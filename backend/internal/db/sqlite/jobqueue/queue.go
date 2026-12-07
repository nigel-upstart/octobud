// Copyright (C) 2025 Austin Beattie
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as
// published by the Free Software Foundation, either version 3 of the
// License, or (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

// Package jobqueue is the SQLite implementation of the application's
// persistent job queue port (jobs.JobQueue).
package jobqueue

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"time"

	"github.com/octobud-hq/octobud/backend/internal/db"
	"github.com/octobud-hq/octobud/backend/internal/db/sqlite"
)

// Jitter configuration for exponential backoff
const (
	// jitterFactor is the range of randomization applied to backoff.
	// 0.5 means the actual delay will be between 50% and 150% of the base backoff.
	jitterFactor = 0.5
)

// Queue is a persistent job queue stored in the SQLite jobs table. It
// implements jobs.JobQueue: delivery is at least once, a dequeued job is
// invisible until it is acked, nacked or reset as stale, and failed jobs are
// retried with exponential backoff until they run out of attempts and are
// dead-lettered (kept with status "failed").
type Queue struct {
	queries *sqlite.Queries
}

// New creates a job queue on the given SQLite database, which must have the
// jobs table from the migrations.
func New(sqlDB *sql.DB) *Queue {
	return &Queue{
		queries: sqlite.New(sqlDB),
	}
}

// Enqueue adds a job to the queue
func (q *Queue) Enqueue(ctx context.Context, params db.EnqueueJobParams) (int64, error) {
	maxAttempts := params.MaxAttempts
	if maxAttempts <= 0 {
		maxAttempts = db.DefaultJobMaxAttempts
	}

	scheduledAt := time.Now().UTC()
	if params.Delay > 0 {
		scheduledAt = scheduledAt.Add(params.Delay)
	}

	// Retry on SQLITE_BUSY to handle concurrent access
	job, err := db.RetryOnBusy(ctx, func() (sqlite.Job, error) {
		return q.queries.EnqueueJob(ctx, sqlite.EnqueueJobParams{
			Queue:       params.Queue,
			Payload:     string(params.Payload),
			MaxAttempts: int64(maxAttempts),
			ScheduledAt: scheduledAt.Format(time.RFC3339),
		})
	})
	if err != nil {
		return 0, err
	}

	return job.ID, nil
}

// Dequeue atomically claims the next available job from a queue
func (q *Queue) Dequeue(ctx context.Context, queue string) (*db.Job, error) {
	// Retry on SQLITE_BUSY to handle concurrent access
	sqliteJob, err := db.RetryOnBusy(ctx, func() (sqlite.Job, error) {
		return q.queries.DequeueJob(ctx, queue)
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, db.ErrNoJobAvailable
		}
		return nil, err
	}

	createdAt, err := time.Parse(time.RFC3339, sqliteJob.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to parse createdAt: %w", err)
	}
	scheduledAt, err := time.Parse(time.RFC3339, sqliteJob.ScheduledAt)
	if err != nil {
		return nil, fmt.Errorf("failed to parse scheduledAt: %w", err)
	}

	return &db.Job{
		ID:          sqliteJob.ID,
		Queue:       sqliteJob.Queue,
		Payload:     []byte(sqliteJob.Payload),
		Attempts:    int(sqliteJob.Attempts),
		MaxAttempts: int(sqliteJob.MaxAttempts),
		CreatedAt:   createdAt,
		ScheduledAt: scheduledAt,
	}, nil
}

// Ack marks a job as successfully completed
func (q *Queue) Ack(ctx context.Context, jobID int64) error {
	// Retry on SQLITE_BUSY - critical to ensure job is marked complete
	return db.RetryVoidOnBusy(ctx, func() error {
		return q.queries.AckJob(ctx, jobID)
	})
}

// Nack marks a job as failed - will retry with backoff or dead-letter
func (q *Queue) Nack(ctx context.Context, jobID int64, jobErr error) error {
	return q.NackWithDelay(ctx, jobID, jobErr, 0)
}

// NackWithDelay marks a job as failed with an optional minimum retry delay.
// If minDelay is provided (> 0), the actual delay will be max(minDelay, calculatedBackoff).
// This is useful when the server provides a Retry-After header that should be respected.
func (q *Queue) NackWithDelay(
	ctx context.Context,
	jobID int64,
	jobErr error,
	minDelay time.Duration,
) error {
	// Retry all operations on SQLITE_BUSY - critical to ensure job state is updated
	// If Nack fails, the job would be stuck in "processing" state until stale job cleanup

	// Get the job to check attempt count
	job, err := db.RetryOnBusy(ctx, func() (sqlite.Job, error) {
		return q.queries.GetJob(ctx, jobID)
	})
	if err != nil {
		return err
	}

	errStr := sql.NullString{}
	if jobErr != nil {
		errStr = sql.NullString{String: jobErr.Error(), Valid: true}
	}

	// If we've exhausted all attempts, mark as failed (dead letter)
	if job.Attempts >= job.MaxAttempts {
		return db.RetryVoidOnBusy(ctx, func() error {
			return q.queries.NackJobFailed(ctx, sqlite.NackJobFailedParams{
				ID:        jobID,
				LastError: errStr,
			})
		})
	}

	// Calculate exponential backoff with jitter to prevent thundering herd
	backoffDelay := calculateBackoffWithJitter(int(job.Attempts))

	// Use the larger of calculated backoff or server-specified minimum delay
	if minDelay > backoffDelay {
		backoffDelay = minDelay
	}

	nextSchedule := time.Now().UTC().Add(backoffDelay)

	return db.RetryVoidOnBusy(ctx, func() error {
		return q.queries.NackJobRetry(ctx, sqlite.NackJobRetryParams{
			ID:          jobID,
			ScheduledAt: nextSchedule.Format(time.RFC3339),
			LastError:   errStr,
		})
	})
}

// calculateBackoffWithJitter computes an exponential backoff delay with random jitter.
// Base formula: 2^attempts seconds, with ±50% jitter.
// This prevents the thundering herd problem when multiple workers fail at the same time.
func calculateBackoffWithJitter(attempts int) time.Duration {
	// Base exponential backoff: 2s, 4s, 8s, 16s, 32s...
	// Starting at 2s gives a reasonable initial delay for API failures.
	baseBackoffSeconds := math.Pow(2, float64(attempts))
	if baseBackoffSeconds < 2 {
		baseBackoffSeconds = 2
	}

	// Cap at 5 minutes before applying jitter
	const maxBackoffSeconds = 300.0
	if baseBackoffSeconds > maxBackoffSeconds {
		baseBackoffSeconds = maxBackoffSeconds
	}

	// Apply jitter: multiply by random factor between (1-jitterFactor) and (1+jitterFactor)
	// This spreads retries across time to avoid synchronized retry storms
	// #nosec G404 -- math/rand is sufficient for jitter; no security requirement
	jitterMultiplier := 1.0 - jitterFactor + (rand.Float64() * 2 * jitterFactor)
	backoffSeconds := baseBackoffSeconds * jitterMultiplier

	return time.Duration(backoffSeconds * float64(time.Second))
}

// ResetStale reclaims jobs stuck in "processing" state
func (q *Queue) ResetStale(ctx context.Context, timeout time.Duration) (int64, error) {
	cutoff := time.Now().UTC().Add(-timeout)
	// Retry on SQLITE_BUSY
	return db.RetryOnBusy(ctx, func() (int64, error) {
		return q.queries.ResetStaleJobs(ctx, sql.NullString{
			String: cutoff.Format(time.RFC3339),
			Valid:  true,
		})
	})
}

// Stats returns queue statistics for a specific queue
func (q *Queue) Stats(ctx context.Context, queue string) (db.JobQueueStats, error) {
	stats, err := q.queries.GetQueueStats(ctx, queue)
	if err != nil {
		return db.JobQueueStats{}, err
	}
	return db.JobQueueStats{
		Pending:    stats.PendingCount,
		Processing: stats.ProcessingCount,
		Failed:     stats.FailedCount,
	}, nil
}

// AllStats returns overall statistics across all queues
func (q *Queue) AllStats(ctx context.Context) (db.JobQueueStats, error) {
	stats, err := q.queries.GetAllQueueStats(ctx)
	if err != nil {
		return db.JobQueueStats{}, err
	}
	return db.JobQueueStats{
		Pending:    stats.PendingCount,
		Processing: stats.ProcessingCount,
		Failed:     stats.FailedCount,
	}, nil
}
