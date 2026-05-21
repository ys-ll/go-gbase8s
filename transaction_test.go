package gbase8s

import (
	"errors"
	"testing"
)

func TestTxCommit(t *testing.T) {
	t.Run("nil conn", func(t *testing.T) {
		tx := &tx{}

		err := tx.Commit()

		if !errors.Is(err, ErrInvalidConn) {
			t.Fatalf("nil conn want %v got %v", ErrInvalidConn, err)
		}
	})

	t.Run("closed conn", func(t *testing.T) {
		conn := &connection{}
		conn.closed.Store(true)

		tx := &tx{
			conn: conn,
		}

		err := tx.Commit()

		if !errors.Is(err, ErrInvalidConn) {
			t.Fatalf("closed conn want %v got %v", ErrInvalidConn, err)
		}
	})

	t.Run("commit success", func(t *testing.T) {
		old := commitHandle
		defer func() {
			commitHandle = old
		}()

		commitHandle = func(conn *connection) error {
			return nil
		}

		tx := &tx{
			conn: &connection{},
		}

		err := tx.Commit()

		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if tx.conn != nil {
			t.Fatalf("tx.conn should be nil")
		}
	})

	t.Run("commit failed", func(t *testing.T) {
		old := commitHandle
		defer func() {
			commitHandle = old
		}()

		expected := errors.New("commit failed")

		commitHandle = func(conn *connection) error {
			return expected
		}

		conn := &connection{}

		tx := &tx{
			conn: conn,
		}

		_ = tx.Commit()
		if tx.conn == nil {
			t.Fatalf("tx.conn should not be nil")
		}
	})
}

func TestTxRollback(t *testing.T) {
	t.Run("nil conn", func(t *testing.T) {
		tx := &tx{}

		err := tx.Rollback()

		if !errors.Is(err, ErrInvalidConn) {
			t.Fatalf("rollback nil conn want %v got %v", ErrInvalidConn, err)
		}
	})

	t.Run("closed conn", func(t *testing.T) {
		conn := &connection{}
		conn.closed.Store(true)

		tx := &tx{
			conn: conn,
		}

		err := tx.Rollback()

		if !errors.Is(err, ErrInvalidConn) {
			t.Fatalf("rollback closed conn want %v got %v", ErrInvalidConn, err)
		}
	})

	t.Run("rollback success", func(t *testing.T) {
		old := rollbackHandle
		defer func() {
			rollbackHandle = old
		}()

		rollbackHandle = func(conn *connection) error {
			return nil
		}

		tx := &tx{
			conn: &connection{},
		}

		err := tx.Rollback()

		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}

		if tx.conn != nil {
			t.Fatalf("tx.conn should be nil")
		}
	})

	t.Run("rollback failed", func(t *testing.T) {
		old := rollbackHandle
		defer func() {
			rollbackHandle = old
		}()

		expected := errors.New("rollback failed")

		rollbackHandle = func(conn *connection) error {
			return expected
		}

		conn := &connection{}

		tx := &tx{
			conn: conn,
		}

		_ = tx.Rollback()

		if tx.conn == nil {
			t.Fatalf("tx.conn should not be nil")
		}
	})
}
