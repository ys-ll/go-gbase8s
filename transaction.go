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
