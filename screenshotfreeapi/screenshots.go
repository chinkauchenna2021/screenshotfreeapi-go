package screenshotfreeapi

import (
	"context"
	"net/http"
	"time"
)

// WaitOptions configures the polling behaviour of the *AndWait methods and
// Screenshots.Wait.
type WaitOptions struct {
	// PollInterval is how often to check job status. Defaults to 2 seconds.
	PollInterval time.Duration
	// Timeout is the maximum time to wait for the job to complete.
	// Defaults to 120 seconds.
	Timeout time.Duration
	// OnProgress is an optional callback invoked after each status poll.
	// It receives the most recent JobStatusResponse so the caller can display
	// progress to end users.
	OnProgress func(JobStatusResponse)
}

// Screenshots provides methods for submitting screenshot capture jobs.
type Screenshots struct {
	http *httpClient
}

// Web enqueues a web screenshot job and returns a JobAccepted response.
//
// The job runs asynchronously. Use Jobs.GetStatus / Jobs.GetResult to poll, or
// call WebAndWait to block until completion.
func (s *Screenshots) Web(ctx context.Context, opts WebScreenshotOptions) (*JobAccepted, error) {
	raw, err := s.http.do(ctx, http.MethodPost, "/screenshots/web", opts, nil, "")
	if err != nil {
		return nil, err
	}
	var result JobAccepted
	if err := decode(raw, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Mobile enqueues a mobile app screenshot job and returns a JobAccepted response.
//
// The job runs asynchronously. Use Jobs.GetStatus / Jobs.GetResult to poll, or
// call MobileAndWait to block until completion.
func (s *Screenshots) Mobile(ctx context.Context, opts MobileScreenshotOptions) (*JobAccepted, error) {
	raw, err := s.http.do(ctx, http.MethodPost, "/screenshots/mobile", opts, nil, "")
	if err != nil {
		return nil, err
	}
	var result JobAccepted
	if err := decode(raw, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// HTML enqueues an HTML-string screenshot job and returns a JobAccepted response.
//
// The job runs asynchronously. Use Jobs.GetStatus / Jobs.GetResult to poll, or
// call HTMLAndWait to block until completion.
func (s *Screenshots) HTML(ctx context.Context, opts HtmlScreenshotOptions) (*JobAccepted, error) {
	raw, err := s.http.do(ctx, http.MethodPost, "/screenshots/html", opts, nil, "")
	if err != nil {
		return nil, err
	}
	var result JobAccepted
	if err := decode(raw, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// WebAndWait submits a web screenshot job and blocks until it completes,
// returning the final JobResult.
//
// Pass nil for waitOpts to use the defaults (2-second poll, 120-second timeout).
func (s *Screenshots) WebAndWait(ctx context.Context, opts WebScreenshotOptions, waitOpts *WaitOptions) (*JobResult, error) {
	accepted, err := s.Web(ctx, opts)
	if err != nil {
		return nil, err
	}
	return s.Wait(ctx, accepted.JobID, waitOpts)
}

// MobileAndWait submits a mobile screenshot job and blocks until it completes,
// returning the final JobResult.
//
// Pass nil for waitOpts to use the defaults (2-second poll, 120-second timeout).
func (s *Screenshots) MobileAndWait(ctx context.Context, opts MobileScreenshotOptions, waitOpts *WaitOptions) (*JobResult, error) {
	accepted, err := s.Mobile(ctx, opts)
	if err != nil {
		return nil, err
	}
	return s.Wait(ctx, accepted.JobID, waitOpts)
}

// HTMLAndWait submits an HTML screenshot job and blocks until it completes,
// returning the final JobResult.
//
// Pass nil for waitOpts to use the defaults (2-second poll, 120-second timeout).
func (s *Screenshots) HTMLAndWait(ctx context.Context, opts HtmlScreenshotOptions, waitOpts *WaitOptions) (*JobResult, error) {
	accepted, err := s.HTML(ctx, opts)
	if err != nil {
		return nil, err
	}
	return s.Wait(ctx, accepted.JobID, waitOpts)
}

// Wait polls GET /jobs/{jobID}/status until the job reaches a terminal state
// ("completed" or "failed"), then fetches and returns the result.
//
// Pass nil for waitOpts to use the defaults (2-second poll, 120-second timeout).
//
// Returns JobFailedError if the job fails, or JobTimeoutError if the polling
// loop exceeds the configured timeout.
func (s *Screenshots) Wait(ctx context.Context, jobID string, waitOpts *WaitOptions) (*JobResult, error) {
	return waitForJob(ctx, s.http, jobID, waitOpts)
}

// waitForJob is the shared polling implementation used by all *AndWait helpers.
func waitForJob(ctx context.Context, hc *httpClient, jobID string, opts *WaitOptions) (*JobResult, error) {
	pollInterval := 2 * time.Second
	timeout := 120 * time.Second
	var onProgress func(JobStatusResponse)

	if opts != nil {
		if opts.PollInterval > 0 {
			pollInterval = opts.PollInterval
		}
		if opts.Timeout > 0 {
			timeout = opts.Timeout
		}
		onProgress = opts.OnProgress
	}

	deadline := time.Now().Add(timeout)
	jobs := &Jobs{http: hc}

	for {
		status, err := jobs.GetStatus(ctx, jobID)
		if err != nil {
			return nil, err
		}

		if onProgress != nil {
			onProgress(*status)
		}

		switch status.Status {
		case "completed":
			return jobs.GetResult(ctx, jobID)
		case "failed":
			return nil, &JobFailedError{JobID: jobID, Reason: status.Error}
		}

		if time.Now().After(deadline) {
			return nil, &JobTimeoutError{JobID: jobID, Timeout: timeout}
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(pollInterval):
		}
	}
}
