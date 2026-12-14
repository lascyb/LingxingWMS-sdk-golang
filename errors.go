package lingxingwms

import (
	"errors"
	"fmt"
)

var (
	// ErrMissingCredential appKey 或 appSecret 为空。
	ErrMissingCredential = errors.New("lingxingwms: appKey and appSecret are required")
)

// APIError 网关返回非 2xx 状态码。
type APIError struct {
	StatusCode int
	Body       []byte
}

func (e *APIError) Error() string {
	return fmt.Sprintf("lingxingwms: http status %d: %s", e.StatusCode, e.Body)
}
