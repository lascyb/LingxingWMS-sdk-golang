# LingxingWMS-sdk-golang

领星 WMS OpenAPI（OMP / v2）Go 基础 SDK。负责组装请求信封并按官方规则 HMAC-SHA256 加签；各接口业务 `data` 按官方文档自行组织。

协议依据：[加签算法](https://apidoc-omp.xlwms.com/docs/开发验签工具)

## 安装

```shell
go get github.com/lascyb/LingxingWMS-sdk-golang
```

要求 Go 1.21 及以上，无第三方依赖。

## 快速开始

```go
package main

import (
	"context"
	"log"

	lingxingwms "github.com/lascyb/LingxingWMS-sdk-golang"
)

func main() {
	client, err := lingxingwms.NewClient("YOUR_APP_KEY", "YOUR_APP_SECRET")
	if err != nil {
		log.Fatal(err)
	}

	var resp map[string]any
	if err := client.Do(context.Background(),
		"/openapi/v2/customer/list",
		map[string]any{"status": 0, "current": 1, "size": 10},
		&resp,
	); err != nil {
		log.Fatal(err)
	}
	log.Println(resp)
}
```

`Client` 可并发使用，建议全局复用一个实例。

> **签名与键序**：官方要求 data 内参数无需再排序，签名串使用 JSON 中的键出现顺序。传 `map` 时键序不稳定，生产环境请用 **结构体** 或 **`json.RawMessage`**。

## NewClient 与选项

```go
func NewClient(appKey, appSecret string, opts ...Option) (*Client, error)
```

| 选项 | 说明 | 默认值 |
| --- | --- | --- |
| `WithBaseURL(url)` | 网关地址 | `https://api.xlwms.com` |
| `WithHTTPClient(hc)` | 替换底层 `*http.Client` | 超时 30s |
| `WithTimeout(d)` | 请求超时 | 30s |
| `WithUserAgent(ua)` | User-Agent | `lingxingwms-sdk-golang` |

`appKey` / `appSecret` 从 OMP 后台 API 信息获取，授权对象选择：**自研系统**。

## 请求信封

`POST`，`Content-Type: application/json`。SDK 自动填充：

| 字段 | 说明 |
| --- | --- |
| `data` | 业务参数 |
| `appKey` | 应用 Key |
| `timestamp` | Unix 秒级时间戳（字符串） |
| `sign` | HMAC-SHA256（小写 hex） |

加签步骤与文档一致：外层参数按字典序拼接 → `appSecret + path + 拼接串 + appSecret` → 以 `appSecret` 为密钥做 HMAC-SHA256。

## Do / DoRaw

```go
func (c *Client) Do(ctx context.Context, path string, data, resp any) error
func (c *Client) DoRaw(ctx context.Context, path string, data any) ([]byte, error)
```

- `path`：如 `/openapi/v2/customer/list`
- `data`：写入信封 `data`；业务成功/失败码由调用方解析响应

## 错误类型

| 错误 | 含义 |
| --- | --- |
| `ErrMissingCredential` | `appKey` 或 `appSecret` 为空 |
| `*APIError` | HTTP 非 2xx |

## License

Apache License 2.0
