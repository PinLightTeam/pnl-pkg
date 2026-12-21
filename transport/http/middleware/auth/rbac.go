package auth

import (
	"net/http"
	"strconv"

	"github.com/PinLightTeam/pnl-pkg/rbac"
	http2 "github.com/PinLightTeam/pnl-pkg/transport/http"
	"github.com/gin-gonic/gin"
)

func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDStr := c.GetHeader("X-User-ID")
		isAdminStr := c.GetHeader("X-User-Admin")

		userID, err := strconv.Atoi(userIDStr)
		if err != nil || userID <= 0 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error":  "unauthorized",
				"detail": "valid X-User-ID header is required",
			})
			return
		}

		isAdmin, err := strconv.ParseBool(isAdminStr)
		if err != nil || !isAdmin {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error":  "forbidden",
				"detail": "admin access required",
			})
			return
		}

		// Сохраняем типизированные значения
		c.Set(http2.UserIDKey, userID)
		c.Set(http2.UserIsAdminKey, isAdmin)
		c.Next()
	}
}

func RequireModerator() gin.HandlerFunc {
	return func(c *gin.Context) {
		if _, ok := loadPermissions(c); !ok {
			return
		}
		isSuperuser, _ := strconv.ParseBool(c.GetHeader("X-User-Admin"))
		if !rbac.IsModeratorOrHigher(GetRoles(c), isSuperuser) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error":  "forbidden",
				"detail": "moderator role required",
			})
			return
		}
		if isSuperuser {
			c.Set(http2.UserIsAdminKey, true)
		}
		c.Next()
	}
}
