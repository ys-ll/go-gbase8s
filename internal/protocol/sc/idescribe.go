package sc

import (
	"encoding/binary"
	"fmt"

	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
)

type idescribeResponse struct {
	sqType constants.ProtocolType
}

func NewIdescribeResp() *idescribeResponse {
	return &idescribeResponse{
		sqType: constants.SQ_IDESCRIBE,
	}
}

func (d *idescribeResponse) DecodeMsg(conn internal.Transport) (resp *protocol.IdescResponse, err error) {
	resp = new(protocol.IdescResponse)
	sqType, err := conn.ReadN(2)
	if err != nil {
		return nil, fmt.Errorf("idescribe response: failed to read sqType: %w", err)
	}
	fieldCnt, err := conn.ReadN(2)
	if err != nil {
		return nil, fmt.Errorf("idescribe response: failed to read field count: %w", err)
	}

	resp.SqType = constants.ProtocolType(binary.BigEndian.Uint16(sqType))
	resp.FieldCnt = binary.BigEndian.Uint16(fieldCnt)

	if resp.FieldCnt > 0 {
		resField := []protocol.IdescFieldInfo{}
		for i := 0; i < int(resp.FieldCnt); i++ {
			fieldType, err := conn.ReadN(2)
			if err != nil {
				return nil, fmt.Errorf("describe response: failed to read field type: %w", err)
			}
			fieldLength, err := conn.ReadN(4)
			if err != nil {
				return nil, fmt.Errorf("describe response: failed to read field len: %w", err)
			}
			resField = append(resField, protocol.IdescFieldInfo{
				Length:  binary.BigEndian.Uint32(fieldLength),
				SqlType: binary.BigEndian.Uint16(fieldType),
			})
		}
		resp.Fields = resField
	}
	return
}
