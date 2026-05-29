package teams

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
	"time"

	"github.com/sprinklr/im-core/plugins"
)

type GraphClient struct {
	cfg        *Config
	httpClient *http.Client
}

func NewGraphClient(cfg *Config) *GraphClient {
	return &GraphClient{
		cfg:        cfg,
		httpClient: http.DefaultClient,
	}
}

// - OBO TOKEN ACQUISITION (delegated)
func (gc *GraphClient) acquireGraphToken(ctx context.Context) (string, error) {
	userToken := plugins.UserAccessTokenFromContext(ctx)
	slog.InfoContext(ctx, "Teams Graph token acquisition started",
		"tenant_id", gc.cfg.TenantID,
		"client_id", gc.cfg.ClientID,
		"client_secret_configured", gc.cfg.ClientSecret != "",
		"graph_scopes", gc.cfg.GraphScopes,
		"user_token_present", userToken != "",
		"user_token_length", len(userToken),
	)
	if userToken == "" {
		slog.ErrorContext(ctx, "Teams Graph token acquisition failed: user access token missing")
		return "", errors.New("user access token missing (delegated flow)")
	}

	form := url.Values{}
	form.Set("client_id", gc.cfg.ClientID)
	form.Set("client_secret", gc.cfg.ClientSecret)
	form.Set("grant_type", "urn:ietf:params:oauth:grant-type:jwt-bearer")
	form.Set("requested_token_use", "on_behalf_of")
	form.Set("assertion", userToken)
	form.Set("scope", gc.cfg.GraphScopes)

	tokenURL := fmt.Sprintf(
		"%s/%s/oauth2/v2.0/token",
		gc.cfg.TokenEndpointBaseURL,
		gc.cfg.TenantID,
	)
	slog.InfoContext(ctx, "Teams Graph token request prepared",
		"token_url", tokenURL,
		"grant_type", form.Get("grant_type"),
		"requested_token_use", form.Get("requested_token_use"),
		"scope", form.Get("scope"),
		"assertion_present", form.Get("assertion") != "",
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, bytes.NewBufferString(form.Encode()))
	if err != nil {
		slog.ErrorContext(ctx, "Teams Graph token request creation failed", "error", err)
		return "", err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := gc.httpClient.Do(req)
	if err != nil {
		slog.ErrorContext(ctx, "Teams Graph token request failed", "error", err)
		return "", err
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			slog.Error("failed to close response body", "error", err)
		}
	}()

	body, _ := io.ReadAll(resp.Body)
	slog.InfoContext(ctx, "Teams Graph token response received",
		"status_code", resp.StatusCode,
		"response_body_length", len(body),
	)
	if resp.StatusCode != http.StatusOK {
		slog.ErrorContext(ctx, "Teams Graph token response rejected",
			"status_code", resp.StatusCode,
			"response_body", string(body),
		)
		return "", fmt.Errorf("failed to acquire Graph token: %s", string(body))
	}

	var tokenResp struct {
		AccessToken string `json:"access_token"`
	}

	if err := json.Unmarshal(body, &tokenResp); err != nil {
		slog.ErrorContext(ctx, "Teams Graph token response decode failed", "error", err)
		return "", err
	}

	if tokenResp.AccessToken == "" {
		slog.ErrorContext(ctx, "Teams Graph token response missing access_token")
		return "", errors.New("graph token missing access_token")
	}

	slog.InfoContext(ctx, "Teams Graph token acquired",
		"access_token_present", tokenResp.AccessToken != "",
		"access_token_length", len(tokenResp.AccessToken),
	)
	return tokenResp.AccessToken, nil
}

// - CREATE MEETING — DELEGATED (/me)
func (gc *GraphClient) CreateMeeting(ctx context.Context, subject string) (string, string, error) {
	slog.InfoContext(ctx, "Teams meeting creation started", "subject", subject)
	token, err := gc.acquireGraphToken(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "Teams meeting creation failed during token acquisition", "subject", subject, "error", err)
		return "", "", err
	}
	slog.InfoContext(ctx, "Teams meeting token ready",
		"subject", subject,
		"graph_token_present", token != "",
		"graph_token_length", len(token),
	)

	start := time.Now().UTC().Add(5 * time.Minute).Format(time.RFC3339)
	end := time.Now().UTC().Add(65 * time.Minute).Format(time.RFC3339)

	payload := map[string]any{
		"startDateTime": start,
		"endDateTime":   end,
		"subject":       subject,
	}

	body, _ := json.Marshal(payload)
	endpoint := gc.cfg.GraphAPIBaseURL + "/me/onlineMeetings"
	slog.InfoContext(ctx, "Teams meeting request prepared",
		"endpoint", endpoint,
		"method", http.MethodPost,
		"payload", payload,
		"body", string(body),
	)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		endpoint,
		bytes.NewBuffer(body),
	)
	if err != nil {
		slog.ErrorContext(ctx, "Teams meeting request creation failed", "endpoint", endpoint, "error", err)
		return "", "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := gc.httpClient.Do(req)
	if err != nil {
		slog.ErrorContext(ctx, "Teams meeting request failed", "endpoint", endpoint, "error", err)
		return "", "", err
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			slog.Error("failed to close response body", "error", err)
		}
	}()

	respBody, _ := io.ReadAll(resp.Body)
	slog.InfoContext(ctx, "Teams meeting response received",
		"endpoint", endpoint,
		"status_code", resp.StatusCode,
		"response_body", string(respBody),
	)
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		slog.ErrorContext(ctx, "Teams meeting creation rejected",
			"endpoint", endpoint,
			"status_code", resp.StatusCode,
			"response_body", string(respBody),
		)
		return "", "", fmt.Errorf("Graph CreateMeeting failed: %s", string(respBody))
	}

	var meeting struct {
		ID      string `json:"id"`
		JoinURL string `json:"joinUrl"`
	}

	if err := json.Unmarshal(respBody, &meeting); err != nil {
		slog.ErrorContext(ctx, "Teams meeting response decode failed", "error", err)
		return "", "", err
	}
	slog.InfoContext(ctx, "Teams meeting created",
		"meeting_id", meeting.ID,
		"join_url", meeting.JoinURL,
		"subject", subject,
		"start_date_time", start,
		"end_date_time", end,
	)

	return meeting.JoinURL, meeting.ID, nil
}

// - ADD PARTICIPANT — DELEGATED
func (gc *GraphClient) AddParticipantToMeeting(ctx context.Context, meetingID string, email string) error {
	slog.InfoContext(ctx, "Teams meeting participant add started", "meeting_id", meetingID, "email", email)
	token, err := gc.acquireGraphToken(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "Teams meeting participant add failed during token acquisition",
			"meeting_id", meetingID,
			"email", email,
			"error", err,
		)
		return err
	}

	payload := map[string]any{
		"participants": map[string]any{
			"attendees": []map[string]any{
				{
					"identity": map[string]any{
						"user": map[string]any{
							"id": email,
						},
					},
				},
			},
		},
	}

	body, _ := json.Marshal(payload)
	endpoint := gc.cfg.GraphAPIBaseURL + "/me/onlineMeetings/" + meetingID
	slog.InfoContext(ctx, "Teams meeting participant request prepared",
		"endpoint", endpoint,
		"method", http.MethodPatch,
		"meeting_id", meetingID,
		"email", email,
		"payload", payload,
		"body", string(body),
		"graph_token_present", token != "",
		"graph_token_length", len(token),
	)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPatch,
		endpoint,
		bytes.NewBuffer(body),
	)
	if err != nil {
		slog.ErrorContext(ctx, "Teams meeting participant request creation failed",
			"endpoint", endpoint,
			"error", err,
		)
		return err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := gc.httpClient.Do(req)
	if err != nil {
		slog.ErrorContext(ctx, "Teams meeting participant request failed",
			"endpoint", endpoint,
			"error", err,
		)
		return err
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			slog.Error("failed to close response body", "error", err)
		}
	}()

	respBody, _ := io.ReadAll(resp.Body)
	slog.InfoContext(ctx, "Teams meeting participant response received",
		"endpoint", endpoint,
		"status_code", resp.StatusCode,
		"response_body", string(respBody),
	)
	if resp.StatusCode != http.StatusOK {
		slog.ErrorContext(ctx, "Teams meeting participant add rejected",
			"endpoint", endpoint,
			"status_code", resp.StatusCode,
			"response_body", string(respBody),
		)
		return fmt.Errorf("Graph AddParticipant failed: %s", string(respBody))
	}

	slog.InfoContext(ctx, "Teams meeting participant added", "meeting_id", meetingID, "email", email)
	return nil
}
