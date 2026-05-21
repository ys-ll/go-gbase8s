//go:build integration

// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s_test

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"
)

var testDB *sql.DB

func TestMain(m *testing.M) {
	if testDSN == "" {
		println("skip integration test: GBASE_DSN not set")
		os.Exit(0)
	}

	var err error
	testDB, err = sql.Open("gbase8s", testDSN)
	if err != nil {
		panic(err)
	}

	testDB.SetMaxOpenConns(5)
	testDB.SetMaxIdleConns(2)
	testDB.SetConnMaxLifetime(time.Minute)

	if err = testDB.Ping(); err != nil {
		panic(err)
	}

	code := m.Run()

	_ = testDB.Close()
	os.Exit(code)
}

// ---- Helpers ----

func mustExec(ctx context.Context, t *testing.T, query string, args ...interface{}) {
	t.Helper()
	if _, err := testDB.ExecContext(ctx, query, args...); err != nil {
		t.Fatalf("exec %q: %v", query, err)
	}
}

func mustQuery(ctx context.Context, t *testing.T, query string, args ...interface{}) *sql.Rows {
	t.Helper()
	rows, err := testDB.QueryContext(ctx, query, args...)
	if err != nil {
		t.Fatalf("query %q: %v", query, err)
	}
	return rows
}

func mustQueryRow(ctx context.Context, t *testing.T, query string, dest interface{}, args ...interface{}) {
	t.Helper()
	row := testDB.QueryRowContext(ctx, query, args...)
	if err := row.Scan(dest); err != nil {
		t.Fatalf("query row %q: %v", query, err)
	}
}

func TestIntegrationPing(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := testDB.PingContext(ctx); err != nil {
		t.Fatalf("ping failed: %v", err)
	}
}

func TestIntegrationExec(t *testing.T) {
	_, err := testDB.Exec(`
		CREATE TABLE IF NOT EXISTS test_go_driver (
			id SERIAL PRIMARY KEY,
			name VARCHAR(50)
		)
	`)
	if err != nil {
		t.Fatalf("create table failed: %v", err)
	}

	res, err := testDB.Exec(`INSERT INTO test_go_driver(name) VALUES(?)`, "hello")
	if err != nil {
		t.Fatalf("insert exec failed: %v", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		t.Fatalf("rows affected failed: %v", err)
	}

	if affected != 1 {
		t.Fatalf("expected 1 row affected, got %d", affected)
	}
}

func TestIntegrationQuery(t *testing.T) {
	rows, err := testDB.Query(`SELECT id, name FROM test_go_driver LIMIT 1`)
	if err != nil {
		t.Fatalf("query failed: %v", err)
	}
	defer rows.Close()

	var (
		id   int
		name string
	)

	if rows.Next() {
		if err := rows.Scan(&id, &name); err != nil {
			t.Fatalf("scan failed: %v", err)
		}
	}

	if err := rows.Err(); err != nil {
		t.Fatalf("rows error: %v", err)
	}
}

func TestIntegrationPrepare(t *testing.T) {
	stmt, err := testDB.Prepare(`INSERT INTO test_go_driver(name) VALUES(?)`)
	if err != nil {
		t.Fatalf("prepare failed: %v", err)
	}
	defer stmt.Close()

	_, err = stmt.Exec("prepared")
	if err != nil {
		t.Fatalf("exec prepared failed: %v", err)
	}
}

func TestIntegrationTransaction(t *testing.T) {
	tx, err := testDB.Begin()
	if err != nil {
		t.Fatalf("begin tx failed: %v", err)
	}

	_, err = tx.Exec(`INSERT INTO test_go_driver(name) VALUES(?)`, "tx_test")
	if err != nil {
		_ = tx.Rollback()
		t.Fatalf("insert tx failed: %v", err)
	}

	err = tx.Commit()
	if err != nil {
		t.Fatalf("commit failed: %v", err)
	}
}

func TestIntegrationTransactionRollback(t *testing.T) {
	tx, err := testDB.Begin()
	if err != nil {
		t.Fatalf("begin failed: %v", err)
	}

	_, err = tx.Exec(`INSERT INTO test_go_driver(name) VALUES(?)`, "rollback_test")
	if err != nil {
		_ = tx.Rollback()
		t.Fatalf("insert tx failed: %v", err)
	}

	_ = tx.Rollback()
}

func TestIntegrationConcurrent(t *testing.T) {
	n := 10
	errCh := make(chan error, n)

	for i := 0; i < n; i++ {
		go func(i int) {
			_, err := testDB.Exec(
				`INSERT INTO test_go_driver(name) VALUES(?)`,
				"concurrent",
			)
			errCh <- err
		}(i)
	}

	for i := 0; i < n; i++ {
		if err := <-errCh; err != nil {
			t.Fatalf("concurrent insert failed: %v", err)
		}
	}
}

func TestIntegrationError(t *testing.T) {
	_, err := testDB.Exec(`
		CREATE TABLE IF NOT EXISTS test_go_driver (
			id SERIAL PRIMARY KEY AUTO_INCREMENT,
			name VARCHAR(50)
		)
	`)
	if err == nil {
		t.Fatalf("create table should failed: %v", err)
	}
}

func TestIntegrationCleanup(t *testing.T) {
	_, err := testDB.Exec(`DROP TABLE test_go_driver`)
	if err != nil {
		t.Fatalf("drop table failed: %v", err)
	}
}
