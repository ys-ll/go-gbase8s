package gbase8s

import (
	"database/sql/driver"
	"fmt"
	"io"
	"reflect"

	"github.com/maktub/go-gbase8s/internal/biz"
	"github.com/maktub/go-gbase8s/internal/parser"
	"github.com/maktub/go-gbase8s/internal/protocol"
)

type rows struct {
	stmt    *stmt
	columns []string
	buffer  []*protocol.TupleResponse // 缓存 fetch 到的多行数据
	index   int                       // 当前行在 buffer 中的索引
	done    bool
}

func (r *rows) Columns() []string {
	fields := r.stmt.desc.Fields
	cols := make([]string, len(fields))
	for i, f := range fields {
		cols[i] = f.Name // 假设 FieldDesc 有 Name 字段
	}
	return cols
}

func (r *rows) Close() (err error) {
	if err = (&biz.Close{Conn: r.stmt.conn}).Handle(r.stmt.stmtID); err != nil {
		return r.stmt.conn.markBadConn(err)
	}
	r.stmt = nil
	r.buffer = nil
	return nil
}

func (r *rows) Next(dest []driver.Value) error {
	if r.stmt == nil {
		return fmt.Errorf("rows have been closed")
	}

	if r.stmt.conn == nil {
		return fmt.Errorf("statement connection is nil")
	}

	if err := r.stmt.conn.error(); err != nil {
		return err
	}

	for len(r.buffer) == 0 && !r.done {
		if data, err := (&biz.Fetch{Conn: r.stmt.conn}).Handle(r.stmt.stmtID, r.stmt.desc); err != nil {
			return r.stmt.conn.markBadConn(err)
		} else if len(data) == 0 {
			r.done = true
			return io.EOF
		} else {
			r.buffer = data
			r.index = 0
		}
	}

	if r.done || r.index >= len(r.buffer) {
		return io.EOF
	}

	tuple := r.buffer[r.index]
	r.index++
	if tuple == nil {
		return fmt.Errorf("encountered nil tuple at index %d", r.index-1)
	}
	return r.parseTuple(tuple.FieldsData, dest) // 通用解析！

}

func (r *rows) parseTuple(rawData []byte, dest []driver.Value) (err error) {
	if r.stmt == nil || r.stmt.desc == nil {
		return fmt.Errorf("statement or descriptor is nil")
	}

	fields := r.stmt.desc.Fields
	if len(dest) != len(fields) {
		return fmt.Errorf("column count mismatch: destination slice has %d elements, but query returns %d columns", len(dest), len(fields))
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
	parseTime := r.stmt.conn.cfg.ParseTime
	for i, field := range fields {
		if offset >= len(rawData) {
			return fmt.Errorf("unexpected end of tuple data at column %d (offset: %d, data length: %d)", i, offset, len(rawData))
		}
		offset, val, blobHeader, err = parser.ParseField(rawData, field, offset, parseTime)
		if err != nil {
			return r.stmt.conn.markBadConn(err)
		}
		if len(blobHeader) > 0 {
			tmpBlob = append(tmpBlob, blobStruct{index: i, header: blobHeader})
		}
		dest[i] = val
	}

	for _, blobx := range tmpBlob {
		if data, err := (&biz.FetchBlob{Conn: r.stmt.conn}).Handle(r.stmt.stmtID, blobx.header); err != nil {
			return r.stmt.conn.markBadConn(err)
		} else {
			dest[blobx.index] = data
		}
	}

	return nil
}

func (r *rows) HasNextResultSet() (b bool) {
	panic("not implemented") // TODO: Implement
}

func (r *rows) ColumnTypeDatabaseTypeName(i int) string {
	panic("not implemented") // TODO: Implement
}

func (r *rows) ColumnTypeLength(i int) (length int64, ok bool) {
	panic("not implemented") // TODO: Implement

}

func (r *rows) ColumnTypeNullable(i int) (nullable, ok bool) {
	panic("not implemented") // TODO: Implement
}

func (r *rows) ColumnTypePrecisionScale(i int) (int64, int64, bool) {
	panic("not implemented") // TODO: Implement
}

func (r *rows) ColumnTypeScanType(i int) reflect.Type {
	panic("not implemented") // TODO: Implement
}
