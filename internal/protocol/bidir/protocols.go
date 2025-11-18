package bidir

import (
	"bytes"
	"fmt"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol/base"
	"github.com/maktub/go-gbase8s/internal/util"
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
	util.WriteUShort(&buf, uint16(p.sqType))
	util.WritePadLenBlkStr(&buf, string(constants.SendProto))
	return buf.Bytes()
}

func (p *protocols) DecodeMsg(conn util.Transport) (string, error) {
	resp, err := p.DecodeStandResp(conn)
	if err != nil {
		return "", err
	}
	if resp.SqType != p.sqType {
		return "", fmt.Errorf("unexpected sqType: got %s(%d), want %s(%d)",
			constants.GetSqTypeName(uint16(resp.SqType)), resp.SqType,
			constants.GetSqTypeName(uint16(p.sqType)), p.sqType)
	}
	return resp.Data, nil
}
