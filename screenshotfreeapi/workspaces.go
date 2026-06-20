package screenshotfreeapi

import (
	"context"
	"fmt"
	"net/http"
)

// Workspaces provides methods for creating and managing team workspaces.
//
// All methods require a JWT obtained from Auth.GetToken. Pass the raw JWT
// string as the jwt parameter; the client sends it as "Bearer {jwt}".
type Workspaces struct {
	http *httpClient
}

// messageResponse is a generic single-field response body.
type messageResponse struct {
	Message string `json:"message"`
}

// Create creates a new team workspace owned by the authenticated user.
//
// jwt is the management JWT returned by Auth.GetToken.
func (w *Workspaces) Create(ctx context.Context, jwt string, opts CreateWorkspaceOptions) (*Workspace, error) {
	raw, err := w.http.do(ctx, http.MethodPost, "/workspaces", opts, nil, "Bearer "+jwt)
	if err != nil {
		return nil, err
	}
	var result Workspace
	if err := decode(raw, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// List returns all workspaces that the authenticated user belongs to,
// including workspaces where they are an owner, admin, or member.
//
// jwt is the management JWT returned by Auth.GetToken.
func (w *Workspaces) List(ctx context.Context, jwt string) ([]Workspace, error) {
	raw, err := w.http.do(ctx, http.MethodGet, "/workspaces", nil, nil, "Bearer "+jwt)
	if err != nil {
		return nil, err
	}
	var result []Workspace
	if err := decode(raw, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// Get returns the details of a single workspace, including its member list.
//
// jwt is the management JWT returned by Auth.GetToken.
// workspaceID is the unique workspace identifier.
func (w *Workspaces) Get(ctx context.Context, jwt, workspaceID string) (*Workspace, error) {
	if workspaceID == "" {
		return nil, fmt.Errorf("screenshotfreeapi: workspaceID must not be empty")
	}
	raw, err := w.http.do(ctx, http.MethodGet, "/workspaces/"+workspaceID, nil, nil, "Bearer "+jwt)
	if err != nil {
		return nil, err
	}
	var result Workspace
	if err := decode(raw, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// InviteMember sends an invitation to the provided email address, adding the
// user to the workspace with the specified role.
//
// jwt is the management JWT returned by Auth.GetToken.
// workspaceID is the unique workspace identifier.
func (w *Workspaces) InviteMember(ctx context.Context, jwt, workspaceID string, opts InviteMemberOptions) (string, error) {
	if workspaceID == "" {
		return "", fmt.Errorf("screenshotfreeapi: workspaceID must not be empty")
	}
	raw, err := w.http.do(ctx, http.MethodPost,
		"/workspaces/"+workspaceID+"/invite", opts, nil, "Bearer "+jwt)
	if err != nil {
		return "", err
	}
	var result messageResponse
	if err := decode(raw, &result); err != nil {
		return "", err
	}
	return result.Message, nil
}

// UpdateMember changes an existing workspace member's role.
//
// jwt is the management JWT returned by Auth.GetToken.
// workspaceID is the unique workspace identifier.
// userID is the member's user ID to update.
func (w *Workspaces) UpdateMember(ctx context.Context, jwt, workspaceID, userID string, opts UpdateMemberOptions) (string, error) {
	if workspaceID == "" {
		return "", fmt.Errorf("screenshotfreeapi: workspaceID must not be empty")
	}
	if userID == "" {
		return "", fmt.Errorf("screenshotfreeapi: userID must not be empty")
	}
	raw, err := w.http.do(ctx, http.MethodPatch,
		"/workspaces/"+workspaceID+"/members/"+userID, opts, nil, "Bearer "+jwt)
	if err != nil {
		return "", err
	}
	var result messageResponse
	if err := decode(raw, &result); err != nil {
		return "", err
	}
	return result.Message, nil
}

// RemoveMember removes a member from a workspace.
//
// jwt is the management JWT returned by Auth.GetToken.
// workspaceID is the unique workspace identifier.
// userID is the member's user ID to remove.
func (w *Workspaces) RemoveMember(ctx context.Context, jwt, workspaceID, userID string) (string, error) {
	if workspaceID == "" {
		return "", fmt.Errorf("screenshotfreeapi: workspaceID must not be empty")
	}
	if userID == "" {
		return "", fmt.Errorf("screenshotfreeapi: userID must not be empty")
	}
	raw, err := w.http.do(ctx, http.MethodDelete,
		"/workspaces/"+workspaceID+"/members/"+userID, nil, nil, "Bearer "+jwt)
	if err != nil {
		return "", err
	}
	var result messageResponse
	if err := decode(raw, &result); err != nil {
		return "", err
	}
	return result.Message, nil
}
