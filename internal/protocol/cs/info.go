package cs

import (
	"bytes"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/util"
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
	if err := util.WriteUShort(&buf, uint16(i.sqType)); err != nil {
		return nil, util.Wrap("encode_info", util.KindIO,
			"failed to write message type", err, false, nil)
	}

	if err := util.WriteUShort(&buf, constants.INFO_ENV); err != nil {
		return nil, util.Wrap("encode_info", util.KindIO,
			"failed to write info env", err, false, nil)
	}

	if err := util.WriteUShort(&buf, 38); err != nil { //todo 临时写死 我看应该是 key 长度  +  val 长度（奇数需要转偶数）+ 结束的2 + 不知道为啥少4位 在加上4位00 00 00 00
		return nil, util.Wrap("encode_info", util.KindIO,
			"failed to write length", err, false, nil)
	}

	if err := util.WriteUShort(&buf, 12); err != nil { //todo 临时写死
		return nil, util.Wrap("encode_info", util.KindIO,
			"failed to write key length", err, false, nil)
	}

	if err := util.WriteUShort(&buf, 4); err != nil { //todo 临时写死
		return nil, util.Wrap("encode_info", util.KindIO,
			"failed to write value length", err, false, nil)
	}

	for k, v := range data {
		if err := util.WritePadLenBlkStr(&buf, k); err != nil {
			return nil, util.Wrap("encode_info", util.KindIO,
				"failed to write key", err, false, map[string]interface{}{
					"key": k,
				})
		}
		if err := util.WritePadLenBlkStr(&buf, v); err != nil {
			return nil, util.Wrap("encode_info", util.KindIO,
				"failed to write value", err, false, map[string]interface{}{
					"key":   k,
					"value": v,
				})
		}
	}

	if err := util.WriteUShort(&buf, 0); err != nil {
		return nil, util.Wrap("encode_info", util.KindIO,
			"failed to write end marker", err, false, nil)
	}

	if err := util.WriteUShort(&buf, 0); err != nil {
		return nil, util.Wrap("encode_info", util.KindIO,
			"failed to write final marker", err, false, nil)
	}
	return buf.Bytes(), nil
}

func (i *infoMessage) PacketAttributes() (string, []protocol.PacketAttribute) {
	return i.sqType.String(), []protocol.PacketAttribute{}
}
