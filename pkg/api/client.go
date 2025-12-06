package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"roguerunner/pkg/types"
)

// Client handles GitHub Actions API communication
type Client struct {
	httpClient *http.Client
	userAgent  string
}

// NewClient creates a new API client
func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 30 * time.Second},
		userAgent:  types.UserAgent,
	}
}

// GetTenantCredentials exchanges a registration token for tenant credentials
func (c *Client) GetTenantCredentials(url, token string) (*types.RunnerRegistrationResponse, error) {
	apiURL := GetAPIURL(url) + "/actions/runner-registration"

	reqBody := &types.RunnerRegistrationRequest{
		URL:         url,
		RunnerEvent: "registration",
	}

	bodyBytes, _ := json.Marshal(reqBody)

	req, err := http.NewRequest("POST", apiURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "RemoteAuth "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
	}

	var result types.RunnerRegistrationResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetRunnerGroups fetches available runner groups
func (c *Client) GetRunnerGroups(url, token string) ([]types.RunnerGroup, error) {
	apiURL := GetRunnerGroupsURL(url)

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "RemoteAuth "+token)
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
	}

	var result types.RunnerGroupsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result.RunnerGroups, nil
}

// RegisterRunnerV2 registers a runner using the V2 API
func (c *Client) RegisterRunnerV2(url, token string, req *types.RegisterRunnerRequest) (*types.RegisterRunnerResponse, error) {
	apiURL := GetAPIURL(url) + "/actions/runners/register"

	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	encoder.Encode(req)
	bodyBytes := buf.Bytes()

	httpReq, err := http.NewRequest("POST", apiURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}

	httpReq.Header.Set("Authorization", "RemoteAuth "+token)
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("User-Agent", c.userAgent)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
	}

	var result types.RegisterRunnerResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetAgentPools fetches agent pools from the pipelines server (legacy flow)
func (c *Client) GetAgentPools(serverURL, oauthToken string) ([]types.TaskAgentPool, error) {
	apiURL := strings.TrimSuffix(serverURL, "/") + "/_apis/distributedtask/pools"

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+oauthToken)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
	}

	var result types.TaskAgentPoolsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result.Value, nil
}

// AddAgentLegacy registers an agent using the legacy API
func (c *Client) AddAgentLegacy(serverURL, oauthToken string, poolID int, agent *types.TaskAgent) (*types.TaskAgent, error) {
	apiURL := fmt.Sprintf("%s/_apis/distributedtask/pools/%d/agents?api-version=6.0-preview",
		strings.TrimSuffix(serverURL, "/"), poolID)

	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	encoder.Encode(agent)
	bodyBytes := buf.Bytes()

	req, err := http.NewRequest("POST", apiURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+oauthToken)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
	}

	var result types.TaskAgent
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// ExchangeOAuthToken exchanges a signed JWT (client assertion) for an OAuth access token
func (c *Client) ExchangeOAuthToken(authURL, clientID, clientAssertion string) (string, error) {
	// Format: grant_type=client_credentials&client_assertion_type=urn:ietf:params:oauth:client-assertion-type:jwt-bearer&client_assertion=<JWT>
	data := fmt.Sprintf("grant_type=client_credentials&client_assertion_type=%s&client_assertion=%s",
		"urn%3Aietf%3Aparams%3Aoauth%3Aclient-assertion-type%3Ajwt-bearer", clientAssertion)

	req, err := http.NewRequest("POST", authURL, strings.NewReader(data))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("OAuth token exchange failed %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		AccessToken string `json:"access_token"`
		TokenType   string `json:"token_type"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	return result.AccessToken, nil
}

// CreateBrokerSession creates a session with the GitHub Actions broker
func (c *Client) CreateBrokerSession(accessToken string, session *types.BrokerSession) (*types.BrokerSession, error) {
	// The broker URL is always broker.actions.githubusercontent.com
	apiURL := "https://broker.actions.githubusercontent.com/session"

	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	encoder.Encode(session)
	bodyBytes := buf.Bytes()

	req, err := http.NewRequest("POST", apiURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
	}

	var result types.BrokerSession
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// CreateSession creates a message session for the agent (legacy Azure DevOps style)
func (c *Client) CreateSession(serverURL, oauthToken string, poolID int, session *types.TaskAgentSession) (*types.TaskAgentSession, error) {
	apiURL := fmt.Sprintf("%s/_apis/distributedtask/pools/%d/sessions?api-version=6.0-preview",
		strings.TrimSuffix(serverURL, "/"), poolID)

	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	encoder.Encode(session)
	bodyBytes := buf.Bytes()

	req, err := http.NewRequest("POST", apiURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+oauthToken)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
	}

	var result types.TaskAgentSession
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetMessage polls for a job message
func (c *Client) GetMessage(serverURL, oauthToken string, poolID int, sessionID string, lastMessageID int64) (*types.TaskAgentMessage, error) {
	apiURL := fmt.Sprintf("%s/_apis/distributedtask/pools/%d/messages?sessionId=%s&api-version=6.0-preview",
		strings.TrimSuffix(serverURL, "/"), poolID, sessionID)

	if lastMessageID > 0 {
		apiURL += fmt.Sprintf("&lastMessageId=%d", lastMessageID)
	}

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+oauthToken)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)

	// Longer timeout for long-polling
	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// 200 = message, 202 = no message (poll again)
	if resp.StatusCode == http.StatusAccepted {
		return nil, nil
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
	}

	var result types.TaskAgentMessage
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// DeleteMessage acknowledges/deletes a message
func (c *Client) DeleteMessage(serverURL, oauthToken string, poolID int, messageID int64, sessionID string) error {
	apiURL := fmt.Sprintf("%s/_apis/distributedtask/pools/%d/messages/%d?sessionId=%s&api-version=6.0-preview",
		strings.TrimSuffix(serverURL, "/"), poolID, messageID, sessionID)

	req, err := http.NewRequest("DELETE", apiURL, nil)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+oauthToken)
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// URL helpers

func GetAPIURL(url string) string {
	url = strings.TrimSuffix(url, "/")

	if strings.Contains(url, "github.com") {
		return "https://api.github.com"
	}

	parts := strings.Split(url, "/")
	if len(parts) >= 3 {
		return strings.Join(parts[:3], "/") + "/api/v3"
	}

	return url + "/api/v3"
}

// CompleteJob marks a job as completed on the run service
func (c *Client) CompleteJob(runServiceURL, accessToken string, req *types.CompleteJobRequest) error {
	if !strings.HasSuffix(runServiceURL, "/") {
		runServiceURL += "/"
	}
	apiURL := runServiceURL + "completejob"

	bodyBytes, err := json.Marshal(req)
	if err != nil {
		return err
	}

	httpReq, err := http.NewRequest("POST", apiURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return err
	}

	httpReq.Header.Set("Authorization", "Bearer "+accessToken)
	httpReq.Header.Set("Content-Type", "application/json; charset=utf-8")
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("User-Agent", c.userAgent)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("completejob API error %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// DeleteBrokerSession deletes the broker session
func (c *Client) DeleteBrokerSession(accessToken, sessionID string) error {
	apiURL := fmt.Sprintf("https://broker.actions.githubusercontent.com/session?sessionId=%s", sessionID)

	req, err := http.NewRequest("DELETE", apiURL, nil)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("delete session API error %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

func GetRunnerGroupsURL(url string) string {
	url = strings.TrimSuffix(url, "/")
	pathParts := strings.Split(strings.TrimPrefix(url, "https://github.com/"), "/")

	if strings.Contains(url, "github.com") {
		if len(pathParts) == 1 {
			return fmt.Sprintf("https://api.github.com/orgs/%s/actions/runner-groups", pathParts[0])
		} else if len(pathParts) >= 2 {
			return fmt.Sprintf("https://api.github.com/repos/%s/%s/actions/runner-groups", pathParts[0], pathParts[1])
		}
	}

	parts := strings.Split(url, "/")
	if len(parts) >= 3 {
		base := strings.Join(parts[:3], "/")
		if len(pathParts) == 1 {
			return fmt.Sprintf("%s/api/v3/orgs/%s/actions/runner-groups", base, pathParts[0])
		} else if len(pathParts) >= 2 {
			return fmt.Sprintf("%s/api/v3/repos/%s/%s/actions/runner-groups", base, pathParts[0], pathParts[1])
		}
	}

	return url + "/actions/runner-groups"
}

// GetBrokerMessage polls for a message from broker.actions.githubusercontent.com
func (c *Client) GetBrokerMessage(ctx context.Context, accessToken, sessionID, runnerVersion, os, architecture string, disableUpdate bool) (*types.BrokerMessage, error) {
	apiURL := fmt.Sprintf("https://broker.actions.githubusercontent.com/message?sessionId=%s&status=Online&runnerVersion=%s&os=%s&architecture=%s&disableUpdate=%t",
		sessionID, runnerVersion, os, architecture, disableUpdate)

	req, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)

	// Long-polling timeout
	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// 200 = message available, other codes may indicate no message or error
	if resp.StatusCode == http.StatusAccepted || resp.StatusCode == http.StatusNoContent {
		return nil, nil
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("broker API error %d: %s", resp.StatusCode, string(body))
	}

	var result types.BrokerMessage
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// AcknowledgeBrokerMessage sends POST /acknowledge to broker.actions.githubusercontent.com
func (c *Client) AcknowledgeBrokerMessage(accessToken, sessionID, runnerVersion, os, architecture, runnerRequestID string) error {
	apiURL := fmt.Sprintf("https://broker.actions.githubusercontent.com/acknowledge?sessionId=%s&status=Online&runnerVersion=%s&os=%s&architecture=%s",
		sessionID, runnerVersion, os, architecture)

	ackReq := types.AcknowledgeRequest{
		RunnerRequestID: runnerRequestID,
	}

	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	encoder.Encode(ackReq)

	req, err := http.NewRequest("POST", apiURL, &buf)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("acknowledge API error %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// GetRunServiceToken exchanges credentials for a run service access token
func (c *Client) GetRunServiceToken(oauthEndpoint, clientID string, rsaKey interface{}) (string, error) {
	// This reuses ExchangeOAuthToken but for the run service endpoint
	// The oauthEndpoint is extracted from the run_service_url
	return c.ExchangeOAuthToken(oauthEndpoint, clientID, "")
}

// AcquireJob calls POST /{id}/acquirejob on the run service
func (c *Client) AcquireJob(runServiceURL, accessToken, runnerRequestID, runnerOS, billingOwnerID string) (*types.AcquireJobResponse, error) {
	// Ensure URL ends with / before appending acquirejob
	if !strings.HasSuffix(runServiceURL, "/") {
		runServiceURL += "/"
	}
	apiURL := runServiceURL + "acquirejob"

	acquireReq := types.AcquireJobRequest{
		JobMessageID:   runnerRequestID,
		RunnerOS:       runnerOS,
		BillingOwnerID: billingOwnerID,
	}

	// Use json.Marshal to avoid trailing newline from Encoder
	bodyBytes, err := json.Marshal(acquireReq)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", apiURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("acquirejob API error %d: %s", resp.StatusCode, string(body))
	}

	var result types.AcquireJobResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}
