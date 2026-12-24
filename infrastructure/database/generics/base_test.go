package generics

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync/atomic"
	"testing"

	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type testEntity struct {
	ID   uint
	Name string
}

func (testEntity) TableName() string { return "test_entities" }

type dbState struct {
	queryErr  error
	createErr error
	returnRow bool
	creates   atomic.Int32
}

var testDBID atomic.Int64

type fakeDriver struct{ state *dbState }
type fakeConn struct{ state *dbState }
type fakeTx struct{}
type fakeRows struct {
	sent bool
	row  bool
}

func (d fakeDriver) Open(string) (driver.Conn, error)                           { return fakeConn{d.state}, nil }
func (fakeConn) Prepare(string) (driver.Stmt, error)                            { return nil, errors.New("not implemented") }
func (fakeConn) Close() error                                                   { return nil }
func (c fakeConn) Begin() (driver.Tx, error)                                    { return fakeTx{}, nil }
func (c fakeConn) BeginTx(context.Context, driver.TxOptions) (driver.Tx, error) { return fakeTx{}, nil }
func (fakeTx) Commit() error                                                    { return nil }
func (fakeTx) Rollback() error                                                  { return nil }
func (c fakeConn) ExecContext(context.Context, string, []driver.NamedValue) (driver.Result, error) {
	c.state.creates.Add(1)
	if c.state.createErr != nil {
		return nil, c.state.createErr
	}
	return driver.RowsAffected(1), nil
}
func (c fakeConn) QueryContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Rows, error) {
	if strings.HasPrefix(query, "INSERT") {
		c.state.creates.Add(1)
		if c.state.createErr != nil {
			return nil, c.state.createErr
		}
		return &fakeRows{row: true}, nil
	}
	if c.state.queryErr != nil {
		return nil, c.state.queryErr
	}
	return &fakeRows{row: c.state.returnRow}, nil
}
func (r *fakeRows) Columns() []string { return []string{"id", "name"} }
func (r *fakeRows) Close() error      { return nil }
func (r *fakeRows) Next(dest []driver.Value) error {
	if r.sent || !r.row {
		return io.EOF
	}
	r.sent = true
	dest[0], dest[1] = int64(12), "loaded"
	return nil
}

func testDB(t *testing.T, state *dbState) *gorm.DB {
	t.Helper()
	name := fmt.Sprintf("generics-test-%d", testDBID.Add(1))
	sql.Register(name, fakeDriver{state})
	db, err := sql.Open(name, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	gormDB, err := gorm.Open(postgres.New(postgres.Config{Conn: db}), &gorm.Config{DisableAutomaticPing: true, SkipDefaultTransaction: true})
	if err != nil {
		t.Fatal(err)
	}
	return gormDB
}

func TestBaseCreateAndGetByID(t *testing.T) {
	state := &dbState{returnRow: true}
	repo := NewBase[testEntity](testDB(t, state), zap.NewNop(), "test")
	obj := &testEntity{Name: "created"}
	if err := repo.Create(context.Background(), obj); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if state.creates.Load() != 1 {
		t.Fatalf("create calls = %d, want 1", state.creates.Load())
	}
	got, err := repo.GetByID(context.Background(), 12)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}
	if got.ID != 12 || got.Name != "loaded" {
		t.Fatalf("GetByID() = %+v", got)
	}
}

func TestBaseReturnsDatabaseErrors(t *testing.T) {
	t.Run("not found mapped to ErrNotFound", func(t *testing.T) {
		repo := NewBase[testEntity](testDB(t, &dbState{}), zap.NewNop(), "test")
		if _, err := repo.GetByID(context.Background(), 12); !errors.Is(err, ErrNotFound) {
			t.Fatalf("GetByID() error = %v, want ErrNotFound", err)
		}
	})
	t.Run("query error preserved", func(t *testing.T) {
		want := errors.New("query failed")
		repo := NewBase[testEntity](testDB(t, &dbState{queryErr: want}), zap.NewNop(), "test")
		if _, err := repo.GetByID(context.Background(), 12); !errors.Is(err, want) {
			t.Fatalf("GetByID() error = %v, want query error", err)
		}
	})
	t.Run("create error preserved", func(t *testing.T) {
		want := errors.New("insert failed")
		repo := NewBase[testEntity](testDB(t, &dbState{createErr: want}), zap.NewNop(), "test")
		if err := repo.Create(context.Background(), &testEntity{}); !errors.Is(err, want) {
			t.Fatalf("Create() error = %v, want insert error", err)
		}
	})
}

func TestBaseUsesFallbackDatabaseForContext(t *testing.T) {
	db := testDB(t, &dbState{})
	repo := NewBase[testEntity](db, zap.NewNop(), "test")
	ctx := context.Background()
	got := repo.dbCtx(ctx)
	if got == db || got.Statement.Context != ctx {
		t.Fatal("dbCtx should return fallback bound to context")
	}
}

var _ driver.ConnBeginTx = fakeConn{}
var _ driver.ExecerContext = fakeConn{}
var _ driver.QueryerContext = fakeConn{}
var _ driver.Rows = (*fakeRows)(nil)
var _ Entity = testEntity{}
