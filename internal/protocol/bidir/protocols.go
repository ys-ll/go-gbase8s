package bidir

import (
	"bytes"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/protocol/base"
	"github.com/maktub/go-gbase8s/internal/util"
)

type protocols struct {
	sqType    constants.ProtocolType
	sendProto []byte
	base.BaseResponse
}

func NewProtocols() *protocols {
	return &protocols{
		sqType:       constants.SQ_PROTOCOLS,
		sendProto:    constants.SendProto,
		BaseResponse: base.BaseResponse{},
	}
}

func (p *protocols) EncodeMsg() ([]byte, error) {
	var buf bytes.Buffer
	if err := util.WriteUShort(&buf, uint16(p.sqType)); err != nil {
		return nil, util.Wrap("encode_protocols", util.KindIO,
			"failed to write protocol type", err, false, nil)
	}
	if err := util.WritePadLenBlkStr(&buf, string(p.sendProto)); err != nil {
		return nil, util.Wrap("encode_protocols", util.KindIO,
			"failed to write protocol data", err, false, nil)
	}
	return buf.Bytes(), nil
}

func (p *protocols) DecodeMsg(conn util.Transport) (*protocol.StandardResponse, error) {
	resp, err := p.DecodeStandResp(conn)
	if err != nil {
		return resp, util.Wrap("decode_protocols", util.KindProtocol,
			"failed to decode standard response", err, false, nil)
	}
	if resp.SqType != p.sqType {
		return resp, util.Newf("decode_protocols", util.KindProtocol,
			"unexpected sqType: got %s(%d), want %s(%d)",
			constants.GetSqTypeName(uint16(resp.SqType)), resp.SqType,
			constants.GetSqTypeName(uint16(p.sqType)), p.sqType)
	}
	return resp, nil
}

func (p *protocols) PacketAttributes() (string, []protocol.PacketAttribute) {
	return p.sqType.String(), []protocol.PacketAttribute{
		{
			Key:   "SendProtocol",
			Value: p.sendProto,
		},
	}
}
