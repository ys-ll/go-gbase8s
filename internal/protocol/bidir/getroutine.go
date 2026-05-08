// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package bidir

import (
	"bytes"
	"encoding/binary"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol"
	"gitee.com/GBase8s/go-gbase8s/internal/util"
)

type getroutine struct {
	sqType     constants.ProtocolType
	signature  string
	sendFparam bool
}

func NewGetroutine(signature string) *getroutine {
	return &getroutine{
		sqType:     constants.SQ_GETROUTINE,
		signature:  signature,
		sendFparam: false,
	}
}

func (g *getroutine) EncodeMsg() ([]byte, error) {
	var buf bytes.Buffer
	if err := util.WriteUShort(&buf, uint16(g.sqType)); err != nil {
		return nil, util.Wrap("encode_getroutine_type", util.KindIO, "failed to write protocol type", err)
	}
	if err := util.WritePad4LenBlkStr(&buf, g.signature); err != nil {
		return nil, util.Wrap("encode_getroutine_signature", util.KindIO, "failed to write signature", err)
	}
	if err := util.WriteUShort(&buf, util.BoolToUInt16(g.sendFparam)); err != nil {
		return nil, util.Wrap("encode_getroutine_sendFparam", util.KindIO, "failed to write sendFparam", err)
	}
	return buf.Bytes(), nil
}

func (g *getroutine) PacketAttributes() (string, []protocol.PacketAttribute) {
	return g.sqType.String(), []protocol.PacketAttribute{
		{Key: "Signature", Value: g.signature},
		{Key: "SendFparam", Value: g.sendFparam},
	}
}

type getroutineResponse struct {
}

func NewGetroutineResp() *getroutineResponse {
	return &getroutineResponse{}
}

func (g *getroutineResponse) DecodeMsg(conn util.Transport) (*protocol.GetroutineResponse, error) {
	handlerByte, err := conn.ReadN(4)
	if err != nil {
		return nil, util.Wrap("decode_getroutine_response", util.KindIO, "failed to read handle", err)
	}
	handler := binary.BigEndian.Uint32(handlerByte)
	resp := &protocol.GetroutineResponse{
		SqType:  constants.SQ_GETROUTINE,
		Handler: handler,
	}
	return resp, nil
}
