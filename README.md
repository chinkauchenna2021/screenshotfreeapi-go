# screenshotfreeapi-go

Official Go SDK for the [ScreenshotFreeAPI](https://api.screenshotfreeapi.com) — screenshot-as-a-service for developers.

## Installation

```bash
go get github.com/chinkauchenna2021/screenshotfreeapi-go
```

Requires Go 1.21+. No external dependencies — stdlib only.

---

## Quick Start

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/chinkauchenna2021/screenshotfreeapi-go/screenshotfreeapi"
)

func main() {
    client := screenshotfreeapi.NewClient(screenshotfreeapi.ClientOptions{
        APIKey: "sfa_your_api_key_here",
    })

    result, err := client.Capture(context.Background(), "https://stripe.com/pricing", nil)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println("Screenshot URL:", result.Screenshots[0].URL)
}
```

---

## Configuration

```go
client := screenshotfreeapi.NewClient(screenshotfreeapi.ClientOptions{
    APIKey:     "sfa_...",           // Required
    BaseURL:    "https://api.screenshotfreeapi.com", // Optional, this is the default
    Timeout:    30 * time.Second,    // Optional, default 30s
    MaxRetries: 3,                   // Optional, default 3
    RetryDelay: time.Second,         // Optional, default 1s (base for exponential backoff)
})
```

The client retries automatically on `429 Too Many Requests` and `5xx` server errors
using exponential backoff (1 s, 2 s, 4 s). On `429` it respects the `Retry-After`
response header.

---

## Web Screenshots

### Basic capture

```go
accepted, err := client.Screenshots.Web(ctx, screenshotfreeapi.WebScreenshotOptions{
    URL:    "https://example.com",
    Format: "png",
})
if err != nil {
    log.Fatal(err)
}
fmt.Println("Job ID:", accepted.JobID)
```

### AI-targeted element

```go
result, err := client.Screenshots.WebAndWait(ctx, screenshotfreeapi.WebScreenshotOptions{
    URL:         "https://stripe.com/pricing",
    Description: "the pricing comparison table",
    Format:      "png",
}, nil)
if err != nil {
    log.Fatal(err)
}
fmt.Println("Captured:", result.Screenshots[0].URL)
// result.Metadata["aiSelectorUsed"] == true
// result.Metadata["aiConfidence"]   == 0.92
```

### Full-page screenshot

```go
result, err := client.Screenshots.WebAndWait(ctx, screenshotfreeapi.WebScreenshotOptions{
    URL:      "https://github.com",
    FullPage: true,
    Format:   "jpeg",
    Dimensions: &screenshotfreeapi.Dimensions{
        Width:  1440,
        Height: 900,
    },
}, nil)
```

### CSS selector targeting

```go
result, err := client.Screenshots.WebAndWait(ctx, screenshotfreeapi.WebScreenshotOptions{
    URL:     "https://example.com",
    Element: "#hero-section",
    Format:  "png",
}, nil)
```

### Advanced options

```go
result, err := client.Screenshots.WebAndWait(ctx, screenshotfreeapi.WebScreenshotOptions{
    URL:           "https://example.com",
    Format:        "png",
    BlockAds:      true,
    AcceptCookies: true,
    Stealth:       true,         // BUSINESS plan
    ProxyLocation: "eu-west",   // BUSINESS plan
    BypassCache:   true,
    WebhookURL:    "https://your-app.com/webhook",
    Storage: &screenshotfreeapi.CustomStorage{  // BUSINESS plan
        Bucket:          "my-bucket",
        Region:          "us-east-1",
        AccessKeyID:     "AKIA...",
        SecretAccessKey: "...",
    },
}, nil)
```

### PDF generation

```go
result, err := client.Screenshots.WebAndWait(ctx, screenshotfreeapi.WebScreenshotOptions{
    URL:       "https://example.com",
    Format:    "pdf",
    FullPage:  true,
    PaperSize: "A4",
}, nil)
```

---

## Mobile Screenshots

```go
result, err := client.Screenshots.MobileAndWait(ctx, screenshotfreeapi.MobileScreenshotOptions{
    AppName:             "Instagram",
    Platform:            "both",    // "ios", "android", or "both"
    BundleID:            "com.instagram.android",
    IncludeStoreListing: true,
    DeviceEmulation:     "iPhone 12",
}, nil)
if err != nil {
    log.Fatal(err)
}
for _, shot := range result.Screenshots {
    fmt.Println(shot.URL)
}
```

---

## HTML Rendering

```go
html := `<!DOCTYPE html>
<html><body style="padding:40px;font-family:sans-serif">
  <h1>Invoice #1042</h1>
  <p>Amount due: $99.00</p>
</body></html>`

result, err := client.Screenshots.HTMLAndWait(ctx, screenshotfreeapi.HtmlScreenshotOptions{
    HTML:   html,
    Format: "png",
    Dimensions: &screenshotfreeapi.Dimensions{
        Width:  800,
        Height: 600,
    },
}, nil)
```

---

## Manual Job Polling

Use a context with a deadline for fine-grained timeout control:

```go
// Submit the job.
accepted, err := client.Screenshots.Web(ctx, screenshotfreeapi.WebScreenshotOptions{
    URL: "https://example.com",
})
if err != nil {
    log.Fatal(err)
}

// Poll with a custom context timeout and progress callback.
pollCtx, cancel := context.WithTimeout(ctx, 90*time.Second)
defer cancel()

result, err := client.Screenshots.Wait(pollCtx, accepted.JobID, &screenshotfreeapi.WaitOptions{
    PollInterval: 3 * time.Second,
    Timeout:      90 * time.Second,
    OnProgress: func(status screenshotfreeapi.JobStatusResponse) {
        fmt.Printf("Job %s: %s (%d%%)\n", status.JobID, status.Status, status.Progress)
    },
})
if err != nil {
    log.Fatal(err)
}
fmt.Println(result.Screenshots[0].URL)
```

You can also poll the Jobs service directly:

```go
for {
    status, err := client.Jobs.GetStatus(ctx, jobID)
    if err != nil {
        log.Fatal(err)
    }
    switch status.Status {
    case "completed":
        result, _ := client.Jobs.GetResult(ctx, jobID)
        fmt.Println(result.Screenshots[0].URL)
        return
    case "failed":
        log.Fatalf("Job failed: %s", status.Error)
    }
    time.Sleep(2 * time.Second)
}
```

---

## Authentication

```go
// Register a new account (returns API key — shown once).
reg, err := client.Auth.Register(ctx, "you@example.com", "password123!", "Your Name")
if err != nil {
    log.Fatal(err)
}
fmt.Println("API Key:", reg.APIKey) // store securely — shown once only

// Obtain a management JWT for billing/workspace/monitor endpoints.
token, err := client.Auth.GetToken(ctx, "you@example.com", "password123!")
if err != nil {
    log.Fatal(err)
}

// Renew the JWT before it expires.
newToken, err := client.Auth.RefreshToken(ctx, token.Token)
```

---

## Billing

```go
// List all plans (no auth required).
plans, err := client.Billing.ListPlans(ctx)

// View current subscription (requires JWT).
sub, err := client.Billing.GetCurrentPlan(ctx, jwt)
fmt.Printf("Plan: %s, Usage: %d/%d\n", sub.Plan, sub.ScreenshotsUsed, sub.ScreenshotsLimit)

// View 30-day usage history.
usage, err := client.Billing.GetUsageHistory(ctx, jwt)
for _, day := range usage {
    fmt.Printf("%s: %d screenshots\n", day.Date, day.Count)
}

// Upgrade plan (may return a Flutterwave payment link).
upgrade, err := client.Billing.UpgradePlan(ctx, jwt, "growth")
if upgrade.PaymentLink != "" {
    fmt.Println("Pay here:", upgrade.PaymentLink) // redirect the user
}

// Verify payment after redirect.
verify, err := client.Billing.VerifyPayment(ctx, jwt, txRef)
fmt.Println(verify.Status) // "success"

// Cancel subscription.
msg, err := client.Billing.Cancel(ctx, jwt)
fmt.Println(msg)
```

---

## Workspaces

```go
// Create a workspace.
ws, err := client.Workspaces.Create(ctx, jwt, screenshotfreeapi.CreateWorkspaceOptions{
    Name: "Acme Team",
})

// List workspaces.
workspaces, err := client.Workspaces.List(ctx, jwt)

// Get workspace details.
ws, err := client.Workspaces.Get(ctx, jwt, workspaceID)

// Invite a member.
msg, err := client.Workspaces.InviteMember(ctx, jwt, workspaceID, screenshotfreeapi.InviteMemberOptions{
    Email: "colleague@example.com",
    Role:  "member",
})

// Change a member's role.
msg, err := client.Workspaces.UpdateMember(ctx, jwt, workspaceID, userID, screenshotfreeapi.UpdateMemberOptions{
    Role: "admin",
})

// Remove a member.
msg, err := client.Workspaces.RemoveMember(ctx, jwt, workspaceID, userID)
```

---

## App Monitors

```go
// Create a monitor that checks Instagram daily at 09:00 UTC.
monitor, err := client.Monitors.Create(ctx, jwt, screenshotfreeapi.CreateMonitorOptions{
    AppID:         "com.instagram.android",
    Platform:      "android",
    Schedule:      "0 9 * * *",
    WebhookURL:    "https://your-app.com/monitor-webhook",
    DiffThreshold: 0.05, // alert on >5% pixel change
})

// List monitors.
monitors, err := client.Monitors.List(ctx, jwt)

// Get monitor details.
m, err := client.Monitors.Get(ctx, jwt, monitorID)

// View run history.
runs, err := client.Monitors.GetHistory(ctx, jwt, monitorID, 20) // last 20 runs
for _, run := range runs {
    fmt.Printf("v%s changed=%v diff=%.2f%%\n", run.Version, run.Changed, run.DiffRatio*100)
}

// Delete a monitor.
msg, err := client.Monitors.Delete(ctx, jwt, monitorID)
```

---

## Zapier Integration

```go
// Register a Zapier webhook.
sub, err := client.Integrations.Subscribe(ctx, screenshotfreeapi.ZapierSubscribeOptions{
    Event:     "job.completed",
    TargetURL: "https://hooks.zapier.com/hooks/catch/...",
})

// Unsubscribe.
msg, err := client.Integrations.Unsubscribe(ctx, sub.ID)

// Fetch a sample payload (used by Zapier during Zap setup).
samples, err := client.Integrations.GetTriggerSample(ctx, "job.completed")
```

---

## Webhook Verification

Always verify the `X-ScreenshotFreeAPI-Signature` header on incoming webhooks:

```go
import (
    "io"
    "net/http"
    "os"

    "github.com/chinkauchenna2021/screenshotfreeapi-go/screenshotfreeapi"
)

http.HandleFunc("/webhook", func(w http.ResponseWriter, r *http.Request) {
    body, err := io.ReadAll(r.Body)
    if err != nil {
        http.Error(w, "cannot read body", http.StatusBadRequest)
        return
    }

    sig := r.Header.Get("X-ScreenshotFreeAPI-Signature")
    secret := os.Getenv("SCREENSHOTFREEAPI_WEBHOOK_SECRET")

    if !screenshotfreeapi.VerifyWebhookSignature(body, sig, secret) {
        http.Error(w, "invalid signature", http.StatusUnauthorized)
        return
    }

    // Signature is valid — process the event.
    w.WriteHeader(http.StatusOK)
})
```

---

## Error Handling

The SDK returns typed errors for every HTTP status code. Use a type switch or
`errors.As` to handle specific cases:

```go
result, err := client.Screenshots.WebAndWait(ctx, screenshotfreeapi.WebScreenshotOptions{
    URL: "https://example.com",
}, nil)
if err != nil {
    var authErr *screenshotfreeapi.AuthenticationError
    var rateLimitErr *screenshotfreeapi.RateLimitError
    var quotaErr *screenshotfreeapi.QuotaExceededError
    var notFoundErr *screenshotfreeapi.NotFoundError
    var validationErr *screenshotfreeapi.ValidationError
    var paymentErr *screenshotfreeapi.PaymentRequiredError
    var forbiddenErr *screenshotfreeapi.ForbiddenError
    var jobFailed *screenshotfreeapi.JobFailedError
    var jobTimeout *screenshotfreeapi.JobTimeoutError

    switch {
    case errors.As(err, &authErr):
        log.Fatalf("Invalid API key: %v", authErr)
    case errors.As(err, &rateLimitErr):
        log.Printf("Rate limited, retry after %d seconds", rateLimitErr.RetryAfter)
    case errors.As(err, &quotaErr):
        log.Fatal("Monthly screenshot quota exhausted — upgrade your plan")
    case errors.As(err, &notFoundErr):
        log.Fatalf("Resource not found: %v", notFoundErr)
    case errors.As(err, &validationErr):
        log.Fatalf("Invalid request: %v", validationErr)
    case errors.As(err, &paymentErr):
        log.Fatal("Payment required — check your subscription status")
    case errors.As(err, &forbiddenErr):
        log.Fatal("Access forbidden — API key may be revoked")
    case errors.As(err, &jobFailed):
        log.Fatalf("Job %s failed: %s", jobFailed.JobID, jobFailed.Reason)
    case errors.As(err, &jobTimeout):
        log.Fatalf("Job %s timed out after %s", jobTimeout.JobID, jobTimeout.Timeout)
    default:
        log.Fatalf("Unexpected error: %v", err)
    }
}
```

All typed errors also satisfy the `error` interface through the embedded
`*ScreenshotFreeAPIError`, so you can print them directly:

```go
fmt.Println(err) // "screenshotfreeapi: AuthenticationError (HTTP 401): Invalid API key"
```

---

## Health Check

```go
health, err := client.Health(ctx)
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Status: %s, Version: %s\n", health.Status, health.Version)
for svc, status := range health.Services {
    fmt.Printf("  %s: %s\n", svc, status)
}
```

---

## License

MIT
