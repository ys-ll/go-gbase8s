package sc

import (
	"encoding/binary"
	"fmt"

	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
)

type insertDoneResponse struct {
}

func NewInsertDoneResp() *insertDoneResponse {
	return &insertDoneResponse{}
}

func (d *insertDoneResponse) DecodeMsg(conn internal.Transport) (resp *protocol.InsertDoneResponse, err error) {
	resp = new(protocol.InsertDoneResponse)
	sqType, err := conn.ReadN(2)
	if err != nil {
		return nil, fmt.Errorf("done resp: failed to read sqType: %w", err)
	}
	sid, err := conn.ReadN(2)
	if err != nil {
		return nil, fmt.Errorf("done resp: failed to read warning sid: %w", err)
	}

	serialID, err := conn.ReadN(8)
	if err != nil {
		return nil, fmt.Errorf("done resp: failed to read serial: %w", err)
	}
	refSerialID, err := conn.ReadN(8)
	if err != nil {
		return nil, fmt.Errorf("done resp: failed to read refserial: %w", err)
	}

	resp.SqType = constants.ProtocolType(binary.BigEndian.Uint16(sqType))
	resp.Sid = binary.BigEndian.Uint16(sid)
	resp.SerialID = binary.BigEndian.Uint32(serialID)
	resp.RefSerialID = binary.BigEndian.Uint32(refSerialID)
	return
}
