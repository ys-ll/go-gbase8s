// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package sc

import (
	"encoding/binary"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol"
	"gitee.com/GBase8s/go-gbase8s/internal/util"
)

type errorResponse struct {
}

func NewErrorResp() *errorResponse {
	return &errorResponse{}
}

func (d *errorResponse) DecodeMsg(conn util.Transport) (*protocol.ErrorResponse, error) {
	// 先读取固定长度头部: [sqType(2)] + errCode(2) + ISAMCode(2) + offset(4) + errLen(2)
	header, err := conn.ReadN(10)
	if err != nil {
		return nil, util.Wrap("decode_error", util.KindIO, "failed to read error response header", err)
	}

	errLen := binary.BigEndian.Uint16(header[8:10])
	paddedLen := errLen
	if errLen%2 != 0 {
		paddedLen++ // 保持 2 字节对齐
	}
	errMsg, err := conn.ReadN(int(paddedLen))
	if err != nil {
		return nil, util.Wrap("decode_error", util.KindIO, "failed to read error message", err)
	}

	resp := &protocol.ErrorResponse{
		SqType:   constants.SQ_ERR,
		ErrCode:  int16(binary.BigEndian.Uint16(header[0:2])), //转换成负数
		ISAMCode: int16(binary.BigEndian.Uint16(header[2:4])), //转换成负数
		Offset:   binary.BigEndian.Uint32(header[4:8]),
		ErrLen:   errLen,
		ErrMsg:   string(errMsg[:errLen]), // 只使用实际长度的错误消息
	}
	return resp, nil
}
