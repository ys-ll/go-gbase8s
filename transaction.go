package gbase8s

type tx struct {
	conn *Connection
}

func (tx *tx) Commit() (err error) {
	panic("not implemented") // TODO: Implement
}

func (tx *tx) Rollback() (err error) {
	panic("not implemented") // TODO: Implement
}
