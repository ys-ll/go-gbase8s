//go:build integration

// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s_test

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"
)

// fixture manages a single-column test table: create, populate, query, drop.
type fixture struct {
	ctx context.Context
	t   *testing.T
	tbl string
}

// newFixture drops any existing table, creates a fresh one, and registers cleanup.
// ddl must use %s as the table-name placeholder.
// Returns (nil, false) and skips the subtest if CREATE fails (unsupported type).
func newFixture(ctx context.Context, t *testing.T, name, ddl string) (*fixture, bool) {
	t.Helper()
	tbl := "test_" + name
	mustExec(ctx, t, "DROP TABLE IF EXISTS "+tbl)
	if _, err := testDB.ExecContext(ctx, fmt.Sprintf(ddl, tbl)); err != nil {
		t.Skipf("%s not supported: %v", name, err)
		return nil, false
	}
	// Cleanup runs after defer cancel(), so use a fresh context for DROP TABLE.
	t.Cleanup(func() {
		dropCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		mustExec(dropCtx, t, "DROP TABLE "+tbl)
	})
	return &fixture{ctx: ctx, t: t, tbl: tbl}, true
}

// insert adds each value into the single "col" column.
func (f *fixture) insert(values ...interface{}) {
	f.t.Helper()
	for _, v := range values {
		mustExec(f.ctx, f.t, "INSERT INTO "+f.tbl+" (col) VALUES (?)", v)
	}
}

// queryCol runs SELECT col with an optional WHERE col = ? (pass nil to omit).
func (f *fixture) queryCol(dest, filter interface{}) {
	f.t.Helper()
	if filter != nil {
		mustQueryRow(f.ctx, f.t, fmt.Sprintf("SELECT col FROM %s WHERE col = ?", f.tbl), dest, filter)
	} else {
		mustQueryRow(f.ctx, f.t, fmt.Sprintf("SELECT col FROM %s", f.tbl), dest)
	}
}

// assertEq fails the test if want != got.
func assertEq(t *testing.T, want, got interface{}) {
	t.Helper()
	if want != got {
		t.Errorf("expected %v, got %v", want, got)
	}
}

// newCtx returns a 30-second context and its cancel func.
func newCtx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 30*time.Second)
}

// scalarCase describes a single-column round-trip test.
// run is called with a ready fixture; it must insert data, query, and assert.
type scalarCase struct {
	name string
	ddl  string // must contain %s for the table name
	run  func(t *testing.T, f *fixture)
}

var scalarCases = []scalarCase{
	// Character types
	{"Char", "CREATE TABLE %s (col CHAR(20))",
		stringCase([]interface{}{"alpha", "beta"}, "alpha")},
	{"Varchar", "CREATE TABLE %s (col VARCHAR(50))",
		stringCase([]interface{}{"GBase 8s", "Other"}, "GBase 8s")},
	{"Varchar2", "CREATE TABLE %s (col VARCHAR2(100))",
		stringCase([]interface{}{"varchar2 test data", "another row"}, "varchar2 test data")},
	{"Nchar", "CREATE TABLE %s (col NCHAR(20))",
		stringCase([]interface{}{"nchar测试", "其他"}, "nchar测试")},
	{"Nvarchar", "CREATE TABLE %s (col NVARCHAR(40))",
		stringCase([]interface{}{"nvarchar测试", "其他的"}, "nvarchar测试")},
	{"Nvarchar2", "CREATE TABLE %s (col NVARCHAR2(100))",
		stringCase([]interface{}{"nvarchar2中文测试", "数据库驱动"}, "nvarchar2中文测试")},
	{"Lvarchar", "CREATE TABLE %s (col LVARCHAR(100))",
		stringCase([]interface{}{"large variable character", "other"}, "large variable character")},

	// Numeric types
	{"Smallint", "CREATE TABLE %s (col SMALLINT)", func(t *testing.T, f *fixture) {
		f.insert(int16(100), int16(200))
		var got int16
		f.queryCol(&got, int16(100))
		assertEq(t, int16(100), got)
	}},
	{"Integer", "CREATE TABLE %s (col INTEGER)", func(t *testing.T, f *fixture) {
		f.insert(int32(123456), int32(654321))
		var got int32
		f.queryCol(&got, int32(123456))
		assertEq(t, int32(123456), got)
	}},
	{"Int8", "CREATE TABLE %s (col INT8)", func(t *testing.T, f *fixture) {
		const pos, neg = int64(8888888888), int64(-9999999999)
		f.insert(pos, neg, nil)

		var got int64
		f.queryCol(&got, pos)
		assertEq(t, pos, got)
		f.queryCol(&got, neg)
		assertEq(t, neg, got)

		var null sql.NullInt64
		mustQueryRow(f.ctx, f.t, fmt.Sprintf("SELECT col FROM %s WHERE col IS NULL", f.tbl), &null)
		if null.Valid {
			t.Errorf("expected NULL, got %#v", null)
		}
	}},
	{"BigInt", "CREATE TABLE %s (col BIGINT)", func(t *testing.T, f *fixture) {
		const want = int64(9223372036854775806)
		f.insert(want, int64(1000000000000))
		var got int64
		f.queryCol(&got, want)
		assertEq(t, want, got)
	}},
	{"Smallfloat", "CREATE TABLE %s (col SMALLFLOAT)", func(t *testing.T, f *fixture) {
		f.insert(float32(3.14), "2.71")
		var got float32
		f.queryCol(&got, float32(3.14))
		assertEq(t, float32(3.14), got)
	}},
	{"Float", "CREATE TABLE %s (col FLOAT)", func(t *testing.T, f *fixture) {
		f.insert(float64(1.618), "0.618")
		var got float64
		f.queryCol(&got, float64(1.618))
		assertEq(t, float64(1.618), got)
	}},
	{"DoublePrecision", "CREATE TABLE %s (col DOUBLE PRECISION)", func(t *testing.T, f *fixture) {
		f.insert(float64(1.414213562), "2.236067977")
		var got float64
		f.queryCol(&got, float64(1.414213562))
		assertEq(t, float64(1.414213562), got)
	}},
	{"Decimal", "CREATE TABLE %s (col DECIMAL(10,4))",
		stringCase([]interface{}{"1234.5678", "8765.4321"}, "1234.5678")},
	{"Money", "CREATE TABLE %s (col MONEY(8,2))", func(t *testing.T, f *fixture) {
		f.insert("99.99", "11.11")
		var got []byte
		f.queryCol(&got, "99.99")
		assertEq(t, "99.99", string(got))
	}},

	// Date / time types
	{"Date", "CREATE TABLE %s (col DATE)", func(t *testing.T, f *fixture) {
		const dateVal = "2026-01-30"
		f.insert(dateVal, time.Now())
		var got string
		f.queryCol(&got, dateVal)
		assertEq(t, dateVal, got)
	}},
	{"Datetime", "CREATE TABLE %s (col DATETIME YEAR TO FRACTION(3))", func(t *testing.T, f *fixture) {
		const want = "2026-04-24 15:30:10.123"
		f.insert(want, time.Now())
		var got time.Time
		f.queryCol(&got, want)
		if got.Format("2006-01-02 15:04:05.000") != want {
			t.Errorf("expected %q, got %q", want, got.Format("2006-01-02 15:04:05.000"))
		}
	}},

	// Boolean
	{"Boolean", "CREATE TABLE %s (col BOOLEAN)", func(t *testing.T, f *fixture) {
		f.insert(1, false, "false")
		for _, want := range []bool{true, false} {
			var got bool
			f.queryCol(&got, want)
			assertEq(t, want, got)
		}
	}},

	// JSON (skip if unsupported — handled uniformly by newFixture)
	{"json", "CREATE TABLE %s (col JSON)", func(t *testing.T, f *fixture) {
		f.insert(`{"name":"GBase","version":"8s"}`, `{"key":"value"}`)
		var got string
		mustQueryRow(f.ctx, f.t, fmt.Sprintf("SELECT col FROM %s LIMIT 1", f.tbl), &got)
		if len(got) == 0 {
			t.Error("expected non-empty JSON data, got empty string")
		}
	}},

	// Large objects (skip if unsupported)
	{"Text", "CREATE TABLE %s (col TEXT)", func(t *testing.T, f *fixture) {
		const want = "GBase 8s TEXT column data"
		f.insert(want, "other text")
		var got string
		f.queryCol(&got, nil)
		assertEq(t, want, got)
	}},
	{"Byte", "CREATE TABLE %s (col BYTE)", func(t *testing.T, f *fixture) {
		data := []byte("binary_data")
		f.insert(data, []byte("other_binary"))
		var got []byte
		f.queryCol(&got, nil)
		assertEq(t, string(data), string(got))
	}},
	{"Clob", "CREATE TABLE %s (col CLOB)", func(t *testing.T, f *fixture) {
		const want = "CLOB content"
		f.insert(want)
		var got string
		f.queryCol(&got, nil)
		assertEq(t, want, got)
	}},
	{"Blob", "CREATE TABLE %s (col BLOB)", func(t *testing.T, f *fixture) {
		data := []byte{0x00, 0x01, 0x02}
		f.insert(data)
		var got []byte
		f.queryCol(&got, nil)
		if len(got) != len(data) || got[0] != data[0] {
			t.Errorf("expected %v, got %v", data, got)
		}
	}},
	{"Clob2", "CREATE TABLE %s (col CLOB2)", func(t *testing.T, f *fixture) {
		const want = "This is CLOB2 test data with large text content"
		f.insert(want)
		var got string
		f.queryCol(&got, nil)
		assertEq(t, want, got)
	}},
}

// stringCase is a factory for the common pattern: insert strings, query by first value.
func stringCase(values []interface{}, want string) func(*testing.T, *fixture) {
	return func(t *testing.T, f *fixture) {
		f.insert(values...)
		var got string
		f.queryCol(&got, want)
		assertEq(t, want, got)
	}
}

// TestIntegrationTypes is the single entry point for all scalar-column type tests.
func TestIntegrationTypes(t *testing.T) {
	for _, tc := range scalarCases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := newCtx()
			defer cancel()

			f, ok := newFixture(ctx, t, tc.name, tc.ddl)
			if !ok {
				return
			}
			tc.run(t, f)
		})
	}
}

// ---- Serial types (two-column tables, separate from scalar cases) ----

func TestIntegrationSerialTypes(t *testing.T) {
	cases := []struct {
		name    string
		ddl     string
		insert  []interface{}
		queryID int
		wantID  int64
		wantCol string
	}{
		{"Serial", "CREATE TABLE %s (id SERIAL, col VARCHAR(10))", []interface{}{"first", "second"}, 1, 1, "first"},
		{"Serial8", "CREATE TABLE %s (id SERIAL8, col VARCHAR(10))", []interface{}{"primary", "secondary"}, 2, 2, "secondary"},
		{"BigSerial", "CREATE TABLE %s (id BIGSERIAL, col VARCHAR(20))", []interface{}{"first_row", "second_row"}, 1, 1, "first_row"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := newCtx()
			defer cancel()

			tbl := "test_" + tc.name
			mustExec(ctx, t, fmt.Sprintf("DROP TABLE IF EXISTS %s", tbl))
			mustExec(ctx, t, fmt.Sprintf(tc.ddl, tbl))
			t.Cleanup(func() {
				dropCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				defer cancel()
				mustExec(dropCtx, t, fmt.Sprintf("DROP TABLE %s", tbl))
			})

			for _, v := range tc.insert {
				mustExec(ctx, t, fmt.Sprintf("INSERT INTO %s (col) VALUES (?)", tbl), v)
			}

			var gotID int64
			var gotCol string
			row := testDB.QueryRowContext(ctx, fmt.Sprintf("SELECT id, col FROM %s WHERE id = ?", tbl), tc.queryID)
			if err := row.Scan(&gotID, &gotCol); err != nil {
				t.Fatalf("query by bigserial id failed: %v", err)
			}

			if gotID != tc.wantID || gotCol != tc.wantCol {
				t.Errorf("expected id=%d col=%s, got id=%d col=%q",
					tc.wantID, tc.wantCol, gotID, gotCol)
			}
		})
	}
}
