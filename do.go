package lingxingwms

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

// envelopeReq v2 请求信封。
type envelopeReq struct {
	Data      json.RawMessage `json:"data"`
	AppKey    string          `json:"appKey"`
	Sign      string          `json:"sign"`
	Timestamp string          `json:"timestamp"`
}

// Do 调用接口。path 为文档路径，如 /openapi/v2/customer/list。
//
// data 写入信封的 data 字段：nil / []byte / string / json.RawMessage 或可 json.Marshal 的值。
// 结构体字段顺序会影响签名串中 data 的键序；map 键序不稳定，建议用结构体或 RawMessage。
// resp 不为 nil 时把完整响应 JSON 解码到 resp；业务 code 由调用方自行判断。
func (c *Client) Do(ctx context.Context, path string, data, resp any) error {
	raw, err := c.DoRaw(ctx, path, data)
	if err != nil {
		return err
	}
	if resp != nil {
		if err := json.Unmarshal(raw, resp); err != nil {
			return fmt.Errorf("lingxingwms: decode response: %w", err)
		}
	}
	return nil
}

// DoRaw 调用接口并返回原始响应体。
func (c *Client) DoRaw(ctx context.Context, path string, data any) ([]byte, error) {
	c.mu.RLock()
	appKey := c.appKey
	appSecret := c.appSecret
	baseURL := c.baseURL
	httpClient := c.httpClient
	userAgent := c.userAgent
	now := c.now
	c.mu.RUnlock()

	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	dataJSON, err := ensureDataJSON(data)
	if err != nil {
		return nil, err
	}
	ts := strconv.FormatInt(now().Unix(), 10)
	sign, err := Sign(appKey, appSecret, path, dataJSON, ts)
	if err != nil {
		return nil, err
	}
	env := envelopeReq{
		Data:      dataJSON,
		AppKey:    appKey,
		Sign:      sign,
		Timestamp: ts,
	}
	payload, err := json.Marshal(env)
	if err != nil {
		return nil, fmt.Errorf("lingxingwms: encode envelope: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+path, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("lingxingwms: build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json;charset=utf-8")
	httpReq.Header.Set("User-Agent", userAgent)

	httpResp, err := httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("lingxingwms: send request: %w", err)
	}
	defer httpResp.Body.Close()

	raw, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, fmt.Errorf("lingxingwms: read response: %w", err)
	}
	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		return nil, &APIError{StatusCode: httpResp.StatusCode, Body: raw}
	}
	return raw, nil
}
