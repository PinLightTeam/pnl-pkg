package http

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/PinLightTeam/pnl-pkg/transport/http/middleware/system"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type Server struct {
	httpServer *http.Server
	router     *gin.Engine
	logger     *zap.Logger
}

// NewServer Создает настроенный экземпляр сервера для HTTP поверх GIN
func NewServer(cfg Config, logger *zap.Logger) *Server {
	methods := cfg.AllowMethods
	if len(methods) == 0 {
		methods = defaultAllowMethods
	}
	headers := cfg.AllowHeaders
	if len(headers) == 0 {
		headers = defaultAllowHeaders
	}

	// gin.New() вместо gin.Default(): стандартные gin.Logger()/gin.Recovery()
	// пишут в собственном текстовом формате мимо zap, из-за чего такие записи
	// попадают в Grafana без уровня (unknown).
	gin.SetMode(cfg.Mode)
	router := gin.New()
	router.Use(system.ZapLogger(logger), system.ZapRecovery(logger), system.TimeMiddleware())
	router.HandleMethodNotAllowed = true
	router.Use(cors.New(cors.Config{
		CustomSchemas:    []string{"capacitor://", "ionic://"},
		AllowOrigins:     cfg.AllowOrigins,
		AllowMethods:     methods,
		AllowHeaders:     headers,
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: cfg.AllowCredentials,
		MaxAge:           cfg.MaxAge,
	}))

	// Handle OPTIONS for all routes (including non-existent ones)
	router.NoRoute(func(c *gin.Context) {
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.JSON(404, gin.H{"error": "Not found"})
	})

	router.NoMethod(func(c *gin.Context) {
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.JSON(405, gin.H{"error": "Method not allowed"})
	})

	return &Server{
		httpServer: &http.Server{
			Addr:    fmt.Sprintf(":%d", cfg.Port),
			Handler: router,
		},
		router: router,
		logger: logger,
	}
}

// Router возвращает gin.Engine для регистрации роутов
func (s *Server) Router() *gin.Engine {
	return s.router
}

// Run запускает HTTP сервер
func (s *Server) Run() error {
	s.logger.Info("HTTP server starting", zap.String("address", s.httpServer.Addr))
	if err := s.httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// Shutdown gracefully останавливает сервер
func (s *Server) Shutdown(ctx context.Context) error {
	s.logger.Info("HTTP server stopping")
	return s.httpServer.Shutdown(ctx)
}
