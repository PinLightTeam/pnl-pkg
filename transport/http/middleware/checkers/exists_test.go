package checkers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	pnlErrors "github.com/PinLightTeam/pnl-pkg/errors"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func TestExist(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tt := range []struct {
		name, param string
		check       func(context.Context, uint) (bool, error)
		status      int
		wantCall    bool
		body        string
	}{
		{"exists", "9", func(_ context.Context, id uint) (bool, error) {
			if id != 9 {
				t.Errorf("id=%d", id)
			}
			return true, nil
		}, 200, true, ""},
		{"missing", "9", func(context.Context, uint) (bool, error) { return false, nil }, 404, true, "id not found"},
		{"invalid", "abc", func(context.Context, uint) (bool, error) { return true, nil }, 422, false, "must be a number"},
		{"domain failure", "9", func(context.Context, uint) (bool, error) { return false, pnlErrors.NewForbiddenError("no") }, 403, true, "forbidden"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			check := func(ctx context.Context, id uint) (bool, error) { called = true; return tt.check(ctx, id) }
			r := gin.New()
			r.GET("/:id", Exist(check, zap.NewNop(), "id"), func(c *gin.Context) { c.Status(200) })
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/"+tt.param, nil))
			if w.Code != tt.status || called != tt.wantCall || (tt.body != "" && !hasExist(w.Body.String(), tt.body)) {
				t.Fatalf("got status=%d called=%v body=%s", w.Code, called, w.Body.String())
			}
		})
	}
}
func hasExist(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
