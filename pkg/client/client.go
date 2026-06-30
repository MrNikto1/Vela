package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const (
	defaultTimeout = 30 * time.Second
)

type ServiceClient struct {
	baseURL     string
	httpClient  *http.Client
	timeout     time.Duration
	headers     map[string]string
	retryPolicy *RetryPolicy
}

type ClientOption func(*ServiceClient)

func WithTimeout(timeout time.Duration) ClientOption {
	return func(c *ServiceClient) {
		c.timeout = timeout
	}
}

func WithMaxRetries(n int) ClientOption {
	return func(c *ServiceClient) {
		if c.retryPolicy == nil {
			c.retryPolicy = DefaultRetryPolicy()
		}
		c.retryPolicy.MaxRetries = n
	}
}

func WithHeader(key, value string) ClientOption {
	return func(c *ServiceClient) {
		c.headers[key] = value
	}
}

func WithAuthToken(token string) ClientOption {
	return func(c *ServiceClient) {
		c.headers["Authorization"] = "Bearer " + token
	}
}

func WithHTTPClient(httpClient *http.Client) ClientOption {
	return func(c *ServiceClient) {
		c.httpClient = httpClient
	}
}

func WithRetryPolicy(policy *RetryPolicy) ClientOption {
	return func(c *ServiceClient) {
		c.retryPolicy = policy
	}
}

func NewServiceClient(baseURL string, opts ...ClientOption) *ServiceClient {
	c := &ServiceClient{
		baseURL:     baseURL,
		httpClient:  &http.Client{Timeout: defaultTimeout},
		timeout:     defaultTimeout,
		headers:     make(map[string]string),
		retryPolicy: DefaultRetryPolicy(),
	}

	for _, opt := range opts {
		opt(c)
	}

	return c
}

func (c *ServiceClient) resolveEndpoint(path string) string {
	base := c.baseURL
	u, err := url.JoinPath(base, path)
	if err != nil {
		return base + path
	}
	return u
}

func (c *ServiceClient) doRequest(req *http.Request) (*http.Response, error) {
	for k, v := range c.headers {
		req.Header.Set(k, v)
	}
	if req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if req.Header.Get("Accept") == "" {
		req.Header.Set("Accept", "application/json")
	}

	ctx, cancel := context.WithTimeout(req.Context(), c.timeout)
	defer cancel()
	req = req.WithContext(ctx)

	return c.httpClient.Do(req)
}

func (c *ServiceClient) do(req *http.Request) (*http.Response, error) {
	return c.doWithRetry(req)
}

func (c *ServiceClient) Get(ctx context.Context, path string, result interface{}) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.resolveEndpoint(path), nil)
	if err != nil {
		return fmt.Errorf("failed to create GET request: %w", err)
	}

	resp, err := c.do(req)
	if err != nil {
		return fmt.Errorf("GET %s failed: %w", path, err)
	}
	defer resp.Body.Close()

	return decodeResponse(resp, result)
}

func (c *ServiceClient) Post(ctx context.Context, path string, body, result interface{}) error {
	var reqBody io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.resolveEndpoint(path), reqBody)
	if err != nil {
		return fmt.Errorf("failed to create POST request: %w", err)
	}

	resp, err := c.do(req)
	if err != nil {
		return fmt.Errorf("POST %s failed: %w", path, err)
	}
	defer resp.Body.Close()

	return decodeResponse(resp, result)
}

func (c *ServiceClient) Put(ctx context.Context, path string, body, result interface{}) error {
	var reqBody io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, c.resolveEndpoint(path), reqBody)
	if err != nil {
		return fmt.Errorf("failed to create PUT request: %w", err)
	}

	resp, err := c.do(req)
	if err != nil {
		return fmt.Errorf("PUT %s failed: %w", path, err)
	}
	defer resp.Body.Close()

	return decodeResponse(resp, result)
}

func (c *ServiceClient) Patch(ctx context.Context, path string, body, result interface{}) error {
	var reqBody io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, c.resolveEndpoint(path), reqBody)
	if err != nil {
		return fmt.Errorf("failed to create PATCH request: %w", err)
	}

	resp, err := c.do(req)
	if err != nil {
		return fmt.Errorf("PATCH %s failed: %w", path, err)
	}
	defer resp.Body.Close()

	return decodeResponse(resp, result)
}

func (c *ServiceClient) Delete(ctx context.Context, path string, result interface{}) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, c.resolveEndpoint(path), nil)
	if err != nil {
		return fmt.Errorf("failed to create DELETE request: %w", err)
	}

	resp, err := c.do(req)
	if err != nil {
		return fmt.Errorf("DELETE %s failed: %w", path, err)
	}
	defer resp.Body.Close()

	return decodeResponse(resp, result)
}

type APIError struct {
	StatusCode int
	ErrorCode  string `json:"code"`
	Message    string `json:"message"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("api error [%d] %s: %s", e.StatusCode, e.ErrorCode, e.Message)
}

func decodeResponse(resp *http.Response, result interface{}) error {
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode >= 400 {
		var apiErr APIError
		if err := json.Unmarshal(body, &apiErr); err != nil {
			return &APIError{
				StatusCode: resp.StatusCode,
				Message:    string(body),
			}
		}
		apiErr.StatusCode = resp.StatusCode
		return &apiErr
	}

	if result != nil {
		if err := json.Unmarshal(body, result); err != nil {
			return fmt.Errorf("failed to unmarshal response: %w", err)
		}
	}

	return nil
}
