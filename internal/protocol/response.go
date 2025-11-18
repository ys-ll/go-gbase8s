package protocol

import (
	"fmt"

	"github.com/maktub/go-gbase8s/internal/constants"
)

type StandardResponse struct {
	SqType constants.ProtocolType
	Len    uint16
	Data   string
}

type CostResponse struct {
	SqType constants.ProtocolType
	Rows   uint32
	RowIO  uint32
}

type XactstatResponse struct {
	SqType   constants.ProtocolType
	Event    uint16
	NewLevel uint16
	OldLevel uint16
}

type DoneResponse struct {
	SqType      constants.ProtocolType
	WarningCode uint16
	Rows        uint32
	RowID       uint32
	SerialID    uint32
}

type InsertDoneResponse struct {
	SqType      constants.ProtocolType
	Sid         uint16
	SerialID    uint32
	RefSerialID uint32
}

type ErrorResponse struct {
	SqType   constants.ProtocolType
	ErrCode  int16
	ISAMCode int16
	Offset   uint32
	ErrLen   uint16
	ErrMsg   string
}

func (e *ErrorResponse) String() string {
	return fmt.Sprintf("ErrorResponse{ErrCode: %d,  ErrMsg: %q}", e.ErrCode, e.ErrMsg)
}

type DescResponse struct {
	SqType    constants.ProtocolType
	StmtType  uint16
	StmtID    uint16
	ECost     uint32
	TupleSize uint32
	Output    uint16
	TableSize uint32
	BindNum   uint16
	Fields    []DescFieldInfo
}

type TupleResponse struct {
	SqType     constants.ProtocolType
	WarnCode   uint16
	TupleLen   uint32
	FieldsData []byte
}

type DescFieldInfo struct {
	Idx     uint32
	Offset  uint32
	Type    uint16
	Len     uint32
	ExtInfo DescExtInfo
	Name    string
}

type DescExtInfo struct {
	ExtID         uint32
	OwnerName     string
	ExtTypeName   string
	PassByRefFlag uint16
	Alignment     uint16
	SourceType    uint32
}

type IdescResponse struct {
	SqType   constants.ProtocolType
	FieldCnt uint16
	Fields   []IdescFieldInfo
}

type IdescFieldInfo struct {
	SqlType uint16
	Length  uint32
}
