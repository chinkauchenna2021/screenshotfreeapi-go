package screenshotfreeapi

import (
	"context"
	"net/http"
)

// Billing provides methods for managing subscription plans and viewing usage.
//
// Most methods require a JWT obtained from Auth.GetToken. Pass the raw JWT
// string as the jwt parameter; the client sends it as "Bearer {jwt}".
type Billing struct {
	http *httpClient
}

// upgradePlanRequest is the JSON body for POST /billing/upgrade.
type upgradePlanRequest struct {
	Plan string `json:"plan"`
}

// ListPlans returns all available subscription plan tiers.
//
// This endpoint requires no authentication.
func (b *Billing) ListPlans(ctx context.Context) ([]PlanInfo, error) {
	raw, err := b.http.do(ctx, http.MethodGet, "/billing/plans", nil, nil, "")
	if err != nil {
		return nil, err
	}
	var result []PlanInfo
	if err := decode(raw, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetCurrentPlan returns the authenticated user's active subscription and
// current-period usage counters.
//
// jwt is the management JWT returned by Auth.GetToken.
func (b *Billing) GetCurrentPlan(ctx context.Context, jwt string) (*SubscriptionInfo, error) {
	raw, err := b.http.do(ctx, http.MethodGet, "/billing/plan", nil, nil, "Bearer "+jwt)
	if err != nil {
		return nil, err
	}
	var result SubscriptionInfo
	if err := decode(raw, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetUsageHistory returns 30 days of daily screenshot usage for the
// authenticated user.
//
// jwt is the management JWT returned by Auth.GetToken.
func (b *Billing) GetUsageHistory(ctx context.Context, jwt string) ([]UsageDay, error) {
	raw, err := b.http.do(ctx, http.MethodGet, "/billing/usage", nil, nil, "Bearer "+jwt)
	if err != nil {
		return nil, err
	}
	var result []UsageDay
	if err := decode(raw, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpgradePlan initiates a plan change.
//
// When a payment step is required (e.g. upgrading to a paid tier) the
// returned UpgradeResult contains a PaymentLink to redirect the user to the
// Flutterwave checkout page. After the user completes payment, call
// VerifyPayment with the tx_ref query parameter supplied on the redirect URL.
//
// jwt is the management JWT returned by Auth.GetToken.
// plan is the target plan identifier, e.g. "starter", "growth", "business".
func (b *Billing) UpgradePlan(ctx context.Context, jwt, plan string) (*UpgradeResult, error) {
	body := upgradePlanRequest{Plan: plan}
	raw, err := b.http.do(ctx, http.MethodPost, "/billing/upgrade", body, nil, "Bearer "+jwt)
	if err != nil {
		return nil, err
	}
	var result UpgradeResult
	if err := decode(raw, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// VerifyPayment performs server-side verification of a Flutterwave payment.
//
// Call this after the user returns from the checkout page. The txRef value
// is the tx_ref query parameter appended to your redirect URL by Flutterwave.
//
// jwt is the management JWT returned by Auth.GetToken.
func (b *Billing) VerifyPayment(ctx context.Context, jwt, txRef string) (*VerifyPaymentResult, error) {
	raw, err := b.http.do(ctx, http.MethodGet, "/billing/verify", nil,
		map[string]string{"tx_ref": txRef}, "Bearer "+jwt)
	if err != nil {
		return nil, err
	}
	var result VerifyPaymentResult
	if err := decode(raw, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Cancel cancels the authenticated user's active subscription at the end of
// the current billing period.
//
// Returns the confirmation message from the server.
//
// jwt is the management JWT returned by Auth.GetToken.
func (b *Billing) Cancel(ctx context.Context, jwt string) (string, error) {
	raw, err := b.http.do(ctx, http.MethodPost, "/billing/cancel", nil, nil, "Bearer "+jwt)
	if err != nil {
		return "", err
	}
	var result messageResponse
	if err := decode(raw, &result); err != nil {
		return "", err
	}
	return result.Message, nil
}
