package txmanager

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type txState struct {
	begins    atomic.Int32
	commits   atomic.Int32
	rollbacks atomic.Int32
	beginErr  error
	commitErr error
}

type txDriver struct{ state *txState }
type txConn struct{ state *txState }
type txHandle struct{ state *txState }

func (d txDriver) Open(string) (driver.Conn, error)  { return txConn{state: d.state}, nil }
func (c txConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not implemented") }
func (txConn) Close() error                          { return nil }
func (c txConn) Begin() (driver.Tx, error) {
	return c.BeginTx(context.Background(), driver.TxOptions{})
}
func (c txConn) BeginTx(context.Context, driver.TxOptions) (driver.Tx, error) {
	c.state.begins.Add(1)
	if c.state.beginErr != nil {
		return nil, c.state.beginErr
	}
	return txHandle{state: c.state}, nil
}
func (tx txHandle) Commit() error   { tx.state.commits.Add(1); return tx.state.commitErr }
func (tx txHandle) Rollback() error { tx.state.rollbacks.Add(1); return nil }

func txTestDB(t *testing.T, state *txState) *gorm.DB {
	t.Helper()
	name := fmt.Sprintf("txmanager-test-%p", state)
	sql.Register(name, txDriver{state: state})
	db, err := sql.Open(name, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	gormDB, err := gorm.Open(postgres.New(postgres.Config{Conn: db}), &gorm.Config{DisableAutomaticPing: true})
	if err != nil {
		t.Fatal(err)
	}
	return gormDB
}

func TestDBFromCtx(t *testing.T) {
	fallback := txTestDB(t, &txState{})
	ctx := context.Background()
	got := DBFromCtx(ctx, fallback)
	if got == fallback || got.Statement.Context != ctx {
		t.Fatal("DBFromCtx should return fallback bound to the supplied context")
	}

	tx := txTestDB(t, &txState{})
	txCtx := context.WithValue(ctx, ctxKey{}, tx)
	if got := DBFromCtx(txCtx, fallback); got != tx {
		t.Fatal("DBFromCtx did not return transaction from context")
	}
}

func TestWithTx(t *testing.T) {
	t.Run("commit and transaction context", func(t *testing.T) {
		state := &txState{}
		tm := NewTxManager(txTestDB(t, state))
		marker := new(int)
		if err := tm.WithTx(context.WithValue(context.Background(), "marker", marker), func(ctx context.Context) error {
			if ctx.Value("marker") != marker {
				t.Fatal("parent context value lost")
			}
			if got := DBFromCtx(ctx, nil); got == nil {
				t.Fatal("transaction missing in context")
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		if state.begins.Load() != 1 || state.commits.Load() != 1 || state.rollbacks.Load() != 0 {
			t.Fatalf("tx counts begin=%d commit=%d rollback=%d", state.begins.Load(), state.commits.Load(), state.rollbacks.Load())
		}
	})

	t.Run("callback error rolls back and propagates", func(t *testing.T) {
		state := &txState{}
		tm := NewTxManager(txTestDB(t, state))
		want := errors.New("callback failed")
		if err := tm.WithTx(context.Background(), func(context.Context) error { return want }); !errors.Is(err, want) {
			t.Fatalf("WithTx error = %v, want callback error", err)
		}
		if state.commits.Load() != 0 || state.rollbacks.Load() != 1 {
			t.Fatalf("commit=%d rollback=%d", state.commits.Load(), state.rollbacks.Load())
		}
	})

	t.Run("begin error", func(t *testing.T) {
		want := errors.New("begin failed")
		state := &txState{beginErr: want}
		tm := NewTxManager(txTestDB(t, state))
		called := false
		err := tm.WithTx(context.Background(), func(context.Context) error { called = true; return nil })
		if !errors.Is(err, want) || called {
			t.Fatalf("WithTx error=%v callback called=%v", err, called)
		}
	})

	t.Run("commit error", func(t *testing.T) {
		want := errors.New("commit failed")
		state := &txState{commitErr: want}
		tm := NewTxManager(txTestDB(t, state))
		if err := tm.WithTx(context.Background(), func(context.Context) error { return nil }); !errors.Is(err, want) {
			t.Fatalf("WithTx error = %v, want commit error", err)
		}
		if state.commits.Load() != 1 {
			t.Fatalf("commit count = %d", state.commits.Load())
		}
	})
}

func TestNewTxManager(t *testing.T) {
	db := txTestDB(t, &txState{})
	if got := NewTxManager(db); got.db != db {
		t.Fatal("NewTxManager did not retain database")
	}
}

var _ driver.ConnBeginTx = txConn{}
var _ driver.Tx = txHandle{}
