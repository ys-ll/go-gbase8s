package gbase8s

type tx struct {
	conn *Connection
}

func (tx *tx) Commit() (err error) {
	if tx.conn == nil || tx.conn.closed.Load() {
		return ErrInvalidConn
	}
	//err = tx.conn.exec("COMMIT")  // TODO: Implement
	tx.conn = nil
	return
}

func (tx *tx) Rollback() (err error) {
	if tx.conn == nil || tx.conn.closed.Load() {
		return ErrInvalidConn
	}
	// err = tx.conn.exec("ROLLBACK")  // TODO: Implement
	tx.conn = nil
	return
}
