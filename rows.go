package gbase8s

import (
	"database/sql/driver"
	"io"
	"reflect"

	"github.com/maktub/go-gbase8s/internal/biz"
)

type rows struct {
	stmt    *stmt
	finish  func()
	columns []string
	buffer  [][]interface{} // 缓冲的行数据
	pos     int             // 当前读取位置
	eof     bool
}

func (rows *rows) Columns() []string {
	return rows.columns // 直接返回prepare阶段获取的列信息
}

func (rows *rows) Close() (err error) {
	return nil
	panic("not implemented") // TODO: Implement
}

func (rows *rows) Next(dest []driver.Value) error {
	// 如果缓冲区已读完,发起新的fetch
	if rows.pos >= len(rows.buffer) {
		if rows.eof {
			return io.EOF
		}

		// 发送FETCH请求 (你抓包中的 C->S部分)
		if err := rows.fetchBatch(); err != nil {
			return err
		}

		// 如果fetch后还是没数据,说明结束了
		if len(rows.buffer) == 0 {
			rows.eof = true
			return io.EOF
		}

		rows.pos = 0 // 重置位置
	}

	// 从缓冲区读取当前行
	row := rows.buffer[rows.pos]
	for i, val := range row {
		dest[i] = val
	}
	rows.pos++

	return nil
}

func (rows *rows) fetchBatch() error {
	// 清空旧缓冲
	rows.buffer = rows.buffer[:0]

	// Send command
	fetch := biz.Fetch{
		Conn: rows.stmt.conn,
	}
	err := fetch.Handle(rows.stmt.stmtID, rows.stmt.desc.Fields)
	if err != nil {
		return err
	}

	return nil

	// 接收TUPLE响应 (对应 S->C 的多个SQ_TUPLE)
	// for {
	// 	pkt, err := rows.stmt.conn.readPacket()
	// 	if err != nil {
	// 		return err
	// 	}

	// 	switch pkt.Type {
	// 	case SQ_TUPLE:
	// 		// 解析tuple数据
	// 		row := r.parseTuple(pkt)
	// 		r.buffer = append(r.buffer, row)

	// 	case SQ_EOT: // End of Tuples
	// 		return nil

	// 	case SQ_ERR:
	// 		return parseError(pkt)
	// 	}
	// }
}

// func (rows *rows) parseTuple(pkt *Packet) []interface{} {
// 	// 根据 Tuple length 和列类型解析数据
// 	row := make([]interface{}, len(rows.columns))

// 	offset := 0
// 	for i, colType := range rows.stmt.returnTypes {
// 		switch colType {
// 		case VARCHAR:
// 			length := int(pkt.Data[offset]) // 假设第一个字节是长度
// 			offset++
// 			row[i] = string(pkt.Data[offset : offset+length])
// 			offset += length
// 			// ... 其他类型
// 		}
// 	}

// 	return row
// }

// func (rows *rows) Next(dest []driver.Value) error {

// 	if conn := rows.conn; conn != nil {
// 		// if err := conn.error(); err != nil {
// 		// 	return err
// 		// }

// 		// Fetch next row from stream
// 		if rows.rs.done {
// 			return io.EOF
// 		}

// 		data, err := mc.readPacket()
// 		if err != nil {
// 			return err
// 		}

// 		// EOF Packet
// 		if data[0] == iEOF && len(data) == 5 {
// 			// server_status [2 bytes]
// 			rows.mc.status = readStatus(data[3:])
// 			rows.rs.done = true
// 			if !rows.HasNextResultSet() {
// 				rows.mc = nil
// 			}
// 			return io.EOF
// 		}
// 		if data[0] == iERR {
// 			rows.mc = nil
// 			return mc.handleErrorPacket(data)
// 		}

// 		// RowSet Packet
// 		var (
// 			n      int
// 			isNull bool
// 			pos    int = 0
// 		)

// 		for i := range dest {
// 			// Read bytes and convert to string
// 			var buf []byte
// 			buf, isNull, n, err = readLengthEncodedString(data[pos:])
// 			pos += n

// 			if err != nil {
// 				return err
// 			}

// 			if isNull {
// 				dest[i] = nil
// 				continue
// 			}

// 			switch rows.rs.columns[i].fieldType {
// 			case fieldTypeTimestamp,
// 				fieldTypeDateTime,
// 				fieldTypeDate,
// 				fieldTypeNewDate:
// 				if mc.parseTime {
// 					dest[i], err = parseDateTime(buf, mc.cfg.Loc)
// 				} else {
// 					dest[i] = buf
// 				}

// 			case fieldTypeTiny, fieldTypeShort, fieldTypeInt24, fieldTypeYear, fieldTypeLong:
// 				dest[i], err = strconv.ParseInt(string(buf), 10, 64)

// 			case fieldTypeLongLong:
// 				if rows.rs.columns[i].flags&flagUnsigned != 0 {
// 					dest[i], err = strconv.ParseUint(string(buf), 10, 64)
// 				} else {
// 					dest[i], err = strconv.ParseInt(string(buf), 10, 64)
// 				}

// 			case fieldTypeFloat:
// 				var d float64
// 				d, err = strconv.ParseFloat(string(buf), 32)
// 				dest[i] = float32(d)

// 			case fieldTypeDouble:
// 				dest[i], err = strconv.ParseFloat(string(buf), 64)

// 			default:
// 				dest[i] = buf
// 			}
// 			if err != nil {
// 				return err
// 			}
// 		}
// 		return nil
// 	}
// 	return io.EOF
// 	panic("not implemented") // TODO: Implement
// }

func (rows *rows) HasNextResultSet() (b bool) {
	panic("not implemented") // TODO: Implement
}

func (rows *rows) ColumnTypeDatabaseTypeName(i int) string {
	panic("not implemented") // TODO: Implement
}

func (rows *rows) ColumnTypeLength(i int) (length int64, ok bool) {
	panic("not implemented") // TODO: Implement

}

func (rows *rows) ColumnTypeNullable(i int) (nullable, ok bool) {
	panic("not implemented") // TODO: Implement
}

func (rows *rows) ColumnTypePrecisionScale(i int) (int64, int64, bool) {
	panic("not implemented") // TODO: Implement
}

func (rows *rows) ColumnTypeScanType(i int) reflect.Type {
	panic("not implemented") // TODO: Implement
}
