package biz

import (
	"encoding/binary"
	"fmt"

	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/sc"
)

func resRecvEof(conn internal.Transport, flag string) error {
	sqType, err := conn.PeekN(2)
	if err != nil {
		return fmt.Errorf("%s recv read seek 2 sqltype: %w", flag, err)
	}
	if constants.ProtocolType(binary.BigEndian.Uint16(sqType)) == constants.ProtocolType(constants.SQ_ERR) {
		return errorToEOF(conn, flag)
	}
	return nil
}

func errorToEOF(conn internal.Transport, flag string) error {
	data, err := sc.NewErrorResp().DecodeMsg(conn)
	if err != nil {
		return fmt.Errorf("%s sqlerr read failed: %w", flag, err)
	}
	err = bidir.NewEof().DecodeMsg(conn)
	if err != nil {
		return fmt.Errorf("%s eof read failed: %w", flag, err)
	}
	return fmt.Errorf("%s done read failed: %s", flag, data)
}
