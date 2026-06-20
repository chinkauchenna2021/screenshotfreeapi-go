package screenshotfreeapi

import (
	"context"
	"fmt"
	"net/http"
)

// Integrations provides methods for the Zapier REST Hooks integration.
//
// Zapier uses REST Hooks to receive real-time notifications from the
// ScreenshotFreeAPI. Register a target URL for an event with Subscribe;
// ScreenshotFreeAPI will POST to that URL whenever the event fires.
type Integrations struct {
	http *httpClient
}

// Subscribe registers a Zapier webhook for the given event.
//
// The API key is used for authentication (not a JWT). The returned
// ZapierSubscription includes an ID needed to unsubscribe.
//
// Supported event values include "job.completed" and "job.failed".
func (i *Integrations) Subscribe(ctx context.Context, opts ZapierSubscribeOptions) (*ZapierSubscription, error) {
	raw, err := i.http.do(ctx, http.MethodPost, "/integrations/zapier/subscribe", opts, nil, "")
	if err != nil {
		return nil, err
	}
	var result ZapierSubscription
	if err := decode(raw, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Unsubscribe removes a previously registered Zapier webhook.
//
// subscriptionID is the ID returned by Subscribe.
// Returns the confirmation message from the server.
func (i *Integrations) Unsubscribe(ctx context.Context, subscriptionID string) (string, error) {
	if subscriptionID == "" {
		return "", fmt.Errorf("screenshotfreeapi: subscriptionID must not be empty")
	}
	raw, err := i.http.do(ctx, http.MethodDelete,
		"/integrations/zapier/unsubscribe/"+subscriptionID, nil, nil, "")
	if err != nil {
		return "", err
	}
	var result messageResponse
	if err := decode(raw, &result); err != nil {
		return "", err
	}
	return result.Message, nil
}

// GetTriggerSample fetches a sample payload for the given Zapier trigger event.
//
// Zapier calls this endpoint during Zap setup to preview the shape of the
// data it will receive. The returned slice contains representative event
// objects for the given event name.
//
// event is the trigger event name, e.g. "job.completed".
func (i *Integrations) GetTriggerSample(ctx context.Context, event string) ([]interface{}, error) {
	if event == "" {
		return nil, fmt.Errorf("screenshotfreeapi: event must not be empty")
	}
	raw, err := i.http.do(ctx, http.MethodGet,
		"/integrations/zapier/triggers/"+event, nil, nil, "")
	if err != nil {
		return nil, err
	}
	var result []interface{}
	if err := decode(raw, &result); err != nil {
		return nil, err
	}
	return result, nil
}
