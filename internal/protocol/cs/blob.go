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

type blobMessage struct {
	sqType constants.ProtocolType
	data   string
}

func NewBlobMsg(data string) *blobMessage {
	return &blobMessage{
		sqType: constants.SQ_BLOB,
		data:   data,
	}
}

const BLOB_BUF_SIZE = 1024 - 4

func (b *blobMessage) EncodeMsg() ([]byte, error) {
	var buf bytes.Buffer

	// 分块写入数据
	data := b.data
	for len(data) > 0 {
		chunkSize := len(data) // 计算当前块大小
		if chunkSize > BLOB_BUF_SIZE {
			chunkSize = BLOB_BUF_SIZE
		}
		chunk := data[:chunkSize]
		data = data[chunkSize:]
		// Step 1: 写入消息类型
		if err := util.WriteUShort(&buf, uint16(b.sqType)); err != nil {
			return nil, util.Wrap("encode_blob", util.KindIO, "failed to write message type", err)
		}

		// Step 2: 写入当前数据块（带长度前缀）
		if err := util.WritePadLenBlkStr(&buf, chunk); err != nil {
			return nil, util.Wrap("encode_blob", util.KindIO, "failed to write blob chunk", err)
		}
	}

	// Step 3: 发送结束标记 —— 零长度的 blob 块
	if err := util.WriteUShort(&buf, uint16(b.sqType)); err != nil {
		return nil, util.Wrap("encode_blob", util.KindIO, "failed to write end marker type", err)
	}
	if err := util.WriteUShort(&buf, 0); err != nil {
		return nil, util.Wrap("encode_blob", util.KindIO, "failed to write end marker length", err)
	}

	return buf.Bytes(), nil
}

func (b *blobMessage) PacketAttributes() (string, []protocol.PacketAttribute) {
	return b.sqType.String(), []protocol.PacketAttribute{
		{Key: "DataStat", Value: fmt.Sprintf("<%d bytes of BLOB DATA> %d batch", len(b.data), len(b.data)/BLOB_BUF_SIZE+1)},
	}
}
