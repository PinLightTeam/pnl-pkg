package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const (
	healthy   = "healthy"
	unhealthy = "unhealthy"
)

type ServiceStatus struct {
	Status  string `json:"status"`
	Service string `json:"service"`
}

func newServiceStatus(service, status string) ServiceStatus {
	return ServiceStatus{Status: status, Service: service}
}

// HealthHandler общий метод http для проверки состояния сервиса
func HealthHandler(serviceName string, db *gorm.DB) func(c *gin.Context) {
	return func(c *gin.Context) {
		sqlDB, err := db.DB()
		if err != nil || sqlDB.Ping() != nil {
			c.JSON(http.StatusServiceUnavailable, newServiceStatus(serviceName, unhealthy))
			return
		}
		c.JSON(http.StatusOK, newServiceStatus(serviceName, healthy))
	}
}
