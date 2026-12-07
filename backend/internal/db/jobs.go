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

package db

import (
	"errors"
	"time"
)

// Records exchanged with the persistent job queue. The queue port itself is
// jobs.JobQueue; its records live here, in the persistence port, so that the
// SQLite adapter can implement it without importing the application.

// DefaultJobMaxAttempts is the number of attempts a job gets when
// EnqueueJobParams.MaxAttempts is zero or negative.
const DefaultJobMaxAttempts = 5

// ErrNoJobAvailable is returned by Dequeue when no job is ready to run.
var ErrNoJobAvailable = errors.New("no job available")

// Job is a queued job with its metadata.
type Job struct {
	ID          int64
	Queue       string
	Payload     []byte
	Attempts    int
	MaxAttempts int
	CreatedAt   time.Time
	ScheduledAt time.Time
}

// EnqueueJobParams contains parameters for enqueueing a new job.
type EnqueueJobParams struct {
	Queue       string
	Payload     []byte
	MaxAttempts int           // Default: DefaultJobMaxAttempts
	Delay       time.Duration // For delayed/scheduled jobs
}

// JobQueueStats counts the jobs in a queue by state.
type JobQueueStats struct {
	Pending    int64
	Processing int64
	Failed     int64
}
