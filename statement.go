package gbase8s

import (
	"context"
	"database/sql/driver"
	"errors"

	"github.com/maktub/go-gbase8s/internal/biz"
	"github.com/maktub/go-gbase8s/internal/protocol"
)

type stmt struct {
	conn       *Connection
	stmtType   uint16
	stmtID     uint16
	desc       *protocol.DescResponse
	paramCount int
}

func (stmt *stmt) Close() error {
	return nil
	panic("not implemented") // TODO: Implement
}

func (stmt *stmt) NumInput() int {
	return stmt.paramCount
}

// func (stmt *stmt) CheckNamedValue(nv *driver.NamedValue) (err error) {
// 	return nil
// 	panic("not implemented") // TODO: Implement
// }

func (stmt *stmt) Exec(args []driver.Value) (driver.Result, error) {
	if stmt.conn.closed.Load() {
		return nil, driver.ErrBadConn
	}
	if stmt.paramCount != len(args) {
		return nil, errors.New("gbase8s: not eq args to execute statement")
	}
	if len(args) > 0 {
		execInput := biz.ExecInput{
			Conn: stmt.conn,
		}
		idescResp, err := execInput.Handle(stmt.stmtID)
		if err != nil {
			return nil, err
		}
		fieldInfo := idescResp.Fields
		if len(fieldInfo) != len(args) {
			return nil, errors.New("gbase8s: not eq args to execute statement")
		}
		parseParams := make([]any, len(args))
		for i := 0; i < len(args); i++ {
			parseParams[i] = args[i]
		}

		// Send command
		exec := biz.Execute{
			Conn: stmt.conn,
		}
		resp, err := exec.HandleBind(stmt.stmtID, idescResp.Fields, parseParams)
		if err != nil {
			return nil, err
		}
		result := result{
			affectedRow: int64(resp.RowID),
			insertId:    int64(resp.SerialID),
		} //todo 这个获取的值不对
		return &result, nil
	} else {
		// Send command
		exec := biz.Execute{
			Conn: stmt.conn,
		}
		resp, err := exec.Handle(stmt.stmtID)
		if err != nil {
			return nil, err
		}
		result := result{
			affectedRow: int64(resp.RowID),
			insertId:    int64(resp.SerialID),
		} //todo 这个获取的值不对
		return &result, nil
	}

}

func (stmt *stmt) ExecContext(ctx context.Context, args []driver.NamedValue) (driver.Result, error) {
	dargs, err := namedValueToValue(args)
	if err != nil {
		return nil, err
	}
	if err := stmt.conn.watchCancel(ctx); err != nil {
		return nil, err
	}
	defer stmt.conn.finish()
	return stmt.Exec(dargs)
}

func (stmt *stmt) Query(args []driver.Value) (driver.Rows, error) {
	if stmt.conn.closed.Load() {
		return nil, driver.ErrBadConn
	}
	// Send command
	query := biz.Query{
		Conn: stmt.conn,
	}
	err := query.Handle(stmt.stmtID)
	if err != nil {
		return nil, err
	}

	///rows.rs.columns, err = mc.readColumns(resLen)

	rows := rows{
		stmt: stmt,
	}

	return &rows, nil

	panic("not implemented") // TODO: Implement
}

func (stmt *stmt) QueryContext(ctx context.Context, args []driver.NamedValue) (driver.Rows, error) {
	dargs, err := namedValueToValue(args)
	if err != nil {
		return nil, err
	}

	if err := stmt.conn.watchCancel(ctx); err != nil {
		return nil, err
	}

	rows, err := stmt.Query(dargs)
	if err != nil {
		stmt.conn.finish()
		return nil, err
	}
	// rows.finish = stmt.c.finish
	return rows, err
}

type converter struct{}

func (c converter) ConvertValue(v any) (driver.Value, error) {
	panic("not implemented") // TODO: Implement
}

func namedValueToValue(named []driver.NamedValue) ([]driver.Value, error) {
	dargs := make([]driver.Value, len(named))
	for n, param := range named {
		if len(param.Name) > 0 {
			// TODO: support the use of Named Parameters #561
			return nil, errors.New("gbase8s: driver does not support the use of Named Parameters")
		}
		dargs[n] = param.Value
	}
	return dargs, nil
}

/*
func (stmt *mysqlStmt) Exec(args []driver.Value) (driver.Result, error) {

}



func (stmt *mysqlStmt) query(args []driver.Value) (*binaryRows, error) {
	if stmt.mc.closed.Load() {
		return nil, driver.ErrBadConn
	}
	// Send command
	err := stmt.writeExecutePacket(args)
	if err != nil {
		return nil, stmt.mc.markBadConn(err)
	}

	mc := stmt.mc

	// Read Result
	handleOk := stmt.mc.clearResult()
	resLen, err := handleOk.readResultSetHeaderPacket()
	if err != nil {
		return nil, err
	}

	rows := new(binaryRows)

	if resLen > 0 {
		rows.mc = mc
		rows.rs.columns, err = mc.readColumns(resLen)
	} else {
		rows.rs.done = true

		switch err := rows.NextResultSet(); err {
		case nil, io.EOF:
			return rows, nil
		default:
			return nil, err
		}
	}

	return rows, err
}




*/
