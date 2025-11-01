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
	internal.WriteUShort(&buf, uint16(i.sqType))
	internal.WriteUShort(&buf, constants.INFO_ENV)
	internal.WriteUShort(&buf, 38) //todo  临时写死   我看应该是 key 长度  +  val 长度（奇数需要转偶数）+ 结束的2 + 不知道为啥少4位 在加上4位00 00 00 00

	internal.WriteUShort(&buf, 12) //todo  临时写死
	internal.WriteUShort(&buf, 4)  //todo  临时写死
	for k, v := range data {
		internal.WritePadLenBlkStr(&buf, k)
		internal.WritePadLenBlkStr(&buf, v)
	}
	internal.WriteUShort(&buf, 0)
	internal.WriteUShort(&buf, 0)
	return buf.Bytes()
}
