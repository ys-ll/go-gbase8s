package sc

import (
	"encoding/binary"
	"fmt"

	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
)

type tupleResponse struct {
	sqType constants.ProtocolType
}

func NewTupleResp() *tupleResponse {
	return &tupleResponse{
		sqType: constants.SQ_TUPLE,
	}
}

func (t *tupleResponse) DecodeMsg(conn internal.Transport) ([]*protocol.TupleResponse, error) {
	data := make([]*protocol.TupleResponse, 0)
	for {
		sqTypeBytes, err := conn.PeekN(2)
		if err != nil {
			return nil, fmt.Errorf("failed to peek protocol type: %w", err)
		}
		sqtype := constants.ProtocolType(binary.BigEndian.Uint16(sqTypeBytes))
		if sqtype != constants.SQ_TUPLE {
			break
		}

		headerBuf, err := conn.ReadN(8)
		if err != nil {
			return nil, fmt.Errorf("tuple response: failed to read header: %w", err)
		}
		resp := &protocol.TupleResponse{
			SqType:   constants.ProtocolType(binary.BigEndian.Uint16(headerBuf[0:2])),
			WarnCode: binary.BigEndian.Uint16(headerBuf[2:4]),
			TupleLen: binary.BigEndian.Uint32(headerBuf[4:8]),
		}

		paddedLen := resp.TupleLen
		if resp.TupleLen%2 != 0 {
			paddedLen++ // 保持 2 字节对齐
		}
		fieldsData, err := conn.ReadN(int(paddedLen))
		if err != nil {
			return nil, fmt.Errorf("describe response: failed to read fields description: %w", err)
		}
		resp.FieldsData = fieldsData[:resp.TupleLen]
		data = append(data, resp)
	}

	return data, nil
}
