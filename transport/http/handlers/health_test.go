package handlers

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type healthConnector struct{ pingErr error }

func (c healthConnector) Connect(context.Context) (driver.Conn, error) {
	return healthConn{pingErr: c.pingErr}, nil
}
func (healthConnector) Driver() driver.Driver { return healthDriver{} }

type healthDriver struct{}

func (healthDriver) Open(string) (driver.Conn, error) { return healthConn{}, nil }

type healthConn struct{ pingErr error }

func (healthConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not implemented") }
func (healthConn) Close() error                        { return nil }
func (healthConn) Begin() (driver.Tx, error)           { return nil, errors.New("not implemented") }
func (c healthConn) Ping(context.Context) error        { return c.pingErr }

func gormHealthDB(t *testing.T, pingErr error) *gorm.DB {
	t.Helper()
	sqlDB := sql.OpenDB(healthConnector{pingErr: pingErr})
	t.Cleanup(func() { _ = sqlDB.Close() })
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{DisableAutomaticPing: true})
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func TestHealthHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tt := range []struct {
		name   string
		db     *gorm.DB
		status int
		want   string
	}{
		{"healthy", gormHealthDB(t, nil), http.StatusOK, `"status":"healthy"`},
		{"ping failure", gormHealthDB(t, errors.New("offline")), http.StatusServiceUnavailable, `"status":"unhealthy"`},
		{"missing connection", &gorm.DB{Config: &gorm.Config{}}, http.StatusServiceUnavailable, `"service":"catalog"`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := gin.New()
			r.GET("/health", HealthHandler("catalog", tt.db))
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/health", nil))
			var got ServiceStatus
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if w.Code != tt.status || got.Status != map[bool]string{true: healthy, false: unhealthy}[tt.status == http.StatusOK] || got.Service != "catalog" {
				t.Fatalf("response %d %#v", w.Code, got)
			}
			if got.Status == "" || !strings.Contains(w.Body.String(), tt.want) {
				t.Fatalf("body %s", w.Body.String())
			}
		})
	}
}
