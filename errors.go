package gbase8s

import "errors"

var (
	ErrInvalidConn = errors.New("invalid connection")

	errBadConnNoWrite = errors.New("bad connection")
)
