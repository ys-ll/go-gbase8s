package sc

import (
	"encoding/binary"
	"fmt"

	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
)

type describeResponse struct {
	sqType constants.ProtocolType
}

func NewDescribeResp() *describeResponse {
	return &describeResponse{
		sqType: constants.SQ_DESCRIBE,
	}
}

func (d *describeResponse) DecodeMsg(conn internal.Transport) (*protocol.DescResponse, error) {
	// tupleSize 文档上不对吧 应该也是4猜对吧  32k
	// 一次性读取固定头部字段: sqType(2) + stmtType(2) + stmtID(2) + eCost(4) + tupleSize(4) + output(2) + tableSize(4) = 20字节
	headerBuf, err := conn.ReadN(20)
	if err != nil {
		return nil, fmt.Errorf("describe response: failed to read header: %w", err)
	}

	resp := &protocol.DescResponse{
		SqType:    constants.ProtocolType(binary.BigEndian.Uint16(headerBuf[0:2])),
		StmtType:  binary.BigEndian.Uint16(headerBuf[2:4]),
		StmtID:    binary.BigEndian.Uint16(headerBuf[4:6]),
		ECost:     binary.BigEndian.Uint32(headerBuf[6:10]),
		TupleSize: binary.BigEndian.Uint32(headerBuf[10:14]),
		Output:    binary.BigEndian.Uint16(headerBuf[14:16]),
		TableSize: binary.BigEndian.Uint32(headerBuf[16:20]),
	}

	if resp.Output > 0 {
		data, err := getPrintFields(conn, resp.Output, resp.TableSize)
		if err != nil {
			return nil, fmt.Errorf("describe response: failed to get print fields: %w", err)
		}
		resp.Fields = data
	}
	return resp, nil
}

func getPrintFields(conn internal.Transport, fieldCnt uint16, nameTotal uint32) ([]protocol.DescFieldInfo, error) {
	if fieldCnt == 0 {
		return []protocol.DescFieldInfo{}, nil
	}
	// 计算字段描述数据总长度: 每个字段包含 fieldIdx(4) + fieldOffset(4) + fieldType(2) + fieldLen(4) = 14字节
	fieldsDescLen := int(fieldCnt) * 14
	fieldsDescBuf, err := conn.ReadN(fieldsDescLen)
	if err != nil {
		return nil, fmt.Errorf("describe response: failed to read fields description: %w", err)
	}
	resField := make([]protocol.DescFieldInfo, fieldCnt)
	for i := 0; i < int(fieldCnt); i++ {
		offset := i * 14
		resField[i] = protocol.DescFieldInfo{
			Idx:    binary.BigEndian.Uint32(fieldsDescBuf[offset : offset+4]),
			Offset: binary.BigEndian.Uint32(fieldsDescBuf[offset+4 : offset+8]),
			Type:   binary.BigEndian.Uint16(fieldsDescBuf[offset+8 : offset+10]),
			Len:    binary.BigEndian.Uint32(fieldsDescBuf[offset+10 : offset+14]),
			Name:   "",
		}
	}

	offsetArr := make([]uint32, fieldCnt)
	if fieldCnt > 0 {
		var prvOffset uint32 = 0
		for i := 1; i < int(fieldCnt); i++ {
			currentOffset := resField[i].Idx
			offsetArr[i-1] = currentOffset - prvOffset
			prvOffset = currentOffset
		}
		if fieldCnt > 0 { // 最后一个字段的名称长度
			offsetArr[fieldCnt-1] = nameTotal - prvOffset
		}
	}
	for k, v := range offsetArr {
		fieldName, err := conn.ReadN(int(v))
		if err != nil {
			return nil, fmt.Errorf("describe response: failed to read field name at index %d: %w", k, err)
		}
		resField[k].Name = string(fieldName)
	}

	if nameTotal%2 != 0 {
		_, err := conn.ReadN(1)
		if err != nil {
			return nil, fmt.Errorf("describe response: failed to read padding byte: %w", err)
		}
	}
	return resField, nil
}
