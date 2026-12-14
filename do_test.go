package lingxingwms

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestDoSignsAndPosts(t *testing.T) {
	fixed := time.Unix(1790056664, 0)
	var gotBody map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/openapi/v2/customer/list" {
			http.NotFound(w, r)
			return
		}
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &gotBody)
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": []any{}})
	}))
	defer srv.Close()

	c, err := NewClient("YOUR_APP_KEY", "YOUR_APP_SECRET",
		WithBaseURL(srv.URL),
		withClock(func() time.Time { return fixed }),
	)
	if err != nil {
		t.Fatal(err)
	}

	type page struct {
		Status  int `json:"status"`
		Current int `json:"current"`
		Size    int `json:"size"`
	}
	var resp map[string]any
	if err := c.Do(context.Background(), "/openapi/v2/customer/list", page{Status: 0, Current: 1, Size: 10}, &resp); err != nil {
		t.Fatal(err)
	}

	wantSign, err := Sign("YOUR_APP_KEY", "YOUR_APP_SECRET", "/openapi/v2/customer/list",
		json.RawMessage(`{"status":0,"current":1,"size":10}`), "1790056664")
	if err != nil {
		t.Fatal(err)
	}
	if gotBody["appKey"] != "YOUR_APP_KEY" {
		t.Fatalf("appKey=%v", gotBody["appKey"])
	}
	if gotBody["timestamp"] != "1790056664" {
		t.Fatalf("timestamp=%v", gotBody["timestamp"])
	}
	if gotBody["sign"] != wantSign {
		t.Fatalf("sign=%v want %s", gotBody["sign"], wantSign)
	}
}

func TestNewClientMissing(t *testing.T) {
	if _, err := NewClient("", "s"); err != ErrMissingCredential {
		t.Fatalf("%v", err)
	}
}
