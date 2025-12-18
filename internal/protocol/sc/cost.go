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
	buf, err := conn.ReadN(8)
	if err != nil {
		return nil, util.Wrap("decode_insert_done", util.KindIO,
			"failed to read insert done response data", err, false, nil)
	}

	resp := &protocol.CostResponse{
		SqType: constants.SQ_COST,
		Rows:   binary.BigEndian.Uint32(buf[0:4]),
		RowIO:  binary.BigEndian.Uint32(buf[4:8]),
	}
	return resp, nil
}
