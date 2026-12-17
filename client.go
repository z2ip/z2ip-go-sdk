package z2ip

import (
    "bytes"
    "context"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "strings"
    "time"
)

type Client struct {
    APIKey string
    BaseURL string
    HTTPClient *http.Client
}

func NewClient(apiKey string) *Client {
    return &Client{APIKey: apiKey, BaseURL: "https://z2ip.com/api/v1", HTTPClient: &http.Client{Timeout: 60 * time.Second}}
}

type APIError struct { Status int; Body string }
func (e *APIError) Error() string { return fmt.Sprintf("Z2IP API returned HTTP %d", e.Status) }

func (c *Client) request(ctx context.Context, method, path string, body any) (map[string]any, error) {
    var reader io.Reader
    if body != nil {
        data, err := json.Marshal(body)
        if err != nil { return nil, err }
        reader = bytes.NewReader(data)
    }
    req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(c.BaseURL, "/") + path, reader)
    if err != nil { return nil, err }
    req.Header.Set("X-API-Key", c.APIKey)
    req.Header.Set("Accept", "application/json")
    req.Header.Set("Content-Type", "application/json")
    response, err := c.HTTPClient.Do(req)
    if err != nil { return nil, err }
    defer response.Body.Close()
    data, err := io.ReadAll(response.Body)
    if err != nil { return nil, err }
    if response.StatusCode < 200 || response.StatusCode >= 300 { return nil, &APIError{response.StatusCode, string(data)} }
    var result map[string]any
    err = json.Unmarshal(data, &result)
    return result, err
}

func (c *Client) ListIpRules(ctx context.Context) (map[string]any, error) {
    return c.request(ctx, "GET", "/resources/dynamic/ip-lists", nil)
}

func (c *Client) AddIpRules(ctx context.Context, body map[string]any) (map[string]any, error) {
    return c.request(ctx, "POST", "/resources/dynamic/ip-lists/add", body)
}

func (c *Client) DeleteIpRules(ctx context.Context, body map[string]any) (map[string]any, error) {
    return c.request(ctx, "POST", "/resources/dynamic/ip-lists/delete", body)
}

func (c *Client) ListBlockedDomains(ctx context.Context) (map[string]any, error) {
    return c.request(ctx, "GET", "/resources/dynamic/blocked-domains", nil)
}

func (c *Client) AddBlockedDomain(ctx context.Context, body map[string]any) (map[string]any, error) {
    return c.request(ctx, "POST", "/resources/dynamic/blocked-domains/add", body)
}

func (c *Client) DeleteBlockedDomain(ctx context.Context, body map[string]any) (map[string]any, error) {
    return c.request(ctx, "POST", "/resources/dynamic/blocked-domains/delete", body)
}

func (c *Client) UpdateIpRemark(ctx context.Context, body map[string]any) (map[string]any, error) {
    return c.request(ctx, "PATCH", "/resources/dynamic/ip-lists/remark", body)
}

func (c *Client) UpdateDomainRemark(ctx context.Context, body map[string]any) (map[string]any, error) {
    return c.request(ctx, "PATCH", "/resources/dynamic/blocked-domains/remark", body)
}
