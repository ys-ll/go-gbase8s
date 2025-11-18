package sc

import (
	"encoding/binary"
	"fmt"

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
		return nil, fmt.Errorf("cost response: failed to read sqType/rows/rowIO: %w", err)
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
