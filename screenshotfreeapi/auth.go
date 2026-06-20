package screenshotfreeapi

import (
	"context"
	"net/http"
)

// Auth provides methods for account registration and JWT token management.
type Auth struct {
	http *httpClient
}

// registerRequest is the JSON body for POST /auth/register.
type registerRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

// tokenRequest is the JSON body for POST /auth/token.
type tokenRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// refreshRequest is the JSON body for POST /auth/refresh.
type refreshRequest struct {
	RefreshToken string `json:"refreshToken"`
}

// Register creates a new ScreenshotFreeAPI account and returns the user's ID,
// email, and API key.
//
// The API key is shown exactly once in the response — store it securely.
// It cannot be retrieved again; if lost, generate a new key from the dashboard.
//
// This endpoint requires no authentication.
func (a *Auth) Register(ctx context.Context, email, password, name string) (*RegisterResult, error) {
	body := registerRequest{Email: email, Password: password, Name: name}
	raw, err := a.http.do(ctx, http.MethodPost, "/auth/register", body, nil, "")
	if err != nil {
		return nil, err
	}
	var result RegisterResult
	if err := decode(raw, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetToken exchanges email and password credentials for a management JWT.
//
// The returned token is required for billing, workspace, and monitor endpoints.
// It is short-lived — use RefreshToken to renew it before expiry.
func (a *Auth) GetToken(ctx context.Context, email, password string) (*TokenResult, error) {
	body := tokenRequest{Email: email, Password: password}
	raw, err := a.http.do(ctx, http.MethodPost, "/auth/token", body, nil, "")
	if err != nil {
		return nil, err
	}
	var result TokenResult
	if err := decode(raw, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// RefreshToken exchanges a refresh token for a new access JWT without
// requiring the user's password.
//
// Use this method to silently renew the token before it expires.
func (a *Auth) RefreshToken(ctx context.Context, refreshToken string) (*TokenResult, error) {
	body := refreshRequest{RefreshToken: refreshToken}
	raw, err := a.http.do(ctx, http.MethodPost, "/auth/refresh", body, nil, "")
	if err != nil {
		return nil, err
	}
	var result TokenResult
	if err := decode(raw, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
