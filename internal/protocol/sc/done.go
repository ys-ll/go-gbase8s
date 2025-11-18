package sc

import (
	"encoding/binary"
	"fmt"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/util"
)

type doneResponse struct {
}

func NewDoneResp() *doneResponse {
	return &doneResponse{}
}

func (d *doneResponse) DecodeMsg(conn util.Transport) (*protocol.DoneResponse, error) {
	// 一次性读取所有字段：sqType(2) + warningCode(2) + rows(4) + rowid(4) + serial(4)
	buf, err := conn.ReadN(16)
	if err != nil {
		return nil, fmt.Errorf("done response: failed to read data: %w", err)
	}

	resp := &protocol.DoneResponse{
		SqType:      constants.ProtocolType(binary.BigEndian.Uint16(buf[0:2])),
		WarningCode: binary.BigEndian.Uint16(buf[2:4]),
		Rows:        binary.BigEndian.Uint32(buf[4:8]),
		RowID:       binary.BigEndian.Uint32(buf[8:12]),
		SerialID:    binary.BigEndian.Uint32(buf[12:16]),
	}
	return resp, nil
}
