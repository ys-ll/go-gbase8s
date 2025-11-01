package bidir

import (
	"bytes"
	"fmt"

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
	internal.WriteUShort(&buf, uint16(p.sqType))
	internal.WritePadLenBlkStr(&buf, string(constants.SendProto))
	return buf.Bytes()
}

func (p *protocols) DecodeMsg(conn internal.Transport) (string, error) {
	resp, err := p.DecodeStandResp(conn)
	if err != nil {
		return "", err
	}
	if resp.SqType != p.sqType {
		return "", fmt.Errorf("unexpected sqType: got %s(%d), want %s(%d)",
			internal.GetSqTypeName(uint16(resp.SqType)), resp.SqType,
			internal.GetSqTypeName(uint16(p.sqType)), p.sqType)
	}
	return resp.Data, nil
}
