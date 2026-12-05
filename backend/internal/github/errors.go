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

package github

import (
	"fmt"
	"time"
)

// APIError represents an error from the GitHub API with optional retry information.
// It captures response headers that indicate when the client should retry, and
// implements the application's retry.StatusError and retry.DelayHint ports.
type APIError struct {
	StatusCode     int            // HTTP status code
	Message        string         // Error message from response body
	RetryAfter     *time.Duration // Parsed from Retry-After header (seconds to wait)
	RateLimitReset *time.Time     // Parsed from x-ratelimit-reset header (UTC timestamp)
}

// Error implements the error interface.
func (e *APIError) Error() string {
	return fmt.Sprintf("github: API status %d: %s", e.StatusCode, e.Message)
}

// HTTPStatus returns the response status code.
func (e *APIError) HTTPStatus() int { return e.StatusCode }

// RateLimited reports whether the response carried a rate-limit reset time.
func (e *APIError) RateLimited() bool { return e.RateLimitReset != nil }

// RetryDelay returns the recommended duration to wait before retrying.
// It prefers RetryAfter if set, otherwise calculates from RateLimitReset.
// Returns nil if no retry information is available.
func (e *APIError) RetryDelay() *time.Duration {
	if e.RetryAfter != nil {
		return e.RetryAfter
	}
	if e.RateLimitReset != nil {
		delay := time.Until(*e.RateLimitReset)
		if delay > 0 {
			return &delay
		}
	}
	return nil
}

// IsRateLimitError returns true if this is a rate limit error (429 or 403 with rate limit).
func (e *APIError) IsRateLimitError() bool {
	return e.StatusCode == 429 || (e.StatusCode == 403 && e.RateLimitReset != nil)
}

// IsServerError returns true if this is a server error (5xx).
func (e *APIError) IsServerError() bool {
	return e.StatusCode >= 500 && e.StatusCode < 600
}
