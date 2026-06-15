package jira

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Client struct {
	baseURL    string
	auth       string
	httpClient *http.Client
}

func newClient(baseURL, email, token string) *Client {
	auth := base64.StdEncoding.EncodeToString(
		[]byte(email + ":" + token),
	)
	// - Create shared http.Client with timeout once (reused across all requests)
	httpClient := &http.Client{
		Timeout: 30 * time.Second,
	}
	return &Client{
		baseURL:    baseURL,
		auth:       auth,
		httpClient: httpClient,
	}
}

// - FIXED POST
func (c *Client) post(
	ctx context.Context,
	path string,
	payload any,
	out any,
) error {

	b, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("post: marshal payload: %w", err)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.baseURL+path,
		bytes.NewBuffer(b),
	)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Basic "+c.auth)
	req.Header.Set("Content-Type", "application/json")

	// - Use shared http.Client with connection pooling
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			slog.Error("failed to close response body", "error", err)
		}
	}()

	if resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("jira api error: %s: %s", resp.Status, string(body))
	}

	if out != nil {
		return json.NewDecoder(resp.Body).Decode(out)
	}

	return nil
}

// findAccountIDByEmail resolves a Jira account ID from an email address via the
// user-search API. Jira's assignee field requires an accountId, not a name/email.
// Returns "" (no error) when no matching user is found, so the caller can skip
// setting the assignee rather than failing the whole sync.
func (c *Client) findAccountIDByEmail(ctx context.Context, email string) (string, error) {
	if email == "" {
		return "", nil
	}

	var users []struct {
		AccountID    string `json:"accountId"`
		EmailAddress string `json:"emailAddress"`
		DisplayName  string `json:"displayName"`
	}

	path := "/rest/api/3/user/search?query=" + url.QueryEscape(email)
	if err := c.get(ctx, path, &users); err != nil {
		return "", err
	}

	// Prefer an exact email match; fall back to the first result.
	for _, u := range users {
		if strings.EqualFold(u.EmailAddress, email) {
			return u.AccountID, nil
		}
	}
	if len(users) > 0 {
		return users[0].AccountID, nil
	}
	return "", nil
}

// - FIXED GET (no marshal here but clean)
func (c *Client) get(
	ctx context.Context,
	path string,
	out any,
) error {

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		c.baseURL+path,
		nil,
	)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Basic "+c.auth)
	req.Header.Set("Content-Type", "application/json")

	// - Use shared http.Client with connection pooling
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			slog.Error("failed to close response body", "error", err)
		}
	}()

	if resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("jira api error: %s: %s", resp.Status, string(body))
	}

	if out != nil {
		return json.NewDecoder(resp.Body).Decode(out)
	}

	return nil
}

// - FIXED PUT (uses shared http.Client with connection pooling)
func (c *Client) put(
	ctx context.Context,
	path string,
	payload any,
) error {

	b, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("put: marshal payload: %w", err)
	}

	slog.Debug("jira PUT request",
		"url", c.baseURL+path,
		"body", string(b),
	)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPut,
		c.baseURL+path,
		bytes.NewBuffer(b),
	)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Basic "+c.auth)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	// - Use shared http.Client (no longer creating new client per request)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			slog.Error("failed to close response body", "error", err)
		}
	}()

	if resp.StatusCode >= 300 {
		var errorBody map[string]interface{}
		_ = json.NewDecoder(resp.Body).Decode(&errorBody)

		errorMessages := extractJiraErrors(errorBody)

		if len(errorMessages) > 0 {
			return fmt.Errorf("jira api error: %s — field errors: %v", resp.Status, errorMessages)
		}

		return fmt.Errorf("jira api error: %s body: %v", resp.Status, errorBody)
	}

	return nil
}

func extractJiraErrors(body map[string]interface{}) []string {
	var errors []string

	if errs, ok := body["errors"].([]interface{}); ok {
		for _, e := range errs {
			if errMap, ok := e.(map[string]interface{}); ok {
				field := errMap["field"]
				msg := errMap["errorMessage"]
				if field != nil && msg != nil {
					errors = append(errors, fmt.Sprintf("%s: %v", field, msg))
				}
			}
		}
	}

	if errMessages, ok := body["errorMessages"].([]interface{}); ok {
		for _, msg := range errMessages {
			errors = append(errors, fmt.Sprintf("%v", msg))
		}
	}

	if errs, ok := body["errors"].(map[string]interface{}); ok {
		for field, msg := range errs {
			errors = append(errors, fmt.Sprintf("%s: %v", field, msg))
		}
	}

	return errors
}

func (c *Client) createComment(
	ctx context.Context,
	issueKey string,
	bodyADF map[string]interface{},
) error {

	payload := map[string]interface{}{
		"body": bodyADF,
	}

	b, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("createComment: marshal payload: %w", err)
	}

	slog.Debug("jira createComment request",
		"url", c.baseURL+"/rest/api/3/issue/"+issueKey+"/comment",
		"body", string(b),
	)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.baseURL+"/rest/api/3/issue/"+issueKey+"/comment",
		bytes.NewBuffer(b),
	)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Basic "+c.auth)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			slog.Error("failed to close response body", "error", err)
		}
	}()

	if resp.StatusCode >= 300 {
		var errorBody map[string]interface{}
		_ = json.NewDecoder(resp.Body).Decode(&errorBody)

		errorMessages := extractJiraErrors(errorBody)

		if len(errorMessages) > 0 {
			return fmt.Errorf("jira api error: %s — field errors: %v", resp.Status, errorMessages)
		}

		return fmt.Errorf("jira api error: %s body: %v", resp.Status, errorBody)
	}

	return nil
}

func (c *Client) GetIssueComments(
	ctx context.Context,
	issueKey string,
) ([]map[string]interface{}, error) {

	var resp struct {
		Comments []map[string]interface{} `json:"comments"`
	}

	err := c.get(
		ctx,
		fmt.Sprintf("/rest/api/3/issue/%s/comment", issueKey),
		&resp,
	)
	if err != nil {
		return nil, err
	}

	return resp.Comments, nil
}
