package sc

import (
	"encoding/binary"
	"fmt"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/util"
)

type describeResponse struct {
	sqType constants.ProtocolType
}

func NewDescribeResp() *describeResponse {
	return &describeResponse{
		sqType: constants.SQ_DESCRIBE,
	}
}

func (d *describeResponse) DecodeMsg(conn util.Transport) (*protocol.DescResponse, error) {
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

func getPrintFields(conn util.Transport, fieldCnt uint16, nameTotal uint32) ([]protocol.DescFieldInfo, error) {
	if fieldCnt == 0 {
		return []protocol.DescFieldInfo{}, nil
	}

	resField := make([]protocol.DescFieldInfo, fieldCnt)
	for i := 0; i < int(fieldCnt); i++ {
		// 计算字段描述数据总长度: 每个字段包含 fieldIdx(4) + fieldOffset(4) + fieldType(2) + (extended) + fieldLen(4)
		fieldsDescBuf, err := conn.ReadN(10)
		if err != nil {
			return nil, fmt.Errorf("describe response: failed to read fields description: %w", err)
		}
		resField[i] = protocol.DescFieldInfo{
			Idx:    binary.BigEndian.Uint32(fieldsDescBuf[0:4]),
			Offset: binary.BigEndian.Uint32(fieldsDescBuf[4:8]),
			Type:   binary.BigEndian.Uint16(fieldsDescBuf[8:10]),
		}

		if !constants.IsSimpleType(int(resField[i].Type)) {
			// 复杂类型，举例：扩展ID(4) + ownerNameLen(2) + ownerName + extTypeNameLen(2) + extTypeName + ... + Len(4)
			extIDBuf, err := conn.ReadN(4) // 扩展ID
			if err != nil {
				return nil, fmt.Errorf("describe response: failed to read extID at index %d: %w", i, err)
			}
			extID := binary.BigEndian.Uint32(extIDBuf)

			ownerNameLenBuf, err := conn.ReadN(2) // Owner Name Length & Owner Name
			if err != nil {
				return nil, fmt.Errorf("describe response: failed to read ownerNameLen at index %d: %w", i, err)
			}
			ownerNameLen := binary.BigEndian.Uint16(ownerNameLenBuf)
			var ownerName string
			if ownerNameLen > 0 {
				orilen := ownerNameLen
				if ownerNameLen%2 != 0 {
					ownerNameLen++
				}
				ownerNameBuf, err := conn.ReadN(int(ownerNameLen))
				if err != nil {
					return nil, fmt.Errorf("describe response: failed to read ownerName at index %d: %w", i, err)
				}
				ownerName = string(ownerNameBuf[0:orilen])
			}

			extTypeNameLenBuf, err := conn.ReadN(2) // Extended Type Name Length & Extended Type Name
			if err != nil {
				return nil, fmt.Errorf("describe response: failed to read extTypeNameLen at index %d: %w", i, err)
			}
			extTypeNameLen := binary.BigEndian.Uint16(extTypeNameLenBuf)
			var extTypeName string
			if extTypeNameLen > 0 {
				orilen := extTypeNameLen
				if extTypeNameLen%2 != 0 {
					extTypeNameLen++
				}
				extTypeNameBuf, err := conn.ReadN(int(extTypeNameLen))
				if err != nil {
					return nil, fmt.Errorf("describe response: failed to read extTypeName at index %d: %w", i, err)
				}
				extTypeName = string(extTypeNameBuf[0:orilen])
			}

			passByRefFlagBuf, err := conn.ReadN(2) // Pass By Reference Flag
			if err != nil {
				return nil, fmt.Errorf("describe response: failed to read Pass By Reference Flag at index %d: %w", i, err)
			}
			passByRefFlag := binary.BigEndian.Uint16(passByRefFlagBuf)

			alignmentBuf, err := conn.ReadN(2) // Alignment
			if err != nil {
				return nil, fmt.Errorf("describe response: failed to read Alignment at index %d: %w", i, err)
			}
			alignment := binary.BigEndian.Uint16(alignmentBuf)

			sourceTypeBuf, err := conn.ReadN(4) // Source Type for Distinct Type
			if err != nil {
				return nil, fmt.Errorf("describe response: failed to read Source Type for Distinct Type at index %d: %w", i, err)
			}
			sourceType := binary.BigEndian.Uint32(sourceTypeBuf)

			resField[i].ExtInfo.ExtID = extID
			resField[i].ExtInfo.OwnerName = ownerName
			resField[i].ExtInfo.ExtTypeName = extTypeName
			resField[i].ExtInfo.PassByRefFlag = passByRefFlag
			resField[i].ExtInfo.Alignment = alignment
			resField[i].ExtInfo.SourceType = sourceType
		}

		lenBuf, err := conn.ReadN(4)
		if err != nil {
			return nil, fmt.Errorf("describe response: failed to read field name at index %d: %w", i, err)
		}
		resField[i].Len = binary.BigEndian.Uint32(lenBuf)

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
