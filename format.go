package lingxingwms

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// formatSignValue 把 JSON 值格式化为文档中的 Java Map 风格字符串。
// 对象键顺序与 JSON 字节中的顺序一致（data 内无需再排序）。
func formatSignValue(raw json.RawMessage) (string, error) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || string(raw) == "null" {
		return "null", nil
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	return readSignValue(dec)
}

func readSignValue(dec *json.Decoder) (string, error) {
	tok, err := dec.Token()
	if err != nil {
		return "", err
	}
	switch v := tok.(type) {
	case json.Delim:
		switch v {
		case '{':
			return readObject(dec)
		case '[':
			return readArray(dec)
		default:
			return "", fmt.Errorf("lingxingwms: unexpected delim %q", v)
		}
	case bool:
		return strconv.FormatBool(v), nil
	case json.Number:
		return v.String(), nil
	case string:
		return v, nil
	case nil:
		return "null", nil
	default:
		return "", fmt.Errorf("lingxingwms: unsupported token %T", tok)
	}
}

func readObject(dec *json.Decoder) (string, error) {
	var b strings.Builder
	b.WriteByte('{')
	first := true
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return "", err
		}
		key, ok := keyTok.(string)
		if !ok {
			return "", fmt.Errorf("lingxingwms: object key must be string, got %T", keyTok)
		}
		val, err := readSignValue(dec)
		if err != nil {
			return "", err
		}
		if !first {
			b.WriteString(", ")
		}
		first = false
		b.WriteString(key)
		b.WriteByte('=')
		b.WriteString(val)
	}
	end, err := dec.Token()
	if err != nil {
		return "", err
	}
	if end != json.Delim('}') {
		return "", fmt.Errorf("lingxingwms: expected }, got %v", end)
	}
	b.WriteByte('}')
	return b.String(), nil
}

func readArray(dec *json.Decoder) (string, error) {
	var b strings.Builder
	b.WriteByte('[')
	first := true
	for dec.More() {
		val, err := readSignValue(dec)
		if err != nil {
			return "", err
		}
		if !first {
			b.WriteString(", ")
		}
		first = false
		b.WriteString(val)
	}
	end, err := dec.Token()
	if err != nil {
		return "", err
	}
	if end != json.Delim(']') {
		return "", fmt.Errorf("lingxingwms: expected ], got %v", end)
	}
	b.WriteByte(']')
	return b.String(), nil
}

// ensureDataJSON 把业务 data 编成 JSON；保持调用方已提供的 RawMessage 字节。
func ensureDataJSON(data any) (json.RawMessage, error) {
	switch v := data.(type) {
	case nil:
		return json.RawMessage("{}"), nil
	case json.RawMessage:
		if len(v) == 0 {
			return json.RawMessage("{}"), nil
		}
		return v, nil
	case []byte:
		if len(v) == 0 {
			return json.RawMessage("{}"), nil
		}
		return json.RawMessage(v), nil
	case string:
		if v == "" {
			return json.RawMessage("{}"), nil
		}
		return json.RawMessage(v), nil
	}
	b, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("lingxingwms: encode data: %w", err)
	}
	return b, nil
}
