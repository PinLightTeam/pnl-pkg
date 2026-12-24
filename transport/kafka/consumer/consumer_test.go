package consumer

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

type testEvent struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

func TestConfigDefaultsAndBuilders(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.MinBytes != 1 || cfg.MaxBytes != 10e6 || cfg.MaxWait != 500*time.Millisecond || cfg.CommitInterval != 0 {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	cfg = cfg.WithBrokers("one:9092", "two:9092").WithTopics("a", "b").WithGroupID("workers")
	if !reflect.DeepEqual(cfg.Brokers, []string{"one:9092", "two:9092"}) || !reflect.DeepEqual(cfg.Topics, []string{"a", "b"}) || cfg.GroupID != "workers" {
		t.Fatalf("builders did not set values: %+v", cfg)
	}
	cfg = cfg.WithTopic("single")
	if !reflect.DeepEqual(cfg.Topics, []string{"single"}) {
		t.Fatalf("WithTopic() = %v", cfg.Topics)
	}
}

func TestErrorClassifiers(t *testing.T) {
	cause := errors.New("cause")
	for _, tt := range []struct{ err, kind error }{{Skip(cause), ErrSkip}, {Retryable(cause), ErrRetryable}, {Fatal(cause), ErrFatal}} {
		if !errors.Is(tt.err, tt.kind) || !errors.Is(tt.err, cause) {
			t.Errorf("%v should wrap both %v and cause", tt.err, tt.kind)
		}
	}
}

func TestRouter(t *testing.T) {
	var got testEvent
	called := 0
	router := NewRouter(func(event testEvent) string { return event.Type }).RegisterFunc("created", func(_ context.Context, event testEvent) error {
		got = event
		called++
		return nil
	})
	if !router.HasHandler("created") || router.HasHandler("missing") {
		t.Fatal("HasHandler incorrect")
	}
	if err := router.Route(context.Background(), testEvent{Type: "created", Value: "v"}); err != nil {
		t.Fatal(err)
	}
	if got.Value != "v" || called != 1 {
		t.Fatalf("handler got %+v, called %d times", got, called)
	}
	if err := router.Route(context.Background(), testEvent{Type: "unknown"}); err != nil || called != 1 {
		t.Fatalf("unregistered type: err=%v calls=%d", err, called)
	}

	wantErr := errors.New("handler failure")
	router.Register("failed", HandlerFunc[testEvent](func(context.Context, testEvent) error { return wantErr }))
	if err := router.Route(context.Background(), testEvent{Type: "failed"}); !errors.Is(err, wantErr) {
		t.Fatalf("Route error = %v", err)
	}
	if gotTypes := router.RegisteredTypes(); len(gotTypes) != 2 {
		t.Fatalf("RegisteredTypes() = %v", gotTypes)
	}
}

func TestRouterMessageHandler(t *testing.T) {
	calls := 0
	router := NewRouter(func(event testEvent) string { return event.Type }).RegisterFunc("created", func(context.Context, testEvent) error { calls++; return nil })
	handler := router.MessageHandler()
	if err := handler(context.Background(), kafka.Message{Value: []byte(`{"type":"created","value":"ok"}`)}); err != nil || calls != 1 {
		t.Fatalf("valid message: err=%v calls=%d", err, calls)
	}
	if err := handler(context.Background(), kafka.Message{Value: []byte(`{"type":"unregistered"}`)}); err != nil || calls != 1 {
		t.Fatalf("unknown event: err=%v calls=%d", err, calls)
	}
	if err := handler(context.Background(), kafka.Message{Value: []byte(`{`)}); !errors.Is(err, ErrSkip) {
		t.Fatalf("malformed JSON error = %v, want ErrSkip", err)
	}
}

func TestProcessMessageCommitPaths(t *testing.T) {
	for _, tt := range []struct {
		name       string
		handlerErr error
	}{
		{name: "success"},
		{name: "skip", handlerErr: Skip(errors.New("bad payload"))},
		{name: "fatal", handlerErr: Fatal(errors.New("permanent"))},
		{name: "plain error", handlerErr: errors.New("handler failed")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			reader := kafka.NewReader(kafka.ReaderConfig{Brokers: []string{"localhost:9092"}, Topic: "test"})
			defer reader.Close()
			called := false
			c := &Consumer{reader: reader, handler: func(context.Context, kafka.Message) error { called = true; return tt.handlerErr }, log: zap.NewNop(), retryDelay: 0}
			c.processMessage(context.Background(), kafka.Message{Topic: "test", Partition: 0, Offset: 1})
			if !called {
				t.Fatal("handler was not called")
			}
		})
	}
}

func TestProcessMessageRetryable(t *testing.T) {
	reader := kafka.NewReader(kafka.ReaderConfig{Brokers: []string{"localhost:9092"}, Topic: "test"})
	defer reader.Close()
	called := false
	c := &Consumer{reader: reader, handler: func(context.Context, kafka.Message) error { called = true; return Retryable(errors.New("temporary")) }, log: zap.NewNop(), retryDelay: 0}
	c.processMessage(context.Background(), kafka.Message{Topic: "test", Partition: 0, Offset: 1})
	if !called {
		t.Fatal("handler was not called")
	}
}

func TestConsumerNewAndShutdown(t *testing.T) {
	c := New(DefaultConfig().WithBrokers("localhost:9092").WithTopic("test"), func(context.Context, kafka.Message) error { return nil }, zap.NewNop())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := c.Shutdown(ctx); err == nil {
		t.Fatal("Shutdown should surface canceled context before Run has started")
	}
}

var _ Handler[testEvent] = HandlerFunc[testEvent](nil)
