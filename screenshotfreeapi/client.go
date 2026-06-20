package screenshotfreeapi

import (
	"context"
	"net/http"
	"time"
)

const (
	// DefaultBaseURL is the production ScreenshotFreeAPI endpoint.
	DefaultBaseURL = "https://api.screenshotfreeapi.com"
	// DefaultTimeout is the HTTP client timeout applied to every request.
	DefaultTimeout = 30 * time.Second
	// DefaultMaxRetries is the number of retry attempts on transient failures.
	DefaultMaxRetries = 3
	// DefaultRetryDelay is the base delay for exponential backoff.
	DefaultRetryDelay = 1 * time.Second
)

// ClientOptions configures a Client instance.
type ClientOptions struct {
	// APIKey is the ScreenshotFreeAPI key used as the Bearer token on all requests.
	// It is shown once at registration (POST /auth/register).
	APIKey string
	// BaseURL overrides the default API base URL. Useful for testing against a
	// local server. Defaults to "https://api.screenshotfreeapi.com".
	BaseURL string
	// Timeout sets the HTTP-level timeout for each individual request.
	// Defaults to 30 seconds.
	Timeout time.Duration
	// MaxRetries is the maximum number of retry attempts on 429 and 5xx
	// responses. Defaults to 3.
	MaxRetries int
	// RetryDelay is the base delay for exponential backoff between retries.
	// Actual delays are RetryDelay * 2^(attempt-1). Defaults to 1 second.
	RetryDelay time.Duration
}

// Client is the root ScreenshotFreeAPI client. Create one with NewClient and
// reuse it across your application — it is safe for concurrent use.
//
// Example:
//
//	client := screenshotfreeapi.NewClient(screenshotfreeapi.ClientOptions{APIKey: "sfa_..."})
//	result, err := client.Capture(ctx, "https://example.com", nil)
type Client struct {
	http *httpClient
	// Screenshots provides methods for submitting screenshot jobs.
	Screenshots *Screenshots
	// Jobs provides methods for polling job status and fetching results.
	Jobs *Jobs
	// Auth provides methods for registering accounts and obtaining JWTs.
	Auth *Auth
	// Billing provides methods for managing plans and viewing usage.
	Billing *Billing
	// Workspaces provides methods for creating and managing team workspaces.
	Workspaces *Workspaces
	// Monitors provides methods for scheduling recurring app monitors.
	Monitors *Monitors
	// Integrations provides methods for the Zapier REST Hooks integration.
	Integrations *Integrations
}

// NewClient creates and returns a new Client configured with opts.
//
// Zero-value fields in opts are replaced with sensible defaults:
//   - BaseURL  → "https://api.screenshotfreeapi.com"
//   - Timeout  → 30 seconds
//   - MaxRetries → 3
//   - RetryDelay → 1 second
func NewClient(opts ClientOptions) *Client {
	if opts.BaseURL == "" {
		opts.BaseURL = DefaultBaseURL
	}
	if opts.Timeout == 0 {
		opts.Timeout = DefaultTimeout
	}
	if opts.MaxRetries == 0 {
		opts.MaxRetries = DefaultMaxRetries
	}
	if opts.RetryDelay == 0 {
		opts.RetryDelay = DefaultRetryDelay
	}

	hc := &httpClient{
		baseURL:    opts.BaseURL,
		apiKey:     opts.APIKey,
		maxRetries: opts.MaxRetries,
		retryDelay: opts.RetryDelay,
		client: &http.Client{
			Timeout: opts.Timeout,
		},
	}

	return &Client{
		http:         hc,
		Screenshots:  &Screenshots{http: hc},
		Jobs:         &Jobs{http: hc},
		Auth:         &Auth{http: hc},
		Billing:      &Billing{http: hc},
		Workspaces:   &Workspaces{http: hc},
		Monitors:     &Monitors{http: hc},
		Integrations: &Integrations{http: hc},
	}
}

// Capture is a convenience method that submits a web screenshot job and waits
// for it to complete, returning the final JobResult.
//
// It is equivalent to calling Screenshots.WebAndWait with a nil WaitOptions
// (which uses the default 2-second poll interval and 120-second timeout).
//
// Example:
//
//	result, err := client.Capture(ctx, "https://stripe.com/pricing", &screenshotfreeapi.WebScreenshotOptions{
//	    Description: "the pricing table",
//	    Format:      "png",
//	})
//	if err != nil {
//	    log.Fatal(err)
//	}
//	fmt.Println(result.Screenshots[0].URL)
func (c *Client) Capture(ctx context.Context, url string, opts *WebScreenshotOptions) (*JobResult, error) {
	var webOpts WebScreenshotOptions
	if opts != nil {
		webOpts = *opts
	}
	webOpts.URL = url
	return c.Screenshots.WebAndWait(ctx, webOpts, nil)
}

// Health checks the liveness of the ScreenshotFreeAPI and its backing services.
//
// This endpoint requires no authentication.
func (c *Client) Health(ctx context.Context) (*HealthResult, error) {
	raw, err := c.http.do(ctx, http.MethodGet, "/health", nil, nil, "")
	if err != nil {
		return nil, err
	}
	var result HealthResult
	if err := decode(raw, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
