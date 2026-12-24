package producer

import (
	"context"
	"reflect"
	"strings"
	"testing"
	"time"

	"go.uber.org/zap"
)

func TestProducerConfigAndMetadata(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.BatchSize != 100 || cfg.BatchTimeout != 10*time.Millisecond || cfg.Async {
		t.Fatalf("unexpected producer defaults: %+v", cfg)
	}
	cfg = cfg.WithBrokers("broker:9092").WithTopic("events")
	if !reflect.DeepEqual(cfg.Brokers, []string{"broker:9092"}) || cfg.Topic != "events" {
		t.Fatalf("builders: %+v", cfg)
	}

	meta := EventMeta{EventType: "created", UserID: "42", SourceID: "svc", Timestamp: "t"}
	got := meta.ToHeaders()
	want := []Header{{Key: "event_type", Value: []byte("created")}, {Key: "user_id", Value: []byte("42")}, {Key: "source_id", Value: []byte("svc")}, {Key: "timestamp", Value: []byte("t")}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ToHeaders() = %#v, want %#v", got, want)
	}
	if got := (EventMeta{}).ToHeaders(); len(got) != 0 {
		t.Fatalf("empty meta produced headers: %+v", got)
	}
}

func TestProducerLocalLifecycleAndValidation(t *testing.T) {
	p := New(DefaultConfig().WithBrokers("localhost:9092").WithTopic("default"), WithLogger(zap.NewNop()))
	p.cancel()
	if err := p.Run(); err != nil {
		t.Fatalf("Run() = %v", err)
	}
	ctx := context.Background()
	if err := p.Publish(ctx, "key", make(chan int), nil); err == nil || !strings.Contains(err.Error(), "marshal event") {
		t.Fatalf("Publish invalid JSON error = %v", err)
	}
	if err := p.PublishWithMeta(ctx, EventMeta{UserID: "1"}, make(chan int)); err == nil {
		t.Fatal("PublishWithMeta should return marshal error")
	}
	if err := p.PublishBatch(ctx, []Message{{Topic: "x", Event: make(chan int)}}); err == nil || !strings.Contains(err.Error(), "marshal event 0") {
		t.Fatalf("PublishBatch invalid event error = %v", err)
	}
	if err := p.PublishBatch(ctx, nil); err != nil {
		t.Fatalf("empty batch should not require a broker: %v", err)
	}
	if err := p.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown() = %v", err)
	}
	if err := New(DefaultConfig(), WithLogger(zap.NewNop())).Close(); err != nil {
		t.Fatalf("Close() = %v", err)
	}
}

func TestProducerShutdownContext(t *testing.T) {
	p := New(DefaultConfig().WithBrokers("localhost:9092"), WithLogger(zap.NewNop()))
	if err := p.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown() = %v", err)
	}
}
