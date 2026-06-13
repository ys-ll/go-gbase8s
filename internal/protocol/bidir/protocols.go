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

type protocols struct {
	sqType    constants.ProtocolType
	sendProto []byte
}

func NewProtocols() *protocols {
	return &protocols{
		sqType:    constants.SQ_PROTOCOLS,
		sendProto: constants.SendProto,
	}
}

func (p *protocols) EncodeMsg() ([]byte, error) {
	var buf bytes.Buffer
	if err := util.WriteUShort(&buf, uint16(p.sqType)); err != nil {
		return nil, util.Wrap("encode_protocols", util.KindIO, "failed to write protocol type", err)
	}
	if err := util.WritePadLenBlkStr(&buf, string(p.sendProto)); err != nil {
		return nil, util.Wrap("encode_protocols", util.KindIO, "failed to write protocol data", err)
	}
	return buf.Bytes(), nil
}

func (p *protocols) DecodeMsg(conn util.Transport) (*protocol.ProtocolsResponse, error) {
	header, err := conn.ReadN(2)
	if err != nil {
		return nil, util.Wrap("decode_protocols_response", util.KindIO, "failed to read header (sqType + len)", err)
	}
	strLen := binary.BigEndian.Uint16(header[0:2])

	const maxRespLen = 10 * 1024 * 1024 // 10MB
	if int(strLen) > maxRespLen {
		return nil, util.Newf("decode_protocols_response", util.KindProtocol, "response length too large: %d", strLen)
	}

	data, err := conn.ReadN(int(strLen + 1))
	if err != nil {
		return nil, util.Wrap("decode_protocols_response", util.KindIO, "failed to read response data", err)
	}
	resp := &protocol.ProtocolsResponse{
		SqType: constants.SQ_PROTOCOLS,
		Len:    strLen,
		Data:   data,
	}
	if len(data) > 2 {
		protocol.SetProtoOutFlag(data[len(data)-2]) // 根据实际协议偏移，output flag
	}
	return resp, nil
}

func (p *protocols) PacketAttributes() (string, []protocol.PacketAttribute) {
	return p.sqType.String(), []protocol.PacketAttribute{
		{
			Key:   "SendProtocol",
			Value: p.sendProto,
		},
	}
}
