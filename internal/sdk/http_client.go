package sdk

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// HTTPClient SDK 的 HTTP 实现。
type HTTPClient struct {
	baseURL    string
	httpClient *http.Client
	token      string
	apiKey     string
}

// NewHTTPClient 创建基于 HTTP 的 SDK 客户端。
// baseURL: API 基础地址，如 "http://localhost:8080"。
func NewHTTPClient(baseURL string, opts ...ClientOption) *HTTPClient {
	c := &HTTPClient{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 60 * time.Second},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// ClientOption 客户端配置选项。
type ClientOption func(*HTTPClient)

// WithTimeout 设置请求超时。
func WithTimeout(timeout time.Duration) ClientOption {
	return func(c *HTTPClient) {
		c.httpClient.Timeout = timeout
	}
}

// WithAPIKey 设置 API Key。
func WithAPIKey(key string) ClientOption {
	return func(c *HTTPClient) {
		c.apiKey = key
	}
}

// WithToken 设置 JWT token。
func WithToken(token string) ClientOption {
	return func(c *HTTPClient) {
		c.token = token
	}
}

// -------- Client 接口实现 --------

func (c *HTTPClient) Search(ctx context.Context, req *SearchRequest) (*SearchResponse, error) {
	if req.Channel == "" {
		return nil, fmt.Errorf("sdk: channel 不能为空")
	}
	if req.MediaType == "" {
		return nil, fmt.Errorf("sdk: media_type 不能为空")
	}
	if req.Query == "" {
		return nil, fmt.Errorf("sdk: query 不能为空")
	}

	params := url.Values{}
	params.Set("channel", req.Channel)
	params.Set("media_type", req.MediaType)
	params.Set("query", req.Query)
	if req.Page > 0 {
		params.Set("page", strconv.Itoa(req.Page))
	}
	if req.PerPage > 0 {
		params.Set("per_page", strconv.Itoa(req.PerPage))
	}

	var result SearchResponse
	if err := c.get(ctx, "/api/v1/media/search?"+params.Encode(), &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *HTTPClient) Generate(ctx context.Context, req *GenerateRequest) (*GenerateResponse, error) {
	if req.Channel == "" {
		return nil, fmt.Errorf("sdk: channel 不能为空")
	}
	if req.MediaType == "" {
		return nil, fmt.Errorf("sdk: media_type 不能为空")
	}
	if req.Prompt == "" {
		return nil, fmt.Errorf("sdk: query/prompt 不能为空")
	}

	body := map[string]any{
		"channel":    req.Channel,
		"media_type": req.MediaType,
		"query":      req.Prompt,
	}
	for k, v := range req.Params {
		body[k] = v
	}

	var result GenerateResponse
	if err := c.post(ctx, "/api/v1/media/generate", body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *HTTPClient) Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error) {
	if req.Username == "" || req.Password == "" {
		return nil, fmt.Errorf("sdk: 用户名和密码不能为空")
	}

	var result LoginResponse
	if err := c.post(ctx, "/api/v1/auth/login", req, &result); err != nil {
		return nil, err
	}
	// 登录成功后自动设置 token
	c.token = result.Token
	return &result, nil
}

func (c *HTTPClient) Health(ctx context.Context) (*HealthResponse, error) {
	var result HealthResponse
	if err := c.get(ctx, "/api/v1/health", &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *HTTPClient) Channels(ctx context.Context) (*ChannelsResponse, error) {
	var result ChannelsResponse
	if err := c.get(ctx, "/api/v1/channels", &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *HTTPClient) CreateAPIKey(ctx context.Context, req *CreateAPIKeyRequest) (*CreateAPIKeyResponse, error) {
	body := map[string]string{}
	if req.Description != "" {
		body["description"] = req.Description
	}
	var result CreateAPIKeyResponse
	if err := c.post(ctx, "/api/v1/apikeys", body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *HTTPClient) ListAPIKeys(ctx context.Context) (*ListAPIKeysResponse, error) {
	var result ListAPIKeysResponse
	if err := c.get(ctx, "/api/v1/apikeys", &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *HTTPClient) ChangePassword(ctx context.Context, req *ChangePasswordRequest) (*ChangePasswordResponse, error) {
	var result ChangePasswordResponse
	if err := c.put(ctx, "/api/v1/auth/password", req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *HTTPClient) SetAPIKey(key string) {
	c.apiKey = key
}

func (c *HTTPClient) SetToken(token string) {
	c.token = token
}

func (c *HTTPClient) GetFileURL(fileID, mediaType string) string {
	return GetFileURL(fileID, mediaType)
}

// -------- HTTP 底层方法 --------

func (c *HTTPClient) get(ctx context.Context, path string, result interface{}) error {
	return c.do(ctx, http.MethodGet, path, nil, result)
}

func (c *HTTPClient) put(ctx context.Context, path string, body interface{}, result interface{}) error {
	var reqBody io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("sdk: 序列化请求体失败: %w", err)
		}
		reqBody = bytes.NewReader(data)
	}
	return c.do(ctx, http.MethodPut, path, reqBody, result)
}

func (c *HTTPClient) post(ctx context.Context, path string, body interface{}, result interface{}) error {
	var reqBody io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("sdk: 序列化请求体失败: %w", err)
		}
		reqBody = bytes.NewReader(data)
	}
	return c.do(ctx, http.MethodPost, path, reqBody, result)
}

func (c *HTTPClient) do(ctx context.Context, method, path string, body io.Reader, result interface{}) error {
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return fmt.Errorf("sdk: 创建请求失败: %w", err)
	}

	// 认证头
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	} else if c.apiKey != "" {
		req.Header.Set("X-API-Key", c.apiKey)
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("sdk: 请求失败: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("sdk: 读取响应失败: %w", err)
	}

	if resp.StatusCode >= 400 {
		var errResp ErrorResponse
		if json.Unmarshal(respBody, &errResp) == nil && errResp.Error != "" {
			return fmt.Errorf("sdk: %s", errResp.Error)
		}
		return fmt.Errorf("sdk: HTTP %d: %s", resp.StatusCode, string(respBody))
	}

	if result != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, result); err != nil {
			return fmt.Errorf("sdk: 解析响应失败: %w", err)
		}
	}

	return nil
}
