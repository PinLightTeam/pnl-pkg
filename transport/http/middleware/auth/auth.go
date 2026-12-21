package auth

import (
	"net/http"
	"strconv"

	http2 "github.com/PinLightTeam/pnl-pkg/transport/http"
	"github.com/gin-gonic/gin"
)

func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDStr := c.GetHeader(http2.UserIdHeader)
		userNameStr := c.GetHeader(http2.UserNameHeader)

		userID, err := strconv.Atoi(userIDStr)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"details": "Invalid X-User-ID",
			})
			return
		}
		if userNameStr == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"details": "Invalid X-User-Name",
			})
			return
		}
		c.Set(http2.UserIDKey, userID)
		c.Set(http2.UsernameKey, userNameStr)
		c.Next()
	}
}

// AuthOptional проставляет userID/userName в контекст, если заголовки присутствуют,
// но не прерывает запрос при их отсутствии. Используется для эндпоинтов,
// доступных и анонимно, где данные пользователя лишь обогащают ответ.
func AuthOptional() gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDStr := c.GetHeader(http2.UserIdHeader)
		userNameStr := c.GetHeader(http2.UserNameHeader)

		if userID, err := strconv.Atoi(userIDStr); err == nil && userNameStr != "" {
			c.Set(http2.UserIDKey, userID)
			c.Set(http2.UsernameKey, userNameStr)
		}
		c.Next()
	}
}

func NotBanned() gin.HandlerFunc {
	return func(c *gin.Context) {
		isBanned, err := strconv.ParseBool(c.GetHeader(http2.UserBanHeader))
		reason := c.GetHeader(http2.UserBanReasonHeader)
		banText := c.GetHeader(http2.UserBanDetailHeader)
		banTime := c.GetHeader(http2.UserBanTimeHeader)
		if err != nil {
			isBanned = false
		}

		if isBanned {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error":       "account_banned",
				"details":     banText,
				"reason":      reason,
				"bannedUntil": banTime,
			})
			return
		}

		c.Set(http2.UserIsBannedKey, isBanned)
		c.Next()
	}
}
