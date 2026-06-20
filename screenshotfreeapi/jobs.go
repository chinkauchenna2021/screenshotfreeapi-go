package screenshotfreeapi

import (
	"context"
	"fmt"
	"net/http"
)

// Jobs provides methods for polling job status and fetching screenshot results.
type Jobs struct {
	http *httpClient
}

// GetStatus polls the current state of a job.
//
// The returned status field cycles through: "queued" → "processing" →
// "completed" (or "failed"). Poll this endpoint until a terminal state is
// reached, then call GetResult.
func (j *Jobs) GetStatus(ctx context.Context, jobID string) (*JobStatusResponse, error) {
	if jobID == "" {
		return nil, fmt.Errorf("screenshotfreeapi: jobID must not be empty")
	}
	raw, err := j.http.do(ctx, http.MethodGet, "/jobs/"+jobID+"/status", nil, nil, "")
	if err != nil {
		return nil, err
	}
	var result JobStatusResponse
	if err := decode(raw, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetResult returns the screenshot URLs and processing metadata for a
// completed job.
//
// This endpoint returns a 404 if the job is not yet completed or does not
// exist. Always check job status with GetStatus before calling GetResult, or
// use the Screenshots.*AndWait helpers which handle polling automatically.
func (j *Jobs) GetResult(ctx context.Context, jobID string) (*JobResult, error) {
	if jobID == "" {
		return nil, fmt.Errorf("screenshotfreeapi: jobID must not be empty")
	}
	raw, err := j.http.do(ctx, http.MethodGet, "/jobs/"+jobID+"/result", nil, nil, "")
	if err != nil {
		return nil, err
	}
	var result JobResult
	if err := decode(raw, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
