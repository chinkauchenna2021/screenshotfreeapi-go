package screenshotfreeapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// httpClient is the internal HTTP transport layer. It handles request
// serialisation, error parsing, and the retry loop with exponential backoff.
type httpClient struct {
	baseURL    string
	apiKey     string
	client     *http.Client
	maxRetries int
	retryDelay time.Duration
}

// apiError is the shape of the JSON error body returned by the ScreenshotFreeAPI.
type apiError struct {
	Error   string        `json:"error"`
	Message string        `json:"message"`
	Details []interface{} `json:"details"`
}

// do executes an HTTP request and returns the raw response body.
//
// Parameters:
//   - ctx: request context (used for cancellation and deadlines).
//   - method: HTTP verb ("GET", "POST", "PATCH", "DELETE").
//   - path: URL path starting with "/" (e.g. "/screenshots/web").
//   - body: request body serialised to JSON; pass nil for no body.
//   - query: optional URL query parameters.
//   - authHeader: the full value for the Authorization header. When empty the
//     client falls back to "Bearer {apiKey}".
//
// Retries are performed on 429 and 5xx responses using exponential backoff.
func (h *httpClient) do(
	ctx context.Context,
	method, path string,
	body interface{},
	query map[string]string,
	authHeader string,
) ([]byte, error) {
	var lastErr error

	for attempt := 0; attempt <= h.maxRetries; attempt++ {
		if attempt > 0 {
			delay := h.retryDelay * (1 << (attempt - 1)) // 1s, 2s, 4s
			select {
			case <-ctx.Done():
				return nil, fmt.Errorf("screenshotfreeapi: %w", ctx.Err())
			case <-time.After(delay):
			}
		}

		rawBytes, retryAfter, err := h.doOnce(ctx, method, path, body, query, authHeader)
		if err == nil {
			return rawBytes, nil
		}

		// Decide whether to retry.
		switch e := err.(type) {
		case *RateLimitError:
			// Respect Retry-After header if present.
			if e.RetryAfter > 0 {
				wait := time.Duration(e.RetryAfter) * time.Second
				select {
				case <-ctx.Done():
					return nil, fmt.Errorf("screenshotfreeapi: %w", ctx.Err())
				case <-time.After(wait):
				}
			} else {
				delay := h.retryDelay * (1 << attempt)
				select {
				case <-ctx.Done():
					return nil, fmt.Errorf("screenshotfreeapi: %w", ctx.Err())
				case <-time.After(delay):
				}
			}
			lastErr = err
			continue
		case *ScreenshotFreeAPIError:
			if e.StatusCode >= 500 {
				lastErr = err
				_ = retryAfter
				continue
			}
			// 4xx errors (except 429) are not retried.
			return nil, err
		default:
			// Network-level errors — retry.
			lastErr = err
			continue
		}
	}

	return nil, lastErr
}

// doOnce performs a single HTTP round-trip without any retry logic.
// It returns the response body bytes, the parsed Retry-After value (seconds),
// and an error if the response indicates a failure.
func (h *httpClient) doOnce(
	ctx context.Context,
	method, path string,
	body interface{},
	query map[string]string,
	authHeader string,
) ([]byte, int, error) {
	var bodyReader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return nil, 0, fmt.Errorf("screenshotfreeapi: marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(encoded)
	}

	url := h.baseURL + path
	if len(query) > 0 {
		parts := make([]string, 0, len(query))
		for k, v := range query {
			parts = append(parts, k+"="+v)
		}
		url += "?" + strings.Join(parts, "&")
	}

	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return nil, 0, fmt.Errorf("screenshotfreeapi: create request: %w", err)
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "screenshotfreeapi-go/1.0.0")

	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	} else if h.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+h.apiKey)
	}

	resp, err := h.client.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("screenshotfreeapi: execute request: %w", err)
	}
	defer resp.Body.Close()

	rawBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, 0, fmt.Errorf("screenshotfreeapi: read response body: %w", err)
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return rawBody, 0, nil
	}

	// Parse Retry-After header.
	retryAfter := 0
	if ra := resp.Header.Get("Retry-After"); ra != "" {
		if secs, parseErr := strconv.Atoi(ra); parseErr == nil {
			retryAfter = secs
		}
	}

	// Parse error body.
	var apiErr apiError
	_ = json.Unmarshal(rawBody, &apiErr)

	base := &ScreenshotFreeAPIError{
		StatusCode: resp.StatusCode,
		Code:       apiErr.Error,
		Message:    apiErr.Message,
		Details:    apiErr.Details,
	}
	if base.Message == "" {
		base.Message = http.StatusText(resp.StatusCode)
	}

	switch resp.StatusCode {
	case http.StatusBadRequest:
		return nil, 0, &ValidationError{base}
	case http.StatusUnauthorized:
		return nil, 0, &AuthenticationError{base}
	case http.StatusPaymentRequired:
		return nil, 0, &PaymentRequiredError{base}
	case http.StatusForbidden:
		return nil, 0, &ForbiddenError{base}
	case http.StatusNotFound:
		return nil, 0, &NotFoundError{base}
	case http.StatusTooManyRequests:
		if apiErr.Error == "QuotaExceeded" {
			return nil, retryAfter, &QuotaExceededError{base}
		}
		return nil, retryAfter, &RateLimitError{ScreenshotFreeAPIError: base, RetryAfter: retryAfter}
	default:
		return nil, 0, base
	}
}

// decode unmarshals rawBytes into dest.
func decode(rawBytes []byte, dest interface{}) error {
	if err := json.Unmarshal(rawBytes, dest); err != nil {
		return fmt.Errorf("screenshotfreeapi: decode response: %w", err)
	}
	return nil
}
