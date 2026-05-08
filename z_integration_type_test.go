//go:build integration

// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

import (
	"context"
	"database/sql"
	"testing"
	"time"
)

// ---- Character types ----

func TestIntegration_Char(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const tableName = "test_char"
	mustExec(ctx, t, "DROP TABLE IF EXISTS "+tableName)
	mustExec(ctx, t, "CREATE TABLE "+tableName+" (col CHAR(20))")
	defer mustExec(ctx, t, "DROP TABLE "+tableName)

	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", "alpha")
	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", "beta")

	var v string
	// 使用该列进行条件查询
	mustQueryRow(ctx, t, "SELECT col FROM "+tableName+" WHERE col = ?", &v, "alpha")
	if v != "alpha" {
		t.Errorf("expected 'alpha', got %q", v)
	}
}

func TestIntegration_Varchar(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const tableName = "test_varchar"
	mustExec(ctx, t, "DROP TABLE IF EXISTS "+tableName)
	mustExec(ctx, t, "CREATE TABLE "+tableName+" (col VARCHAR(50))")
	defer mustExec(ctx, t, "DROP TABLE "+tableName)

	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", "GBase 8s")
	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", "Other")

	var v string
	mustQueryRow(ctx, t, "SELECT col FROM "+tableName+" WHERE col = ?", &v, "GBase 8s")
	if v != "GBase 8s" {
		t.Errorf("expected 'GBase 8s', got %q", v)
	}
}

func TestIntegration_Varchar2(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const tableName = "test_varchar2"
	mustExec(ctx, t, "DROP TABLE IF EXISTS "+tableName)
	mustExec(ctx, t, "CREATE TABLE "+tableName+" (col VARCHAR2(100))")
	defer mustExec(ctx, t, "DROP TABLE "+tableName)

	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", "varchar2 test data")
	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", "another row")

	var v string
	mustQueryRow(ctx, t, "SELECT col FROM "+tableName+" WHERE col = ?", &v, "varchar2 test data")
	if v != "varchar2 test data" {
		t.Errorf("expected 'varchar2 test data', got %q", v)
	}
}

func TestIntegration_Nchar(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const tableName = "test_nchar"
	mustExec(ctx, t, "DROP TABLE IF EXISTS "+tableName)
	mustExec(ctx, t, "CREATE TABLE "+tableName+" (col NCHAR(20))")
	defer mustExec(ctx, t, "DROP TABLE "+tableName)

	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", "nchar测试")
	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", "其他")

	var v string
	mustQueryRow(ctx, t, "SELECT col FROM "+tableName+" WHERE col = ?", &v, "nchar测试")
	if v != "nchar测试" {
		t.Errorf("expected 'nchar测试', got %q", v)
	}
}

func TestIntegration_Nvarchar(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const tableName = "test_nvarchar"
	mustExec(ctx, t, "DROP TABLE IF EXISTS "+tableName)
	mustExec(ctx, t, "CREATE TABLE "+tableName+" (col NVARCHAR(40))")
	defer mustExec(ctx, t, "DROP TABLE "+tableName)

	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", "nvarchar测试")
	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", "其他的")

	var v string
	mustQueryRow(ctx, t, "SELECT col FROM "+tableName+" WHERE col = ?", &v, "nvarchar测试")
	if v != "nvarchar测试" {
		t.Errorf("expected 'nvarchar测试', got %q", v)
	}
}

func TestIntegration_Nvarchar2(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const tableName = "test_nvarchar2"
	mustExec(ctx, t, "DROP TABLE IF EXISTS "+tableName)
	mustExec(ctx, t, "CREATE TABLE "+tableName+" (col NVARCHAR2(100))")
	defer mustExec(ctx, t, "DROP TABLE "+tableName)

	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", "nvarchar2中文测试")
	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", "数据库驱动")

	var v string
	mustQueryRow(ctx, t, "SELECT col FROM "+tableName+" WHERE col = ?", &v, "nvarchar2中文测试")
	if v != "nvarchar2中文测试" {
		t.Errorf("expected 'nvarchar2中文测试', got %q", v)
	}
}

func TestIntegration_Lvarchar(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const tableName = "test_lvarchar"
	mustExec(ctx, t, "DROP TABLE IF EXISTS "+tableName)
	mustExec(ctx, t, "CREATE TABLE "+tableName+" (col LVARCHAR(100))")
	defer mustExec(ctx, t, "DROP TABLE "+tableName)

	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", "large variable character")
	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", "other")

	var v string
	mustQueryRow(ctx, t, "SELECT col FROM "+tableName+" WHERE col = ?", &v, "large variable character")
	if v != "large variable character" {
		t.Errorf("expected 'large variable character', got %q", v)
	}
}

func TestIntegration_JSON(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const tableName = "test_json"
	_, err := testDB.ExecContext(ctx, "DROP TABLE IF EXISTS "+tableName)
	if err != nil {
		t.Skipf("JSON type not supported: %v", err)
	}
	_, err = testDB.ExecContext(ctx, "CREATE TABLE "+tableName+" (col JSON)")
	if err != nil {
		t.Skipf("JSON type not supported: %v", err)
	}
	defer mustExec(ctx, t, "DROP TABLE "+tableName)

	jsonData := `{"name":"GBase","version":"8s"}`
	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", jsonData)
	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", `{"key":"value"}`)

	var v string
	mustQueryRow(ctx, t, "SELECT col FROM "+tableName+" LIMIT 1", &v)
	if len(v) == 0 {
		t.Errorf("expected non-empty JSON data, got empty string")
	}
}

// ---- Numeric types ----

func TestIntegration_Smallint(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const tableName = "test_smallint"
	mustExec(ctx, t, "DROP TABLE IF EXISTS "+tableName)
	mustExec(ctx, t, "CREATE TABLE "+tableName+" (col SMALLINT)")
	defer mustExec(ctx, t, "DROP TABLE "+tableName)

	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", int16(100))
	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", int16(200))

	var v int16
	mustQueryRow(ctx, t, "SELECT col FROM "+tableName+" WHERE col = ?", &v, int16(100))
	if v != 100 {
		t.Errorf("expected 100, got %d", v)
	}
}

func TestIntegration_Integer(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const tableName = "test_integer"
	mustExec(ctx, t, "DROP TABLE IF EXISTS "+tableName)
	mustExec(ctx, t, "CREATE TABLE "+tableName+" (col INTEGER)")
	defer mustExec(ctx, t, "DROP TABLE "+tableName)

	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", "123456")
	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", int32(654321))

	var v int32
	mustQueryRow(ctx, t, "SELECT col FROM "+tableName+" WHERE col = ?", &v, int32(123456))
	if v != 123456 {
		t.Errorf("expected 123456, got %d", v)
	}
}

func TestIntegration_Int8(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const tableName = "test_int8"
	mustExec(ctx, t, "DROP TABLE IF EXISTS "+tableName)
	mustExec(ctx, t, "CREATE TABLE "+tableName+" (col INT8)")
	defer mustExec(ctx, t, "DROP TABLE "+tableName)

	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", int64(8888888888))
	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", int64(-9999999999))
	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", nil)

	var v int64
	mustQueryRow(ctx, t, "SELECT col FROM "+tableName+" WHERE col = ?", &v, int64(8888888888))
	if v != 8888888888 {
		t.Errorf("expected 8888888888, got %d", v)
	}
	mustQueryRow(ctx, t, "SELECT col FROM "+tableName+" WHERE col = ?", &v, int64(-9999999999))
	if v != -9999999999 {
		t.Errorf("expected -9999999999, got %d", v)
	}
	var vv sql.NullInt64
	mustQueryRow(ctx, t, "SELECT col FROM "+tableName+" WHERE col IS NULL", &vv)
	if vv.Valid {
		t.Errorf("expected nil, got %#v", vv)
	}
}

func TestIntegration_BigInt(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const tableName = "test_bigint"
	mustExec(ctx, t, "DROP TABLE IF EXISTS "+tableName)
	mustExec(ctx, t, "CREATE TABLE "+tableName+" (col BIGINT)")
	defer mustExec(ctx, t, "DROP TABLE "+tableName)

	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", int64(9223372036854775806))
	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", int64(1000000000000))

	var v int64
	mustQueryRow(ctx, t, "SELECT col FROM "+tableName+" WHERE col = ?", &v, int64(9223372036854775806))
	if v != 9223372036854775806 {
		t.Errorf("expected 9223372036854775806, got %d", v)
	}
}

func TestIntegration_Smallfloat(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const tableName = "test_smallfloat"
	mustExec(ctx, t, "DROP TABLE IF EXISTS "+tableName)
	mustExec(ctx, t, "CREATE TABLE "+tableName+" (col SMALLFLOAT)")
	defer mustExec(ctx, t, "DROP TABLE "+tableName)

	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", float32(3.14))
	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", "2.71")

	var v float32
	mustQueryRow(ctx, t, "SELECT col FROM "+tableName+" WHERE col = ?", &v, float32(3.14))
	if v != 3.14 {
		t.Errorf("expected 3.14, got %f", v)
	}
}

func TestIntegration_Float(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const tableName = "test_float"
	mustExec(ctx, t, "DROP TABLE IF EXISTS "+tableName)
	mustExec(ctx, t, "CREATE TABLE "+tableName+" (col FLOAT)")
	defer mustExec(ctx, t, "DROP TABLE "+tableName)

	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", float64(1.618))
	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", "0.618")

	var v float64
	mustQueryRow(ctx, t, "SELECT col FROM "+tableName+" WHERE col = ?", &v, float64(1.618))
	if v != 1.618 {
		t.Errorf("expected 1.618, got %f", v)
	}
}

func TestIntegration_Double(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const tableName = "test_double"
	mustExec(ctx, t, "DROP TABLE IF EXISTS "+tableName)
	mustExec(ctx, t, "CREATE TABLE "+tableName+" (col DOUBLE PRECISION)")
	defer mustExec(ctx, t, "DROP TABLE "+tableName)

	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", float64(1.414213562))
	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", "2.236067977")

	var v float64
	mustQueryRow(ctx, t, "SELECT col FROM "+tableName+" WHERE col = ?", &v, float64(1.414213562))
	if v != 1.414213562 {
		t.Errorf("expected 1.414213562, got %f", v)
	}
}

func TestIntegration_Decimal(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const tableName = "test_decimal"
	mustExec(ctx, t, "DROP TABLE IF EXISTS "+tableName)
	mustExec(ctx, t, "CREATE TABLE "+tableName+" (col DECIMAL(10,4))")
	defer mustExec(ctx, t, "DROP TABLE "+tableName)

	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", 1234.5678)
	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", "8765.4321")

	var v string
	mustQueryRow(ctx, t, "SELECT col FROM "+tableName+" WHERE col = ?", &v, "1234.5678")
	if v != "1234.5678" {
		t.Errorf("expected '1234.5678', got %q", v)
	}
}

func TestIntegration_Money(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const tableName = "test_money"
	mustExec(ctx, t, "DROP TABLE IF EXISTS "+tableName)
	mustExec(ctx, t, "CREATE TABLE "+tableName+" (col MONEY(8,2))")
	defer mustExec(ctx, t, "DROP TABLE "+tableName)

	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", 99.99)
	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", "11.11")

	var v []byte
	mustQueryRow(ctx, t, "SELECT col FROM "+tableName+" WHERE col = ?", &v, "99.99")
	if string(v) != "99.99" {
		t.Errorf("expected '$99.99', got %q", string(v))
	}
}

// ---- Date / time types ----

func TestIntegration_Date(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const tableName = "test_date"
	mustExec(ctx, t, "DROP TABLE IF EXISTS "+tableName)
	mustExec(ctx, t, "CREATE TABLE "+tableName+" (col DATE)")
	defer mustExec(ctx, t, "DROP TABLE "+tableName)

	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", "2026-04-24")
	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", time.Now())

	var v string
	mustQueryRow(ctx, t, "SELECT col FROM "+tableName+" WHERE col = ?", &v, "2026-04-24")
	if v != "2026-04-24" {
		t.Errorf("expected '2026-04-24', got %q", v)
	}
}

func TestIntegration_Datetime(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const tableName = "test_datetime"
	mustExec(ctx, t, "DROP TABLE IF EXISTS "+tableName)
	mustExec(ctx, t, "CREATE TABLE "+tableName+" (col DATETIME YEAR TO FRACTION(3))")
	defer mustExec(ctx, t, "DROP TABLE "+tableName)

	input1 := "2026-04-24 15:30:10.123"
	input2 := time.Now()
	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", input1)
	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", input2)

	var v time.Time
	mustQueryRow(ctx, t, "SELECT col FROM "+tableName+" WHERE col = ?", &v, input1)
	// 去除尾部空格后比较
	if v.Format("2006-01-02 15:04:05.000") != input1 {
		t.Errorf("expected %q, got %q", input1, v)
	}
}

func _TestIntegration_Interval(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const tableName = "test_interval"
	mustExec(ctx, t, "DROP TABLE IF EXISTS "+tableName)
	mustExec(ctx, t, "CREATE TABLE "+tableName+" (col INTERVAL HOUR TO SECOND)")
	defer mustExec(ctx, t, "DROP TABLE "+tableName)

	input1 := "5:12:30"
	input2 := "1:00:00"
	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (INTERVAL (?) HOUR TO SECOND)", input1)
	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (INTERVAL (?) HOUR TO SECOND)", input2)

	var v string
	mustQueryRow(ctx, t, "SELECT CAST(col AS CHAR(15)) FROM "+tableName+" WHERE col = INTERVAL (?) HOUR TO SECOND", &v, input1)
	for len(v) > 0 && v[len(v)-1] == ' ' {
		v = v[:len(v)-1]
	}
	if v != input1 {
		t.Errorf("expected %q, got %q", input1, v)
	}
}

// ---- Large objects ----

func TestIntegration_Text(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const tableName = "test_text"
	mustExec(ctx, t, "DROP TABLE IF EXISTS "+tableName)
	mustExec(ctx, t, "CREATE TABLE "+tableName+" (col TEXT)")
	defer mustExec(ctx, t, "DROP TABLE "+tableName)

	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", "GBase 8s TEXT column data")
	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", "other text")

	var v string
	mustQueryRow(ctx, t, "SELECT col FROM "+tableName, &v)
	if v != "GBase 8s TEXT column data" {
		t.Errorf("expected %q, got %q", "GBase 8s TEXT column data", v)
	}
}

func TestIntegration_Byte(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const tableName = "test_byte"
	mustExec(ctx, t, "DROP TABLE IF EXISTS "+tableName)
	mustExec(ctx, t, "CREATE TABLE "+tableName+" (col BYTE)")
	defer mustExec(ctx, t, "DROP TABLE "+tableName)

	data1 := []byte("binary_data")
	data2 := []byte("other_binary")
	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", data1)
	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", data2)

	var v []byte
	mustQueryRow(ctx, t, "SELECT col FROM "+tableName, &v)
	if string(v) != string(data1) {
		t.Errorf("expected %q, got %q", data1, v)
	}
}

func TestIntegration_Clob(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const tableName = "test_clob"
	_, err := testDB.ExecContext(ctx, "CREATE TABLE "+tableName+" (col CLOB)")
	if err != nil {
		t.Skipf("CLOB not supported in this environment: %v", err)
	}
	defer mustExec(ctx, t, "DROP TABLE "+tableName)

	input := "CLOB content"
	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", input)

	// CLOB 类型不支持直接使用 = 进行比较，这里验证读回内容
	var v string
	mustQueryRow(ctx, t, "SELECT col FROM "+tableName, &v)
	if v != input {
		t.Errorf("expected %q, got %q", input, v)
	}
}

func TestIntegration_Blob(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const tableName = "test_blob"
	_, err := testDB.ExecContext(ctx, "CREATE TABLE "+tableName+" (col BLOB)")
	if err != nil {
		t.Skipf("BLOB not supported in this environment: %v", err)
	}
	defer mustExec(ctx, t, "DROP TABLE "+tableName)

	input := []byte{0x00, 0x01, 0x02}
	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", input)

	// BLOB 类型不支持直接使用 = 进行比较，这里验证读回内容
	var v []byte
	mustQueryRow(ctx, t, "SELECT col FROM "+tableName, &v)
	if len(v) != len(input) || v[0] != input[0] {
		t.Errorf("expected %v, got %v", input, v)
	}
}

func TestIntegration_Clob2(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const tableName = "test_clob2"
	_, err := testDB.ExecContext(ctx, "CREATE TABLE "+tableName+" (col CLOB2)")
	if err != nil {
		t.Skipf("CLOB2 not supported in this environment: %v", err)
	}
	defer mustExec(ctx, t, "DROP TABLE "+tableName)

	input := "This is CLOB2 test data with large text content"
	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", input)

	var v string
	mustQueryRow(ctx, t, "SELECT col FROM "+tableName, &v)
	if v != input {
		t.Errorf("expected %q, got %q", input, v)
	}
}

// ---- Boolean ----

func TestIntegration_Boolean(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const tableName = "test_boolean"
	mustExec(ctx, t, "DROP TABLE IF EXISTS "+tableName)
	mustExec(ctx, t, "CREATE TABLE "+tableName+" (col BOOLEAN)")
	defer mustExec(ctx, t, "DROP TABLE "+tableName)

	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", 1)
	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", false)
	mustExec(ctx, t, "INSERT INTO "+tableName+" (col) VALUES (?)", "false")

	// 查询为真值的行
	var v bool
	mustQueryRow(ctx, t, "SELECT col FROM "+tableName+" WHERE col = ?", &v, true)
	if v != true {
		t.Errorf("expected 't', got %t", v)
	}

	// 查询为假值的行
	mustQueryRow(ctx, t, "SELECT col FROM "+tableName+" WHERE col = ?", &v, false)
	if v != false {
		t.Errorf("expected 'f', got %t", v)
	}
}

// ---- Serial types ----

func TestIntegration_Serial(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const tableName = "test_serial"
	mustExec(ctx, t, "DROP TABLE IF EXISTS "+tableName)
	mustExec(ctx, t, "CREATE TABLE "+tableName+" (id SERIAL, data VARCHAR(10))")
	defer mustExec(ctx, t, "DROP TABLE "+tableName)

	// 插入两行，由生成器自动分配 id
	mustExec(ctx, t, "INSERT INTO "+tableName+" (id, data) VALUES (0, 'first')")
	mustExec(ctx, t, "INSERT INTO "+tableName+" (id, data) VALUES (0, 'second')")

	// 按 SERIAL 列进行查询
	var id int32
	var dt string
	row := testDB.QueryRowContext(ctx, "SELECT id, data FROM "+tableName+" WHERE id = ?", 1)
	if err := row.Scan(&id, &dt); err != nil {
		t.Fatalf("query by serial id failed: %v", err)
	}
	if id != 1 || dt != "first" {
		t.Errorf("expected id=1, data='first'; got id=%d, data=%q", id, dt)
	}
}

func TestIntegration_Serial8(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const tableName = "test_serial8"
	mustExec(ctx, t, "DROP TABLE IF EXISTS "+tableName)
	mustExec(ctx, t, "CREATE TABLE "+tableName+" (id SERIAL8, data VARCHAR(10))")
	defer mustExec(ctx, t, "DROP TABLE "+tableName)

	mustExec(ctx, t, "INSERT INTO "+tableName+" (id, data) VALUES (0, 'primary')")
	mustExec(ctx, t, "INSERT INTO "+tableName+" (id, data) VALUES (0, 'secondary')")

	var id int64
	var dt string
	row := testDB.QueryRowContext(ctx, "SELECT id, data FROM "+tableName+" WHERE id = ?", 2)
	if err := row.Scan(&id, &dt); err != nil {
		t.Fatalf("query by serial8 id failed: %v", err)
	}
	if id != 2 || dt != "secondary" {
		t.Errorf("expected id=2, data='secondary'; got id=%d, data=%q", id, dt)
	}
}

func TestIntegration_BigSerial(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const tableName = "test_bigserial"
	mustExec(ctx, t, "DROP TABLE IF EXISTS "+tableName)
	mustExec(ctx, t, "CREATE TABLE "+tableName+" (id BIGSERIAL, data VARCHAR(20))")
	defer mustExec(ctx, t, "DROP TABLE "+tableName)

	mustExec(ctx, t, "INSERT INTO "+tableName+" (id, data) VALUES (0, 'first_row')")
	mustExec(ctx, t, "INSERT INTO "+tableName+" (id, data) VALUES (0, 'second_row')")

	var id int64
	var data string
	row := testDB.QueryRowContext(ctx, "SELECT id, data FROM "+tableName+" WHERE id = ?", 1)
	if err := row.Scan(&id, &data); err != nil {
		t.Fatalf("query by bigserial id failed: %v", err)
	}
	if id != 1 || data != "first_row" {
		t.Errorf("expected id=1, data='first_row'; got id=%d, data=%q", id, data)
	}
}

