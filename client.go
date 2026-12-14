// Package lingxingwms 是领星 WMS OpenAPI（OMP / v2）的 Go 基础 SDK。
//
// 协议参考：https://apidoc-omp.xlwms.com/docs/开发验签工具
//
// 本包只封装加签信封与 Do/DoRaw；各业务接口 path 与 data 字段由调用方按官方文档自行组织。
package lingxingwms

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	// BaseURLProd 生产环境。
	BaseURLProd = "https://api.xlwms.com"

	defaultUserAgent = "lingxingwms-sdk-golang"
	defaultTimeout   = 30 * time.Second
)

// Client 领星 WMS OpenAPI 客户端，可并发使用。
type Client struct {
	mu sync.RWMutex

	appKey     string
	appSecret  string
	baseURL    string
	httpClient *http.Client
	userAgent  string
	now        func() time.Time
}

// NewClient 创建客户端。appKey、appSecret 见 OMP 后台 API 信息（授权对象：自研系统）。
func NewClient(appKey, appSecret string, opts ...Option) (*Client, error) {
	if appKey == "" || appSecret == "" {
		return nil, ErrMissingCredential
	}
	c := &Client{
		appKey:     appKey,
		appSecret:  appSecret,
		baseURL:    BaseURLProd,
		httpClient: &http.Client{Timeout: defaultTimeout},
		userAgent:  defaultUserAgent,
		now:        time.Now,
	}
	for _, opt := range opts {
		opt(c)
	}
	c.baseURL = strings.TrimRight(c.baseURL, "/")
	if c.baseURL == "" {
		return nil, fmt.Errorf("lingxingwms: base url is empty")
	}
	if c.httpClient == nil {
		c.httpClient = &http.Client{Timeout: defaultTimeout}
	}
	return c, nil
}
