package http

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func TestNewServerRouterDefaultsAndFallbacks(t *testing.T) {
	server := NewServer(Config{Mode: gin.TestMode, AllowOrigins: []string{"*"}}, zap.NewNop())
	server.Router().GET("/known", func(c *gin.Context) { c.String(http.StatusOK, "ok") })
	for _, tt := range []struct {
		method, path string
		status       int
		body         string
	}{
		{http.MethodGet, "/known", 200, "ok"},
		{http.MethodGet, "/missing", 404, "Not found"},
		{http.MethodPost, "/known", 405, "Method not allowed"},
		{http.MethodOptions, "/missing", 204, ""},
	} {
		t.Run(tt.method+tt.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			server.Router().ServeHTTP(w, httptest.NewRequest(tt.method, tt.path, nil))
			if w.Code != tt.status || (tt.body != "" && !strings.Contains(w.Body.String(), tt.body)) {
				t.Fatalf("got %d %s", w.Code, w.Body.String())
			}
		})
	}
}

func TestNewServerCors(t *testing.T) {
	server := NewServer(Config{Mode: gin.TestMode, AllowOrigins: []string{"https://example.test"}, AllowCredentials: true}, zap.NewNop())
	server.Router().GET("/", func(c *gin.Context) { c.Status(200) })
	req := httptest.NewRequest(http.MethodOptions, "/", nil)
	req.Header.Set("Origin", "https://example.test")
	req.Header.Set("Access-Control-Request-Method", "GET")
	w := httptest.NewRecorder()
	server.Router().ServeHTTP(w, req)
	if w.Code != http.StatusNoContent || w.Header().Get("Access-Control-Allow-Origin") != "https://example.test" || w.Header().Get("Access-Control-Allow-Credentials") != "true" {
		t.Fatalf("CORS response %d %v", w.Code, w.Header())
	}
}

func TestServerRouterAndShutdown(t *testing.T) {
	server := NewServer(Config{Mode: gin.TestMode, Port: 9090, AllowOrigins: []string{"*"}}, zap.NewNop())
	if server.Router() == nil {
		t.Fatal("Router returned nil")
	}
	if err := server.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown before Run: %v", err)
	}
}

func TestServerRunAndShutdown(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}

	server := NewServer(Config{Mode: gin.TestMode, Port: port, AllowOrigins: []string{"*"}}, zap.NewNop())
	server.Router().GET("/", func(c *gin.Context) { c.String(http.StatusOK, "running") })
	runErr := make(chan error, 1)
	go func() { runErr <- server.Run() }()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = server.Shutdown(ctx)
	})

	address := net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
	deadline := time.Now().Add(3 * time.Second)
	for {
		conn, dialErr := net.DialTimeout("tcp", address, 25*time.Millisecond)
		if dialErr == nil {
			_ = conn.Close()
			break
		}
		if time.Now().After(deadline) {
			_ = server.Shutdown(context.Background())
			t.Fatalf("server did not start: %v", dialErr)
		}
		time.Sleep(10 * time.Millisecond)
	}

	if err := server.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-runErr:
		if err != nil {
			t.Fatalf("Run returned %v after Shutdown", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Run did not return after Shutdown")
	}
}

func TestServerRunListenFailure(t *testing.T) {
	server := NewServer(Config{Mode: gin.TestMode, Port: -1, AllowOrigins: []string{"*"}}, zap.NewNop())
	if err := server.Run(); err == nil {
		t.Fatal("Run accepted invalid listen port")
	}
}
