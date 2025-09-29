package bidir

import (
	"bytes"
	"errors"

	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol/base"
)

type protocols struct {
	sqType constants.ProtocolType
	base.BaseResponse
}

func NewProtocols() *protocols {
	return &protocols{
		sqType:       constants.SQ_PROTOCOLS,
		BaseResponse: base.BaseResponse{},
	}
}

func (p *protocols) EncodeMsg() []byte {
	var buf bytes.Buffer
	data := append(constants.SendProto, 0x00) // 默认9位 补0
	internal.WriteShort(&buf, uint16(p.sqType))
	internal.WriteShort(&buf, uint16(len(data)))
	internal.WriteBytes(&buf, data)
	return buf.Bytes()
}

func (p *protocols) DecodeMsg(conn internal.Transport) (data string, err error) {
	resp, err := p.DecodeStandResp(conn)
	if err != nil {
		return
	}

	if resp.SqType != p.sqType {
		err = errors.New("x")
		return
	}
	data = resp.Data
	return
}
