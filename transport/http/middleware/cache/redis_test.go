package cache

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type redisHook struct {
	getValue string
	getErr   error
	setErr   error
	delErr   error
}

func (redisHook) DialHook(next redis.DialHook) redis.DialHook { return next }
func (h redisHook) ProcessHook(next redis.ProcessHook) redis.ProcessHook {
	return func(ctx context.Context, cmd redis.Cmder) error {
		switch cmd.Name() {
		case "get":
			get := cmd.(*redis.StringCmd)
			if h.getErr != nil {
				return h.getErr
			}
			get.SetVal(h.getValue)
		case "set":
			return h.setErr
		case "del":
			return h.delErr
		default:
			return next(ctx, cmd)
		}
		return nil
	}
}
func (h redisHook) ProcessPipelineHook(next redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	return next
}

func TestRedisCache(t *testing.T) {
	client := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1"})
	client.AddHook(redisHook{getValue: "cached"})
	t.Cleanup(func() { _ = client.Close() })
	cache := NewRedisCache(client, zap.NewNop())
	ctx := context.Background()

	got, ok := cache.Get(ctx, "key")
	if !ok || string(got) != "cached" {
		t.Fatalf("Get = %q, %v", got, ok)
	}
	if err := cache.Set(ctx, "key", []byte("value"), time.Minute); err != nil {
		t.Fatalf("Set: %v", err)
	}
	if err := cache.Delete(ctx, "key"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
}

func TestRedisCacheGetMissAndFailure(t *testing.T) {
	for _, tt := range []struct {
		name string
		err  error
	}{
		{"miss", redis.Nil},
		{"failure", errors.New("offline")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1"})
			client.AddHook(redisHook{getErr: tt.err})
			t.Cleanup(func() { _ = client.Close() })
			got, ok := NewRedisCache(client, zap.NewNop()).Get(context.Background(), "key")
			if ok || got != nil {
				t.Fatalf("Get = %q, %v, want nil/false", got, ok)
			}
		})
	}
}

func TestRedisCacheSetAndDeleteErrors(t *testing.T) {
	wantErr := errors.New("redis failure")
	client := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1"})
	client.AddHook(redisHook{setErr: wantErr, delErr: wantErr})
	t.Cleanup(func() { _ = client.Close() })
	cache := NewRedisCache(client, zap.NewNop())
	if err := cache.Set(context.Background(), "key", []byte("value"), time.Second); !errors.Is(err, wantErr) {
		t.Fatalf("Set error = %v", err)
	}
	if err := cache.Delete(context.Background(), "key"); !errors.Is(err, wantErr) {
		t.Fatalf("Delete error = %v", err)
	}
}
