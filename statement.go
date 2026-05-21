// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

import (
	"context"
	"database/sql/driver"
	"fmt"

	"gitee.com/GBase8s/go-gbase8s/internal/biz"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol"
)

type stmt struct {
	conn     *connection
	stmtType uint16
	stmtID   uint16
	desc     *protocol.DescResponse
	idesc    *protocol.IdescResponse
	paramNum int
}

var (
	stmtRelease = func(conn *connection, stmtID uint16) error {
		return biz.NewRelease(conn).Handle(stmtID)
	}

	stmtExecute = func(
		conn *connection,
		stmtID uint16,
		idesc *protocol.IdescResponse,
		params []any,
	) (int64, int64, error) {
		return biz.NewExecute(conn, func(str string) ([]byte, error) {
			return biz.NewLargeData(conn).HandleWriteData(str)
		}).Handle(stmtID, idesc, params)
	}

	stmtQuery = func(
		conn *connection,
		stmtID uint16,
		idesc *protocol.IdescResponse,
		params []any,
	) (*protocol.DescResponse, error) {
		return biz.NewQuery(conn, func(str string) ([]byte, error) {
			return biz.NewLargeData(conn).HandleWriteData(str)
		}).Handle(stmtID, idesc, params)
	}
)

func (stmt *stmt) Close() error {
	if stmt.conn == nil || stmt.conn.closed.Load() {
		return driver.ErrBadConn
	}
	if err := stmtRelease(stmt.conn, stmt.stmtID); err != nil {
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
	parseParams, err := stmt.prepareBindArgs(args) // prepare validate & params
	if err != nil {
		return nil, fmt.Errorf("failed to prepare bind arguments: %w", err)
	}

	affectedRow, insertId, err := stmtExecute(stmt.conn, stmt.stmtID, stmt.idesc, parseParams)
	if err != nil {
		return nil, stmt.conn.markBadConn(err)
	}
	result := result{
		affectedRow: affectedRow,
		insertId:    insertId,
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
	parseParams, err := stmt.prepareBindArgs(args)
	if err != nil {
		return nil, fmt.Errorf("failed to prepare bind arguments for query: %w", err)
	}

	desc, err := stmtQuery(stmt.conn, stmt.stmtID, stmt.idesc, parseParams)
	if err != nil {
		return nil, stmt.conn.markBadConn(err)
	}
	descToUse := stmt.desc
	if desc != nil {
		descToUse = desc
	}
	rows := &rows{
		conn: stmt.conn,
		desc: descToUse,
		sid:  stmt.stmtID,
	}
	return rows, nil
}

func (stmt *stmt) QueryContext(ctx context.Context, args []driver.NamedValue) (driver.Rows, error) {
	dargs, err := namedValueToValue(args)
	if err != nil {
		return nil, fmt.Errorf("failed to convert named values: %w", err)
	}

	return stmt.Query(dargs)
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
