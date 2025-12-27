package parser

import (
	"encoding/binary"
	"fmt"
	"unsafe"
)

const (
	VR_ALLOC = 0x0001 // GBasedbt 库进行分配
	VR_NULL  = 0x0002 // 变长二进制变量为 NULL
)

type Varlena struct {
	VlFlags int16  // 标识位 0x0001 - VR_ALLOC, 0x0002 - VR_NULL
	VlLen   int32  // data的大小
	VlOlen  int32  // 实际分配大小
	VlDat   []byte // 存储二进制救援的缓冲区data
}

type TypeID struct {
	TIType  int16 // 从 sqltypes.h 来的类型
	TISpare int16 // 预留字段
	Tixid   int32 // 扩展类型 ID
}

type IfxInt8 struct {
	Data [2]uint32 // 2 个 uint4（在 Go 中用 uint32 表示）
	Sign int16     // 符号：0 = NULL，1 = 正数，-1 = 负数
	_pad int16     // 填充字段，确保4字节对齐
}

var int8Negone = IfxInt8{Data: [2]uint32{1, 0}, Sign: -1}

type LoUDSpec struct {
	CsCreateFlags    int32     // 标志位
	CsOpenlags       int32     // 扩展标志位
	EstimatedNbytes  IfxInt8   // 估计的字节数
	SizeLimit        IfxInt8   // 大小限制
	ExtentSizeKbytes int32     // 扩展大小(KB)
	Sbspace          [128]byte // 存储空间名称
}

// IfxLoColSpec 列规格
type LoColSpec struct {
	FragmentLen    int32     // 片段长度
	Fragment       [128]byte // 片段数据
	DbspaceNameLen int32     // 数据库空间名称长度
	DbspaceName    [128]byte // 数据库空间名称
	ColNameLen     int32     // 列名长度
	ColName        [128]byte // 列名
	ColType        TypeID    // 列类型
	CreatTabid     int32     // 创建表ID
	CreatColid     int32     // 创建列ID
	CreatFlags     int32     // 创建标志
	CreatFlags1    int32     // 扩展创建标志
	OpenFlags      int32     // 打开标志
	OpenFlags1     int32     // 扩展打开标志
}

type LoCreateSpec struct {
	CsMagic uint32    // 魔数，用于验证结构完整性
	CsUD    LoUDSpec  // 用户定义部分
	CsCol   LoColSpec // 列定义部分
}

func NewCreateLoSpec() *LoCreateSpec {
	return &LoCreateSpec{
		// CsMagic: 0xdadafeed,
		CsMagic: 0xedfedada,
		CsUD: LoUDSpec{
			CsOpenlags:       0x00000100, // 创建时候 0x10000
			EstimatedNbytes:  int8Negone, // 未指定估计大小
			SizeLimit:        int8Negone, // 无大小限制
			ExtentSizeKbytes: -1,         // 未指定扩展大小
		},
		CsCol: LoColSpec{
			CreatTabid: -1, // 未指定表ID
			CreatColid: -1, // 未指定列ID
		},
	}
}

func (s *LoCreateSpec) ToBytes() ([]byte, error) {
	size := int(unsafe.Sizeof(*s))
	if size != 596 {
		return nil, fmt.Errorf("struct size is %d, expected 596", size)
	}
	buf := make([]byte, size)
	// 手动按字段写入（确保跨平台一致）
	offset := 0

	// CsMagic
	binary.BigEndian.PutUint32(buf[offset:], uint32(s.CsMagic))
	offset += 4

	// CsUD.CsCreateFlags
	binary.BigEndian.PutUint32(buf[offset:], uint32(s.CsUD.CsCreateFlags))
	offset += 4
	binary.BigEndian.PutUint32(buf[offset:], uint32(s.CsUD.CsOpenlags))
	offset += 4

	// EstimatedNbytes
	binary.LittleEndian.PutUint32(buf[offset:], s.CsUD.EstimatedNbytes.Data[0])
	offset += 4
	binary.LittleEndian.PutUint32(buf[offset:], s.CsUD.EstimatedNbytes.Data[1])
	offset += 4
	binary.BigEndian.PutUint16(buf[offset:], uint16(s.CsUD.EstimatedNbytes.Sign))
	offset += 2
	binary.BigEndian.PutUint16(buf[offset:], uint16(s.CsUD.EstimatedNbytes._pad))
	offset += 2

	// SizeLimit
	binary.LittleEndian.PutUint32(buf[offset:], s.CsUD.SizeLimit.Data[0])
	offset += 4
	binary.LittleEndian.PutUint32(buf[offset:], s.CsUD.SizeLimit.Data[1])
	offset += 4
	binary.BigEndian.PutUint16(buf[offset:], uint16(s.CsUD.SizeLimit.Sign))
	offset += 2
	binary.BigEndian.PutUint16(buf[offset:], uint16(s.CsUD.SizeLimit._pad))
	offset += 2

	// ExtentSizeKbytes
	binary.BigEndian.PutUint32(buf[offset:], uint32(s.CsUD.ExtentSizeKbytes))
	offset += 4

	// Sbspace[128]
	copy(buf[offset:], s.CsUD.Sbspace[:])
	offset += 128

	// === CsCol ===
	binary.BigEndian.PutUint32(buf[offset:], uint32(s.CsCol.FragmentLen))
	offset += 4
	copy(buf[offset:], s.CsCol.Fragment[:])
	offset += 128

	binary.BigEndian.PutUint32(buf[offset:], uint32(s.CsCol.DbspaceNameLen))
	offset += 4
	copy(buf[offset:], s.CsCol.DbspaceName[:])
	offset += 128

	binary.BigEndian.PutUint32(buf[offset:], uint32(s.CsCol.ColNameLen))
	offset += 4
	copy(buf[offset:], s.CsCol.ColName[:])
	offset += 128

	// ColType
	binary.BigEndian.PutUint16(buf[offset:], uint16(s.CsCol.ColType.TIType))
	offset += 2
	binary.BigEndian.PutUint16(buf[offset:], uint16(s.CsCol.ColType.TISpare))
	offset += 2
	binary.BigEndian.PutUint32(buf[offset:], uint32(s.CsCol.ColType.Tixid))
	offset += 4

	// Remaining int32 fields
	fields := []int32{
		s.CsCol.CreatTabid,
		s.CsCol.CreatColid,
		s.CsCol.CreatFlags,
		s.CsCol.CreatFlags1,
		s.CsCol.OpenFlags,
		s.CsCol.OpenFlags1,
	}
	for _, v := range fields {
		binary.BigEndian.PutUint32(buf[offset:], uint32(v))
		offset += 4
	}

	if offset != 596 {
		return nil, fmt.Errorf("serialization wrote %d bytes, expected 596", offset)
	}

	return buf, nil
}
