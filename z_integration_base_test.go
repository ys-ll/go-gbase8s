//go:build integration

// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"
)

var testDB *sql.DB

func TestMain(m *testing.M) {
	dsn := os.Getenv("GBASE_DSN")
	// dsn = "gbase8s://gbasedbt:gbasedbt123@192.168.139.83:9088/c11?GBASEDBTSERVER=G363_3X2_1_783c8d&PROTOCOL=onsoctcp&timeout=30s&glog=false&DBDATE=Y4MD-&ParseTime=true"
	dsn = "gbase8s://gbasedbt:gbasedbt123@192.168.139.83:9088/c11?GBASEDBTSERVER=G363_3X2_1_783c8d&PROTOCOL=onsoctcp&timeout=30s&glog=false&DBDATE=Y4MD-&ParseTime=true"
	if dsn == "" {
		println("skip integration test: GBASE_DSN not set")
		os.Exit(0)
	}

	var err error
	testDB, err = sql.Open("gbase8s", dsn)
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

func TestIntegration_Ping(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := testDB.PingContext(ctx); err != nil {
		t.Fatalf("ping failed: %v", err)
	}
}

func TestIntegration_Exec(t *testing.T) {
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
		t.Fatalf("insert failed: %v", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		t.Fatalf("rows affected failed: %v", err)
	}

	if affected != 1 {
		t.Fatalf("expected 1 row affected, got %d", affected)
	}
}

func TestIntegration_Query(t *testing.T) {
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

func TestIntegration_Prepare(t *testing.T) {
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

func TestIntegration_Transaction(t *testing.T) {
	tx, err := testDB.Begin()
	if err != nil {
		t.Fatalf("begin tx failed: %v", err)
	}

	_, err = tx.Exec(`INSERT INTO test_go_driver(name) VALUES(?)`, "tx_test")
	if err != nil {
		_ = tx.Rollback()
		t.Fatalf("insert failed: %v", err)
	}

	err = tx.Commit()
	if err != nil {
		t.Fatalf("commit failed: %v", err)
	}
}

func TestIntegration_TransactionRollback(t *testing.T) {
	tx, err := testDB.Begin()
	if err != nil {
		t.Fatalf("begin tx failed: %v", err)
	}

	_, err = tx.Exec(`INSERT INTO test_go_driver(name) VALUES(?)`, "rollback_test")
	if err != nil {
		_ = tx.Rollback()
		t.Fatalf("insert failed: %v", err)
	}

	_ = tx.Rollback()
}

func TestIntegration_Concurrent(t *testing.T) {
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

func TestIntegration_Error(t *testing.T) {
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

func TestIntegration_Cleanup(t *testing.T) {
	_, err := testDB.Exec(`DROP TABLE test_go_driver`)
	if err != nil {
		t.Fatalf("drop table failed: %v", err)
	}
}
