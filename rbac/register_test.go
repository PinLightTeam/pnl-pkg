package rbac

import (
	"context"
	"errors"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	"go.uber.org/zap"
)

type registrarFunc func(context.Context, string, []Permission) (int, error)

func (f registrarFunc) RegisterPermissions(ctx context.Context, service string, perms []Permission) (int, error) {
	return f(ctx, service, perms)
}
func TestRegisterInBackground(t *testing.T) {
	for _, fail := range []bool{false, true} {
		t.Run(map[bool]string{false: "success", true: "retry"}[fail], func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			perms := []Permission{{Code: "read", Description: "Read"}}
			done := make(chan struct{}, 1)
			var calls atomic.Int32
			r := registrarFunc(func(gotCtx context.Context, service string, got []Permission) (int, error) {
				if gotCtx != ctx || service != "test" || !reflect.DeepEqual(got, perms) {
					t.Error("registration arguments changed")
				}
				n := calls.Add(1)
				if fail && n == 1 {
					return 0, errors.New("temporarily unavailable")
				}
				done <- struct{}{}
				return len(got), nil
			})
			RegisterInBackground(ctx, r, "test", perms, zap.NewNop())
			select {
			case <-done:
			case <-time.After(5 * time.Second):
				t.Fatal("registration did not finish")
			}
			want := int32(1)
			if fail {
				want = 2
			}
			if calls.Load() != want {
				t.Fatalf("calls=%d, want %d", calls.Load(), want)
			}
		})
	}
}
func TestRegisterCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	called := make(chan struct{}, 1)
	RegisterInBackground(ctx, registrarFunc(func(context.Context, string, []Permission) (int, error) {
		cancel()
		called <- struct{}{}
		return 0, context.Canceled
	}), "test", nil, zap.NewNop())
	select {
	case <-called:
	case <-time.After(time.Second):
		t.Fatal("registrar not called")
	}
}
