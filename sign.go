package lingxingwms

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// Sign 按官方规则计算 sign（HMAC-SHA256，小写十六进制）。
//
// dataJSON 为业务 data 的 JSON 字节；path 如 /openapi/v2/customer/list。
func Sign(appKey, appSecret, path string, dataJSON json.RawMessage, timestamp string) (string, error) {
	content, err := buildSignContent(appKey, appSecret, path, dataJSON, timestamp)
	if err != nil {
		return "", err
	}
	return hmacSHA256Hex(appSecret, content), nil
}

func buildSignContent(appKey, appSecret, path string, dataJSON json.RawMessage, timestamp string) (string, error) {
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	dataStr, err := formatSignValue(dataJSON)
	if err != nil {
		return "", fmt.Errorf("lingxingwms: format data: %w", err)
	}
	params := map[string]string{
		"appKey":    appKey,
		"data":      dataStr,
		"timestamp": timestamp,
	}
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var joined strings.Builder
	for _, k := range keys {
		joined.WriteString(k)
		joined.WriteString(params[k])
	}
	var b strings.Builder
	b.Grow(2*len(appSecret) + len(path) + joined.Len())
	b.WriteString(appSecret)
	b.WriteString(path)
	b.WriteString(joined.String())
	b.WriteString(appSecret)
	return b.String(), nil
}

func hmacSHA256Hex(secret, content string) string {
	m := hmac.New(sha256.New, []byte(secret))
	_, _ = m.Write([]byte(content))
	return hex.EncodeToString(m.Sum(nil))
}
