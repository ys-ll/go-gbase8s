package biz

import (
	"encoding/binary"
	"fmt"

	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/sc"
)

func doneToEof(conn internal.Transport, flag string) (*protocol.DoneResponse, error) {
	sqType, err := conn.PeekN(2)
	if err != nil {
		return nil, fmt.Errorf("%s recv read seek 2 sqltype: %w", flag, err)
	}
	if constants.ProtocolType(binary.BigEndian.Uint16(sqType)) == constants.ProtocolType(constants.SQ_INSERTDONE) {
		_, err = sc.NewInsertDoneResp().DecodeMsg(conn)
		if err != nil {
			return nil, fmt.Errorf("%s insert done read failed: %w", flag, err)
		}
	}

	doneResponse, err := sc.NewDoneResp().DecodeMsg(conn)
	if err != nil {
		return nil, fmt.Errorf("%s done read failed: %w", flag, err)
	}

	_, err = sc.NewCostResp().DecodeMsg(conn)
	if err != nil {
		return nil, fmt.Errorf("%s cost read failed: %w", flag, err)
	}
	err = bidir.NewEof().DecodeMsg(conn)
	if err != nil {
		return nil, fmt.Errorf("%s eof read failed: %w", flag, err)
	}
	return doneResponse, err
}
