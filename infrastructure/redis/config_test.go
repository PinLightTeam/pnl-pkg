package redis

import (
	"testing"
	"time"
)

func TestNewRedisCliCopiesConfig(t *testing.T) {
	cfg := Config{
		Address: "localhost:6380", DialTimeout: 10 * time.Millisecond,
		ReadTimeout: 20 * time.Millisecond, WriteTimeout: 30 * time.Millisecond,
		MaxRetries: 4, DB: 3,
	}
	client := NewRedisCli(cfg)
	defer client.Close()

	got := client.Options()
	if got.Addr != cfg.Address || got.DialTimeout != cfg.DialTimeout || got.ReadTimeout != cfg.ReadTimeout || got.WriteTimeout != cfg.WriteTimeout || got.MaxRetries != cfg.MaxRetries || got.DB != cfg.DB {
		t.Fatalf("client options = %+v, config = %+v", got, cfg)
	}
}
