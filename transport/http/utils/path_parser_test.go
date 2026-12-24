package utils

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestParsePathParams(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tt := range []struct {
		name, param string
		want        uint
		wantErr     bool
	}{
		{"decimal", "123", 123, false}, {"hexadecimal", "0x10", 16, false}, {"zero", "0", 0, false}, {"empty", "", 0, true}, {"text", "abc", 0, true}, {"negative", "-1", 0, true}, {"overflow", "18446744073709551616", 0, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Params = gin.Params{{Key: "id", Value: tt.param}}
			got, err := ParsePathParams(c, "id")
			if (err != nil) != tt.wantErr || got != tt.want {
				t.Fatalf("ParsePathParams=%d, %v; want %d, error=%v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestGetTraceID(t *testing.T) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	if got := GetTraceID(c); got != "" {
		t.Fatalf("missing trace id = %q", got)
	}
	c.Set("traceID", "trace-123")
	if got := GetTraceID(c); got != "trace-123" {
		t.Fatalf("trace id = %q", got)
	}
}
