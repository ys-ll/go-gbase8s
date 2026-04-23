// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package sc

import (
	"encoding/binary"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/util"
)

type xactstatResponse struct {
}

func NewXactstatResp() *xactstatResponse {
	return &xactstatResponse{}
}

func (x *xactstatResponse) DecodeMsg(conn util.Transport) (*protocol.XactstatResponse, error) {
	buf, err := conn.ReadN(6)
	if err != nil {
		return nil, util.Wrap("decode_xactstat", util.KindIO, "failed to read xactstat response data", err)
	}
	resp := &protocol.XactstatResponse{
		SqType:   constants.SQ_XACTSTAT,
		Event:    binary.BigEndian.Uint16(buf[0:2]),
		NewLevel: binary.BigEndian.Uint16(buf[2:4]),
		OldLevel: binary.BigEndian.Uint16(buf[4:6]),
	}
	return resp, nil
}
