package gbase8s

import (
	"database/sql/driver"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"reflect"
	"strings"

	"github.com/maktub/go-gbase8s/internal/biz"
	"github.com/maktub/go-gbase8s/internal/protocol"
)

type rows struct {
	stmt    *stmt
	finish  func()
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
	if f := r.finish; f != nil {
		f()
		r.finish = nil
	}

	// Remove unread packets from stream
	//  handleOk.discardResults() // TODO: Implement 调用协议

	r.stmt = nil
	r.buffer = nil
	return err
}

func (r *rows) Next(dest []driver.Value) error {

	if c := r.stmt.conn; c != nil {
		if err := c.error(); err != nil {
			return err
		}

		for len(r.buffer) == 0 && !r.done {
			fetch := biz.Fetch{
				Conn: r.stmt.conn,
			}
			data, err := fetch.Handle(r.stmt.stmtID, r.stmt.desc.Fields)
			if err != nil {
				return err
			}

			// debug
			// for _, v := range data {
			// 	fmt.Println(v)
			// }

			if len(data) == 0 {
				r.done = true
				return io.EOF
			}
			r.buffer = data
			r.index = 0
		}

		if r.done || r.index >= len(r.buffer) {
			return io.EOF
		}

		tuple := r.buffer[r.index]
		r.index++

		return r.parseTuple(tuple.FieldsData, dest) // 通用解析！
	}
	return io.EOF

}

func (r *rows) parseTuple(rawData []byte, dest []driver.Value) error {
	fields := r.stmt.desc.Fields
	if len(dest) != len(fields) {
		return fmt.Errorf("column count mismatch: dest=%d, fields=%d", len(dest), len(fields))
	}

	offset := 0
	for i, field := range fields {
		if offset >= len(rawData) {
			return fmt.Errorf("unexpected end of tuple data at column %d", i)
		}
		var val driver.Value
		var typ = MASKNONULL(int(field.Type))

		switch typ {
		case SQLSMINT:
			if len(rawData) < offset+SIZSMINT {
				return fmt.Errorf("truncated integer data for column %s", field.Name)
			}
			u := int64(binary.BigEndian.Uint16(rawData[offset : offset+SIZSMINT]))
			offset += SIZSMINT
			val = int64(int16(u))

		case SQLINT, SQLSERIAL:
			if len(rawData) < offset+SIZINT {
				return fmt.Errorf("truncated integer data for column %s", field.Name)
			}
			u := int64(binary.BigEndian.Uint32(rawData[offset : offset+SIZINT]))
			offset += SIZINT
			val = int64(int32(u))

		case SQLBIGINT, SQLBIGSERIAL:
			if len(rawData) < offset+SIZBIGINT {
				return fmt.Errorf("truncated integer data for column %s", field.Name)
			}
			u := int64(binary.BigEndian.Uint64(rawData[offset : offset+SIZBIGINT]))
			offset += SIZBIGINT
			val = int64(int64(u))

		case SQLINT8, SQLSERIAL8:
			if len(rawData) < offset+SIZINT8 {
				return fmt.Errorf("truncated integer data for column %s", field.Name)
			}
			// 结构拆分：2 + 4 + 4
			sign := binary.BigEndian.Uint16(rawData[offset : offset+2])
			low := binary.BigEndian.Uint32(rawData[offset+2 : offset+6])
			high := binary.BigEndian.Uint32(rawData[offset+6 : offset+10])
			offset += SIZINT8
			// 合并成完整 64 位数
			value := (uint64(high) << 32) | uint64(low)
			// 判断符号
			if sign == 0xFFFF {
				val = -int64(value)
			} else {
				val = int64(value)
			}

		case SQLVCHAR, SQLNVCHAR, SQLLVARCHAR:
			// 假设 VARCHAR 使用 2 字节大端长度前缀（根据你的数据）
			if len(rawData) < offset+2 {
				return fmt.Errorf("truncated varchar length for column %s", field.Name)
			}
			length := int(binary.BigEndian.Uint16(rawData[offset : offset+2]))
			offset += 2
			if len(rawData) < offset+length {
				return fmt.Errorf("truncated varchar data for column %s", field.Name)
			}
			val = string(rawData[offset : offset+length])
			offset += length

		case SQLCHAR, SQLNCHAR:
			length := int(field.Len)
			originVal := string(rawData[offset : offset+length])
			val = strings.TrimRight(originVal, " ")
			offset += length

		case SQLTEXT, SQLBYTES: //blob

		case SQLSMFLOAT:
			d1Bits := binary.BigEndian.Uint32(rawData[offset : offset+int(SIZSMFLOAT)])
			val = math.Float32frombits(d1Bits)
			offset += int(SIZSMFLOAT)

		case SQLFLOAT:
			d1Bits := binary.BigEndian.Uint64(rawData[offset : offset+int(SIZFLOAT)])
			val = math.Float64frombits(d1Bits)
			offset += int(SIZFLOAT)

		case SQLDECIMAL, SQLMONEY, SQLDTIME, SQLINTERVAL:
			// TODO: 根据你的协议解析数字 其他类型
		// 	// 例如：8 字节 int64 表示 Unix 毫秒
		// 	if len(rawData) < offset+8 {
		// 		return fmt.Errorf("truncated datetime for column %s", field.Name)
		// 	}
		// 	ts := int64(binary.BigEndian.Uint64(rawData[offset : offset+8]))
		// 	val = time.Unix(0, ts*int64(time.Millisecond))
		// 	offset += 8

		// case SQL_NULL:
		// 	val = nil
		// 	// NULL 可能不占字节，或占 1 字节标志位，按协议调整

		default:
			// 未知类型：跳过或报错
			return fmt.Errorf("unsupported column type %v for field %s", field.Type, field.Name)
		}

		dest[i] = val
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
