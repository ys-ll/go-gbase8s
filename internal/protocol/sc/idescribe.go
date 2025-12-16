// idescribe.go
package sc

import (
	"encoding/binary"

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
		return nil, util.Wrap("decode_idescribe", util.KindIO,
			"failed to read idescribe response header", err, false, nil)
	}
	fieldCnt := binary.BigEndian.Uint16(headerBuf[2:4])

	if fieldCnt > MaxFieldCount {
		return nil, util.Newf("decode_idescribe", util.KindProtocol,
			"field count too large: %d (max allowed: %d)", fieldCnt, MaxFieldCount)
	}

	resp := &protocol.IdescResponse{
		SqType:   constants.ProtocolType(binary.BigEndian.Uint16(headerBuf[0:2])),
		FieldCnt: fieldCnt,
	}

	if resp.FieldCnt > 0 {
		resp.Fields = make([]protocol.IdescField, resp.FieldCnt)
		for i := 0; i < int(resp.FieldCnt); i++ {
			//conn.ReadN(1) // todo. 新版本协议bug //  00 7d   00 01    00 00 0d   00 00   00 80
			fieldsBuf, err := conn.ReadN(2)
			if err != nil {
				return nil, util.Wrap("decode_idescribe", util.KindIO,
					"failed to read field data", err, false, map[string]interface{}{
						"field_index": i,
						"field_count": resp.FieldCnt,
					})
			}
			resp.Fields[i] = protocol.IdescField{
				SqlType: binary.BigEndian.Uint16(fieldsBuf),
			}

			if !constants.IsSimpleType(int(resp.Fields[i].SqlType)) {
				ext, err := getTypeExtInfo(conn, i)
				if err != nil {
					return nil, util.Wrap("decode_idescribe", util.KindInternal,
						"failed to get extType info", err, false, map[string]interface{}{
							"field_index": i,
						})
				}
				resp.Fields[i].ExtInfo = ext
			}

			lenBuf, err := conn.ReadN(4)
			if err != nil {
				return nil, util.Wrap("decode_idescribe", util.KindIO,
					"failed to read field length", err, false, map[string]interface{}{
						"field_index": i,
					})
			}
			resp.Fields[i].Length = binary.BigEndian.Uint32(lenBuf)
		}
	}
	return resp, nil
}
