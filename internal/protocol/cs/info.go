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

type infoMessage struct {
	sqType constants.ProtocolType
}

func NewInfoMsg() *infoMessage {
	return &infoMessage{
		sqType: constants.SQ_INFO,
	}
}

func (i *infoMessage) EncodeMsg() ([]byte, error) {
	const encodeInfo = "encode_info"
	var buf bytes.Buffer
	data := map[string]string{
		"DBTEMP":      "/tmp",
		"SUBQCACHESZ": "10",
		// "SQLMODE":     "oracle",
	}
	if err := util.WriteUShort(&buf, uint16(i.sqType)); err != nil {
		return nil, util.Wrap(encodeInfo, util.KindIO, "failed to write message type", err)
	}

	if err := util.WriteUShort(&buf, constants.INFO_ENV); err != nil {
		return nil, util.Wrap(encodeInfo, util.KindIO, "failed to write info env", err)
	}

	if err := util.WriteUShort(&buf, 38); err != nil { //zyf 临时写 我看应该是 key 长度  +  val 长度（奇数需要转偶数）+ 结束的2 + 不知道为啥少4位 在加上4位00 00 00 00
		return nil, util.Wrap(encodeInfo, util.KindIO, "failed to write length", err)
	}

	if err := util.WriteUShort(&buf, 12); err != nil { //zyf 临时写
		return nil, util.Wrap(encodeInfo, util.KindIO, "failed to write key length", err)
	}

	if err := util.WriteUShort(&buf, 4); err != nil { //zyf 临时写
		return nil, util.Wrap(encodeInfo, util.KindIO, "failed to write value length", err)
	}

	for k, v := range data {
		if err := util.WritePadLenBlkStr(&buf, k); err != nil {
			return nil, util.Wrap(encodeInfo, util.KindIO, "failed to write key", err)
		}
		if err := util.WritePadLenBlkStr(&buf, v); err != nil {
			return nil, util.Wrap(encodeInfo, util.KindIO, "failed to write value", err)
		}
	}

	if err := util.WriteUShort(&buf, 0); err != nil {
		return nil, util.Wrap(encodeInfo, util.KindIO, "failed to write end marker", err)
	}

	if err := util.WriteUShort(&buf, 0); err != nil {
		return nil, util.Wrap(encodeInfo, util.KindIO, "failed to write final marker2", err)
	}
	return buf.Bytes(), nil
}

func (i *infoMessage) PacketAttributes() (string, []protocol.PacketAttribute) {
	return i.sqType.String(), []protocol.PacketAttribute{}
}
