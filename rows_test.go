// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

import (
	"database/sql/driver"
	"io"
	"reflect"
	"testing"
	"time"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
)

// --- 辅助函数 ---

func field(name string, typ uint16, length uint32) protocol.DescFieldInfo {
	return protocol.DescFieldInfo{Name: name, Type: typ, Len: length}
}

func desc(fields ...protocol.DescFieldInfo) *protocol.DescResponse {
	return &protocol.DescResponse{Fields: fields}
}

func openConn() *Connection {
	return &Connection{cfg: &Config{}, closech: make(chan struct{})}
}

// --- Columns ---

func TestRows_Columns_Empty(t *testing.T) {
	r := &rows{desc: desc()}
	if cols := r.Columns(); len(cols) != 0 {
		t.Errorf("got %v, want []", cols)
	}
}

func TestRows_Columns_Names(t *testing.T) {
	r := &rows{desc: desc(field("id", constants.SQLINT, 4), field("name", constants.SQLCHAR, 32))}
	cols := r.Columns()
	if cols[0] != "id" || cols[1] != "name" {
		t.Errorf("got %v", cols)
	}
}

// --- Next ---

func TestRows_Next_NilConn(t *testing.T) {
	r := &rows{conn: nil}
	if err := r.Next(nil); err == nil {
		t.Error("expected error for nil conn")
	}
}

func TestRows_Next_ClosedConn(t *testing.T) {
	c := openConn()
	c.closed.Store(true)
	r := &rows{conn: c}
	if err := r.Next(nil); err != ErrInvalidConn {
		t.Errorf("got %v, want ErrInvalidConn", err)
	}
}

func TestRows_Next_DoneReturnsEOF(t *testing.T) {
	c := openConn()
	r := &rows{conn: c, done: true, buffer: []*protocol.TupleResponse{}}
	if err := r.Next(make([]driver.Value, 0)); err != io.EOF {
		t.Errorf("got %v, want io.EOF", err)
	}
}

func TestRows_Next_IndexBeyondBufferReturnsEOF(t *testing.T) {
	c := openConn()
	r := &rows{conn: c, done: true, buffer: []*protocol.TupleResponse{{}, {}}, index: 5}
	if err := r.Next(make([]driver.Value, 0)); err != io.EOF {
		t.Errorf("got %v, want io.EOF", err)
	}
}

func _TestRows_Next_NilTupleReturnsUnexpectedEOF(t *testing.T) {
	c := openConn()
	r := &rows{conn: c, done: true, buffer: []*protocol.TupleResponse{nil}, index: 0}
	if err := r.Next(make([]driver.Value, 0)); err != io.ErrUnexpectedEOF {
		t.Errorf("got %v, want io.ErrUnexpectedEOF", err)
	}
}

// --- parseTuple ---

func TestRows_ParseTuple_NilDesc(t *testing.T) {
	r := &rows{desc: nil}
	if err := r.parseTuple([]byte{}, nil); err == nil {
		t.Error("expected error for nil desc")
	}
}

func TestRows_ParseTuple_NilRawData(t *testing.T) {
	r := &rows{desc: desc(field("a", constants.SQLINT, 4))}
	if err := r.parseTuple(nil, make([]driver.Value, 1)); err == nil {
		t.Error("expected error for nil rawData")
	}
}

func TestRows_ParseTuple_ColumnCountMismatch(t *testing.T) {
	r := &rows{desc: desc(field("a", constants.SQLINT, 4), field("b", constants.SQLINT, 4))}
	if err := r.parseTuple([]byte{1, 2, 3, 4}, make([]driver.Value, 1)); err == nil {
		t.Error("expected column count mismatch error")
	}
}

// --- ColumnTypeDatabaseTypeName ---

func TestRows_ColumnTypeDatabaseTypeName_NilDesc(t *testing.T) {
	r := &rows{desc: nil}
	if s := r.ColumnTypeDatabaseTypeName(0); s != "" {
		t.Errorf("got %q, want empty", s)
	}
}

func TestRows_ColumnTypeDatabaseTypeName_NegativeIndex(t *testing.T) {
	r := &rows{desc: desc(field("a", constants.SQLCHAR, 4))}
	if s := r.ColumnTypeDatabaseTypeName(-1); s != "" {
		t.Errorf("got %q, want empty", s)
	}
}

func TestRows_ColumnTypeDatabaseTypeName_OutOfRange(t *testing.T) {
	r := &rows{desc: desc(field("a", constants.SQLCHAR, 4))}
	if s := r.ColumnTypeDatabaseTypeName(5); s != "" {
		t.Errorf("got %q, want empty", s)
	}
}

func TestRows_ColumnTypeDatabaseTypeName_Char(t *testing.T) {
	r := &rows{desc: desc(field("a", constants.SQLCHAR, 4))}
	if s := r.ColumnTypeDatabaseTypeName(0); s != "CHAR" {
		t.Errorf("got %q, want CHAR", s)
	}
}

func TestRows_ColumnTypeDatabaseTypeName_Int(t *testing.T) {
	r := &rows{desc: desc(field("a", constants.SQLINT, 4))}
	if s := r.ColumnTypeDatabaseTypeName(0); s != "INT" {
		t.Errorf("got %q, want INTEGER", s)
	}
}

func TestRows_ColumnTypeDatabaseTypeName_Decimal(t *testing.T) {
	r := &rows{desc: desc(field("a", constants.SQLDECIMAL, 8))}
	if s := r.ColumnTypeDatabaseTypeName(0); s != "DECIMAL" {
		t.Errorf("got %q, want DECIMAL", s)
	}
}

// --- ColumnTypeLength ---

func TestRows_ColumnTypeLength_NilDesc(t *testing.T) {
	r := &rows{desc: nil}
	if _, ok := r.ColumnTypeLength(0); ok {
		t.Error("expected ok=false for nil desc")
	}
}

func TestRows_ColumnTypeLength_OutOfRange(t *testing.T) {
	r := &rows{desc: desc(field("a", constants.SQLCHAR, 32))}
	if _, ok := r.ColumnTypeLength(9); ok {
		t.Error("expected ok=false for out-of-range index")
	}
}

func TestRows_ColumnTypeLength_Valid(t *testing.T) {
	r := &rows{desc: desc(field("a", constants.SQLCHAR, 32))}
	l, ok := r.ColumnTypeLength(0)
	if !ok || l != 32 {
		t.Errorf("got l=%d ok=%v, want l=32 ok=true", l, ok)
	}
}

// --- ColumnTypeNullable ---

func TestRows_ColumnTypeNullable_NilDesc(t *testing.T) {
	r := &rows{desc: nil}
	if _, ok := r.ColumnTypeNullable(0); ok {
		t.Error("expected ok=false for nil desc")
	}
}

func TestRows_ColumnTypeNullable_OutOfRange(t *testing.T) {
	r := &rows{desc: desc(field("a", constants.SQLCHAR, 4))}
	if _, ok := r.ColumnTypeNullable(5); ok {
		t.Error("expected ok=false for out-of-range index")
	}
}

func TestRows_ColumnTypeNullable_Valid(t *testing.T) {
	r := &rows{desc: desc(field("a", constants.SQLCHAR, 4))}
	if _, ok := r.ColumnTypeNullable(0); !ok {
		t.Error("expected ok=true for valid index")
	}
}

// --- ColumnTypePrecisionScale ---

func TestRows_ColumnTypePrecisionScale_NilDesc(t *testing.T) {
	r := &rows{desc: nil}
	if _, _, ok := r.ColumnTypePrecisionScale(0); ok {
		t.Error("expected ok=false for nil desc")
	}
}

func TestRows_ColumnTypePrecisionScale_OutOfRange(t *testing.T) {
	r := &rows{desc: desc(field("a", constants.SQLDECIMAL, 8))}
	if _, _, ok := r.ColumnTypePrecisionScale(9); ok {
		t.Error("expected ok=false for out-of-range index")
	}
}

func TestRows_ColumnTypePrecisionScale_NonNumeric(t *testing.T) {
	r := &rows{desc: desc(field("a", constants.SQLCHAR, 4))}
	if _, _, ok := r.ColumnTypePrecisionScale(0); ok {
		t.Error("expected ok=false for non-numeric type")
	}
}

func TestRows_ColumnTypePrecisionScale_Decimal(t *testing.T) {
	r := &rows{desc: desc(field("a", constants.SQLDECIMAL, 8))}
	if _, _, ok := r.ColumnTypePrecisionScale(0); !ok {
		t.Error("expected ok=true for DECIMAL")
	}
}

func TestRows_ColumnTypePrecisionScale_Money(t *testing.T) {
	r := &rows{desc: desc(field("a", constants.SQLMONEY, 8))}
	if _, _, ok := r.ColumnTypePrecisionScale(0); !ok {
		t.Error("expected ok=true for MONEY")
	}
}

func TestRows_ColumnTypePrecisionScale_Float(t *testing.T) {
	r := &rows{desc: desc(field("a", constants.SQLFLOAT, 8))}
	if _, _, ok := r.ColumnTypePrecisionScale(0); !ok {
		t.Error("expected ok=true for FLOAT")
	}
}

func TestRows_ColumnTypePrecisionScale_SmallFloat(t *testing.T) {
	r := &rows{desc: desc(field("a", constants.SQLSMFLOAT, 4))}
	if _, _, ok := r.ColumnTypePrecisionScale(0); !ok {
		t.Error("expected ok=true for SMALLFLOAT")
	}
}

// --- ColumnTypeScanType ---

func TestRows_ColumnTypeScanType_NilDesc(t *testing.T) {
	r := &rows{desc: nil}
	if r.ColumnTypeScanType(0) != reflect.TypeOf(nil) {
		t.Error("expected nil reflect.Type for nil desc")
	}
}

func TestRows_ColumnTypeScanType_OutOfRange(t *testing.T) {
	r := &rows{desc: desc(field("a", constants.SQLCHAR, 4))}
	if r.ColumnTypeScanType(9) != reflect.TypeOf(nil) {
		t.Error("expected nil reflect.Type for out-of-range index")
	}
}

func TestRows_ColumnTypeScanType_Char(t *testing.T) {
	c := openConn()
	r := &rows{conn: c, desc: desc(field("a", constants.SQLCHAR, 32))}
	if got := r.ColumnTypeScanType(0); got != reflect.TypeOf("") {
		t.Errorf("got %v, want string", got)
	}
}

func TestRows_ColumnTypeScanType_NChar(t *testing.T) {
	c := openConn()
	r := &rows{conn: c, desc: desc(field("a", constants.SQLNCHAR, 32))}
	if got := r.ColumnTypeScanType(0); got != reflect.TypeOf("") {
		t.Errorf("got %v, want string", got)
	}
}

func TestRows_ColumnTypeScanType_VChar(t *testing.T) {
	c := openConn()
	r := &rows{conn: c, desc: desc(field("a", constants.SQLVCHAR, 64))}
	if got := r.ColumnTypeScanType(0); got != reflect.TypeOf("") {
		t.Errorf("got %v, want string", got)
	}
}

func TestRows_ColumnTypeScanType_NVChar(t *testing.T) {
	c := openConn()
	r := &rows{conn: c, desc: desc(field("a", constants.SQLNVCHAR, 64))}
	if got := r.ColumnTypeScanType(0); got != reflect.TypeOf("") {
		t.Errorf("got %v, want string", got)
	}
}

func TestRows_ColumnTypeScanType_Text(t *testing.T) {
	c := openConn()
	r := &rows{conn: c, desc: desc(field("a", constants.SQLTEXT, 0))}
	if got := r.ColumnTypeScanType(0); got != reflect.TypeOf("") {
		t.Errorf("got %v, want string", got)
	}
}

func TestRows_ColumnTypeScanType_SmallInt(t *testing.T) {
	c := openConn()
	r := &rows{conn: c, desc: desc(field("a", constants.SQLSMINT, 2))}
	if got := r.ColumnTypeScanType(0); got != reflect.TypeOf(int64(0)) {
		t.Errorf("got %v, want int64", got)
	}
}

func TestRows_ColumnTypeScanType_Int(t *testing.T) {
	c := openConn()
	r := &rows{conn: c, desc: desc(field("a", constants.SQLINT, 4))}
	if got := r.ColumnTypeScanType(0); got != reflect.TypeOf(int64(0)) {
		t.Errorf("got %v, want int64", got)
	}
}

func TestRows_ColumnTypeScanType_Int8(t *testing.T) {
	c := openConn()
	r := &rows{conn: c, desc: desc(field("a", constants.SQLINT8, 8))}
	if got := r.ColumnTypeScanType(0); got != reflect.TypeOf(int64(0)) {
		t.Errorf("got %v, want int64", got)
	}
}

func TestRows_ColumnTypeScanType_Serial(t *testing.T) {
	c := openConn()
	r := &rows{conn: c, desc: desc(field("a", constants.SQLSERIAL, 4))}
	if got := r.ColumnTypeScanType(0); got != reflect.TypeOf(int64(0)) {
		t.Errorf("got %v, want int64", got)
	}
}

func TestRows_ColumnTypeScanType_Serial8(t *testing.T) {
	c := openConn()
	r := &rows{conn: c, desc: desc(field("a", constants.SQLSERIAL8, 8))}
	if got := r.ColumnTypeScanType(0); got != reflect.TypeOf(int64(0)) {
		t.Errorf("got %v, want int64", got)
	}
}

func TestRows_ColumnTypeScanType_Float(t *testing.T) {
	c := openConn()
	r := &rows{conn: c, desc: desc(field("a", constants.SQLFLOAT, 8))}
	if got := r.ColumnTypeScanType(0); got != reflect.TypeOf(float64(0)) {
		t.Errorf("got %v, want float64", got)
	}
}

func TestRows_ColumnTypeScanType_SmallFloat(t *testing.T) {
	c := openConn()
	r := &rows{conn: c, desc: desc(field("a", constants.SQLSMFLOAT, 4))}
	if got := r.ColumnTypeScanType(0); got != reflect.TypeOf(float64(0)) {
		t.Errorf("got %v, want float64", got)
	}
}

func TestRows_ColumnTypeScanType_Decimal(t *testing.T) {
	c := openConn()
	r := &rows{conn: c, desc: desc(field("a", constants.SQLDECIMAL, 8))}
	if got := r.ColumnTypeScanType(0); got != reflect.TypeOf(float64(0)) {
		t.Errorf("got %v, want float64", got)
	}
}

func TestRows_ColumnTypeScanType_Money(t *testing.T) {
	c := openConn()
	r := &rows{conn: c, desc: desc(field("a", constants.SQLMONEY, 8))}
	if got := r.ColumnTypeScanType(0); got != reflect.TypeOf(float64(0)) {
		t.Errorf("got %v, want float64", got)
	}
}

func TestRows_ColumnTypeScanType_Date_ParseTimeTrue(t *testing.T) {
	c := openConn()
	c.cfg.ParseTime = true
	r := &rows{conn: c, desc: desc(field("a", constants.SQLDATE, 4))}
	if got := r.ColumnTypeScanType(0); got != reflect.TypeOf(time.Time{}) {
		t.Errorf("got %v, want time.Time", got)
	}
}

func TestRows_ColumnTypeScanType_Date_ParseTimeFalse(t *testing.T) {
	c := openConn()
	c.cfg.ParseTime = false
	r := &rows{conn: c, desc: desc(field("a", constants.SQLDATE, 4))}
	if got := r.ColumnTypeScanType(0); got != reflect.TypeOf("") {
		t.Errorf("got %v, want string", got)
	}
}

func TestRows_ColumnTypeScanType_DateTime_ParseTimeTrue(t *testing.T) {
	c := openConn()
	c.cfg.ParseTime = true
	r := &rows{conn: c, desc: desc(field("a", constants.SQLDTIME, 8))}
	if got := r.ColumnTypeScanType(0); got != reflect.TypeOf(time.Time{}) {
		t.Errorf("got %v, want time.Time", got)
	}
}

func TestRows_ColumnTypeScanType_DateTime_ParseTimeFalse(t *testing.T) {
	c := openConn()
	c.cfg.ParseTime = false
	r := &rows{conn: c, desc: desc(field("a", constants.SQLDTIME, 8))}
	if got := r.ColumnTypeScanType(0); got != reflect.TypeOf("") {
		t.Errorf("got %v, want string", got)
	}
}

func TestRows_ColumnTypeScanType_Interval_ParseTimeTrue(t *testing.T) {
	c := openConn()
	c.cfg.ParseTime = true
	r := &rows{conn: c, desc: desc(field("a", constants.SQLINTERVAL, 8))}
	if got := r.ColumnTypeScanType(0); got != reflect.TypeOf(time.Time{}) {
		t.Errorf("got %v, want time.Time", got)
	}
}

func TestRows_ColumnTypeScanType_Interval_ParseTimeFalse(t *testing.T) {
	c := openConn()
	c.cfg.ParseTime = false
	r := &rows{conn: c, desc: desc(field("a", constants.SQLINTERVAL, 8))}
	if got := r.ColumnTypeScanType(0); got != reflect.TypeOf("") {
		t.Errorf("got %v, want string", got)
	}
}

func TestRows_ColumnTypeScanType_Bytes_Default(t *testing.T) {
	c := openConn()
	r := &rows{conn: c, desc: desc(field("a", constants.SQLBYTES, 0))}
	if got := r.ColumnTypeScanType(0); got != reflect.TypeOf([]byte{}) {
		t.Errorf("got %v, want []byte", got)
	}
}

// --- HasNextResultSet ---

func TestRows_HasNextResultSet_AlwaysFalse(t *testing.T) {
	if (&rows{}).HasNextResultSet() {
		t.Error("expected false")
	}
}
