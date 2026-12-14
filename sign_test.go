package lingxingwms

import (
	"encoding/json"
	"testing"
)

func TestBuildSignContentCustomerList(t *testing.T) {
	data := json.RawMessage(`{"status":0,"current":1,"size":10}`)
	got, err := buildSignContent(
		"YOUR_APP_KEY",
		"YOUR_APP_SECRET",
		"/openapi/v2/customer/list",
		data,
		"1790056664",
	)
	if err != nil {
		t.Fatal(err)
	}
	want := "YOUR_APP_SECRET/openapi/v2/customer/listappKeyYOUR_APP_KEYdata{status=0, current=1, size=10}timestamp1790056664YOUR_APP_SECRET"
	if got != want {
		t.Fatalf("content\n got %q\nwant %q", got, want)
	}
}

func TestSignDeterministic(t *testing.T) {
	data := json.RawMessage(`{"status":0,"current":1,"size":10}`)
	s1, err := Sign("YOUR_APP_KEY", "your_app_secret_here_32_bytes_long", "/openapi/v2/customer/list", data, "1790056664")
	if err != nil {
		t.Fatal(err)
	}
	s2, err := Sign("YOUR_APP_KEY", "your_app_secret_here_32_bytes_long", "/openapi/v2/customer/list", data, "1790056664")
	if err != nil {
		t.Fatal(err)
	}
	if s1 != s2 || len(s1) != 64 {
		t.Fatalf("sign=%q len=%d", s1, len(s1))
	}
}
