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
	"sync"
	"time"

	"github.com/sprinklr/im-core/plugins"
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
	locks      sync.Map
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
		)
		return "", "", "", fmt.Errorf("graph create meeting failed: status %d", resp.StatusCode)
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
func (gc *GraphClient) AddParticipantToMeeting(
	ctx context.Context,
	meetingID,
	email string,
) error {

	// Per-meeting lock to prevent concurrent attendee replacement
	lockIface, _ := gc.locks.LoadOrStore(meetingID, &sync.Mutex{})
	lock := lockIface.(*sync.Mutex)
	lock.Lock()
	defer lock.Unlock()

	token, err := gc.acquireGraphToken(ctx)
	if err != nil {
		return err
	}

	existingAttendees, err := gc.getMeetingAttendees(ctx, token, meetingID)
	if err != nil {
		slog.ErrorContext(ctx, "graph get meeting attendees failed",
			"meeting_id", meetingID, "error", err)
		return fmt.Errorf("failed to get attendees: %w", err)
	}

	slog.InfoContext(ctx, "graph get meeting attendees response",
		"meeting_id", meetingID,
		"attendee_count", len(existingAttendees),
	)

	// Build attendee map for O(1) duplicate detection
	attendeeMap := map[string]map[string]any{}
	var existingUPNs []string
	for _, attendee := range existingAttendees {
		if upn, ok := attendee["upn"].(string); ok {
			key := strings.ToLower(upn)
			attendeeMap[key] = attendee
			existingUPNs = append(existingUPNs, upn)
		}
	}

	// Check duplicate by UPN (case-insensitive)
	emailLower := strings.ToLower(email)
	if _, exists := attendeeMap[emailLower]; exists {
		slog.InfoContext(ctx,
			"user already attendee (upn match)",
			"meeting_id", meetingID,
			"email", email,
		)
		return nil
	}

	// Construct new attendee using UPN format
	newAttendee := map[string]any{
		"upn":  email,
		"role": "attendee",
	}
	attendeeMap[emailLower] = newAttendee

	// Rebuild full collection from map
	var allAttendees []map[string]any
	for _, attendee := range attendeeMap {
		allAttendees = append(allAttendees, attendee)
	}

	slog.InfoContext(ctx,
		"graph patch attendees request",
		"meeting_id", meetingID,
		"existing_count", len(existingUPNs),
		"new_email", email,
		"final_count", len(allAttendees),
	)

	payload := map[string]any{
		"participants": map[string]any{
			"attendees": allAttendees,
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

	// respBody, _ := io.ReadAll(resp.Body)

	slog.InfoContext(ctx,
		"graph patch attendees response",
		"meeting_id", meetingID,
		"status_code", resp.StatusCode,
	)

	if resp.StatusCode != http.StatusOK {
		slog.ErrorContext(ctx, "graph add participant failed",
			"meeting_id", meetingID,
			"email", email,
			"status_code", resp.StatusCode,
		)
		return fmt.Errorf(
			"graph add participant failed: status %d",
			resp.StatusCode,
		)
	}

	slog.InfoContext(ctx, "graph add participant succeeded",
		"meeting_id", meetingID,
		"email", email,
		"total_attendees", len(allAttendees),
	)

	return nil
}

func (gc *GraphClient) getMeetingAttendees(
	ctx context.Context,
	token,
	meetingID string,
) ([]map[string]any, error) {

	endpoint := fmt.Sprintf(
		"%s/users/%s/onlineMeetings/%s",
		gc.cfg.GraphAPIBaseURL,
		gc.cfg.OrganizerID,
		meetingID,
	)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		endpoint,
		nil,
	)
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

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		slog.Error("failed to read response body", "error", err)
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	slog.InfoContext(ctx,
		"graph get meeting response",
		"meeting_id", meetingID,
		"status_code", resp.StatusCode,
	)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"graph get meeting failed: status %d",
			resp.StatusCode,
		)
	}

	var meeting struct {
		Participants struct {
			Attendees []map[string]any `json:"attendees"`
		} `json:"participants"`
	}

	if err := json.Unmarshal(respBody, &meeting); err != nil {
		return nil, err
	}

	if meeting.Participants.Attendees == nil {
		return []map[string]any{}, nil
	}

	return meeting.Participants.Attendees, nil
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
		slog.Error("graph user search failed",
			"status_code", resp.StatusCode,
		)
		return nil, fmt.Errorf("graph user search failed: status %d", resp.StatusCode)
	}

	var searchResp GraphUserSearchResponse
	if err := json.Unmarshal(respBody, &searchResp); err != nil {
		return nil, err
	}

	return searchResp.Value, nil
}

func (gc *GraphClient) GetMeetingParticipants(ctx context.Context, meetingID string) ([]plugins.MeetingParticipant, error) {
	token, err := gc.acquireGraphToken(ctx)
	if err != nil {
		return nil, err
	}

	attendees, err := gc.getMeetingAttendees(ctx, token, meetingID)
	if err != nil {
		slog.ErrorContext(ctx, "graph get meeting participants failed",
			"meeting_id", meetingID, "error", err)
		return nil, err
	}

	participants := make([]plugins.MeetingParticipant, 0, len(attendees))
	for _, attendee := range attendees {
		p := plugins.MeetingParticipant{}
		slog.Info("meeting attendee raw",
			"attendee", attendee,
		)

		if upn, ok := attendee["upn"].(string); ok {
			p.Email = upn
		}

		if identity, ok := attendee["identity"].(map[string]interface{}); ok {
			if user, ok := identity["user"].(map[string]interface{}); ok {
				if displayName, ok := user["displayName"].(string); ok {
					p.DisplayName = displayName
				}

				if id, ok := user["id"].(string); ok {
					p.ID = id // if your struct has an ID field
				}
			}
		}

		if p.DisplayName == "" && p.Email != "" {
			p.DisplayName = p.Email
		}

		participants = append(participants, p)
	}

	slog.InfoContext(ctx, "graph get meeting participants completed",
		"meeting_id", meetingID,
		"participant_count", len(participants),
	)

	return participants, nil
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
