package types

import (
	"encoding/hex"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/paulmach/orb"
	"github.com/paulmach/orb/encoding/ewkb"
)

func TestPhotoRoundTrip(t *testing.T) {
	want := Photo{URL: "https://example.test/image.png", FileName: "image.png", Size: 1234, Width: 640, Height: 480, MimeType: "image/png", Hash: "source-hash", StorageKey: "images/one", UploadedAt: time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)}
	value, err := want.Value()
	if err != nil {
		t.Fatal(err)
	}
	for _, input := range []any{value, string(value.([]byte))} {
		var got Photo
		if err := got.Scan(input); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	}
	got := want
	if err := got.Scan(nil); err != nil || got != (Photo{}) {
		t.Fatalf("nil scan: %+v %v", got, err)
	}
	for _, input := range []any{123, []byte("{"), "not-json"} {
		if err := got.Scan(input); err == nil {
			t.Errorf("Scan(%v) should fail", input)
		}
	}
}
func TestPhotosRoundTrip(t *testing.T) {
	want := Photos{{URL: "one"}, {URL: "two", Width: 10}}
	value, err := want.Value()
	if err != nil {
		t.Fatal(err)
	}
	for _, input := range []any{value, string(value.([]byte))} {
		var got Photos
		if err := got.Scan(input); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("%+v", got)
		}
	}
	got := want
	if err := got.Scan(nil); err != nil || got == nil || len(got) != 0 {
		t.Fatalf("%v %v", got, err)
	}
	for _, input := range []any{false, "{", []byte("invalid")} {
		if err := got.Scan(input); err == nil {
			t.Errorf("Scan(%v) should fail", input)
		}
	}
	for _, empty := range []Photos{nil, {}} {
		if v, err := empty.Value(); v != nil || err != nil {
			t.Fatalf("empty Value=%v,%v", v, err)
		}
	}
}
func TestPhotoJSON(t *testing.T) {
	data, err := json.Marshal(Photo{URL: "one"})
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got["url"] != "one" {
		t.Fatal(got)
	}
	for _, key := range []string{"file_name", "size", "width", "height", "mime_type", "hash", "storage_key"} {
		if _, ok := got[key]; ok {
			t.Errorf("zero field %s not omitted", key)
		}
	}
}
func TestPointRoundTrip(t *testing.T) {
	want := Point{orb.Point{37.62, 55.75}}
	value, err := want.Value()
	if err != nil {
		t.Fatal(err)
	}
	hexValue, ok := value.(string)
	if !ok {
		t.Fatalf("unexpected value %T", value)
	}
	raw, err := hex.DecodeString(hexValue)
	if err != nil {
		t.Fatal(err)
	}
	geom, srid, err := ewkb.Unmarshal(raw)
	if err != nil || srid != 4326 || !reflect.DeepEqual(geom, want.Point) {
		t.Fatalf("geometry=%v srid=%d err=%v", geom, srid, err)
	}
	for _, input := range []any{hexValue, strings.ToUpper(hexValue), []byte(hexValue), raw} {
		var got Point
		if err := got.Scan(input); err != nil {
			t.Fatalf("Scan(%T): %v", input, err)
		}
		if got != want {
			t.Fatalf("%+v", got)
		}
	}
	got := want
	if err := got.Scan(nil); err != nil || got != (Point{}) {
		t.Fatalf("%+v %v", got, err)
	}
	for _, input := range []any{12, "zz", "a", []byte("abc"), []byte{}, []byte{1, 2, 3}} {
		if err := got.Scan(input); err == nil {
			t.Errorf("Scan(%v) should fail", input)
		}
	}
	line, err := ewkb.MarshalToHex(orb.LineString{{0, 0}, {1, 1}}, 4326)
	if err != nil {
		t.Fatal(err)
	}
	if err := got.Scan(line); err == nil {
		t.Fatal("accepted non-point geometry")
	}
	// Plain little-endian WKB Point(1,2), without SRID.
	if err := got.Scan("0101000000000000000000f03f0000000000000040"); err != nil || got.Point != (orb.Point{1, 2}) {
		t.Fatalf("WKB fallback: %+v %v", got, err)
	}
}
func TestIsHexString(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want bool
	}{{"", false}, {"0123456789abcdefABCDEF", true}, {"0x01", false}, {"12g", false}, {" 12", false}} {
		if got := isHexString([]byte(tc.in)); got != tc.want {
			t.Errorf("isHexString(%q)=%v", tc.in, got)
		}
	}
}
