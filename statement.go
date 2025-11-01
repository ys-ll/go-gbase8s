package gbase8s

import (
	"context"
	"database/sql/driver"
	"errors"

	"github.com/maktub/go-gbase8s/internal/biz"
	"github.com/maktub/go-gbase8s/internal/protocol"
)

type stmt struct {
	conn     *Connection
	stmtType uint16
	stmtID   uint16
	desc     *protocol.DescResponse
	paramNum int
}

func (stmt *stmt) Close() error {
	if stmt.conn == nil || stmt.conn.closed.Load() {
		return driver.ErrBadConn
	}
	// err := stmt.mc.writeCommandPacketUint32(comStmtClose, stmt.id) // TODO: Implement
	stmt.conn = nil
	stmt.desc = nil
	//return err
	return nil
}

func (stmt *stmt) NumInput() int {
	return stmt.paramNum
}

func (stmt *stmt) CheckNamedValue(nv *driver.NamedValue) (err error) {
	return nil // may be extend
}

func (stmt *stmt) Exec(args []driver.Value) (driver.Result, error) {
	// prepare validate & params
	parseParams, err := stmt.prepareBindArgs(args)
	if err != nil {
		return nil, err
	}

	exec := biz.Execute{Conn: stmt.conn}
	var resp *protocol.DoneResponse
	if parseParams != nil {
		if resp, err = exec.HandleBind(stmt.stmtID, parseParams); err != nil {
			return nil, err
		}
	} else {
		if resp, err = exec.Handle(stmt.stmtID); err != nil {
			return nil, err
		}
	}
	result := result{
		affectedRow: int64(resp.RowID),
		insertId:    int64(resp.SerialID),
	} //todo 这个获取的值不对
	return &result, nil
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
	return stmt.query(args)
}

func (stmt *stmt) QueryContext(ctx context.Context, args []driver.NamedValue) (driver.Rows, error) {
	dargs, err := namedValueToValue(args)
	if err != nil {
		return nil, err
	}

	if err := stmt.conn.watchCancel(ctx); err != nil {
		return nil, err
	}

	rows, err := stmt.query(dargs)
	if err != nil {
		stmt.conn.finish()
		return nil, err
	}
	rows.finish = stmt.conn.finish
	return rows, err
}

func (stmt *stmt) query(args []driver.Value) (*rows, error) {
	// prepare validate & params
	parseParams, err := stmt.prepareBindArgs(args)
	if err != nil {
		return nil, err
	}

	query := biz.Query{Conn: stmt.conn}
	if parseParams != nil {
		if err = query.HandleBind(stmt.stmtID, parseParams); err != nil {
			return nil, err
		}
	} else {
		if err = query.Handle(stmt.stmtID); err != nil {
			return nil, err
		}
	}
	rows := &rows{
		stmt: stmt,
	}
	return rows, nil

	// todo 干什么 是否有用
	// if resLen > 0 {
	// 	rows.mc = mc
	// 	rows.rs.columns, err = mc.readColumns(resLen)
	// } else {
	// 	rows.rs.done = true

	// 	switch err := rows.NextResultSet(); err {
	// 	case nil, io.EOF:
	// 		return rows, nil
	// 	default:
	// 		return nil, err
	// 	}
	// }

}

// prepareBindArgs 验证连接与参数个数，并返回转换后的参数切片和 idesc 响应（如果有）
func (stmt *stmt) prepareBindArgs(args []driver.Value) (parseParams []any, err error) {
	if stmt.conn == nil || stmt.conn.closed.Load() {
		err = driver.ErrBadConn
		return
	}
	if stmt.paramNum != len(args) {
		err = errors.New("gbase8s: params not eq args to statement")
		return
	}
	if len(args) == 0 {
		return nil, nil
	}

	parseParams = make([]any, len(args))
	for i := 0; i < len(args); i++ {
		parseParams[i] = args[i]
	}
	return parseParams, nil
}

func namedValueToValue(named []driver.NamedValue) ([]driver.Value, error) {
	dargs := make([]driver.Value, len(named))
	for n, param := range named {
		if len(param.Name) > 0 {
			return nil, errors.New("gbase8s: driver does not support the use of Named Parameters")
		}
		dargs[n] = param.Value
	}
	return dargs, nil
}
