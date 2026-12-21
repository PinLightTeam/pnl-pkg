package rbac

import (
	"context"
	"time"

	"go.uber.org/zap"
)

type Permission struct {
	Code        string
	Description string
}

type Registrar interface {
	RegisterPermissions(ctx context.Context, service string, perms []Permission) (int, error)
}

const (
	minBackoff = time.Second
	maxBackoff = time.Minute
)

// RegisterInBackground регистрирует права с ретраями, не блокируя старт: auth-бэкенд может подняться позже.
func RegisterInBackground(ctx context.Context, r Registrar, service string, perms []Permission, log *zap.Logger) {
	go func() {
		backoff := minBackoff
		for {
			n, err := r.RegisterPermissions(ctx, service, perms)
			if err == nil {
				log.Info("permissions registered", zap.String("rbac_owner", service), zap.Int("count", n))
				return
			}
			log.Warn("permissions registration failed, retrying",
				zap.String("rbac_owner", service), zap.Duration("in", backoff), zap.Error(err))

			select {
			case <-ctx.Done():
				return
			case <-time.After(backoff):
			}
			backoff = min(backoff*2, maxBackoff)
		}
	}()
}
