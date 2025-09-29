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

func (d *describeResponse) DecodeMsg(conn internal.Transport) (resp *protocol.DescResponse, err error) {
	resp = new(protocol.DescResponse)
	sqType, err := conn.ReadN(2)
	if err != nil {
		return nil, fmt.Errorf("describe response: failed to read sqType: %w", err)
	}
	stmtType, err := conn.ReadN(2)
	if err != nil {
		return nil, fmt.Errorf("describe response: failed to read stmttype: %w", err)
	}
	stmtID, err := conn.ReadN(2)
	if err != nil {
		return nil, fmt.Errorf("describe response: failed to read stmtid: %w", err)
	}
	eCost, err := conn.ReadN(4)
	if err != nil {
		return nil, fmt.Errorf("describe response: failed to read ecost: %w", err)
	}
	tupleSize, err := conn.ReadN(4) // 文档上不对吧 应该也是4猜对吧  32k
	if err != nil {
		return nil, fmt.Errorf("describe response: failed to read tuple size: %w", err)
	}
	output, err := conn.ReadN(2)
	if err != nil {
		return nil, fmt.Errorf("describe response: failed to read output: %w", err)
	}
	tableSize, err := conn.ReadN(4)
	if err != nil {
		return nil, fmt.Errorf("describe response: failed to read table size: %w", err)
	}

	resp.SqType = constants.ProtocolType(binary.BigEndian.Uint16(sqType))
	resp.StmtType = binary.BigEndian.Uint16(stmtType)
	resp.StmtID = binary.BigEndian.Uint16(stmtID)
	resp.ECost = binary.BigEndian.Uint32(eCost)
	resp.TupleSize = binary.BigEndian.Uint32(tupleSize)
	resp.Output = binary.BigEndian.Uint16(output)
	resp.TableSize = binary.BigEndian.Uint32(tableSize)

	if resp.Output > 0 {
		data, err := getPrintFields(conn, resp.Output, resp.TableSize)
		if err != nil {
			return nil, err
		}
		resp.Fields = data
	}
	if resp.StmtType == constants.SQ_INSERT {
		_, err = NewInsertDoneResp().DecodeMsg(conn)
		if err != nil {
			return nil, err
		}
	}
	return
}

func getPrintFields(conn internal.Transport, fieldCnt uint16, nameTotal uint32) ([]protocol.DescFieldInfo, error) {
	var offsetArr []uint32
	resField := []protocol.DescFieldInfo{}
	var prvOffset uint32 = 0
	for i := 0; i < int(fieldCnt); i++ {
		fieldIdx, err := conn.ReadN(4)
		if err != nil {
			return nil, fmt.Errorf("describe response: failed to read field index: %w", err)
		}
		fieldOffset, err := conn.ReadN(4)
		if err != nil {
			return nil, fmt.Errorf("describe response: failed to read field offset: %w", err)
		}
		fieldType, err := conn.ReadN(2)
		if err != nil {
			return nil, fmt.Errorf("describe response: failed to read field type: %w", err)
		}
		fieldLen, err := conn.ReadN(4)
		if err != nil {
			return nil, fmt.Errorf("describe response: failed to read field len: %w", err)
		}
		resField = append(resField, protocol.DescFieldInfo{
			Idx:    binary.BigEndian.Uint32(fieldIdx),
			Offset: binary.BigEndian.Uint32(fieldOffset),
			Type:   binary.BigEndian.Uint16(fieldType),
			Len:    binary.BigEndian.Uint32(fieldLen),
			Name:   "",
		})
		if i >= 1 {
			fmt.Println(prvOffset, binary.BigEndian.Uint32(fieldIdx))
			offsetArr = append(offsetArr, binary.BigEndian.Uint32(fieldIdx)-prvOffset)
			prvOffset = binary.BigEndian.Uint32(fieldIdx)
		}
	}
	offsetArr = append(offsetArr, nameTotal-prvOffset)
	for k, v := range offsetArr {
		fieldName, err := conn.ReadN(uint16(v))
		if err != nil {
			return nil, fmt.Errorf("describe response: failed to read field name: %w", err)
		}
		resField[k].Name = string(fieldName)
	}
	if nameTotal%2 != 0 {
		conn.ReadN(1)
	}
	return resField, nil
}
