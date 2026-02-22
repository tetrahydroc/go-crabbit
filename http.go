package crabbit

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

const apiBase = "/api"

// APIResponse is the standard response wrapper from Crabbit
type APIResponse struct {
	Status  string          `json:"status"`
	Data    json.RawMessage `json:"data,omitempty"`
	Message string          `json:"message,omitempty"`
	Code    string          `json:"code,omitempty"`
}

// APIError represents an error response from the API
type APIError struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Code    string `json:"code"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (c *Client) buildURL(endpoint string, params map[string]string) string {
	joinedURL, _ := url.JoinPath(c.cfg.Host, apiBase, endpoint)
	parsedURL, _ := url.Parse(joinedURL)

	if len(params) > 0 {
		query := url.Values{}
		for key, value := range params {
			query.Add(key, value)
		}
		parsedURL.RawQuery = query.Encode()
	}

	return parsedURL.String()
}

func (c *Client) setHeaders(req *http.Request) {
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	if c.cfg.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)
	}

	if c.cfg.BasicUser != "" && c.cfg.BasicPass != "" {
		req.SetBasicAuth(c.cfg.BasicUser, c.cfg.BasicPass)
	}
}

func (c *Client) doRequest(req *http.Request) (*APIResponse, error) {
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Handle non-2xx status codes
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var apiErr APIError
		if err := json.Unmarshal(body, &apiErr); err != nil {
			return nil, fmt.Errorf("request failed with status %d: %s", resp.StatusCode, string(body))
		}
		return nil, &apiErr
	}

	var apiResp APIResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if apiResp.Status == "error" {
		return nil, &APIError{
			Status:  apiResp.Status,
			Message: apiResp.Message,
			Code:    apiResp.Code,
		}
	}

	return &apiResp, nil
}

func (c *Client) get(ctx context.Context, endpoint string, params map[string]string) (*APIResponse, error) {
	reqURL := c.buildURL(endpoint, params)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	c.setHeaders(req)

	return c.doRequest(req)
}

func (c *Client) post(ctx context.Context, endpoint string, body interface{}) (*APIResponse, error) {
	return c.postWithParams(ctx, endpoint, nil, body)
}

func (c *Client) postWithParams(ctx context.Context, endpoint string, params map[string]string, body interface{}) (*APIResponse, error) {
	reqURL := c.buildURL(endpoint, params)

	var reqBody io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewReader(jsonBody)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, reqURL, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	c.setHeaders(req)

	return c.doRequest(req)
}

func (c *Client) put(ctx context.Context, endpoint string, body interface{}) (*APIResponse, error) {
	reqURL := c.buildURL(endpoint, nil)

	var reqBody io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewReader(jsonBody)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, reqURL, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	c.setHeaders(req)

	return c.doRequest(req)
}

func (c *Client) delete(ctx context.Context, endpoint string, params map[string]string) (*APIResponse, error) {
	reqURL := c.buildURL(endpoint, params)

	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	c.setHeaders(req)

	return c.doRequest(req)
}
