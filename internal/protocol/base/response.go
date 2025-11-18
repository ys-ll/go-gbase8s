package base

import (
	"encoding/binary"
	"fmt"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/util"
)

type BaseResponse struct {
	SqType constants.ProtocolType
}

func (b *BaseResponse) DecodeStandResp(conn util.Transport) (*protocol.StandardResponse, error) {
	header, err := conn.ReadN(4)
	if err != nil {
		return nil, fmt.Errorf("failed to read header (sqType + len): %w", err)
	}
	sqType := binary.BigEndian.Uint16(header[0:2])
	strLen := binary.BigEndian.Uint16(header[2:4])

	const maxRespLen = 10 * 1024 * 1024 // 10MB
	if int(strLen) > maxRespLen {
		return nil, fmt.Errorf("response length too large: %d", strLen)
	}

	data, err := conn.ReadN(int(strLen + 1))
	if err != nil {
		return nil, fmt.Errorf("failed to read response data with length %d: %w", strLen+1, err)
	}
	resp := &protocol.StandardResponse{
		SqType: constants.ProtocolType(sqType),
		Len:    strLen,
		Data:   string(data),
	}
	return resp, nil
}
