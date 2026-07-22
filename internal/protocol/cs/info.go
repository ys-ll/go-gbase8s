// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package cs

import (
	"bytes"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
	"gitee.com/GBase8s/go-gbase8s/internal/transport"
	"gitee.com/GBase8s/go-gbase8s/internal/util"
)

type infoMessage struct {
	sqType constants.ProtocolType
}

func NewInfoMsg() *infoMessage {
	return &infoMessage{
		sqType: constants.SQ_INFO,
	}
}

func (i *infoMessage) EncodeMsg() ([]byte, error) {
	var buf bytes.Buffer
	data := map[string]string{
		"DBTEMP":      "/tmp",
		"SUBQCACHESZ": "10",
		// "SQLMODE":     "oracle",
	}
	op := util.Op("encode_info")
	if err := transport.WriteUShort(&buf, uint16(i.sqType)); err != nil {
		return nil, op.Wrap(util.KindIO, "failed to write message type", err)
	}

	if err := transport.WriteUShort(&buf, constants.INFO_ENV); err != nil {
		return nil, op.Wrap(util.KindIO, "failed to write info env", err)
	}

	//zyf 临时写 我看应该是 key 长度  +  val 长度（奇数需要转偶数）+ 结束的2 + 不知道为啥少4位 在加上4位00 00 00 00
	if err := transport.WriteUShort(&buf, 38); err != nil {
		return nil, op.Wrap(util.KindIO, "failed to write length", err)
	}
	//zyf 临时写
	if err := transport.WriteUShort(&buf, 12); err != nil {
		return nil, op.Wrap(util.KindIO, "failed to write key length", err)
	}
	//zyf 临时写
	if err := transport.WriteUShort(&buf, 4); err != nil {
		return nil, op.Wrap(util.KindIO, "failed to write value length", err)
	}

	for k, v := range data {
		if err := transport.WritePadLenBlkStr(&buf, k); err != nil {
			return nil, op.Wrap(util.KindIO, "failed to write key", err)
		}
		if err := transport.WritePadLenBlkStr(&buf, v); err != nil {
			return nil, op.Wrap(util.KindIO, "failed to write value", err)
		}
	}

	if err := transport.WriteUShort(&buf, 0); err != nil {
		return nil, op.Wrap(util.KindIO, "failed to write end marker", err)
	}

	if err := transport.WriteUShort(&buf, 0); err != nil {
		return nil, op.Wrap(util.KindIO, "failed to write final marker2", err)
	}
	return buf.Bytes(), nil
}

func (i *infoMessage) PacketAttributes() (string, []transport.PacketAttribute) {
	return i.sqType.String(), []transport.PacketAttribute{}
}
