package directory

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// GraphUser represents a user result from Microsoft Graph.
type GraphUser struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
	Mail        string `json:"mail"`
	UPN         string `json:"userPrincipalName"`
}

// GraphGroup represents a group result from Microsoft Graph.
type GraphGroup struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
	Mail        string `json:"mail"`
}

// GraphMember represents a group member result from Microsoft Graph.
type GraphMember struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
	Mail        string `json:"mail"`
	UPN         string `json:"userPrincipalName"`
	ODataType   string `json:"@odata.type"`
}

// GraphClient handles Microsoft Graph API calls for the Authentication Entra ID tenant.
type GraphClient struct {
	cfg            *Config
	httpClient     *http.Client
	accessToken    string
	tokenExpiresAt time.Time
	tokenMu        sync.Mutex
}

// NewGraphClient creates a new Graph client for the directory plugin.
func NewGraphClient(cfg *Config) *GraphClient {
	return &GraphClient{
		cfg:        cfg,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// acquireGraphToken obtains an app-only access token for the auth tenant.
func (gc *GraphClient) acquireGraphToken(ctx context.Context) (string, error) {
	gc.tokenMu.Lock()
	defer gc.tokenMu.Unlock()

	now := time.Now()
	if gc.accessToken != "" && now.Add(5*time.Minute).Before(gc.tokenExpiresAt) {
		return gc.accessToken, nil
	}

	form := url.Values{}
	form.Set("client_id", gc.cfg.ClientID)
	form.Set("client_secret", gc.cfg.ClientSecret)
	form.Set("grant_type", "client_credentials")
	form.Set("scope", gc.cfg.GraphScopes)

	slog.Debug("graph auth debug",
		"tenant_id_present", gc.cfg.TenantID != "",
		"client_id_present", gc.cfg.ClientID != "",
		"client_secret_present", gc.cfg.ClientSecret != "",
		"scope", gc.cfg.GraphScopes,
	)
	tokenURL := fmt.Sprintf(
		"%s/%s/oauth2/v2.0/token",
		gc.cfg.TokenEndpointBaseURL,
		gc.cfg.TenantID,
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, bytes.NewBufferString(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := gc.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			slog.Error("failed to close token response body", "error", err)
		}
	}()

	body, err := readGraphResponseBody(ctx, resp, "graph token request")
	if err != nil {
		return "", err
	}

	if resp.StatusCode != http.StatusOK {
		slog.Error("graph token request failed",
			"status_code", resp.StatusCode,
			"response_body", string(body),
			"tenant_id", gc.cfg.TenantID,
			"scope", gc.cfg.GraphScopes,
			"token_url", tokenURL,
		)

		return "", fmt.Errorf(
			"graph token request failed: status %d body=%s",
			resp.StatusCode,
			string(body),
		)
	}

	var tokenResp struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}

	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return "", err
	}

	if tokenResp.AccessToken == "" {
		return "", errors.New("empty graph access token")
	}

	expiresIn := tokenResp.ExpiresIn
	if expiresIn <= 0 {
		expiresIn = 3600
	}
	gc.accessToken = tokenResp.AccessToken
	gc.tokenExpiresAt = now.Add(time.Duration(expiresIn) * time.Second)

	return gc.accessToken, nil
}

// SearchUsers searches for users in the Entra ID tenant by display name.
func (gc *GraphClient) SearchUsers(ctx context.Context, query string) ([]GraphUser, error) {
	token, err := gc.acquireGraphToken(ctx)
	if err != nil {
		return nil, err
	}

	filter := fmt.Sprintf("startswith(displayName,'%s')", strings.ReplaceAll(query, "'", "''"))
	params := url.Values{}
	params.Set("$filter", filter)
	params.Set("$select", "id,displayName,mail,userPrincipalName")
	params.Set("$top", "50")

	endpoint := fmt.Sprintf("%s/users?%s", gc.cfg.GraphAPIBaseURL, params.Encode())

	slog.DebugContext(ctx, "directory graph: search users",
		"query", query,
		"endpoint", endpoint,
	)
	slog.InfoContext(ctx, "directory graph: search users",
		"query_length", len(query),
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := gc.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			slog.Error("failed to close response body", "error", err)
		}
	}()

	respBody, err := readGraphResponseBody(ctx, resp, "directory graph: search users")
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		slog.Error("directory graph: search users failed",
			"status_code", resp.StatusCode,
		)
		return nil, fmt.Errorf("graph user search failed: status %d", resp.StatusCode)
	}

	var result struct {
		Value []GraphUser `json:"value"`
	}

	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, err
	}

	slog.InfoContext(ctx, "directory graph: search users complete",
		"query_length", len(query),
		"result_count", len(result.Value),
	)

	return result.Value, nil
}

// GetUser retrieves a single user by ID.
func (gc *GraphClient) GetUser(ctx context.Context, userID string) (*GraphUser, error) {
	token, err := gc.acquireGraphToken(ctx)
	if err != nil {
		return nil, err
	}

	endpoint := fmt.Sprintf("%s/users/%s?$select=id,displayName,mail,userPrincipalName", gc.cfg.GraphAPIBaseURL, url.PathEscape(userID))

	slog.InfoContext(ctx, "directory graph: get user",
		"user_id", userID,
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := gc.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			slog.Error("failed to close response body", "error", err)
		}
	}()

	respBody, err := readGraphResponseBody(ctx, resp, "directory graph: get user")
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		slog.Error("directory graph: get user failed",
			"status_code", resp.StatusCode,
			"user_id", userID,
		)
		return nil, fmt.Errorf("graph get user failed: status %d", resp.StatusCode)
	}

	var user GraphUser
	if err := json.Unmarshal(respBody, &user); err != nil {
		return nil, err
	}

	return &user, nil
}

// SearchGroups searches for groups in the Entra ID tenant by display name.
func (gc *GraphClient) SearchGroups(ctx context.Context, query string) ([]GraphGroup, error) {
	token, err := gc.acquireGraphToken(ctx)
	if err != nil {
		return nil, err
	}

	filter := fmt.Sprintf("startswith(displayName,'%s')", strings.ReplaceAll(query, "'", "''"))
	params := url.Values{}
	params.Set("$filter", filter)
	params.Set("$select", "id,displayName,mail")
	params.Set("$top", "50")

	endpoint := fmt.Sprintf("%s/groups?%s", gc.cfg.GraphAPIBaseURL, params.Encode())

	slog.DebugContext(ctx, "directory graph: search groups",
		"query", query,
		"endpoint", endpoint,
	)
	slog.InfoContext(ctx, "directory graph: search groups",
		"query_length", len(query),
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := gc.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			slog.Error("failed to close response body", "error", err)
		}
	}()

	respBody, err := readGraphResponseBody(ctx, resp, "directory graph: search groups")
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		slog.Error("directory graph: search groups failed",
			"status_code", resp.StatusCode,
		)
		return nil, fmt.Errorf("graph group search failed: status %d", resp.StatusCode)
	}

	var result struct {
		Value []GraphGroup `json:"value"`
	}

	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, err
	}

	slog.InfoContext(ctx, "directory graph: search groups complete",
		"query_length", len(query),
		"result_count", len(result.Value),
	)

	return result.Value, nil
}

// GetGroupMembers retrieves all members of a specific group.
// Uses pagination to fetch all members.
func (gc *GraphClient) GetGroupMembers(ctx context.Context, groupID string) ([]GraphMember, error) {
	token, err := gc.acquireGraphToken(ctx)
	if err != nil {
		return nil, err
	}

	slog.InfoContext(ctx, "directory graph: get group members",
		"group_id", groupID,
	)

	var allMembers []GraphMember
	nextURL := fmt.Sprintf("%s/groups/%s/members?$select=id,displayName,mail,userPrincipalName", gc.cfg.GraphAPIBaseURL, url.PathEscape(groupID))

	for nextURL != "" {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, nextURL, nil)
		if err != nil {
			return nil, err
		}

		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")

		resp, err := gc.httpClient.Do(req)
		if err != nil {
			return nil, err
		}

		respBody, readErr := readGraphResponseBody(ctx, resp, "directory graph: get group members")
		closeErr := resp.Body.Close()
		if closeErr != nil {
			slog.Error("failed to close response body", "error", closeErr)
		}
		if readErr != nil {
			return nil, readErr
		}

		if resp.StatusCode != http.StatusOK {
			slog.Error("directory graph: get group members failed",
				"status_code", resp.StatusCode,
				"group_id", groupID,
			)
			return nil, fmt.Errorf("graph get group members failed: status %d", resp.StatusCode)
		}

		var result struct {
			Value    []GraphMember `json:"value"`
			NextLink string        `json:"@odata.nextLink"`
		}

		if err := json.Unmarshal(respBody, &result); err != nil {
			return nil, err
		}

		allMembers = append(allMembers, result.Value...)
		nextURL = result.NextLink
	}

	slog.InfoContext(ctx, "directory graph: get group members complete",
		"group_id", groupID,
		"member_count", len(allMembers),
	)

	return allMembers, nil
}

func readGraphResponseBody(ctx context.Context, resp *http.Response, operation string) ([]byte, error) {
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		slog.ErrorContext(ctx, operation+": read response body failed",
			"status_code", resp.StatusCode,
			"error", err,
		)
		return nil, fmt.Errorf("%s: read response body failed: status %d: %w", operation, resp.StatusCode, err)
	}
	return body, nil
}
