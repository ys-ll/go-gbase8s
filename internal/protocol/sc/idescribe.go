package sc

import (
	"encoding/binary"
	"fmt"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/util"
)

// MaxFieldCount 最大字段数量限制，防止恶意数据导致内存溢出
const MaxFieldCount = 10000

type idescribeResponse struct {
	sqType constants.ProtocolType
}

func NewIdescribeResp() *idescribeResponse {
	return &idescribeResponse{
		sqType: constants.SQ_IDESCRIBE,
	}
}

func (d *idescribeResponse) DecodeMsg(conn util.Transport) (*protocol.IdescResponse, error) {
	// 先读取头部信息：sqType(2) + fieldCnt(2)
	headerBuf, err := conn.ReadN(4)
	if err != nil {
		return nil, fmt.Errorf("idescribe response: failed to read header: %w", err)
	}
	fieldCnt := binary.BigEndian.Uint16(headerBuf[2:4])

	if fieldCnt > MaxFieldCount {
		return nil, fmt.Errorf("idescribe response: field count too large: %d", fieldCnt)
	}

	resp := &protocol.IdescResponse{
		SqType:   constants.ProtocolType(binary.BigEndian.Uint16(headerBuf[0:2])),
		FieldCnt: fieldCnt,
	}

	if resp.FieldCnt > 0 {
		fieldsDataLen := int(resp.FieldCnt) * 6
		fieldsBuf, err := conn.ReadN(fieldsDataLen)
		if err != nil {
			return nil, fmt.Errorf("idescribe response: failed to read fields data: %w", err)
		}

		resp.Fields = make([]protocol.IdescFieldInfo, resp.FieldCnt)
		for i := 0; i < int(resp.FieldCnt); i++ {
			offset := i * 6
			resp.Fields[i] = protocol.IdescFieldInfo{
				SqlType: binary.BigEndian.Uint16(fieldsBuf[offset : offset+2]),
				Length:  binary.BigEndian.Uint32(fieldsBuf[offset+2 : offset+6]),
			}
		}
	}
	return resp, nil
}
