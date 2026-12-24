package database

import (
	"context"
	"testing"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm/logger"
)

func TestConfigDSN(t *testing.T) {
	got := (Config{Host: "db", Port: 5432, User: "app", Password: "secret", DBName: "service", SSLMode: "disable"}).DSN()
	want := "host=db port=5432 user=app password=secret dbname=service sslmode=disable"
	if got != want {
		t.Fatalf("DSN() = %q, want %q", got, want)
	}
}

func TestOptions(t *testing.T) {
	o := defaultOptions()
	if o.MaxOpenConnections != 25 || o.MaxIdleConnections != 5 || o.ConnMaxLifetime != 5*time.Minute || o.ConnMaxIdleTime != 5*time.Minute || o.LogLevel != LogError || o.SlowThreshold != 200*time.Millisecond {
		t.Fatalf("unexpected defaults: %+v", o)
	}

	WithMaxOpenConnections(0)(o)
	WithMaxIdleConnections(2)(o)
	WithConnMaxLifetime(time.Second)(o)
	WithLogLevel(LogInfo)(o)
	if o.MaxOpenConnections != 0 || o.MaxIdleConnections != 2 || o.ConnMaxLifetime != time.Second || o.LogLevel != LogInfo {
		t.Fatalf("options not applied: %+v", o)
	}
}

func TestGormLoggerModesAndTrace(t *testing.T) {
	log := &gormLogger{log: zap.NewNop(), logLevel: logger.Info, slowThreshold: time.Second}
	if got := log.LogMode(logger.Error).(*gormLogger).logLevel; got != logger.Error {
		t.Fatalf("LogMode level = %v, want %v", got, logger.Error)
	}

	called := 0
	fc := func() (string, int64) { called++; return "SELECT 1", 1 }
	log.Trace(context.Background(), time.Now(), fc, nil)
	log.Trace(context.Background(), time.Now().Add(-2*time.Second), fc, nil)
	log.Trace(context.Background(), time.Now(), fc, context.DeadlineExceeded)
	if called != 3 {
		t.Fatalf("Trace called query formatter %d times, want 3", called)
	}

	log.LogMode(logger.Silent).(*gormLogger).Trace(context.Background(), time.Now(), fc, nil)
	if called != 3 {
		t.Fatalf("silent Trace called query formatter; count = %d", called)
	}

	log.Info(context.Background(), "info")
	log.Warn(context.Background(), "warn")
	log.Error(context.Background(), "error")
}

func TestNewGormLoggerLevelMapping(t *testing.T) {
	for _, tt := range []struct {
		level LogLevel
		want  logger.LogLevel
	}{{LogSilent, logger.Silent}, {LogError, logger.Error}, {LogWarn, logger.Warn}, {LogInfo, logger.Info}, {99, logger.Error}} {
		got := newGormLogger(zap.NewNop(), tt.level, 0).(*gormLogger)
		if got.logLevel != tt.want {
			t.Errorf("level %d mapped to %v, want %v", tt.level, got.logLevel, tt.want)
		}
	}
}
