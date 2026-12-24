package httperror

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	pnlErrors "github.com/PinLightTeam/pnl-pkg/errors"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func TestHandleError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tt := range []struct {
		name   string
		err    error
		status int
		body   string
	}{
		{"validation", pnlErrors.NewFieldValidationError("title", "required", "value_error.missing", nil), 422, `"loc":["body","title"]`},
		{"not found", pnlErrors.NewNotFoundError("item", "id", 4), 404, `"loc":["body","id"]`},
		{"forbidden", pnlErrors.NewForbiddenError("not allowed"), 403, `"message":"not allowed"`},
		{"internal domain", pnlErrors.NewInternalError("secret detail", nil), 500, `"error":"internal server error"`},
		{"unavailable", pnlErrors.NewServiceUnavailableError("upstream", nil), 503, `"error":"service unavailable"`},
		{"unknown", errors.New("private detail"), 500, `"error":"internal server error"`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := gin.New()
			r.GET("/resource", func(c *gin.Context) { c.Set("traceID", "trace-1"); HandleError(c, tt.err, zap.NewNop()) })
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/resource", nil))
			if w.Code != tt.status || !containsHTTPError(w.Body.String(), tt.body) {
				t.Fatalf("got %d %s", w.Code, w.Body.String())
			}
			if (tt.name == "internal domain" || tt.name == "unknown") && containsHTTPError(w.Body.String(), "secret detail") {
				t.Fatal("internal details leaked")
			}
		})
	}
}

func containsHTTPError(s, sub string) bool {
	if sub == "" {
		return true
	}
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
