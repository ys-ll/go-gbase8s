// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

import (
	"database/sql/driver"
	"fmt"
	"io"
	"reflect"
	"time"

	"gitee.com/GBase8s/go-gbase8s/internal/biz"
	"gitee.com/GBase8s/go-gbase8s/internal/constants"
	"gitee.com/GBase8s/go-gbase8s/internal/parser"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol"
	"gitee.com/GBase8s/go-gbase8s/internal/util"
)

type rows struct {
	conn   *connection
	desc   *protocol.DescResponse
	buffer []*protocol.TupleResponse // 缓存 fetch 到的多行数据
	sid    uint16
	index  int // 当前行在 buffer 中的索引
	done   bool
}

func (r *rows) Columns() []string {
	fields := r.desc.Fields
	cols := make([]string, len(fields))
	for i, f := range fields {
		cols[i] = f.Name
	}
	return cols
}

func (r *rows) Close() error {
	if err := (&biz.Close{Conn: r.conn}).Handle(r.sid); err != nil {
		return r.conn.markBadConn(err)
	}
	r.buffer = nil
	return nil
}

func (r *rows) Next(dest []driver.Value) error {
	if r.conn == nil {
		return fmt.Errorf("statement connection is nil")
	}

	if err := r.conn.error(); err != nil {
		return err
	}

	for (len(r.buffer) == 0 || r.index >= len(r.buffer)) && !r.done {
		data, err := (&biz.Fetch{Conn: r.conn}).Handle(r.sid, r.desc)
		if err != nil {
			return r.conn.markBadConn(err)
		}
		if len(data) == 0 { // 没有更多数据
			r.done = true
			return io.EOF
		}
		// 更新缓冲区
		r.buffer = data
		r.index = 0
	}

	if r.done || r.index >= len(r.buffer) {
		return io.EOF
	}

	tuple := r.buffer[r.index]
	r.index++
	if tuple == nil {
		return io.ErrUnexpectedEOF
	}
	return r.parseTuple(tuple.FieldsData, dest) // 通用解析！
}

func (r *rows) parseTuple(rawData []byte, dest []driver.Value) (err error) {
	if r.desc == nil {
		return fmt.Errorf("descriptor is nil")
	}

	fields := r.desc.Fields
	if len(dest) != len(fields) {
		return fmt.Errorf("column count mismatch: expected %d, got %d", len(fields), len(dest))
	}

	if rawData == nil {
		return fmt.Errorf("raw data is nil")
	}

	type blobStruct struct {
		index  int
		header []byte
	}
	var tmpBlob []blobStruct
	var val driver.Value
	var blobHeader []byte
	offset := 0
	parseTime := r.conn.cfg.ParseTime
	cbackFunc := func(b []byte) ([]byte, error) {
		return (&biz.LargeData{Conn: r.conn}).HandleReadData(b)
	}
	for i, field := range fields {
		if offset >= len(rawData) {
			return fmt.Errorf("unexpected end of tuple data at column %d (offset:%d,len:%d)", i, offset, len(rawData))
		}
		offset, val, blobHeader, err = parser.ParseField(rawData, field, offset, cbackFunc, parseTime)
		if err != nil {
			return r.conn.markBadConn(err)
		}
		if len(blobHeader) > 0 {
			tmpBlob = append(tmpBlob, blobStruct{index: i, header: blobHeader})
		}
		dest[i] = val
	}

	for _, blobx := range tmpBlob {
		data, err := (&biz.FetchBlob{Conn: r.conn}).Handle(r.sid, blobx.header)
		if err != nil {
			return r.conn.markBadConn(err)
		}
		dest[blobx.index] = data
	}
	return nil
}

func (r *rows) ColumnTypeDatabaseTypeName(i int) string {
	if r.desc == nil || i < 0 || i >= len(r.desc.Fields) {
		return ""
	}
	typeName, _ := constants.TypeNameAndNullable(r.desc.Fields[i].Type)
	return typeName
}

func (r *rows) ColumnTypeLength(i int) (length int64, ok bool) {
	if r.desc == nil || i < 0 || i >= len(r.desc.Fields) {
		return 0, false
	}

	return int64(r.desc.Fields[i].Len), true
}

func (r *rows) ColumnTypeNullable(i int) (nullable, ok bool) {
	if r.desc == nil || i < 0 || i >= len(r.desc.Fields) {
		return false, false
	}
	_, nullable = constants.TypeNameAndNullable(r.desc.Fields[i].Type)
	return nullable, true
}

func (r *rows) ColumnTypePrecisionScale(i int) (precision, scale int64, ok bool) {
	if r.desc == nil || i < 0 || i >= len(r.desc.Fields) {
		return 0, 0, false
	}
	switch r.ColumnTypeDatabaseTypeName(i) {
	case "SMALLFLOAT", "FLOAT", "DOUBLE", "DECIMAL", "MONEY":
		_, precision, scale := util.GetDecimalLength(int(r.desc.Fields[i].Len))
		return int64(precision), int64(scale), true
	}
	return 0, 0, false
}

func (r *rows) ColumnTypeScanType(i int) reflect.Type {
	if r.desc == nil || i < 0 || i >= len(r.desc.Fields) {
		return reflect.TypeOf(nil)
	}

	switch r.ColumnTypeDatabaseTypeName(i) {
	case "CHAR", "NCHAR", "VARCHAR", "VARCHAR2", "NVARCHAR", "NVARCHAR2", "LVARCHAR", "TEXT":
		return reflect.TypeOf("")
	case "SMALLINT", "INTEGER", "INT", "BIGINT", "INT8", "BIGSERIAL", "SERIAL8", "SERIAL":
		return reflect.TypeOf(int64(0))
	case "SMALLFLOAT", "FLOAT", "DOUBLE", "DECIMAL", "MONEY":
		return reflect.TypeOf(float64(0))
	case "DATE", "DATETIME", "INTERVAL":
		if r.conn.cfg.ParseTime {
			return reflect.TypeOf(time.Time{})
		}
		return reflect.TypeOf("")
	case "BOOL":
		return reflect.TypeOf(false)
	default: //  "BYTES",
		return reflect.TypeOf([]byte{})
	}
}

func (r *rows) HasNextResultSet() (b bool) {
	return false
}
