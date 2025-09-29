package cs

import (
	"bytes"

	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/constants"
)

type infoMessage struct {
	sqType constants.ProtocolType
}

func NewInfoMsg() *infoMessage {
	return &infoMessage{
		sqType: constants.SQ_INFO,
	}
}

func (i *infoMessage) EncodeMsg() []byte {
	var buf bytes.Buffer
	data := map[string]string{
		"DBTEMP":      "/tmp",
		"SUBQCACHESZ": "10",
		// "SQLMODE":     "oracle",
	}
	internal.WriteShort(&buf, uint16(i.sqType))
	internal.WriteShort(&buf, constants.INFO_ENV)
	internal.WriteShort(&buf, 38) //todo  临时写死   我看应该是 key 长度  +  val 长度（奇数需要转偶数）+ 结束的2 + 不知道为啥少4位 在加上4位00 00 00 00

	internal.WriteShort(&buf, 12) //todo  临时写死
	internal.WriteShort(&buf, 4)  //todo  临时写死
	for k, v := range data {
		payload, paylen := internal.PadStrToEvenBytes(k)
		internal.WriteShort(&buf, paylen)
		internal.WriteBytes(&buf, payload)

		payload, paylen = internal.PadStrToEvenBytes(v)
		internal.WriteShort(&buf, paylen)
		internal.WriteBytes(&buf, payload)
	}
	internal.WriteShort(&buf, 0)
	internal.WriteShort(&buf, 0)
	return buf.Bytes()
}
