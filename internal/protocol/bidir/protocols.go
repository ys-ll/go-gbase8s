package bidir

import (
	"bytes"
	"encoding/binary"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/util"
)

type protocols struct {
	sqType    constants.ProtocolType
	sendProto []byte
}

func NewProtocols() *protocols {
	return &protocols{
		sqType:    constants.SQ_PROTOCOLS,
		sendProto: constants.SendProto,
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

func (p *protocols) DecodeMsg(conn util.Transport) (*protocol.ProtocolsResponse, error) {
	header, err := conn.ReadN(2)
	if err != nil {
		return nil, util.Wrap("decode_standard_response", util.KindIO,
			"failed to read header (sqType + len)", err, false, nil)
	}
	strLen := binary.BigEndian.Uint16(header[0:2])

	const maxRespLen = 10 * 1024 * 1024 // 10MB
	if int(strLen) > maxRespLen {
		return nil, util.Newf("decode_standard_response", util.KindProtocol,
			"response length too large: %d", strLen)
	}

	data, err := conn.ReadN(int(strLen + 1))
	if err != nil {
		return nil, util.Wrap("decode_standard_response", util.KindIO,
			"failed to read response data", err, false, map[string]interface{}{
				"expected_length": strLen + 1,
			})
	}
	resp := &protocol.ProtocolsResponse{
		SqType: constants.SQ_PROTOCOLS,
		Len:    strLen,
		Data:   data,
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
