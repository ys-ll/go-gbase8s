package sc

import (
	"encoding/binary"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/util"
)

type insertDoneResponse struct {
}

func NewInsertDoneResp() *insertDoneResponse {
	return &insertDoneResponse{}
}

func (d *insertDoneResponse) DecodeMsg(conn util.Transport) (*protocol.InsertDoneResponse, error) {
	// 一次性读取所有字段：sqType(2) + sid(2) + serialID(8) + refSerialID(8)
	buf, err := conn.ReadN(20)
	if err != nil {
		return nil, util.Wrap("decode_insert_done", util.KindIO,
			"failed to read insert done response data", err, false, nil)
	}
	resp := &protocol.InsertDoneResponse{
		SqType:      constants.ProtocolType(binary.BigEndian.Uint16(buf[0:2])),
		Sid:         binary.BigEndian.Uint16(buf[2:4]),
		SerialID:    binary.BigEndian.Uint64(buf[4:12]),
		RefSerialID: binary.BigEndian.Uint64(buf[12:20]),
	}
	return resp, nil
}
