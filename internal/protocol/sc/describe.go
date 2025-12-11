package sc

import (
	"encoding/binary"
	"strings"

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
		return nil, util.Wrap("decode_describe", util.KindIO,
			"failed to read describe response header", err, false, nil)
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
			return nil, util.Wrap("decode_describe", util.KindIO,
				"failed to get print fields", err, false, map[string]interface{}{
					"output_count": resp.Output,
					"table_size":   resp.TableSize,
				})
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
			return nil, util.Wrap("get_print_fields", util.KindIO,
				"failed to read fields description", err, false, map[string]interface{}{
					"field_index": i,
					"field_count": fieldCnt,
				})
		}
		resField[i] = protocol.DescFieldInfo{
			Idx:    binary.BigEndian.Uint32(fieldsDescBuf[0:4]),
			Offset: binary.BigEndian.Uint32(fieldsDescBuf[4:8]),
			Type:   binary.BigEndian.Uint16(fieldsDescBuf[8:10]),
		}

		if !constants.IsSimpleType(int(resField[i].Type)) {
			ext, err := getTypeExtInfo(conn, i)
			if err != nil {
				return nil, util.Wrap("get_print_fields", util.KindIO,
					"failed to get extType info", err, false, map[string]interface{}{
						"field_index": i,
					})
			}
			resField[i].ExtInfo = ext
		}

		lenBuf, err := conn.ReadN(4)
		if err != nil {
			return nil, util.Wrap("get_print_fields", util.KindIO,
				"failed to read field length", err, false, map[string]interface{}{
					"field_index": i,
				})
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
			return nil, util.Wrap("get_print_fields", util.KindIO,
				"failed to read field name", err, false, map[string]interface{}{
					"field_index": k,
					"name_length": v,
				})
		}
		resField[k].Name = strings.TrimRight(string(fieldName), "\x00")
	}

	if nameTotal%2 != 0 {
		_, err := conn.ReadN(1)
		if err != nil {
			return nil, util.Wrap("get_print_fields", util.KindIO,
				"failed to read padding byte", err, false, nil)
		}
	}
	return resField, nil
}

func getTypeExtInfo(conn util.Transport, i int) (protocol.DescExtInfo, error) {
	var result protocol.DescExtInfo
	// 复杂类型，举例：扩展ID(4) + ownerNameLen(2) + ownerName + extTypeNameLen(2) + extTypeName + ... + Len(4)
	extIDBuf, err := conn.ReadN(4) // 扩展ID
	if err != nil {
		return result, util.Wrap("get_type_ext_info", util.KindIO,
			"failed to read extID", err, false, map[string]interface{}{
				"field_index": i,
			})
	}
	extID := binary.BigEndian.Uint32(extIDBuf)

	ownerNameLenBuf, err := conn.ReadN(2) // Owner Name Length & Owner Name
	if err != nil {
		return result, util.Wrap("get_type_ext_info", util.KindIO,
			"failed to read ownerNameLen", err, false, map[string]interface{}{
				"field_index": i,
			})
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
			return result, util.Wrap("get_type_ext_info", util.KindIO,
				"failed to read ownerName", err, false, map[string]interface{}{
					"field_index": i,
					"name_length": ownerNameLen,
				})
		}
		ownerName = string(ownerNameBuf[0:orilen])
	}

	extTypeNameLenBuf, err := conn.ReadN(2) // Extended Type Name Length & Extended Type Name
	if err != nil {
		return result, util.Wrap("get_type_ext_info", util.KindIO,
			"failed to read extTypeNameLen", err, false, map[string]interface{}{
				"field_index": i,
			})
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
			return result, util.Wrap("get_type_ext_info", util.KindIO,
				"failed to read extTypeName", err, false, map[string]interface{}{
					"field_index": i,
					"name_length": extTypeNameLen,
				})
		}
		extTypeName = string(extTypeNameBuf[0:orilen])
	}

	passByRefFlagBuf, err := conn.ReadN(2) // Pass By Reference Flag
	if err != nil {
		return result, util.Wrap("get_type_ext_info", util.KindIO,
			"failed to read Pass By Reference Flag", err, false, map[string]interface{}{
				"field_index": i,
			})
	}
	passByRefFlag := binary.BigEndian.Uint16(passByRefFlagBuf)

	alignmentBuf, err := conn.ReadN(2) // Alignment
	if err != nil {
		return result, util.Wrap("get_type_ext_info", util.KindIO,
			"failed to read Alignment", err, false, map[string]interface{}{
				"field_index": i,
			})
	}
	alignment := binary.BigEndian.Uint16(alignmentBuf)

	sourceTypeBuf, err := conn.ReadN(4) // Source Type for Distinct Type
	if err != nil {
		return result, util.Wrap("get_type_ext_info", util.KindIO,
			"failed to read Source Type for Distinct Type", err, false, map[string]interface{}{
				"field_index": i,
			})
	}
	sourceType := binary.BigEndian.Uint32(sourceTypeBuf)

	result = protocol.DescExtInfo{
		ExtID:         extID,
		OwnerName:     ownerName,
		ExtTypeName:   extTypeName,
		PassByRefFlag: passByRefFlag,
		Alignment:     alignment,
		SourceType:    sourceType,
	}
	return result, nil
}
