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

func authRequest(middleware gin.HandlerFunc, headers map[string]string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware)
	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"id": c.GetInt(httpctx.UserIDKey), "name": c.GetString(httpctx.UsernameKey), "banned": c.GetBool(httpctx.UserIsBannedKey)})
	})
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestAuthRequired(t *testing.T) {
	tests := []struct {
		name    string
		headers map[string]string
		status  int
		body    string
	}{
		{"valid", map[string]string{httpctx.UserIdHeader: "42", httpctx.UserNameHeader: "Ada"}, 200, `"id":42`},
		{"missing id", map[string]string{httpctx.UserNameHeader: "Ada"}, 401, `"details":"Invalid X-User-ID"`},
		{"invalid id", map[string]string{httpctx.UserIdHeader: "nope", httpctx.UserNameHeader: "Ada"}, 401, `"details":"Invalid X-User-ID"`},
		{"empty name", map[string]string{httpctx.UserIdHeader: "42"}, 401, `"details":"Invalid X-User-Name"`},
		{"negative id accepted by parser", map[string]string{httpctx.UserIdHeader: "-1", httpctx.UserNameHeader: "Ada"}, 200, `"id":-1`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := authRequest(AuthRequired(), tt.headers)
			if w.Code != tt.status || !contains(w.Body.String(), tt.body) {
				t.Fatalf("status/body = %d %s", w.Code, w.Body.String())
			}
		})
	}
}

func TestAuthOptional(t *testing.T) {
	for _, tt := range []struct {
		name     string
		headers  map[string]string
		wantID   int
		wantName string
	}{
		{"valid", map[string]string{httpctx.UserIdHeader: "7", httpctx.UserNameHeader: "Lin"}, 7, "Lin"},
		{"absent", nil, 0, ""},
		{"bad id", map[string]string{httpctx.UserIdHeader: "x", httpctx.UserNameHeader: "Lin"}, 0, ""},
		{"missing name", map[string]string{httpctx.UserIdHeader: "7"}, 0, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w := authRequest(AuthOptional(), tt.headers)
			var got map[string]any
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if w.Code != 200 || int(got["id"].(float64)) != tt.wantID || got["name"] != tt.wantName {
				t.Fatalf("got %v, status %d", got, w.Code)
			}
		})
	}
}

func TestNotBanned(t *testing.T) {
	for _, tt := range []struct {
		name, flag string
		status     int
		want       bool
		detail     string
	}{
		{"false", "false", 200, false, ""}, {"true", "true", 403, false, `"error":"account_banned"`},
		{"invalid treated as false", "invalid", 200, false, ""}, {"missing treated as false", "", 200, false, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			headers := map[string]string{httpctx.UserBanHeader: tt.flag, httpctx.UserBanReasonHeader: "policy", httpctx.UserBanDetailHeader: "detail", httpctx.UserBanTimeHeader: "tomorrow"}
			w := authRequest(NotBanned(), headers)
			if w.Code != tt.status || !contains(w.Body.String(), tt.detail) {
				t.Fatalf("got %d %s", w.Code, w.Body.String())
			}
			if tt.status == 200 && !contains(w.Body.String(), `"banned":false`) {
				t.Fatalf("missing context flag: %s", w.Body.String())
			}
			if tt.status == 403 && (!contains(w.Body.String(), `"reason":"policy"`) || !contains(w.Body.String(), `"bannedUntil":"tomorrow"`)) {
				t.Fatalf("missing ban details: %s", w.Body.String())
			}
		})
	}
}

func contains(s, part string) bool { return strings.Contains(s, part) }
