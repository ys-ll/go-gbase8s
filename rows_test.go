// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

import (
	"database/sql/driver"
	"errors"
	"io"
	"reflect"
	"testing"
	"time"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
	"gitee.com/GBase8s/go-gbase8s/internal/parser"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol"
)

func TestRowsColumns(t *testing.T) {
	r := &rows{
		desc: &protocol.DescResponse{
			Fields: []protocol.DescFieldInfo{
				{Name: "id"},
				{Name: "name"},
			},
		},
	}

	cols := r.Columns()

	if len(cols) != 2 {
		t.Fatalf("unexpected len: %d", len(cols))
	}

	if cols[0] != "id" || cols[1] != "name" {
		t.Fatalf("unexpected cols: %+v", cols)
	}
}

func TestRowsClose(t *testing.T) {
	origin := rowsClose

	t.Cleanup(func() {
		rowsClose = origin
	})

	tests := []struct {
		name    string
		mock    func(*connection, uint16) error
		wantErr bool
	}{
		{
			name: "success",
			mock: func(*connection, uint16) error {
				return nil
			},
		},
		{
			name: "close error",
			mock: func(*connection, uint16) error {
				return errors.New("close failed")
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rowsClose = tt.mock

			r := &rows{
				conn:   &connection{},
				buffer: []*protocol.TupleResponse{{}},
			}

			err := r.Close()

			if tt.wantErr {
				if err == nil {
					t.Fatal("a1 expected error")
				}
				return
			}

			if err != nil {
				t.Fatalf("a1 unexpected err: %v", err)
			}

			if r.buffer != nil {
				t.Fatal("a1 expected buffer nil")
			}
		})
	}
}

func TestRowsNext(t *testing.T) {
	originFetch := rowsFetch
	originParse := rowsParseField

	t.Cleanup(func() {
		rowsFetch = originFetch
		rowsParseField = originParse
	})

	tests := []struct {
		name      string
		rows      *rows
		dest      []driver.Value
		mockFetch func(*connection, uint16, *protocol.DescResponse) ([]*protocol.TupleResponse, error)
		mockParse func(
			raw []byte,
			field protocol.DescFieldInfo,
			offset int,
			cb parser.LoDecodeFunc,
			parseTime bool,
			loc *time.Location,
		) (int, driver.Value, []byte, error)
		check func(t *testing.T, dest []driver.Value, err error)
	}{
		{
			name: "nil conn",
			rows: &rows{},
			dest: nil,
			check: func(t *testing.T, dest []driver.Value, err error) {
				if err == nil {
					t.Fatal("b2 expected error")
				}
			},
		},
		{
			name: "done eof",
			rows: &rows{
				conn:  &connection{},
				done:  true,
				index: 1,
				buffer: []*protocol.TupleResponse{
					{},
				},
			},
			dest: nil,
			check: func(t *testing.T, dest []driver.Value, err error) {
				if !errors.Is(err, io.EOF) {
					t.Fatalf("bx2 unexpected err: %v", err)
				}
			},
		},
		{
			name: "fetch error",
			rows: &rows{
				conn: &connection{},
				desc: &protocol.DescResponse{},
			},
			dest: make([]driver.Value, 0),
			mockFetch: func(*connection, uint16, *protocol.DescResponse) ([]*protocol.TupleResponse, error) {
				return nil, errors.New("fetch failed")
			},
			check: func(t *testing.T, dest []driver.Value, err error) {
				if err == nil {
					t.Fatal("b3 expected error")
				}
			},
		},
		{
			name: "fetch eof",
			rows: &rows{
				conn: &connection{},
				desc: &protocol.DescResponse{},
			},
			dest: make([]driver.Value, 0),
			mockFetch: func(*connection, uint16, *protocol.DescResponse) ([]*protocol.TupleResponse, error) {
				return nil, nil
			},
			check: func(t *testing.T, dest []driver.Value, err error) {
				if !errors.Is(err, io.EOF) {
					t.Fatalf("cs3 unexpected err: %v", err)
				}
			},
		},
		{
			name: "tuple nil",
			rows: &rows{
				conn: &connection{},
				desc: &protocol.DescResponse{},
			},
			dest: make([]driver.Value, 0),
			mockFetch: func(*connection, uint16, *protocol.DescResponse) ([]*protocol.TupleResponse, error) {
				return []*protocol.TupleResponse{nil}, nil
			},
			check: func(t *testing.T, dest []driver.Value, err error) {
				if !errors.Is(err, io.ErrUnexpectedEOF) {
					t.Fatalf("cd5 unexpected err: %v", err)
				}
			},
		},
		{
			name: "parse error",
			rows: &rows{
				conn: &connection{
					cfg: &Config{},
				},
				desc: &protocol.DescResponse{
					Fields: []protocol.DescFieldInfo{
						{},
					},
				},
			},
			dest: make([]driver.Value, 1),
			mockFetch: func(*connection, uint16, *protocol.DescResponse) ([]*protocol.TupleResponse, error) {
				return []*protocol.TupleResponse{
					{
						FieldsData: []byte{1},
					},
				}, nil
			},
			mockParse: func(
				raw []byte,
				field protocol.DescFieldInfo,
				offset int,
				cb parser.LoDecodeFunc,
				parseTime bool,
				loc *time.Location,
			) (int, driver.Value, []byte, error) {
				return 0, nil, nil, errors.New("aa parse failed")
			},
			check: func(t *testing.T, dest []driver.Value, err error) {
				if err == nil {
					t.Fatal("c3 expected error")
				}
			},
		},
		{
			name: "success",
			rows: &rows{
				conn: &connection{
					cfg: &Config{},
				},
				desc: &protocol.DescResponse{
					Fields: []protocol.DescFieldInfo{
						{},
					},
				},
			},
			dest: make([]driver.Value, 1),
			mockFetch: func(*connection, uint16, *protocol.DescResponse) ([]*protocol.TupleResponse, error) {
				return []*protocol.TupleResponse{
					{
						FieldsData: []byte{1},
					},
				}, nil
			},
			mockParse: func(
				raw []byte,
				field protocol.DescFieldInfo,
				offset int,
				cb parser.LoDecodeFunc,
				parseTime bool,
				loc *time.Location,
			) (int, driver.Value, []byte, error) {
				return 1, "abc", nil, nil
			},
			check: func(t *testing.T, dest []driver.Value, err error) {
				if err != nil {
					t.Fatalf("dd1 unexpected err: %v", err)
				}

				if dest[0] != "abc" {
					t.Fatalf("dd2 unexpected value: %v", dest[0])
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rowsFetch = originFetch
			rowsParseField = originParse

			if tt.mockFetch != nil {
				rowsFetch = tt.mockFetch
			}

			if tt.mockParse != nil {
				rowsParseField = tt.mockParse
			}

			err := tt.rows.Next(tt.dest)

			tt.check(t, tt.dest, err)
		})
	}
}

func TestRowsParseTuple(t *testing.T) {
	originParse := rowsParseField
	originBlob := rowsFetchBlob

	t.Cleanup(func() {
		rowsParseField = originParse
		rowsFetchBlob = originBlob
	})

	tests := []struct {
		name    string
		rows    *rows
		raw     []byte
		dest    []driver.Value
		mock    func()
		wantErr string
	}{
		{
			name:    "nil desc",
			rows:    &rows{},
			wantErr: "descriptor is nil",
		},
		{
			name: "column mismatch",
			rows: &rows{
				desc: &protocol.DescResponse{
					Fields: []protocol.DescFieldInfo{{}},
				},
			},
			dest:    []driver.Value{},
			wantErr: "column count mismatch",
		},
		{
			name: "nil raw",
			rows: &rows{
				desc: &protocol.DescResponse{
					Fields: []protocol.DescFieldInfo{{}},
				},
			},
			dest:    make([]driver.Value, 1),
			wantErr: "raw data is nil",
		},
		{
			name: "unexpected eof",
			rows: &rows{
				desc: &protocol.DescResponse{
					Fields: []protocol.DescFieldInfo{
						{},
						{},
					},
				},
				conn: &connection{
					cfg: &Config{},
				},
			},
			raw:     []byte{1},
			dest:    make([]driver.Value, 2),
			wantErr: "unexpected end of tuple data",
		},
		{
			name: "parse error",
			rows: &rows{
				desc: &protocol.DescResponse{
					Fields: []protocol.DescFieldInfo{{}},
				},
				conn: &connection{
					cfg: &Config{},
				},
			},
			raw:  []byte{1},
			dest: make([]driver.Value, 1),
			mock: func() {
				rowsParseField = func(
					raw []byte,
					field protocol.DescFieldInfo,
					offset int,
					cb parser.LoDecodeFunc,
					parseTime bool,
					loc *time.Location,
				) (int, driver.Value, []byte, error) {
					return 0, nil, nil, errors.New("bp parse failed")
				}
			},
			wantErr: "bp parse failed",
		},
		{
			name: "blob error",
			rows: &rows{
				conn: &connection{
					cfg: &Config{},
				},
				sid: 1,
				desc: &protocol.DescResponse{
					Fields: []protocol.DescFieldInfo{{}},
				},
			},
			raw:  []byte{1},
			dest: make([]driver.Value, 1),
			mock: func() {
				rowsParseField = func(
					raw []byte,
					field protocol.DescFieldInfo,
					offset int,
					cb parser.LoDecodeFunc,
					parseTime bool,
					loc *time.Location,
				) (int, driver.Value, []byte, error) {
					return 1, "x", []byte{1}, nil
				}
				rowsFetchBlob = func(*connection, uint16, []byte) ([]byte, error) {
					return nil, errors.New("blob failed")
				}
			},
			wantErr: "blob failed",
		},
		{
			name: "success",
			rows: &rows{
				conn: &connection{
					cfg: &Config{},
				},
				sid: 1,
				desc: &protocol.DescResponse{
					Fields: []protocol.DescFieldInfo{{}},
				},
			},
			raw:  []byte{1},
			dest: make([]driver.Value, 1),
			mock: func() {
				rowsParseField = func(
					raw []byte,
					field protocol.DescFieldInfo,
					offset int,
					cb parser.LoDecodeFunc,
					parseTime bool,
					loc *time.Location,
				) (int, driver.Value, []byte, error) {
					return 1, "ok", nil, nil
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.mock != nil {
				tt.mock()
			}

			err := tt.rows.parseTuple(tt.raw, tt.dest)

			if tt.wantErr != "" {
				return
			}

			if err != nil {
				t.Fatalf("cf1 unexpected err: %v", err)
			}
		})
	}
}

func TestRowsColumnTypes(t *testing.T) {
	r := &rows{
		conn: &connection{
			cfg: &Config{
				ParseTime: true,
			},
		},
		desc: &protocol.DescResponse{
			Fields: []protocol.DescFieldInfo{
				{Type: constants.SQLVCHAR, Len: 10},
				{Type: constants.SQLINT, Len: 8},
				{Type: constants.SQLFLOAT, Len: 16},
				{Type: constants.SQLDATE, Len: 4},
			},
		},
	}

	if r.ColumnTypeDatabaseTypeName(0) == "" {
		t.Fatal("expected type")
	}

	l, ok := r.ColumnTypeLength(0)

	if !ok || l != 10 {
		t.Fatal("unexpected length")
	}

	_, ok = r.ColumnTypeNullable(0)

	if !ok {
		t.Fatal("expected nullable")
	}

	_, _, ok = r.ColumnTypePrecisionScale(2)

	if ok {
		t.Fatal("expected precision")
	}

	if r.ColumnTypeScanType(0) != reflect.TypeOf("") {
		t.Fatal("unexpected scan type 0")
	}

	if r.ColumnTypeScanType(1) != reflect.TypeOf(int64(0)) {
		t.Fatal("unexpected scan type 0")
	}

	if r.ColumnTypeScanType(2) != reflect.TypeOf(float64(0)) {
		t.Fatal("unexpected scan type 2")
	}

	if r.ColumnTypeScanType(3) != reflect.TypeOf(time.Time{}) {
		t.Fatal("unexpected scan type 3")
	}
}

func TestRowsColumnTypesInvalid(t *testing.T) {
	r := &rows{}

	if r.ColumnTypeDatabaseTypeName(0) != "" {
		t.Fatal("expected empty")
	}

	_, ok := r.ColumnTypeLength(0)

	if ok {
		t.Fatal("len expected false")
	}

	_, ok = r.ColumnTypeNullable(0)

	if ok {
		t.Fatal("nil expected false")
	}

	_, _, ok = r.ColumnTypePrecisionScale(0)

	if ok {
		t.Fatal("scale expected false")
	}

	if r.ColumnTypeScanType(0) != reflect.TypeOf(nil) {
		t.Fatal("unexpected type")
	}
}

func TestRowsColumnTypePrecisionScaleInvalid(t *testing.T) {
	r := &rows{
		desc: &protocol.DescResponse{
			Fields: []protocol.DescFieldInfo{
				{
					Type: constants.SQLINT,
				},
			},
		},
	}

	_, _, ok := r.ColumnTypePrecisionScale(0)

	if ok {
		t.Fatal("ps expected false")
	}
}

func TestRowsColumnTypeScanTypeMore(t *testing.T) {
	r := &rows{
		conn: &connection{
			cfg: &Config{
				ParseTime: false,
			},
		},
		desc: &protocol.DescResponse{
			Fields: []protocol.DescFieldInfo{
				{
					Type: constants.SQLDATE,
				},
				{
					Type: constants.SQLBOOL,
				},
				{
					Type: constants.SQLBYTES,
				},
			},
		},
	}

	if r.ColumnTypeScanType(0) != reflect.TypeOf("") {
		t.Fatal("z unexpected date type")
	}

	if r.ColumnTypeScanType(1) != reflect.TypeOf(false) {
		t.Fatal("x unexpected bool type")
	}

	if r.ColumnTypeScanType(2) != reflect.TypeOf([]byte{}) {
		t.Fatal("w unexpected bytes type")
	}
}

func TestRowsHasNextResultSet(t *testing.T) {
	r := &rows{}

	if r.HasNextResultSet() {
		t.Fatal("rset xpected false")
	}
}

func Test_rows_NextResultSet(t *testing.T) {
	r := &rows{}

	if r.NextResultSet() != nil {
		t.Fatal("rset xpected nil")
	}
}
