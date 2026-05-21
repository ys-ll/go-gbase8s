// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

import "gitee.com/GBase8s/go-gbase8s/internal/biz"

var commitHandle = func(conn *connection) error {
	return biz.NewCommit(conn).Handle()
}

var rollbackHandle = func(conn *connection) error {
	return biz.NewRollback(conn).Handle()
}

type tx struct {
	conn *connection
}

func (tx *tx) Commit() (err error) {
	if tx.conn == nil || tx.conn.closed.Load() {
		return ErrInvalidConn
	}

	if err = commitHandle(tx.conn); err != nil {
		return tx.conn.markBadConn(err)
	}

	tx.conn = nil
	return nil
}

func (tx *tx) Rollback() (err error) {
	if tx.conn == nil || tx.conn.closed.Load() {
		return ErrInvalidConn
	}

	if err = rollbackHandle(tx.conn); err != nil {
		return tx.conn.markBadConn(err)
	}

	tx.conn = nil
	return nil
}
