// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package cs

import (
	"bytes"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol"
	"gitee.com/GBase8s/go-gbase8s/internal/util"
)

type nfetchMessage struct {
	sqType       constants.ProtocolType
	BufferSize   uint32
	FetchArrSize uint32
}

func NewNfetchMsg(tsize uint32) *nfetchMessage {
	bufSize := tsize
	if bufSize > 1024*102400 {
		bufSize = 1024 * 102400
	} else if bufSize < 1024*4 {
		bufSize = 1024 * 4
	}
	return &nfetchMessage{
		sqType:       constants.SQ_NFETCH,
		BufferSize:   bufSize,
		FetchArrSize: 0,
	}
}

func (n *nfetchMessage) EncodeMsg() ([]byte, error) {
	var buf bytes.Buffer
	if err := util.WriteUShort(&buf, uint16(n.sqType)); err != nil {
		return nil, util.Wrap("encode_nfetch", util.KindIO, "failed to write message type", err)
	}
	if err := util.WriteUInt(&buf, n.BufferSize); err != nil {
		return nil, util.Wrap("encode_nfetch", util.KindIO, "failed to write buffer size", err)
	}
	if err := util.WriteUShort(&buf, 0); err != nil {
		return nil, util.Wrap("encode_nfetch", util.KindIO, "failed to write padding", err)
	}
	return buf.Bytes(), nil
}

func (n *nfetchMessage) PacketAttributes() (string, []protocol.PacketAttribute) {
	return n.sqType.String(), []protocol.PacketAttribute{
		{
			Key:   "TupleBufferSize",
			Value: n.BufferSize,
		},
		{
			Key:   "FetchArraySize",
			Value: n.FetchArrSize,
		},
	}
}
