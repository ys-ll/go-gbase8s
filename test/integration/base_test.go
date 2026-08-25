//go:build integration

// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s_test

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"testing"
	"time"

	"gitee.com/GBase8s/go-gbase8s"
)

var (
	defaultDSN = fmt.Sprintf("gbase8s://gbasedbt:%s@192.168.139.83:9088/c11?PROTOCOL=onsoctcp&timeout=30s&wiretrace=false&DBDATE=Y4MD-&ParseTime=true&loc=Asia/Shanghai", "gbasedbt123") //&wiretrace=true
	// defaultDSN = fmt.Sprintf("gbase8s://gbasedbt:%s@192.168.139.83:9086/x_my_frame?sqlmode=mysql&PROTOCOL=onsoctcp&timeout=30s&wiretrace=false&DBDATE=Y4MD-&ParseTime=true", "gbasedbt123")

	//defaultDSN = "gbase8s://gbasedbt:gbasedbt123@192.168.139.83:9086/xv107?sqlmode=mysql&PROTOCOL=onsoctcp&DBDATE=Y4MD-&ParseTime=true&timeout=30s&gbug=false&GBASEDBTSERVER=G363_rc25_23e0d2&wiretrace=true"

	testDSN    string
	testConfig *gbase8s.Config
	testDB, db *sql.DB
)

func init() {
	testDSN = os.Getenv("GBASE_DSN")
	if testDSN == "" {
		testDSN = defaultDSN
	}

	// var testConfig = &gbase8s.Config{
	// 	User:           "gbasedbt",
	// 	Passwd:         "gbasedbt123",
	// 	Addr:           "192.168.139.83:9088",
	// 	DBName:         "c11",
	// 	Sqlmode:        "oracle",
	// 	Protocol:       "onsoctcp",
	// 	GbasedbtServer: "G363_3X2_1_783c8d",
	// }
	testConfig = parseDSNToConfig(testDSN)

}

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

	testDB.SetMaxOpenConns(30)
	testDB.SetMaxIdleConns(15) // 与 MaxOpenConns 保持一致，避免空闲连接被过早回收后又要重建
	testDB.SetConnMaxLifetime(3 * time.Minute)

	if err = testDB.Ping(); err != nil {
		panic(err)
	}
	db = testDB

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
			id XINT PRIMARY KEY AUTO_INCREMENT,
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
