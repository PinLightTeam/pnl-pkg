package auth

import (
	"net/http"
	"strconv"
	"strings"

	http2 "github.com/PinLightTeam/pnl-pkg/transport/http"
	"github.com/gin-gonic/gin"
)

// Permissions — итоговые права из X-User-Permissions. Бэкенд уже раскрыл паттерны по каталогу,
// поэтому здесь только точные коды, scoped-коды `code@type:id` и `*`.
type Permissions map[string]struct{}

func ParsePermissions(header string) Permissions {
	p := make(Permissions)
	for _, code := range strings.Split(header, ",") {
		if code = strings.TrimSpace(code); code != "" {
			p[code] = struct{}{}
		}
	}
	return p
}

// Has проверяет право глобально, а при непустом scope — ещё и на конкретный объект.
func (p Permissions) Has(code, scope string) bool {
	if _, ok := p[http2.Wildcard]; ok {
		return true
	}
	if _, ok := p[code]; ok {
		return true
	}
	if scope == "" {
		return false
	}
	_, ok := p[code+http2.ScopeSeparator+scope]
	return ok
}

func (p Permissions) HasAny(codes ...string) bool {
	for _, code := range codes {
		if p.Has(code, "") {
			return true
		}
	}
	return false
}

func (p Permissions) HasAll(codes ...string) bool {
	for _, code := range codes {
		if !p.Has(code, "") {
			return false
		}
	}
	return true
}

// WithPermissions кладёт права и роли в контекст; запрос без валидного X-User-ID — 401.
// Нужен, когда права проверяются в хендлере (например, scoped через GetPermissions).
func WithPermissions() gin.HandlerFunc {
	return func(c *gin.Context) {
		if _, ok := loadPermissions(c); !ok {
			return
		}
		c.Next()
	}
}

// RequirePermission пускает, только если есть все перечисленные права.
func RequirePermission(codes ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		perms, ok := loadPermissions(c)
		if !ok {
			return
		}
		if !perms.HasAll(codes...) {
			abortForbidden(c, codes, "all")
			return
		}
		c.Next()
	}
}

// RequireAnyPermission пускает, если есть хотя бы одно из прав.
func RequireAnyPermission(codes ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		perms, ok := loadPermissions(c)
		if !ok {
			return
		}
		if !perms.HasAny(codes...) {
			abortForbidden(c, codes, "any")
			return
		}
		c.Next()
	}
}

// GetPermissions возвращает права из контекста; пустой набор, если middleware не подключён.
func GetPermissions(c *gin.Context) Permissions {
	if v, ok := c.Get(http2.UserPermissionsKey); ok {
		if p, ok := v.(Permissions); ok {
			return p
		}
	}
	return Permissions{}
}

func GetRoles(c *gin.Context) []string {
	if v, ok := c.Get(http2.UserRolesKey); ok {
		if r, ok := v.([]string); ok {
			return r
		}
	}
	return nil
}

// loadPermissions разбирает заголовки один раз на запрос, даже если middleware стоят цепочкой.
func loadPermissions(c *gin.Context) (Permissions, bool) {
	if v, ok := c.Get(http2.UserPermissionsKey); ok {
		if p, ok := v.(Permissions); ok {
			return p, true
		}
	}

	userID, err := strconv.Atoi(c.GetHeader(http2.UserIdHeader))
	if err != nil || userID <= 0 {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"error":  "unauthorized",
			"detail": "valid X-User-ID header is required",
		})
		return nil, false
	}

	perms := ParsePermissions(c.GetHeader(http2.UserPermissionsHeader))
	roles := make([]string, 0)
	for _, r := range strings.Split(c.GetHeader(http2.UserRolesHeader), ",") {
		if r = strings.TrimSpace(r); r != "" {
			roles = append(roles, r)
		}
	}

	c.Set(http2.UserIDKey, userID)
	c.Set(http2.UserPermissionsKey, perms)
	c.Set(http2.UserRolesKey, roles)
	return perms, true
}

func abortForbidden(c *gin.Context, codes []string, mode string) {
	c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
		"error":       "forbidden",
		"detail":      "insufficient permissions",
		"permissions": codes,
		"mode":        mode,
	})
}
