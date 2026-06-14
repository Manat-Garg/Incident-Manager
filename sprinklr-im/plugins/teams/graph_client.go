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
	"strings"
	"time"
)

type GraphUser struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
	Mail        string `json:"mail"`
	UPN         string `json:"userPrincipalName"`
}

type GraphUserSearchResponse struct {
	Value []GraphUser `json:"value"`
}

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

// APP FLOW TOKEN (client_credentials)
func (gc *GraphClient) acquireGraphToken(ctx context.Context) (string, error) {

	form := url.Values{}
	form.Set("client_id", gc.cfg.ClientID)
	form.Set("client_secret", gc.cfg.ClientSecret)
	form.Set("grant_type", "client_credentials")
	form.Set("scope", gc.cfg.GraphScopes)

	tokenURL := fmt.Sprintf(
		"%s/%s/oauth2/v2.0/token",
		gc.cfg.TokenEndpointBaseURL,
		gc.cfg.TenantID,
	)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		tokenURL,
		bytes.NewBufferString(form.Encode()),
	)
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
			slog.Error("failed to close response body", "error", err)
		}
	}()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		slog.Error("failed to read response body", "error", err)
		return "", err
	}

	if resp.StatusCode != http.StatusOK {
		slog.Error("graph token request failed",
			"status_code", resp.StatusCode,
			"response_body", string(body),
		)
		return "", fmt.Errorf("graph token failed")
	}

	var tokenResp struct {
		AccessToken string `json:"access_token"`
	}

	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return "", err
	}

	if tokenResp.AccessToken == "" {
		return "", errors.New("empty graph access token")
	}

	return tokenResp.AccessToken, nil
}

// CREATE MEETING
func (gc *GraphClient) CreateMeeting(ctx context.Context, subject string) (string, string, string, error) {

	token, err := gc.acquireGraphToken(ctx)
	if err != nil {
		return "", "", "", err
	}

	start := time.Now().UTC().Add(5 * time.Minute).Format(time.RFC3339)
	end := time.Now().UTC().Add(65 * time.Minute).Format(time.RFC3339)

	payload := map[string]any{
		"startDateTime": start,
		"endDateTime":   end,
		"subject":       subject,
	}

	body, _ := json.Marshal(payload)

	endpoint := fmt.Sprintf(
		"%s/users/%s/onlineMeetings",
		gc.cfg.GraphAPIBaseURL,
		gc.cfg.OrganizerID,
	)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		endpoint,
		bytes.NewBuffer(body),
	)
	if err != nil {
		return "", "", "", err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := gc.httpClient.Do(req)
	if err != nil {
		return "", "", "", err
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			slog.Error("failed to close response body", "error", err)
		}
	}()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		slog.Error("failed to read response body", "error", err)
		return "", "", "", err
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		slog.Error("graph create meeting failed",
			"status_code", resp.StatusCode,
			"response_body", string(respBody),
		)
		return "", "", "", fmt.Errorf("graph create meeting failed")
	}

	var meeting struct {
		ID      string `json:"id"`
		JoinURL string `json:"joinWebUrl"`

		ChatInfo struct {
			ThreadID string `json:"threadId"`
		} `json:"chatInfo"`
	}

	if err := json.Unmarshal(respBody, &meeting); err != nil {
		return "", "", "", err
	}

	return meeting.JoinURL, meeting.ID, meeting.ChatInfo.ThreadID, nil
}

// ADD PARTICIPANT
func (gc *GraphClient) AddParticipantToMeeting(ctx context.Context, meetingID, email string) error {

	token, err := gc.acquireGraphToken(ctx)
	if err != nil {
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

	endpoint := fmt.Sprintf(
		"%s/users/%s/onlineMeetings/%s",
		gc.cfg.GraphAPIBaseURL,
		gc.cfg.OrganizerID,
		meetingID,
	)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPatch,
		endpoint,
		bytes.NewBuffer(body),
	)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := gc.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			slog.Error("failed to close response body", "error", err)
		}
	}()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		slog.Error("failed to read response body", "error", err)
		return fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		slog.Error("graph add participant failed",
			"status_code", resp.StatusCode,
			"response_body", string(respBody),
		)
		return fmt.Errorf("graph add participant failed")
	}

	return nil
}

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

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("graph user search failed: %s", string(respBody))
	}

	var searchResp GraphUserSearchResponse
	if err := json.Unmarshal(respBody, &searchResp); err != nil {
		return nil, err
	}

	return searchResp.Value, nil
}

func (gc *GraphClient) GetMeetingChatMessages(
	ctx context.Context,
	meetingID string,
) ([]map[string]interface{}, error) {

	token, err := gc.acquireGraphToken(ctx)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf(
		"%s/users/%s/onlineMeetings/%s/chatMessages",
		gc.cfg.GraphAPIBaseURL,
		gc.cfg.OrganizerID,
		meetingID,
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := gc.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			slog.Error("failed to close response body", "error", err)
		}
	}()

	var result struct {
		Value []map[string]interface{} `json:"value"`
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	return result.Value, nil
}

func (gc *GraphClient) GetTranscripts(
	ctx context.Context,
	meetingID string,
) ([]map[string]interface{}, error) {

	token, err := gc.acquireGraphToken(ctx)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf(
		"%s/users/%s/onlineMeetings/%s/transcripts",
		gc.cfg.GraphAPIBaseURL,
		gc.cfg.OrganizerID,
		meetingID,
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := gc.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			slog.Error("failed to close response body", "error", err)
		}
	}()

	var result struct {
		Value []map[string]interface{} `json:"value"`
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	return result.Value, nil
}

func (gc *GraphClient) GetTranscriptContent(
	ctx context.Context,
	meetingID, transcriptID string,
) (string, error) {

	token, err := gc.acquireGraphToken(ctx)
	if err != nil {
		return "", err
	}

	url := fmt.Sprintf(
		"%s/users/%s/onlineMeetings/%s/transcripts/%s/content",
		gc.cfg.GraphAPIBaseURL,
		gc.cfg.OrganizerID,
		meetingID,
		transcriptID,
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := gc.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			slog.Error("failed to close response body", "error", err)
		}
	}()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(body), nil
}
