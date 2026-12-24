package auth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	httpctx "github.com/PinLightTeam/pnl-pkg/transport/http"
	"github.com/gin-gonic/gin"
)

func TestPermissions(t *testing.T) {
	p := ParsePermissions(" read, write@project:7, ,read ")
	for _, tt := range []struct {
		name, code, scope string
		want              bool
	}{
		{"global exact", "read", "", true}, {"scoped", "write", "project:7", true},
		{"wrong scope", "write", "project:8", false}, {"scope required", "write", "", false}, {"missing", "delete", "", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := p.Has(tt.code, tt.scope); got != tt.want {
				t.Fatalf("Has = %v, want %v", got, tt.want)
			}
		})
	}
	if !ParsePermissions("*").Has("anything", "") {
		t.Fatal("wildcard did not grant permission")
	}
	if !p.HasAny("delete", "read") || p.HasAny("delete", "other") {
		t.Fatal("HasAny returned unexpected result")
	}
	if !p.HasAll("read") || p.HasAll("read", "delete") || !p.HasAll() || p.HasAny() {
		t.Fatal("HasAll/HasAny boundary behavior changed")
	}
}

func permissionRequest(middleware gin.HandlerFunc, headers map[string]string, endpoint func(*gin.Context)) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware)
	r.GET("/", endpoint)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestPermissionMiddleware(t *testing.T) {
	headers := map[string]string{httpctx.UserIdHeader: "12", httpctx.UserPermissionsHeader: " read,write@project:3 ", httpctx.UserRolesHeader: " member, moderator,,"}
	endpoint := func(c *gin.Context) {
		c.JSON(200, gin.H{"id": c.GetInt(httpctx.UserIDKey), "perms": GetPermissions(c), "roles": GetRoles(c)})
	}
	for _, tt := range []struct {
		name       string
		middleware gin.HandlerFunc
		headers    map[string]string
		status     int
		body       string
	}{
		{"with permissions", WithPermissions(), headers, 200, `"read"`},
		{"missing id", WithPermissions(), map[string]string{httpctx.UserPermissionsHeader: "*"}, 401, "valid X-User-ID"},
		{"invalid id", WithPermissions(), map[string]string{httpctx.UserIdHeader: "0"}, 401, "valid X-User-ID"},
		{"require all allowed", RequirePermission("read"), headers, 200, `"id":12`},
		{"require all denied", RequirePermission("read", "delete"), headers, 403, `"mode":"all"`},
		{"require any allowed", RequireAnyPermission("delete", "read"), headers, 200, `"id":12`},
		{"require any denied", RequireAnyPermission("delete"), headers, 403, `"mode":"any"`},
		{"empty requirements", RequirePermission(), headers, 200, `"id":12`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w := permissionRequest(tt.middleware, tt.headers, endpoint)
			if w.Code != tt.status || !strings.Contains(w.Body.String(), tt.body) {
				t.Fatalf("got %d %s", w.Code, w.Body.String())
			}
			if tt.status == 200 && tt.name == "with permissions" && (!strings.Contains(w.Body.String(), `"member","moderator"`) || !strings.Contains(w.Body.String(), `"id":12`)) {
				t.Fatalf("context wasn't loaded: %s", w.Body.String())
			}
		})
	}
}

func TestGetPermissionsAndRolesForMissingOrWrongContextTypes(t *testing.T) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	if len(GetPermissions(c)) != 0 || GetRoles(c) != nil {
		t.Fatal("empty context should return empty permissions and nil roles")
	}
	c.Set(httpctx.UserPermissionsKey, "wrong")
	c.Set(httpctx.UserRolesKey, "wrong")
	if len(GetPermissions(c)) != 0 || GetRoles(c) != nil {
		t.Fatal("wrong context types should be ignored")
	}
}

func TestLoadPermissionsDoesNotReparseContext(t *testing.T) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	p := Permissions{"cached": {}}
	c.Set(httpctx.UserPermissionsKey, p)
	got, ok := loadPermissions(c)
	if !ok || len(got) != 1 || !got.Has("cached", "") {
		t.Fatalf("cached permissions lost: %#v", got)
	}
}

func TestForbiddenResponseShape(t *testing.T) {
	w := permissionRequest(RequirePermission("one", "two"), map[string]string{httpctx.UserIdHeader: "1"}, func(c *gin.Context) { c.Status(200) })
	var got map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if w.Code != 403 || got["error"] != "forbidden" || got["detail"] != "insufficient permissions" {
		t.Fatalf("unexpected response: %d %#v", w.Code, got)
	}
	if got["mode"] != "all" {
		t.Fatalf("mode = %v", got["mode"])
	}
}
