package lingxingwms

import (
	"encoding/json"
	"testing"
)

func TestFormatSignValueObject(t *testing.T) {
	raw := json.RawMessage(`{"status":0,"current":1,"size":10}`)
	got, err := formatSignValue(raw)
	if err != nil {
		t.Fatal(err)
	}
	want := "{status=0, current=1, size=10}"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestFormatSignValueNested(t *testing.T) {
	raw := json.RawMessage(`{"waveNo":"W2503200SL","sortingList":[{"outboundOrderNo":"OBS0012503200SN","productList":[{"sortingQuantity":5,"barcode":"SKU202306001"},{"sortingQuantity":8,"barcode":"EAN9876543210987"}]}]}`)
	got, err := formatSignValue(raw)
	if err != nil {
		t.Fatal(err)
	}
	want := "{waveNo=W2503200SL, sortingList=[{outboundOrderNo=OBS0012503200SN, productList=[{sortingQuantity=5, barcode=SKU202306001}, {sortingQuantity=8, barcode=EAN9876543210987}]}]}"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}
