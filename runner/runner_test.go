package runner

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"go.uber.org/zap"
)

type testServer struct {
	run      func() error
	shutdown func(context.Context) error
}

func (s testServer) Run() error                         { return s.run() }
func (s testServer) Shutdown(ctx context.Context) error { return s.shutdown(ctx) }
func TestRunNoServers(t *testing.T) {
	if err := Run(zap.NewNop()); err != nil {
		t.Fatal(err)
	}
}
func TestRunFailureShutsDownAllServers(t *testing.T) {
	want := errors.New("server failed")
	var ready sync.WaitGroup
	ready.Add(2)
	stopped := make(chan struct{})
	shutdowns := make(chan context.Context, 2)
	servers := []Server{
		testServer{run: func() error { ready.Done(); ready.Wait(); return want }, shutdown: func(ctx context.Context) error { shutdowns <- ctx; return nil }},
		testServer{run: func() error { ready.Done(); <-stopped; return nil }, shutdown: func(ctx context.Context) error { shutdowns <- ctx; close(stopped); return nil }},
	}
	done := make(chan error, 1)
	go func() { done <- Run(zap.NewNop(), servers...) }()
	select {
	case err := <-done:
		if !errors.Is(err, want) {
			t.Fatalf("got %v, want %v", err, want)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("runner did not shut down")
	}
	if len(shutdowns) != 2 {
		t.Fatalf("shutdown called %d times", len(shutdowns))
	}
	for range 2 {
		ctx := <-shutdowns
		deadline, ok := ctx.Deadline()
		if !ok || time.Until(deadline) > defaultShutdownTimeout {
			t.Fatal("shutdown context lacks bounded deadline")
		}
	}
}
