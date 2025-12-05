package sc

import (
	"encoding/binary"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/util"
)

type costResponse struct {
}

func NewCostResp() *costResponse {
	return &costResponse{}
}

func (c *costResponse) DecodeMsg(conn util.Transport) (*protocol.CostResponse, error) {
	buf, err := conn.ReadN(10)
	if err != nil {
		return nil, util.Wrap("decode_insert_done", util.KindIO,
			"failed to read insert done response data", err, false, nil)
	}

	sqType := binary.BigEndian.Uint16(buf[0:2])
	rows := binary.BigEndian.Uint32(buf[2:6])
	rowIO := binary.BigEndian.Uint32(buf[6:10])

	resp := &protocol.CostResponse{
		SqType: constants.ProtocolType(sqType),
		Rows:   rows,
		RowIO:  rowIO,
	}
	return resp, nil
}
