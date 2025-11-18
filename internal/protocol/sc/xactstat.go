package sc

import (
	"encoding/binary"
	"fmt"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/util"
)

type xactstatResponse struct {
}

func NewXactstatResp() *xactstatResponse {
	return &xactstatResponse{}
}

func (x *xactstatResponse) DecodeMsg(conn util.Transport) (*protocol.XactstatResponse, error) {
	buf, err := conn.ReadN(8)
	if err != nil {
		return nil, fmt.Errorf("cost response: failed to read sqType/rows/rowIO: %w", err)
	}

	sqType := binary.BigEndian.Uint16(buf[0:2])
	event := binary.BigEndian.Uint16(buf[2:4])
	newLevel := binary.BigEndian.Uint16(buf[4:6])
	oldLevel := binary.BigEndian.Uint16(buf[6:8])

	resp := &protocol.XactstatResponse{
		SqType:   constants.ProtocolType(sqType),
		Event:    event,
		NewLevel: newLevel,
		OldLevel: oldLevel,
	}
	return resp, nil
}
