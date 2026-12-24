package system

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func TestTraceMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, given := range []string{"provided-trace", ""} {
		t.Run(given, func(t *testing.T) {
			r := gin.New()
			r.Use(TraceMiddleware())
			r.GET("/", func(c *gin.Context) { c.String(200, "%s", c.GetString("traceID")) })
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if given != "" {
				req.Header.Set("X-Trace-Id", given)
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			id := w.Header().Get("X-Trace-ID")
			if id == "" || w.Body.String() != id {
				t.Fatalf("trace header/body mismatch: %q %q", id, w.Body.String())
			}
			if given != "" && id != given {
				t.Fatalf("trace ID = %q", id)
			}
			if given == "" {
				if _, err := uuid.Parse(id); err != nil {
					t.Fatalf("generated trace ID invalid: %q", id)
				}
			}
		})
	}
}

func TestTimeMiddlewareSetsResponseHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(TimeMiddleware())
	r.GET("/", func(c *gin.Context) { c.String(200, "ok") })
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if w.Code != 200 || w.Header().Get("X-Request-Time") == "" {
		t.Fatalf("response %d %v", w.Code, w.Header())
	}
}

func TestZapRecoveryReturnsInternalError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(ZapRecovery(zap.NewNop()))
	r.GET("/panic", func(*gin.Context) { panic("sensitive") })
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/panic", nil))
	if w.Code != 500 || w.Body.String() != `{"error":"internal server error"}` {
		t.Fatalf("recovery response: %d %q", w.Code, w.Body.String())
	}
}

func TestZapLoggerStatusAndCompletion(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, status := range []int{200, 404, 500} {
		r := gin.New()
		r.Use(ZapLogger(zap.NewNop()))
		r.GET("/log", func(c *gin.Context) {
			c.Set("traceID", "t-1")
			if status == 500 {
				_ = c.Error(gin.Error{Err: contextErr{}, Type: gin.ErrorTypePrivate})
			}
			c.Status(status)
		})
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/log?x=1", nil))
		if w.Code != status {
			t.Fatalf("status %d want %d", w.Code, status)
		}
	}
}

type contextErr struct{}

func (contextErr) Error() string { return "handler failed" }
