package gbase8s

import (
	"context"
	"database/sql/driver"
	"fmt"

	"github.com/maktub/go-gbase8s/internal/biz"
	"github.com/maktub/go-gbase8s/internal/protocol"
)

type stmt struct {
	conn     *Connection
	stmtType uint16
	stmtID   uint16
	desc     *protocol.DescResponse
	idesc    *protocol.IdescResponse
	paramNum int
}

func (stmt *stmt) Close() error {
	if stmt.conn == nil || stmt.conn.closed.Load() {
		return driver.ErrBadConn
	}
	if err := (&biz.Release{Conn: stmt.conn}).Handle(stmt.stmtID); err != nil {
		return stmt.conn.markBadConn(err)
	}
	stmt.conn = nil
	stmt.desc = nil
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
		return nil, fmt.Errorf("failed to prepare bind arguments: %w", err)
	}

	exec := &biz.Execute{Conn: stmt.conn}
	resp, err := exec.Handle(stmt.stmtID, stmt.idesc, parseParams)
	if err != nil {
		return nil, stmt.conn.markBadConn(err)
	}
	result := result{
		affectedRow: int64(resp.Rows),
		insertId:    int64(resp.SerialID),
	}
	return &result, nil
}

func (stmt *stmt) ExecContext(ctx context.Context, args []driver.NamedValue) (driver.Result, error) {
	dargs, err := namedValueToValue(args)
	if err != nil {
		return nil, fmt.Errorf("failed to convert named values: %w", err)
	}
	return stmt.Exec(dargs)
}

func (stmt *stmt) Query(args []driver.Value) (driver.Rows, error) {
	return stmt.query(args)
}

func (stmt *stmt) QueryContext(ctx context.Context, args []driver.NamedValue) (driver.Rows, error) {
	dargs, err := namedValueToValue(args)
	if err != nil {
		return nil, fmt.Errorf("failed to convert named values: %w", err)
	}

	rows, err := stmt.query(dargs)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}
	return rows, err
}

func (stmt *stmt) query(args []driver.Value) (*rows, error) {
	parseParams, err := stmt.prepareBindArgs(args)
	if err != nil {
		return nil, fmt.Errorf("failed to prepare bind arguments for query: %w", err)
	}

	query := &biz.Query{Conn: stmt.conn}

	if err = query.Handle(stmt.stmtID, stmt.idesc, parseParams); err != nil {
		return nil, stmt.conn.markBadConn(err)
	}
	rows := &rows{
		stmt: stmt,
	}
	return rows, nil
}

// prepareBindArgs 验证连接与参数个数，并返回转换后的参数切片和 idesc 响应（如果有）
func (stmt *stmt) prepareBindArgs(args []driver.Value) (parseParams []any, err error) {
	if stmt.conn == nil || stmt.conn.closed.Load() {
		err = driver.ErrBadConn
		return
	}
	if stmt.paramNum != len(args) {
		return nil, fmt.Errorf("parameter count mismatch: expected %d, got %d", stmt.paramNum, len(args))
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
			return nil, fmt.Errorf("named parameters are not supported, but got parameter named %q at position %d", param.Name, n+1)
		}
		dargs[n] = param.Value
	}
	return dargs, nil
}
