// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package cs

import (
	"bytes"
	"fmt"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/util"
)

type bbindMessage struct {
	sqType   constants.ProtocolType
	idesc    *protocol.IdescResponse
	bbindCnt uint16
	args     []any
	blobIdx  []int
}

func NewBBindMsg(args []any, idesc *protocol.IdescResponse) *bbindMessage {
	return &bbindMessage{
		sqType: constants.SQ_BBIND,
		idesc:  idesc,
		args:   args,
	}
}

func (b *bbindMessage) EncodeMsg() ([]byte, error) {
	var blobdata []string
	for i, field := range b.idesc.Fields {
		var sqtype int
		sqtype = constants.UdtConv(int(field.SqlType), field.ExtInfo.ExtID)
		if sqtype == int(field.SqlType) {
			sqtype = constants.MASKNONULL(int(field.SqlType))
		}
		if (sqtype == constants.SQLBYTES || sqtype == constants.SQLTEXT) && b.args[i] != nil {
			b.bbindCnt++
			blobdata = append(blobdata, util.ToString(b.args[i]))
			b.blobIdx = append(b.blobIdx, i)
		}
	}

	if b.bbindCnt == 0 {
		return nil, nil
	}

	var buf bytes.Buffer
	if err := util.WriteUShort(&buf, uint16(b.sqType)); err != nil {
		return nil, util.Wrap("encode_bbind", util.KindIO, "failed to write message type", err)
	}
	if err := util.WriteUShort(&buf, uint16(b.bbindCnt)); err != nil {
		return nil, util.Wrap("encode_bbind", util.KindIO, "failed to write parameter len", err)
	}

	if b.bbindCnt > 0 {
		for _, bdata := range blobdata {
			res, err := NewBlobMsg(bdata).EncodeMsg()
			if err != nil {
				return nil, util.Wrap("encode_bind", util.KindInternal,
					"failed to encode parameter values", err)
			}
			util.WriteBytes(&buf, res)
		}
	}
	return buf.Bytes(), nil
}

func (b *bbindMessage) PacketAttributes() (string, []protocol.PacketAttribute) {
	if b.bbindCnt != 0 {
		var fieldAttrs []protocol.PacketAttribute
		for i, v := range b.blobIdx {
			val := util.ToString(b.args[v])
			fieldAttrs = append(fieldAttrs, protocol.PacketAttribute{
				Key:   fmt.Sprintf("%d) Field DataStat", i),
				Value: fmt.Sprintf("<%d bytes of BLOB DATA> %d batch", len(util.ToString(val)), len(util.ToString(val))/BLOB_BUF_SIZE+1),
			})
		}
		return b.sqType.String(), []protocol.PacketAttribute{
			{Key: "BlobFieldCnt", Value: b.bbindCnt},
			{Key: "# SQ_BLOB", Value: fieldAttrs},
		}
	}
	return b.sqType.String(), []protocol.PacketAttribute{
		{Key: "IsSend", Value: "NO"},
	}
}
