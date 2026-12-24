package kafka

import (
	"reflect"
	"testing"

	"github.com/segmentio/kafka-go"
)

func TestHeadersRoundTrip(t *testing.T) {
	meta := EventMeta{EventType: "user.created", UserID: "u-1", SourceID: "auth", Timestamp: "now"}
	msg := kafka.Message{Headers: MakeHeaders(meta)}
	if got := ExtractMeta(msg); !reflect.DeepEqual(got, meta) {
		t.Fatalf("ExtractMeta() = %+v, want %+v", got, meta)
	}
	for _, key := range []string{HeaderEventType, HeaderUserID, HeaderSourceID, HeaderTimestamp} {
		if got := GetHeader(msg, key); got == "" {
			t.Errorf("GetHeader(%q) unexpectedly empty", key)
		}
	}
	if got := GetHeader(msg, "missing"); got != "" {
		t.Errorf("missing header = %q", got)
	}
}

func TestHeadersOmitEmptyFieldsAndUseLastDuplicate(t *testing.T) {
	if got := MakeHeaders(EventMeta{}); len(got) != 0 {
		t.Fatalf("empty metadata produced headers: %+v", got)
	}
	msg := kafka.Message{Headers: []kafka.Header{{Key: HeaderUserID, Value: []byte("first")}, {Key: HeaderUserID, Value: []byte("last")}, {Key: "other", Value: []byte("ignored")}}}
	if got := GetHeader(msg, HeaderUserID); got != "first" {
		t.Fatalf("GetHeader duplicate = %q, expected first match", got)
	}
	if got := ExtractMeta(msg).UserID; got != "last" {
		t.Fatalf("ExtractMeta duplicate = %q, expected last match", got)
	}
}
