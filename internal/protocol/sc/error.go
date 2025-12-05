package sc

import (
	"encoding/binary"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/util"
)

type errorResponse struct {
}

func NewErrorResp() *errorResponse {
	return &errorResponse{}
}

func (d *errorResponse) DecodeMsg(conn util.Transport) (*protocol.ErrorResponse, error) {
	// 先读取固定长度头部: sqType(2) + errCode(2) + ISAMCode(2) + offset(4) + errLen(2)
	header, err := conn.ReadN(12)
	if err != nil {
		return nil, util.Wrap("decode_error", util.KindIO,
			"failed to read error response header", err, false, nil)
	}

	errLen := binary.BigEndian.Uint16(header[10:12])
	paddedLen := errLen
	if errLen%2 != 0 {
		paddedLen++ // 保持 2 字节对齐
	}
	errMsg, err := conn.ReadN(int(paddedLen))
	if err != nil {
		return nil, util.Wrap("decode_error", util.KindIO,
			"failed to read error message", err, false, map[string]interface{}{
				"message_length": paddedLen,
			})
	}

	resp := &protocol.ErrorResponse{
		SqType:   constants.ProtocolType(binary.BigEndian.Uint16(header[0:2])),
		ErrCode:  int16(binary.BigEndian.Uint16(header[2:4])), //转换成负数
		ISAMCode: int16(binary.BigEndian.Uint16(header[4:6])), //转换成负数
		Offset:   binary.BigEndian.Uint32(header[6:10]),
		ErrLen:   errLen,
		ErrMsg:   string(errMsg[:errLen]), // 只使用实际长度的错误消息
	}
	return resp, nil
}
