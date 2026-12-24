package database

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"strings"
	"testing"

	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestNewRejectsInvalidConnectionConfig(t *testing.T) {
	cfg := Config{Host: "127.0.0.1", Port: -1, SSLMode: "disable"}
	for _, log := range []*zap.Logger{nil, zap.NewNop()} {
		db, err := New(cfg, log, WithMaxOpenConnections(2))
		if db != nil || err == nil || !strings.Contains(err.Error(), "failed to connect to database") {
			t.Fatalf("New = %v, %v", db, err)
		}
	}
}
func TestMustNewPanicsOnInvalidConfig(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected connection failure panic")
		}
	}()
	MustNew(Config{Port: -1}, nil)
}

type unusedConnector struct{}

func (unusedConnector) Connect(context.Context) (driver.Conn, error) {
	return nil, errors.New("unexpected connection attempt")
}
func (unusedConnector) Driver() driver.Driver { return unusedDriver{} }

type unusedDriver struct{}

func (unusedDriver) Open(string) (driver.Conn, error) {
	return nil, errors.New("unexpected connection attempt")
}

func TestClose(t *testing.T) {
	sqlDB := sql.OpenDB(unusedConnector{})
	t.Cleanup(func() { _ = sqlDB.Close() })
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{DisableAutomaticPing: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := Close(db); err != nil {
		t.Fatal(err)
	}
	if err := sqlDB.Ping(); err == nil {
		t.Fatal("database was not closed")
	}
	if err := Close(&gorm.DB{Config: &gorm.Config{}}); err == nil {
		t.Fatal("expected invalid database handle error")
	}
}
