package screenshotfreeapi

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
)

// Monitors provides methods for creating and managing scheduled app monitors.
//
// Monitors capture recurring screenshots of an app store listing and fire a
// webhook when the app changes (e.g. new screenshots, version bump).
//
// All methods require a JWT obtained from Auth.GetToken. Pass the raw JWT
// string as the jwt parameter; the client sends it as "Bearer {jwt}".
type Monitors struct {
	http *httpClient
}

// Create creates a new app monitor that runs on the given cron schedule.
//
// jwt is the management JWT returned by Auth.GetToken.
func (m *Monitors) Create(ctx context.Context, jwt string, opts CreateMonitorOptions) (*Monitor, error) {
	raw, err := m.http.do(ctx, http.MethodPost, "/monitors/app", opts, nil, "Bearer "+jwt)
	if err != nil {
		return nil, err
	}
	var result Monitor
	if err := decode(raw, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// List returns all monitors belonging to the authenticated user.
//
// jwt is the management JWT returned by Auth.GetToken.
func (m *Monitors) List(ctx context.Context, jwt string) ([]Monitor, error) {
	raw, err := m.http.do(ctx, http.MethodGet, "/monitors/app", nil, nil, "Bearer "+jwt)
	if err != nil {
		return nil, err
	}
	var result []Monitor
	if err := decode(raw, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// Get returns the details of a single monitor.
//
// jwt is the management JWT returned by Auth.GetToken.
// monitorID is the unique monitor identifier.
func (m *Monitors) Get(ctx context.Context, jwt, monitorID string) (*Monitor, error) {
	if monitorID == "" {
		return nil, fmt.Errorf("screenshotfreeapi: monitorID must not be empty")
	}
	raw, err := m.http.do(ctx, http.MethodGet, "/monitors/app/"+monitorID, nil, nil, "Bearer "+jwt)
	if err != nil {
		return nil, err
	}
	var result Monitor
	if err := decode(raw, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Delete deletes a monitor. The monitor will no longer run after this call.
//
// jwt is the management JWT returned by Auth.GetToken.
// monitorID is the unique monitor identifier.
func (m *Monitors) Delete(ctx context.Context, jwt, monitorID string) (string, error) {
	if monitorID == "" {
		return "", fmt.Errorf("screenshotfreeapi: monitorID must not be empty")
	}
	raw, err := m.http.do(ctx, http.MethodDelete, "/monitors/app/"+monitorID, nil, nil, "Bearer "+jwt)
	if err != nil {
		return "", err
	}
	var result messageResponse
	if err := decode(raw, &result); err != nil {
		return "", err
	}
	return result.Message, nil
}

// GetHistory returns the run history for a monitor, ordered by most recent
// first.
//
// jwt is the management JWT returned by Auth.GetToken.
// monitorID is the unique monitor identifier.
// limit sets the maximum number of runs to return. Pass 0 to use the server
// default.
func (m *Monitors) GetHistory(ctx context.Context, jwt, monitorID string, limit int) ([]MonitorRun, error) {
	if monitorID == "" {
		return nil, fmt.Errorf("screenshotfreeapi: monitorID must not be empty")
	}
	query := map[string]string{}
	if limit > 0 {
		query["limit"] = strconv.Itoa(limit)
	}
	raw, err := m.http.do(ctx, http.MethodGet, "/monitors/app/"+monitorID+"/history",
		nil, query, "Bearer "+jwt)
	if err != nil {
		return nil, err
	}
	var result []MonitorRun
	if err := decode(raw, &result); err != nil {
		return nil, err
	}
	return result, nil
}
