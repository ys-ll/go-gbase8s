package sc

import (
	"encoding/binary"
	"fmt"

	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
)

type errorResponse struct {
}

func NewErrorResp() *errorResponse {
	return &errorResponse{}
}

func (d *errorResponse) DecodeMsg(conn internal.Transport) (resp *protocol.ErrorResponse, err error) {
	resp = new(protocol.ErrorResponse)
	sqType, err := conn.ReadN(2)
	if err != nil {
		return nil, fmt.Errorf("error resp: failed to read sqType: %w", err)
	}
	errCode, err := conn.ReadN(2)
	if err != nil {
		return nil, fmt.Errorf("error resp: failed to read error code: %w", err)
	}
	ISAMCode, err := conn.ReadN(2)
	if err != nil {
		return nil, fmt.Errorf("error resp: failed to read ISAMCode: %w", err)
	}
	offset, err := conn.ReadN(4)
	if err != nil {
		return nil, fmt.Errorf("error resp: failed to read offset: %w", err)
	}
	errLenB, err := conn.ReadN(2)
	if err != nil {
		return nil, fmt.Errorf("error resp: failed to read errLen: %w", err)
	}
	errlen := binary.BigEndian.Uint16(errLenB)
	errlenTmp := errlen
	if errlen%2 != 0 {
		errlenTmp = errlen + 1
	}
	errMsg, err := conn.ReadN(errlenTmp)
	if err != nil {
		return nil, fmt.Errorf("error resp: failed to read errMsg: %w", err)
	}

	resp.SqType = constants.ProtocolType(binary.BigEndian.Uint16(sqType))
	// resp.ErrCode = binary.BigEndian.Uint16(errCode)
	// resp.ISAMCode = binary.BigEndian.Uint16(ISAMCode)
	// 转换成负数
	resp.ErrCode = int16(binary.BigEndian.Uint16(errCode))
	resp.ISAMCode = int16(binary.BigEndian.Uint16(ISAMCode))
	resp.Offset = binary.BigEndian.Uint32(offset)
	resp.ErrLen = errlen
	resp.ErrMsg = string(errMsg)
	return
}
