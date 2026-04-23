// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

import "github.com/maktub/go-gbase8s/internal/biz"

type tx struct {
	conn *Connection
}

func (tx *tx) Commit() (err error) {
	if tx.conn == nil || tx.conn.closed.Load() {
		return ErrInvalidConn
	}
	if err = (&biz.Commit{Conn: tx.conn}).Handle(); err != nil {
		return tx.conn.markBadConn(err)
	}
	tx.conn = nil
	return nil
}

func (tx *tx) Rollback() (err error) {
	if tx.conn == nil || tx.conn.closed.Load() {
		return ErrInvalidConn
	}
	if err = (&biz.Rollback{Conn: tx.conn}).Handle(); err != nil {
		return tx.conn.markBadConn(err)
	}
	tx.conn = nil
	return nil
}
