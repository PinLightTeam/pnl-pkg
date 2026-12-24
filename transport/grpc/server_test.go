package grpc

import (
	"context"
	"testing"
	"time"

	"go.uber.org/zap"
	grpcgo "google.golang.org/grpc"
)

func TestNewServerAndShutdown(t *testing.T) {
	called := 0
	server, err := NewServer(Config{Port: 0}, zap.NewNop(), func(s *grpcgo.Server) {
		if s == nil {
			t.Error("nil server passed to registrar")
		}
		called++
	}, func(s *grpcgo.Server) { called++ })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { server.grpcServer.Stop(); _ = server.listener.Close() })
	if called != 2 || server.listener.Addr() == nil {
		t.Fatal("server not initialized")
	}
	done := make(chan error, 1)
	go func() { done <- server.Run() }()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-ctx.Done():
		t.Fatal("Run did not stop after Shutdown")
	}
	if err := server.Shutdown(ctx); err != nil {
		t.Fatalf("repeated Shutdown: %v", err)
	}
}
func TestNewServerInvalidPort(t *testing.T) {
	server, err := NewServer(Config{Port: -1}, zap.NewNop())
	if err == nil || server != nil {
		t.Fatalf("got %v, %v", server, err)
	}
}
