package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	httpctx "github.com/PinLightTeam/pnl-pkg/transport/http"
	"github.com/gin-gonic/gin"
)

func TestAdminOnly(t *testing.T) {
	for _, tt := range []struct {
		name    string
		headers map[string]string
		status  int
		body    string
	}{
		{"admin", map[string]string{httpctx.UserIdHeader: "3", "X-User-Admin": "true"}, 200, `"id":3`},
		{"bad id", map[string]string{"X-User-Admin": "true"}, 401, "valid X-User-ID"},
		{"zero id", map[string]string{httpctx.UserIdHeader: "0", "X-User-Admin": "true"}, 401, "valid X-User-ID"},
		{"not admin", map[string]string{httpctx.UserIdHeader: "3", "X-User-Admin": "false"}, 403, "admin access required"},
		{"invalid admin", map[string]string{httpctx.UserIdHeader: "3", "X-User-Admin": "yes"}, 403, "admin access required"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			r := gin.New()
			r.Use(AdminOnly())
			r.GET("/", func(c *gin.Context) {
				c.JSON(200, gin.H{"id": c.GetInt(httpctx.UserIDKey), "admin": c.GetBool(httpctx.UserIsAdminKey)})
			})
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			for k, v := range tt.headers {
				req.Header.Set(k, v)
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != tt.status || !strings.Contains(w.Body.String(), tt.body) {
				t.Fatalf("got %d %s", w.Code, w.Body.String())
			}
		})
	}
}

func TestRequireModerator(t *testing.T) {
	base := map[string]string{httpctx.UserIdHeader: "5", httpctx.UserPermissionsHeader: "read"}
	for _, tt := range []struct {
		name   string
		extras map[string]string
		status int
	}{
		{"moderator", map[string]string{httpctx.UserRolesHeader: "member, moderator"}, 200},
		{"admin flag implies moderator", map[string]string{"X-User-Admin": "true"}, 200},
		{"ordinary role denied", map[string]string{httpctx.UserRolesHeader: "member"}, 403},
		{"missing role denied", nil, 403},
		{"auth required", map[string]string{httpctx.UserRolesHeader: "moderator"}, 401},
	} {
		t.Run(tt.name, func(t *testing.T) {
			headers := map[string]string{}
			for k, v := range base {
				headers[k] = v
			}
			if tt.name == "auth required" {
				delete(headers, httpctx.UserIdHeader)
			}
			for k, v := range tt.extras {
				headers[k] = v
			}
			gin.SetMode(gin.TestMode)
			r := gin.New()
			r.Use(RequireModerator())
			r.GET("/", func(c *gin.Context) { c.JSON(200, gin.H{"admin": c.GetBool(httpctx.UserIsAdminKey)}) })
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			for k, v := range headers {
				req.Header.Set(k, v)
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != tt.status {
				t.Fatalf("status %d body %s", w.Code, w.Body.String())
			}
			if tt.name == "admin flag implies moderator" && !strings.Contains(w.Body.String(), `"admin":true`) {
				t.Fatalf("admin context missing: %s", w.Body.String())
			}
		})
	}
}
