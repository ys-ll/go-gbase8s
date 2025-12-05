package base

import (
	"encoding/binary"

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
		return nil, util.Wrap("decode_standard_response", util.KindIO,
			"failed to read header (sqType + len)", err, false, nil)
	}
	sqType := binary.BigEndian.Uint16(header[0:2])
	strLen := binary.BigEndian.Uint16(header[2:4])

	const maxRespLen = 10 * 1024 * 1024 // 10MB
	if int(strLen) > maxRespLen {
		return nil, util.Newf("decode_standard_response", util.KindProtocol,
			"response length too large: %d", strLen)
	}

	data, err := conn.ReadN(int(strLen + 1))
	if err != nil {
		return nil, util.Wrap("decode_standard_response", util.KindIO,
			"failed to read response data", err, false, map[string]interface{}{
				"expected_length": strLen + 1,
			})
	}
	resp := &protocol.StandardResponse{
		SqType: constants.ProtocolType(sqType),
		Len:    strLen,
		Data:   string(data),
	}
	return resp, nil
}
