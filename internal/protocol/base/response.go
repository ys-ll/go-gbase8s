package base

import (
	"encoding/binary"
	"fmt"

	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
)

type BaseResponse struct {
	sqType constants.ProtocolType
}

func (b *BaseResponse) DecodeStandResp(conn internal.Transport) (resp *protocol.StandardResponse, err error) {
	resp = new(protocol.StandardResponse)
	sqType, err := conn.ReadN(2)
	if err != nil {
		return nil, fmt.Errorf("failed to read protocol type: %w", err)
	}
	sqLens, err := conn.ReadN(2)
	if err != nil {
		return nil, fmt.Errorf("failed to read data length: %w", err)
	}
	strLen := binary.BigEndian.Uint16(sqLens)
	data, err := conn.ReadN(strLen + 1)
	if err != nil {
		return nil, fmt.Errorf("failed to read response data with length %d: %w", strLen+1, err)
	}
	resp.SqType = constants.ProtocolType(binary.BigEndian.Uint16(sqType))
	resp.Len = strLen
	resp.Data = string(data)
	return
}
