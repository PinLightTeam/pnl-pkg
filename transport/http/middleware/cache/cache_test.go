package cache

import (
	"context"
	"testing"
	"time"
)

func TestMemoryCacheSetGetDelete(t *testing.T) {
	c := NewMemoryCache()
	ctx := context.Background()
	if value, ok := c.Get(ctx, "missing"); ok || value != nil {
		t.Fatalf("missing key = %q, %v", value, ok)
	}
	want := []byte("payload")
	if err := c.Set(ctx, "key", want, time.Minute); err != nil {
		t.Fatal(err)
	}
	got, ok := c.Get(ctx, "key")
	if !ok || string(got) != string(want) {
		t.Fatalf("Get = %q, %v", got, ok)
	}
	if err := c.Delete(ctx, "key"); err != nil {
		t.Fatal(err)
	}
	if _, ok := c.Get(ctx, "key"); ok {
		t.Fatal("deleted key still exists")
	}
	if err := c.Delete(ctx, "missing"); err != nil {
		t.Fatalf("deleting absent key: %v", err)
	}
}

func TestMemoryCacheOverwrites(t *testing.T) {
	c := NewMemoryCache()
	ctx := context.Background()
	if err := c.Set(ctx, "k", []byte("old"), time.Minute); err != nil {
		t.Fatal(err)
	}
	if err := c.Set(ctx, "k", []byte("new"), time.Minute); err != nil {
		t.Fatal(err)
	}
	got, ok := c.Get(ctx, "k")
	if !ok || string(got) != "new" {
		t.Fatalf("Get = %q, %v", got, ok)
	}
}
