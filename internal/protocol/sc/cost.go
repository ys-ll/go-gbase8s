package sc

import (
	"encoding/binary"
	"fmt"

	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
)

type costResponse struct {
}

func NewCostResp() *costResponse {
	return &costResponse{}
}

func (c *costResponse) DecodeMsg(conn internal.Transport) (resp *protocol.CostResponse, err error) {
	resp = new(protocol.CostResponse)
	sqType, err := conn.ReadN(2)
	if err != nil {
		return nil, fmt.Errorf("cost response: failed to read sqType: %w", err)
	}

	rows, err := conn.ReadN(4)
	if err != nil {
		return nil, fmt.Errorf("cost response: failed to read rows: %w", err)
	}
	rowIO, err := conn.ReadN(4)
	if err != nil {
		return nil, fmt.Errorf("cost response: failed to read rowIO: %w", err)
	}
	resp.SqType = constants.ProtocolType(binary.BigEndian.Uint16(sqType))
	resp.Rows = binary.BigEndian.Uint32(rows)
	resp.RowIO = binary.BigEndian.Uint32(rowIO)
	return
}