// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package typeconv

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

type GbsInt8 struct {
	Data [2]uint32 // 2 个 uint4（在 Go 中用 uint32 表示）
	Sign int16     // 符号：0 = NULL，1 = 正数，-1 = 负数
	_pad int16     // 填充字段，确保4字节对齐
}

var int8Negone = GbsInt8{Data: [2]uint32{1, 0}, Sign: -1}

type LoUDSpec struct {
	CsCreateFlags    int32     // 标志位
	CsOpenlags       int32     // 扩展标志位
	EstimatedNbytes  GbsInt8   // 估计的字节数
	SizeLimit        GbsInt8   // 大小限制
	ExtentSizeKbytes int32     // 扩展大小(KB)
	Sbspace          [128]byte // 存储空间名称
}

// GbsLoColSpec 列规格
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

// --------------------------------

func (ls *LoStat) ToBytes() ([]byte, error) {
	size := int(unsafe.Sizeof(*ls))
	buf := make([]byte, size)

	// 手动按字段写入（确保跨平台一致）
	offset := 0

	// ls_magic
	binary.BigEndian.PutUint32(buf[offset:], uint32(ls.ls_magic))
	offset += 4

	// ls_size (GbsInt8)
	binary.LittleEndian.PutUint32(buf[offset:], ls.ls_size.Data[0])
	offset += 4
	binary.LittleEndian.PutUint32(buf[offset:], ls.ls_size.Data[1])
	offset += 4
	binary.BigEndian.PutUint16(buf[offset:], uint16(ls.ls_size.Sign))
	offset += 2
	binary.BigEndian.PutUint16(buf[offset:], uint16(ls.ls_size._pad))
	offset += 2

	// ls_uid
	binary.BigEndian.PutUint32(buf[offset:], uint32(ls.ls_uid))
	offset += 4

	// ls_atime
	binary.BigEndian.PutUint32(buf[offset:], uint32(ls.ls_atime))
	offset += 4

	// ls_mtime
	binary.BigEndian.PutUint32(buf[offset:], uint32(ls.ls_mtime))
	offset += 4

	// ls_mtimeusec
	binary.BigEndian.PutUint32(buf[offset:], uint32(ls.ls_mtimeusec))
	offset += 4

	// ls_ctime
	binary.BigEndian.PutUint32(buf[offset:], uint32(ls.ls_ctime))
	offset += 4

	// ls_refcnt
	binary.BigEndian.PutUint32(buf[offset:], uint32(ls.ls_refcnt))
	offset += 4

	// ls_create_spec.cs_magic
	binary.BigEndian.PutUint32(buf[offset:], uint32(ls.ls_create_spec.cs_magic))
	offset += 4

	// cs_ud fields
	binary.BigEndian.PutUint32(buf[offset:], uint32(ls.ls_create_spec.cs_ud.cs_creat_flags))
	offset += 4
	binary.BigEndian.PutUint32(buf[offset:], uint32(ls.ls_create_spec.cs_ud.cs_open_flags))
	offset += 4

	// cs_estimated_nbytes (GbsInt8)
	binary.LittleEndian.PutUint32(buf[offset:], ls.ls_create_spec.cs_ud.cs_estimated_nbytes.Data[0])
	offset += 4
	binary.LittleEndian.PutUint32(buf[offset:], ls.ls_create_spec.cs_ud.cs_estimated_nbytes.Data[1])
	offset += 4
	binary.BigEndian.PutUint16(buf[offset:], uint16(ls.ls_create_spec.cs_ud.cs_estimated_nbytes.Sign))
	offset += 2
	binary.BigEndian.PutUint16(buf[offset:], uint16(ls.ls_create_spec.cs_ud.cs_estimated_nbytes._pad))
	offset += 2

	// cs_size_limit (GbsInt8)
	binary.LittleEndian.PutUint32(buf[offset:], ls.ls_create_spec.cs_ud.cs_size_limit.Data[0])
	offset += 4
	binary.LittleEndian.PutUint32(buf[offset:], ls.ls_create_spec.cs_ud.cs_size_limit.Data[1])
	offset += 4
	binary.BigEndian.PutUint16(buf[offset:], uint16(ls.ls_create_spec.cs_ud.cs_size_limit.Sign))
	offset += 2
	binary.BigEndian.PutUint16(buf[offset:], uint16(ls.ls_create_spec.cs_ud.cs_size_limit._pad))
	offset += 2

	// cs_extent_size_kbytes
	binary.BigEndian.PutUint32(buf[offset:], uint32(ls.ls_create_spec.cs_ud.cs_extent_size_kbytes))
	offset += 4

	// cs_sbspace[128]
	copy(buf[offset:], ls.ls_create_spec.cs_ud.cs_sbspace[:])
	offset += 128

	// ca_fragmentlen
	binary.BigEndian.PutUint32(buf[offset:], uint32(ls.ls_create_spec.cs_col.ca_fragmentlen))
	offset += 4
	// ca_fragment[128]
	copy(buf[offset:], ls.ls_create_spec.cs_col.ca_fragment[:])
	offset += 128

	// ca_dbspace_namelen
	binary.BigEndian.PutUint32(buf[offset:], uint32(ls.ls_create_spec.cs_col.ca_dbspace_namelen))
	offset += 4
	// ca_dbspace_name[128]
	copy(buf[offset:], ls.ls_create_spec.cs_col.ca_dbspace_name[:])
	offset += 128

	// ca_columnlen
	binary.BigEndian.PutUint32(buf[offset:], uint32(ls.ls_create_spec.cs_col.ca_columnlen))
	offset += 4
	// ca_columnname[128]
	copy(buf[offset:], ls.ls_create_spec.cs_col.ca_columnname[:])
	offset += 128

	// ca_type (type_id_t)
	binary.BigEndian.PutUint16(buf[offset:], uint16(ls.ls_create_spec.cs_col.ca_type.TIType))
	offset += 2
	binary.BigEndian.PutUint16(buf[offset:], uint16(ls.ls_create_spec.cs_col.ca_type.TISpare))
	offset += 2
	binary.BigEndian.PutUint32(buf[offset:], uint32(ls.ls_create_spec.cs_col.ca_type.Tixid))
	offset += 4

	// Remaining int32 fields in ca_type
	binary.BigEndian.PutUint32(buf[offset:], uint32(ls.ls_create_spec.cs_col.ca_creat_tabid))
	offset += 4
	binary.BigEndian.PutUint32(buf[offset:], uint32(ls.ls_create_spec.cs_col.ca_creat_colid))
	offset += 4
	binary.BigEndian.PutUint32(buf[offset:], uint32(ls.ls_create_spec.cs_col.ca_creat_flags))
	offset += 4
	binary.BigEndian.PutUint32(buf[offset:], uint32(ls.ls_create_spec.cs_col.ca_creat_flags1))
	offset += 4
	binary.BigEndian.PutUint32(buf[offset:], uint32(ls.ls_create_spec.cs_col.ca_open_flags))
	offset += 4
	binary.BigEndian.PutUint32(buf[offset:], uint32(ls.ls_create_spec.cs_col.ca_open_flags1))
	offset += 4

	// ls_type (type_id_t)
	binary.BigEndian.PutUint16(buf[offset:], uint16(ls.ls_type.TIType))
	offset += 2
	binary.BigEndian.PutUint16(buf[offset:], uint16(ls.ls_type.TISpare))
	offset += 2
	binary.BigEndian.PutUint32(buf[offset:], uint32(ls.ls_type.Tixid))
	offset += 4

	if offset != size {
		return nil, fmt.Errorf("serialization wrote %d bytes, expected %d", offset, size)
	}

	return buf, nil
}

// Zero 初始化 LoStat 结构体的所有字段为零值
func NewLoStat() *LoStat {
	ls := &LoStat{
		ls_magic:     0,
		ls_size:      int8Negone,
		ls_uid:       0,
		ls_atime:     0,
		ls_mtime:     0,
		ls_mtimeusec: 0,
		ls_ctime:     0,
		ls_refcnt:    0,
	}
	return ls
}

// 02 84 be ba da fe 10 00 00 00 00 00 00 00 01 00 33 4e 00 00 00 00 1d df 65 69 1d df 65 69

type LoStat struct {
	ls_magic       int32 // SBLO_STAT_MAGIC - for validation
	ls_size        GbsInt8
	ls_uid         int32
	ls_atime       int32
	ls_mtime       int32
	ls_mtimeusec   int32
	ls_ctime       int32
	ls_refcnt      int32
	ls_create_spec loCreateSpec
	ls_type        TypeID
}

type loCreateSpec struct {
	cs_magic int32 // SBLO_SPEC_MAGIC - validation
	cs_ud    loUserDefinedAttrs
	cs_col   loColAttrs
}

type loUserDefinedAttrs struct {
	cs_creat_flags        int32 // create-time flags; see below
	cs_open_flags         int32 // open flags; see above
	cs_estimated_nbytes   GbsInt8
	cs_size_limit         GbsInt8
	cs_extent_size_kbytes int32
	cs_sbspace            [128]byte // space name (char array)
}

type loColAttrs struct {
	ca_fragmentlen     int32     // length of fragment name or 0
	ca_fragment        [128]byte // the fragment to place LO in
	ca_dbspace_namelen int32     // space the column is in (length)
	ca_dbspace_name    [128]byte // space name (char array)
	ca_columnlen       int32     // length of column name
	ca_columnname      [128]byte // column name (char array)
	ca_type            TypeID    // type of Column
	ca_creat_tabid     int32     // id of the table LO created under
	ca_creat_colid     int32     // id of the column table created in
	ca_creat_flags     int32     // flags to use at LO creation time
	ca_creat_flags1    int32     // reserved for future
	ca_open_flags      int32     // flags to use at open time
	ca_open_flags1     int32     // reserved for future
}

func ParseGbsInt8(data [10]byte) int64 {
	low := binary.LittleEndian.Uint32(data[0:4])
	high := binary.LittleEndian.Uint32(data[4:8])
	sign := binary.LittleEndian.Uint16(data[8:10])
	result := int64(low) | int64(high)<<32
	if sign != 1 {
		result = -result
	}
	return result
}
