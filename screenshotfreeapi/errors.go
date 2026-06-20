// Package screenshotfreeapi provides a Go client for the ScreenshotFreeAPI.
// It covers screenshots, jobs, auth, billing, workspaces, monitors,
// integrations, and webhook verification.
package screenshotfreeapi

import (
	"fmt"
	"time"
)

// ScreenshotFreeAPIError is the base error type returned by the
// ScreenshotFreeAPI when the server responds with a 4xx or 5xx status code.
type ScreenshotFreeAPIError struct {
	// StatusCode is the HTTP status code returned by the API.
	StatusCode int
	// Code is the machine-readable error code from the response body.
	Code string
	// Message is the human-readable error description from the response body.
	Message string
	// Details holds optional structured validation details from the response.
	Details []interface{}
}

// Error implements the error interface.
func (e *ScreenshotFreeAPIError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("screenshotfreeapi: %s (HTTP %d): %s", e.Code, e.StatusCode, e.Message)
	}
	return fmt.Sprintf("screenshotfreeapi: HTTP %d: %s", e.StatusCode, e.Message)
}

// AuthenticationError is returned when the API key or JWT is missing or invalid
// (HTTP 401).
type AuthenticationError struct {
	*ScreenshotFreeAPIError
}

// ForbiddenError is returned when the API key has been revoked or the account
// is suspended (HTTP 403).
type ForbiddenError struct {
	*ScreenshotFreeAPIError
}

// NotFoundError is returned when the requested resource does not exist or is
// not owned by the authenticated key (HTTP 404).
type NotFoundError struct {
	*ScreenshotFreeAPIError
}

// ValidationError is returned when the request body fails schema validation
// (HTTP 400).
type ValidationError struct {
	*ScreenshotFreeAPIError
}

// RateLimitError is returned when the per-key rate limit is exceeded (HTTP 429
// without a QuotaExceeded body code).
// RetryAfter is the number of seconds to wait before retrying, parsed from the
// Retry-After response header.
type RateLimitError struct {
	*ScreenshotFreeAPIError
	// RetryAfter is the number of seconds the caller should wait before retrying.
	RetryAfter int
}

// QuotaExceededError is returned when the monthly screenshot quota for the
// current plan has been exhausted (HTTP 429 with error code "QuotaExceeded").
type QuotaExceededError struct {
	*ScreenshotFreeAPIError
}

// PaymentRequiredError is returned when the subscription is cancelled or a
// payment is overdue (HTTP 402).
type PaymentRequiredError struct {
	*ScreenshotFreeAPIError
}

// JobFailedError is returned by WaitForJob / Screenshots.*AndWait when the
// remote job transitions to the "failed" status before completing.
type JobFailedError struct {
	// JobID is the identifier of the failed job.
	JobID string
	// Reason is the error message from the job status response.
	Reason string
}

// Error implements the error interface.
func (e *JobFailedError) Error() string {
	return fmt.Sprintf("screenshotfreeapi: job %s failed: %s", e.JobID, e.Reason)
}

// JobTimeoutError is returned by WaitForJob / Screenshots.*AndWait when the
// polling loop exceeds the configured timeout duration.
type JobTimeoutError struct {
	// JobID is the identifier of the job that timed out.
	JobID string
	// Timeout is the duration that was exceeded.
	Timeout time.Duration
}

// Error implements the error interface.
func (e *JobTimeoutError) Error() string {
	return fmt.Sprintf("screenshotfreeapi: job %s did not complete within %s", e.JobID, e.Timeout)
}
