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

// Package retry is the application's retry policy for calls to remote
// services: it decides which failures are transient and how long the service
// asked callers to wait. Adapters describe their errors through the
// StatusError and DelayHint interfaces, so errors.As works without importing
// them.
package retry

import (
	"errors"
	"net"
	"net/url"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// StatusError is implemented by errors that carry a remote service's HTTP
// status code. RateLimited reports whether the response carried rate-limit
// information, which makes a 403 transient.
type StatusError interface {
	error
	HTTPStatus() int
	RateLimited() bool
}

// DelayHint is implemented by errors that know when a retry may succeed, for
// example from a Retry-After or rate-limit reset header.
type DelayHint interface {
	error
	RetryDelay() *time.Duration
}

// Delay returns the delay the remote service asked for before retrying, or nil
// if the error carries no such hint.
func Delay(err error) *time.Duration {
	var hint DelayHint
	if errors.As(err, &hint) {
		return hint.RetryDelay()
	}
	return nil
}

// IsRetriable determines if a failed remote call should be retried.
// Returns true for transient errors that might succeed on retry:
// - Network errors (timeout, connection refused, etc.)
// - HTTP 429 (rate limit)
// - HTTP 5xx (server errors)
// Returns false for permanent errors that won't succeed on retry:
// - HTTP 403 (forbidden - org restrictions, unless rate limited)
// - HTTP 404 (not found - deleted PR/issue)
// - HTTP 401 (unauthorized - auth issues)
func IsRetriable(err error) bool {
	if err == nil {
		return false
	}

	// Structured errors from adapters carry their status code.
	var statusErr StatusError
	if errors.As(err, &statusErr) {
		return isRetriableStatusCode(statusErr.HTTPStatus(), statusErr.RateLimited())
	}

	// Check for network errors
	var netErr net.Error
	if errors.As(err, &netErr) {
		if netErr.Timeout() {
			return true
		}
		return true // Connection errors are retriable
	}

	// Check for connection refused and other syscall errors
	var sysErr syscall.Errno
	if errors.As(err, &sysErr) {
		// Connection refused, connection reset, etc. are retriable
		return true
	}

	// Check for URL errors (often wrap network errors)
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		// If it's a timeout or temporary error, retry
		if urlErr.Timeout() || urlErr.Temporary() {
			return true
		}
		// Recursively check the underlying error
		return IsRetriable(urlErr.Err)
	}

	// Parse error message for HTTP status codes (legacy path for unstructured errors)
	// Format: "github: API status %d: %s" or similar patterns containing "status <code>"
	errStr := err.Error()

	// Look for "status" followed by a number
	statusIdx := strings.Index(errStr, "status")
	if statusIdx == -1 {
		// No status code in error, check if it's a generic network error
		// Most other errors are likely network-related and should be retriable
		return true
	}

	// Extract status code from error message
	// Format: "github: subject status 403: ..."
	parts := strings.Fields(errStr[statusIdx:])
	if len(parts) < 2 {
		return true // Can't parse, assume retriable
	}

	// parts[1] might be "403:" so strip any trailing colon
	statusStr := strings.TrimSuffix(parts[1], ":")
	statusCode, parseErr := strconv.Atoi(statusStr)
	if parseErr != nil {
		return true // Can't parse status code, assume retriable
	}

	return isRetriableStatusCode(statusCode, false)
}

// isRetriableStatusCode determines if an HTTP status code indicates a retriable error.
// The isRateLimited parameter indicates if rate limit headers were present (for 403 responses).
func isRetriableStatusCode(statusCode int, isRateLimited bool) bool {
	switch statusCode {
	case 429: // Rate limit - definitely retriable
		return true
	case 500, 502, 503, 504: // Server errors - retriable
		return true
	case 403:
		// 403 is retriable if it's due to rate limiting, otherwise permanent
		return isRateLimited
	case 404, 401: // Permanent errors - not retriable
		return false
	default:
		// Unknown status code - be conservative and retry
		// 4xx errors (except 403, 404, 401) might be retriable (e.g., 408 Request Timeout)
		if statusCode >= 500 {
			return true // All 5xx are retriable
		}
		if statusCode == 408 { // Request Timeout
			return true
		}
		// Other 4xx errors - assume not retriable
		return false
	}
}
