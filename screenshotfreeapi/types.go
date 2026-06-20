package screenshotfreeapi

// Dimensions represents a custom viewport width and height in pixels.
type Dimensions struct {
	// Width is the viewport width in pixels.
	Width int `json:"width"`
	// Height is the viewport height in pixels.
	Height int `json:"height"`
}

// CustomStorage configures a bring-your-own S3 bucket for screenshot storage.
// Requires the BUSINESS plan.
type CustomStorage struct {
	// Bucket is the S3 bucket name.
	Bucket string `json:"bucket"`
	// Region is the AWS region of the bucket (e.g. "us-east-1").
	Region string `json:"region"`
	// AccessKeyID is the AWS access key ID with write permissions to the bucket.
	AccessKeyID string `json:"accessKeyId"`
	// SecretAccessKey is the AWS secret access key.
	SecretAccessKey string `json:"secretAccessKey"`
	// Prefix is an optional path prefix within the bucket.
	Prefix string `json:"prefix,omitempty"`
}

// VideoOptions configures video recording for web screenshots.
// Requires the GROWTH plan.
type VideoOptions struct {
	// Duration is the length of the recording in seconds.
	Duration int `json:"duration,omitempty"`
	// FPS is the frames-per-second for the video (e.g. 30).
	FPS int `json:"fps,omitempty"`
}

// WebScreenshotOptions holds all parameters for a web screenshot request.
type WebScreenshotOptions struct {
	// URL is the page to capture. Must be a publicly reachable HTTPS URL.
	URL string `json:"url"`
	// Description triggers AI-powered element targeting. Provide a plain-English
	// description such as "the pricing table" and Claude will locate the element.
	Description string `json:"description,omitempty"`
	// Element is a CSS selector to capture instead of the full viewport.
	Element string `json:"element,omitempty"`
	// Dimensions sets a custom viewport size before capturing.
	Dimensions *Dimensions `json:"dimensions,omitempty"`
	// FullPage captures the entire scrollable page height when true.
	FullPage bool `json:"fullPage,omitempty"`
	// Scrolling records a scrolling video when true (requires VideoOptions).
	Scrolling bool `json:"scrolling,omitempty"`
	// Format is the output image format: "png" (default), "jpeg", "webp", or "pdf".
	Format string `json:"format,omitempty"`
	// PaperSize sets the PDF paper size (e.g. "A4"). Only used when Format is "pdf".
	PaperSize string `json:"paperSize,omitempty"`
	// BlockAds removes ad elements before capture when true. Requires STARTER plan.
	BlockAds bool `json:"blockAds,omitempty"`
	// AcceptCookies automatically dismisses cookie consent banners when true.
	AcceptCookies bool `json:"acceptCookies,omitempty"`
	// Stealth enables stealth mode to bypass bot-detection. Requires BUSINESS plan.
	Stealth bool `json:"stealth,omitempty"`
	// ProxyLocation routes the request through a specific geographic proxy.
	// Example values: "us-east", "eu-west". Requires BUSINESS plan.
	ProxyLocation string `json:"proxyLocation,omitempty"`
	// Video configures video capture options. Requires GROWTH plan.
	Video *VideoOptions `json:"video,omitempty"`
	// BypassCache forces a fresh capture, ignoring any cached screenshot.
	BypassCache bool `json:"bypassCache,omitempty"`
	// Storage configures a custom S3 bucket for this job. Requires BUSINESS plan.
	Storage *CustomStorage `json:"storage,omitempty"`
	// WebhookURL receives a POST callback when the job completes or fails.
	WebhookURL string `json:"webhookUrl,omitempty"`
}

// MobileScreenshotOptions holds all parameters for a mobile app screenshot request.
type MobileScreenshotOptions struct {
	// AppName is the display name of the app to search for (e.g. "Instagram").
	AppName string `json:"appName,omitempty"`
	// Platform specifies which store(s) to capture: "ios", "android", or "both".
	Platform string `json:"platform,omitempty"`
	// BundleID is the package name / bundle identifier
	// (e.g. "com.instagram.android").
	BundleID string `json:"bundleId,omitempty"`
	// IncludeStoreListing returns the store listing screenshots when true.
	IncludeStoreListing bool `json:"includeStoreListing,omitempty"`
	// DeviceEmulation sets the Playwright device preset
	// (e.g. "iPhone 12", "Pixel 5").
	DeviceEmulation string `json:"deviceEmulation,omitempty"`
	// WebhookURL receives a POST callback when the job completes or fails.
	WebhookURL string `json:"webhookUrl,omitempty"`
}

// HtmlScreenshotOptions holds all parameters for an HTML-string screenshot request.
type HtmlScreenshotOptions struct {
	// HTML is the raw HTML markup to render and capture.
	HTML string `json:"html"`
	// Dimensions sets a custom viewport size.
	Dimensions *Dimensions `json:"dimensions,omitempty"`
	// Format is the output image format: "png" (default), "jpeg", "webp".
	Format string `json:"format,omitempty"`
	// FullPage captures the full rendered height when true.
	FullPage bool `json:"fullPage,omitempty"`
	// WebhookURL receives a POST callback when the job completes or fails.
	WebhookURL string `json:"webhookUrl,omitempty"`
}

// JobAccepted is the 202 response body returned when a screenshot job is
// successfully enqueued.
type JobAccepted struct {
	// JobID is the unique identifier for the queued job.
	JobID string `json:"jobId"`
	// Status is always "queued" on creation.
	Status string `json:"status"`
	// StatusURL is the relative path to poll for job status.
	StatusURL string `json:"statusUrl"`
	// EstimatedSeconds is a rough estimate of processing time.
	EstimatedSeconds int `json:"estimatedSeconds"`
}

// JobStatusResponse is returned by GET /jobs/{id}/status.
type JobStatusResponse struct {
	// JobID is the unique job identifier.
	JobID string `json:"jobId"`
	// Status is one of: "queued", "processing", "completed", "failed".
	Status string `json:"status"`
	// Progress is a 0–100 completion percentage.
	Progress int `json:"progress"`
	// Error holds the failure reason when Status is "failed".
	Error string `json:"error"`
	// CreatedAt is an ISO-8601 timestamp of when the job was created.
	CreatedAt string `json:"createdAt"`
	// UpdatedAt is an ISO-8601 timestamp of the most recent status change.
	UpdatedAt string `json:"updatedAt"`
	// CompletedAt is an ISO-8601 timestamp set when the job finishes.
	CompletedAt string `json:"completedAt"`
}

// ScreenshotItem represents a single captured screenshot within a job result.
type ScreenshotItem struct {
	// URL is the presigned S3 URL (or local URL) to download the screenshot.
	URL string `json:"url"`
	// Format is the image format: "png", "jpeg", "webp", or "pdf".
	Format string `json:"format"`
	// Width is the captured image width in pixels.
	Width int `json:"width"`
	// Height is the captured image height in pixels.
	Height int `json:"height"`
	// CapturedAt is an ISO-8601 timestamp of when the screenshot was taken.
	CapturedAt string `json:"capturedAt"`
	// Selector is the CSS selector used for element targeting, if any.
	Selector string `json:"selector"`
}

// JobResult is returned by GET /jobs/{id}/result once the job is completed.
type JobResult struct {
	// JobID is the unique job identifier.
	JobID string `json:"jobId"`
	// Type indicates the job category: "web", "mobile", or "html".
	Type string `json:"type"`
	// Screenshots is the list of captured images.
	Screenshots []ScreenshotItem `json:"screenshots"`
	// Metadata contains processing details such as AI selector info and timing.
	Metadata map[string]interface{} `json:"metadata"`
}

// RegisterResult is returned by POST /auth/register.
type RegisterResult struct {
	// UserID is the newly created user's unique identifier.
	UserID string `json:"userId"`
	// Email is the registered email address.
	Email string `json:"email"`
	// APIKey is the raw API key shown exactly once — store it securely.
	APIKey string `json:"apiKey"`
}

// TokenResult is returned by POST /auth/token and POST /auth/refresh.
type TokenResult struct {
	// Token is the signed JWT for use on billing, workspace, and monitor endpoints.
	Token string `json:"token"`
	// ExpiresAt is the ISO-8601 expiry timestamp of the token.
	ExpiresAt string `json:"expiresAt"`
}

// PlanInfo describes a single subscription plan tier.
type PlanInfo struct {
	// ID is the machine-readable plan identifier (e.g. "starter").
	ID string `json:"id"`
	// Name is the human-readable plan name (e.g. "Starter").
	Name string `json:"name"`
	// Price is the monthly price in USD.
	Price float64 `json:"price"`
	// ScreenshotsPerMonth is the included screenshot quota.
	ScreenshotsPerMonth int `json:"screenshotsPerMonth"`
	// RequestsPerMinute is the rate limit for this plan.
	RequestsPerMinute int `json:"requestsPerMinute"`
	// Features lists the plan's included features.
	Features []string `json:"features"`
}

// SubscriptionInfo describes the authenticated user's active subscription.
type SubscriptionInfo struct {
	// Plan is the current plan identifier.
	Plan string `json:"plan"`
	// Status is the subscription status (e.g. "active", "cancelled").
	Status string `json:"status"`
	// ScreenshotsUsed is the number of screenshots consumed this billing period.
	ScreenshotsUsed int `json:"screenshotsUsed"`
	// ScreenshotsLimit is the total allowed screenshots for the billing period.
	ScreenshotsLimit int `json:"screenshotsLimit"`
	// RenewsAt is the ISO-8601 date of the next billing cycle.
	RenewsAt string `json:"renewsAt"`
	// CancelledAt is set when the subscription has been cancelled.
	CancelledAt string `json:"cancelledAt,omitempty"`
}

// UsageDay represents screenshot consumption on a single day.
type UsageDay struct {
	// Date is the ISO-8601 date string (YYYY-MM-DD).
	Date string `json:"date"`
	// Count is the number of screenshots captured on this date.
	Count int `json:"count"`
}

// UpgradeResult is returned by POST /billing/upgrade.
type UpgradeResult struct {
	// PaymentLink is the Flutterwave checkout URL when a payment step is required.
	PaymentLink string `json:"paymentLink,omitempty"`
	// Plan is the target plan identifier.
	Plan string `json:"plan"`
	// Message is a human-readable status message.
	Message string `json:"message"`
}

// VerifyPaymentResult is returned by GET /billing/verify.
type VerifyPaymentResult struct {
	// Status indicates whether the payment was verified (e.g. "success").
	Status string `json:"status"`
	// Message is a human-readable description of the verification result.
	Message string `json:"message"`
}

// WorkspaceMember represents a single member of a workspace.
type WorkspaceMember struct {
	// UserID is the member's unique identifier.
	UserID string `json:"userId"`
	// Name is the member's display name.
	Name string `json:"name"`
	// Email is the member's email address.
	Email string `json:"email"`
	// Role is the member's role: "owner", "admin", or "member".
	Role string `json:"role"`
	// JoinedAt is the ISO-8601 timestamp of when the member joined.
	JoinedAt string `json:"joinedAt"`
}

// Workspace represents a team workspace that shares an API key pool.
type Workspace struct {
	// WorkspaceID is the unique workspace identifier.
	WorkspaceID string `json:"workspaceId"`
	// Name is the workspace display name.
	Name string `json:"name"`
	// OwnerID is the user ID of the workspace owner.
	OwnerID string `json:"ownerId"`
	// Members is the list of workspace members including the owner.
	Members []WorkspaceMember `json:"members"`
	// CreatedAt is the ISO-8601 timestamp of workspace creation.
	CreatedAt string `json:"createdAt"`
}

// CreateWorkspaceOptions holds the parameters for creating a new workspace.
type CreateWorkspaceOptions struct {
	// Name is the workspace display name.
	Name string `json:"name"`
}

// InviteMemberOptions holds parameters for inviting a user to a workspace.
type InviteMemberOptions struct {
	// Email is the email address of the user to invite.
	Email string `json:"email"`
	// Role is the role to assign: "admin" or "member".
	Role string `json:"role,omitempty"`
}

// UpdateMemberOptions holds parameters for changing a workspace member's role.
type UpdateMemberOptions struct {
	// Role is the new role to assign: "admin" or "member".
	Role string `json:"role"`
}

// CreateMonitorOptions holds the parameters for creating a new app monitor.
type CreateMonitorOptions struct {
	// AppID is the app store identifier or bundle ID to monitor.
	AppID string `json:"appId"`
	// Platform specifies which store to monitor: "ios" or "android".
	Platform string `json:"platform"`
	// Schedule is a cron expression defining how often to run (e.g. "0 9 * * *").
	Schedule string `json:"schedule"`
	// WebhookURL receives a POST callback when a change is detected.
	WebhookURL string `json:"webhookUrl"`
	// DiffThreshold is the minimum pixel-change ratio (0–1) required to trigger
	// a webhook. Defaults to 0 (any change triggers).
	DiffThreshold float64 `json:"diffThreshold,omitempty"`
}

// Monitor represents a scheduled recurring app monitor.
type Monitor struct {
	// MonitorID is the unique monitor identifier.
	MonitorID string `json:"monitorId"`
	// AppID is the app store identifier being monitored.
	AppID string `json:"appId"`
	// Platform is "ios" or "android".
	Platform string `json:"platform"`
	// Schedule is the cron expression for the run frequency.
	Schedule string `json:"schedule"`
	// NextRunAt is the ISO-8601 timestamp of the next scheduled run.
	NextRunAt string `json:"nextRunAt"`
	// Active indicates whether the monitor is currently enabled.
	Active bool `json:"active"`
}

// MonitorRun represents a single execution of a monitor.
type MonitorRun struct {
	// RunID is the unique identifier for this run.
	RunID string `json:"runId"`
	// CapturedAt is the ISO-8601 timestamp when the screenshot was taken.
	CapturedAt string `json:"capturedAt"`
	// Version is the detected app version at the time of capture.
	Version string `json:"version"`
	// DiffRatio is the fraction of pixels that changed since the previous run
	// (0.0 = no change, 1.0 = completely different).
	DiffRatio float64 `json:"diffRatio"`
	// ScreenshotURL is the presigned URL to the captured screenshot.
	ScreenshotURL string `json:"screenshotUrl"`
	// Changed indicates whether the diff ratio exceeded the monitor's threshold.
	Changed bool `json:"changed"`
}

// ZapierSubscribeOptions holds parameters for registering a Zapier webhook.
type ZapierSubscribeOptions struct {
	// Event is the trigger event name (e.g. "job.completed").
	Event string `json:"event"`
	// TargetURL is the Zapier webhook URL to call when the event fires.
	TargetURL string `json:"targetUrl"`
}

// ZapierSubscription is the response from POST /integrations/zapier/subscribe.
type ZapierSubscription struct {
	// ID is the unique identifier for this subscription.
	ID string `json:"id"`
	// Event is the subscribed event name.
	Event string `json:"event"`
	// TargetURL is the registered Zapier webhook URL.
	TargetURL string `json:"targetUrl"`
	// CreatedAt is the ISO-8601 timestamp of subscription creation.
	CreatedAt string `json:"createdAt"`
}

// HealthResult is returned by GET /health.
type HealthResult struct {
	// Status is "ok" when all services are healthy.
	Status string `json:"status"`
	// Version is the deployed API version string.
	Version string `json:"version"`
	// Uptime is the number of seconds the process has been running.
	Uptime float64 `json:"uptime"`
	// Services maps service names to their status strings
	// (e.g. {"postgres": "ok", "redis": "ok"}).
	Services map[string]string `json:"services"`
}
