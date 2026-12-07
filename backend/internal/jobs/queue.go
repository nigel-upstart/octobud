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

package jobs

import (
	"context"
	"time"

	"github.com/octobud-hq/octobud/backend/internal/db"
)

// Queue names for different job types
const (
	QueueProcessNotification      = "process_notification"
	QueueApplyRule                = "apply_rule"
	QueueSyncOlder                = "sync_older"
	QueueApplyRulesToNotification = "apply_rules_to_notification"
)

// Default configuration
const (
	DefaultMaxAttempts       = db.DefaultJobMaxAttempts
	DefaultVisibilityTimeout = 5 * time.Minute
)

// ErrNoJobAvailable is returned when Dequeue finds no jobs to process
var ErrNoJobAvailable = db.ErrNoJobAvailable

// Job represents a queued job with its metadata
type Job = db.Job

// EnqueueParams contains parameters for enqueueing a new job
type EnqueueParams = db.EnqueueJobParams

// QueueStats contains statistics about the job queue
type QueueStats = db.JobQueueStats

// JobQueue is the port to the persistent job queue the scheduler's workers
// consume. Implementations (the SQLite adapter, internal/db/sqlite/jobqueue)
// must deliver each job at least once: a dequeued job is hidden from other
// workers until it is acked, nacked, or reset by ResetStale after the
// visibility timeout. Nack retries the job with exponential backoff until it
// has used MaxAttempts, then dead-letters it (keeps it as failed).
type JobQueue interface {
	// Enqueue adds a job to the queue
	Enqueue(ctx context.Context, params EnqueueParams) (int64, error)

	// Dequeue atomically claims the next available job from a queue
	// Returns ErrNoJobAvailable if no jobs are available
	Dequeue(ctx context.Context, queue string) (*Job, error)

	// Ack marks a job as successfully completed (deletes it)
	Ack(ctx context.Context, jobID int64) error

	// Nack marks a job as failed - will retry with backoff or dead-letter
	Nack(ctx context.Context, jobID int64, err error) error

	// NackWithDelay marks a job as failed with a minimum retry delay.
	// This is useful when the server provides a Retry-After header.
	// The actual delay will be max(minDelay, calculatedBackoff).
	NackWithDelay(ctx context.Context, jobID int64, err error, minDelay time.Duration) error

	// ResetStale reclaims jobs stuck in "processing" state (crashed workers)
	ResetStale(ctx context.Context, timeout time.Duration) (int64, error)

	// AllStats returns overall statistics across all queues
	AllStats(ctx context.Context) (QueueStats, error)
}
