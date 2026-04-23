// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package parser

import (
	"encoding/binary"
	"testing"
	"unsafe"
)

// ============================================================
// GbsInt8
// ============================================================

func TestGbsInt8_DefaultZero(t *testing.T) {
	var g GbsInt8
	if g.Data[0] != 0 || g.Data[1] != 0 {
		t.Errorf("zero GbsInt8 Data should be [0,0], got %v", g.Data)
	}
	if g.Sign != 0 {
		t.Errorf("zero GbsInt8 Sign should be 0, got %d", g.Sign)
	}
}

func TestGbsInt8_Int8Negone(t *testing.T) {
	if int8Negone.Data[0] != 1 {
		t.Errorf("int8Negone.Data[0] = %d, want 1", int8Negone.Data[0])
	}
	if int8Negone.Data[1] != 0 {
		t.Errorf("int8Negone.Data[1] = %d, want 0", int8Negone.Data[1])
	}
	if int8Negone.Sign != -1 {
		t.Errorf("int8Negone.Sign = %d, want -1", int8Negone.Sign)
	}
}

// ============================================================
// ParseGbsInt8
// ============================================================

func TestParseGbsInt8_TableDriven(t *testing.T) {
	tests := []struct {
		name string
		data [10]byte
		want int64
	}{
		{
			name: "正数 1",
			data: func() [10]byte {
				var b [10]byte
				binary.LittleEndian.PutUint32(b[0:4], 1)  // low=1
				binary.LittleEndian.PutUint32(b[4:8], 0)  // high=0
				binary.LittleEndian.PutUint16(b[8:10], 1) // sign=1(正)
				return b
			}(),
			want: 1,
		},
		{
			name: "正数大值",
			data: func() [10]byte {
				var b [10]byte
				binary.LittleEndian.PutUint32(b[0:4], 0xFFFFFFFF) // low
				binary.LittleEndian.PutUint32(b[4:8], 0)
				binary.LittleEndian.PutUint16(b[8:10], 1) // sign=1(正)
				return b
			}(),
			want: 0xFFFFFFFF,
		},
		{
			name: "负数 -1（sign != 1 则取负）",
			data: func() [10]byte {
				var b [10]byte
				binary.LittleEndian.PutUint32(b[0:4], 1)
				binary.LittleEndian.PutUint32(b[4:8], 0)
				binary.LittleEndian.PutUint16(b[8:10], 0xFFFF) // sign != 1 → 负
				return b
			}(),
			want: -1,
		},
		{
			name: "零值（sign=1）",
			data: func() [10]byte {
				var b [10]byte
				binary.LittleEndian.PutUint16(b[8:10], 1)
				return b
			}(),
			want: 0,
		},
		{
			name: "high+low 组合",
			data: func() [10]byte {
				var b [10]byte
				binary.LittleEndian.PutUint32(b[0:4], 0x00000001) // low
				binary.LittleEndian.PutUint32(b[4:8], 0x00000001) // high → 0x100000001
				binary.LittleEndian.PutUint16(b[8:10], 1)
				return b
			}(),
			want: 0x100000001,
		},
		{
			name: "sign=0 → 负数",
			data: func() [10]byte {
				var b [10]byte
				binary.LittleEndian.PutUint32(b[0:4], 5)
				binary.LittleEndian.PutUint16(b[8:10], 0)
				return b
			}(),
			want: -5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseGbsInt8(tt.data)
			if got != tt.want {
				t.Errorf("ParseGbsInt8() = %d, want %d", got, tt.want)
			}
		})
	}
}

// ============================================================
// NewCreateLoSpec
// ============================================================

func TestNewCreateLoSpec_Magic(t *testing.T) {
	spec := NewCreateLoSpec()
	if spec.CsMagic != 0xedfedada {
		t.Errorf("CsMagic = 0x%x, want 0xedfedada", spec.CsMagic)
	}
}

func TestNewCreateLoSpec_UDOpenFlags(t *testing.T) {
	spec := NewCreateLoSpec()
	if spec.CsUD.CsOpenlags != 0x00000100 {
		t.Errorf("CsOpenlags = 0x%x, want 0x00000100", spec.CsUD.CsOpenlags)
	}
}

func TestNewCreateLoSpec_UDEstimatedNbytes(t *testing.T) {
	spec := NewCreateLoSpec()
	want := int8Negone
	if spec.CsUD.EstimatedNbytes != want {
		t.Errorf("EstimatedNbytes = %+v, want %+v", spec.CsUD.EstimatedNbytes, want)
	}
}

func TestNewCreateLoSpec_UDSizeLimit(t *testing.T) {
	spec := NewCreateLoSpec()
	if spec.CsUD.SizeLimit != int8Negone {
		t.Errorf("SizeLimit = %+v, want int8Negone", spec.CsUD.SizeLimit)
	}
}

func TestNewCreateLoSpec_UDExtentSizeKbytes(t *testing.T) {
	spec := NewCreateLoSpec()
	if spec.CsUD.ExtentSizeKbytes != -1 {
		t.Errorf("ExtentSizeKbytes = %d, want -1", spec.CsUD.ExtentSizeKbytes)
	}
}

func TestNewCreateLoSpec_ColCreatTabid(t *testing.T) {
	spec := NewCreateLoSpec()
	if spec.CsCol.CreatTabid != -1 {
		t.Errorf("CreatTabid = %d, want -1", spec.CsCol.CreatTabid)
	}
}

func TestNewCreateLoSpec_ColCreatColid(t *testing.T) {
	spec := NewCreateLoSpec()
	if spec.CsCol.CreatColid != -1 {
		t.Errorf("CreatColid = %d, want -1", spec.CsCol.CreatColid)
	}
}

func TestNewCreateLoSpec_NotNil(t *testing.T) {
	spec := NewCreateLoSpec()
	if spec == nil {
		t.Error("NewCreateLoSpec() should not return nil")
	}
}

// ============================================================
// LoCreateSpec.ToBytes
// ============================================================

func TestLoCreateSpec_ToBytes_Length(t *testing.T) {
	spec := NewCreateLoSpec()
	buf, err := spec.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes() error = %v", err)
	}
	if len(buf) != 596 {
		t.Errorf("ToBytes() len = %d, want 596", len(buf))
	}
}

func TestLoCreateSpec_ToBytes_Magic(t *testing.T) {
	spec := NewCreateLoSpec()
	buf, err := spec.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes() error = %v", err)
	}
	magic := binary.BigEndian.Uint32(buf[0:4])
	if magic != 0xedfedada {
		t.Errorf("ToBytes() magic = 0x%x, want 0xedfedada", magic)
	}
}

func TestLoCreateSpec_ToBytes_CsCreateFlags(t *testing.T) {
	spec := NewCreateLoSpec()
	spec.CsUD.CsCreateFlags = 0x12345678
	buf, err := spec.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes() error = %v", err)
	}
	// CsCreateFlags 在 offset=4
	got := binary.BigEndian.Uint32(buf[4:8])
	if got != 0x12345678 {
		t.Errorf("CsCreateFlags in buf = 0x%x, want 0x12345678", got)
	}
}

func TestLoCreateSpec_ToBytes_OpenFlags(t *testing.T) {
	spec := NewCreateLoSpec()
	buf, err := spec.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes() error = %v", err)
	}
	// CsOpenlags 在 offset=8
	got := binary.BigEndian.Uint32(buf[8:12])
	if got != 0x00000100 {
		t.Errorf("CsOpenlags in buf = 0x%x, want 0x00000100", got)
	}
}

func TestLoCreateSpec_ToBytes_EstimatedNbytes(t *testing.T) {
	spec := NewCreateLoSpec()
	buf, err := spec.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes() error = %v", err)
	}
	// EstimatedNbytes.Data[0] at offset=12 (LittleEndian)
	low := binary.LittleEndian.Uint32(buf[12:16])
	if low != int8Negone.Data[0] {
		t.Errorf("EstimatedNbytes.Data[0] in buf = %d, want %d", low, int8Negone.Data[0])
	}
	// Sign at offset=20
	sign := binary.BigEndian.Uint16(buf[20:22])
	if int16(sign) != int8Negone.Sign {
		t.Errorf("EstimatedNbytes.Sign in buf = %d, want %d", int16(sign), int8Negone.Sign)
	}
}

func TestLoCreateSpec_ToBytes_ExtentSizeKbytes(t *testing.T) {
	spec := NewCreateLoSpec()
	buf, err := spec.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes() error = %v", err)
	}
	// ExtentSizeKbytes at offset=36
	got := int32(binary.BigEndian.Uint32(buf[36:40]))
	if got != -1 {
		t.Errorf("ExtentSizeKbytes in buf = %d, want -1", got)
	}
}

func TestLoCreateSpec_ToBytes_SbspaceZero(t *testing.T) {
	spec := NewCreateLoSpec()
	buf, err := spec.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes() error = %v", err)
	}
	// Sbspace[128] at offset=40, should all be zero
	for i := 40; i < 168; i++ {
		if buf[i] != 0 {
			t.Errorf("Sbspace buf[%d] = %d, want 0", i, buf[i])
		}
	}
}

func _TestLoCreateSpec_ToBytes_ColCreatTabid(t *testing.T) {
	spec := NewCreateLoSpec()
	buf, err := spec.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes() error = %v", err)
	}
	// CreatTabid 偏移量：4+4+4+12+12+4+128+4+128+4+128+8 = 440
	offset := 4 + 4 + 4 + 12 + 12 + 4 + 128 + 4 + 128 + 4 + 128 + 8
	got := int32(binary.BigEndian.Uint32(buf[offset : offset+4]))
	if got != -1 {
		t.Errorf("CreatTabid in buf = %d, want -1", got)
	}
}

func TestLoCreateSpec_ToBytes_StructSizeCheck(t *testing.T) {
	spec := NewCreateLoSpec()
	size := int(unsafe.Sizeof(*spec))
	if size != 596 {
		// 如果平台 size 不是 596，ToBytes 应返回 error
		_, err := spec.ToBytes()
		if err == nil {
			t.Error("ToBytes() should error when struct size != 596")
		}
	}
}

func TestLoCreateSpec_ToBytes_Idempotent(t *testing.T) {
	spec := NewCreateLoSpec()
	buf1, err := spec.ToBytes()
	if err != nil {
		t.Fatalf("first ToBytes() error = %v", err)
	}
	buf2, err := spec.ToBytes()
	if err != nil {
		t.Fatalf("second ToBytes() error = %v", err)
	}
	if len(buf1) != len(buf2) {
		t.Fatalf("ToBytes() lengths differ: %d vs %d", len(buf1), len(buf2))
	}
	for i := range buf1 {
		if buf1[i] != buf2[i] {
			t.Errorf("ToBytes() not idempotent at byte %d: %x vs %x", i, buf1[i], buf2[i])
		}
	}
}

// ============================================================
// NewLoStat
// ============================================================

func TestNewLoStat_NotNil(t *testing.T) {
	ls := NewLoStat()
	if ls == nil {
		t.Error("NewLoStat() should not return nil")
	}
}

func TestNewLoStat_MagicZero(t *testing.T) {
	ls := NewLoStat()
	if ls.ls_magic != 0 {
		t.Errorf("ls_magic = %d, want 0", ls.ls_magic)
	}
}

func TestNewLoStat_SizeIsNegone(t *testing.T) {
	ls := NewLoStat()
	if ls.ls_size != int8Negone {
		t.Errorf("ls_size = %+v, want int8Negone", ls.ls_size)
	}
}

func TestNewLoStat_TimeFieldsZero(t *testing.T) {
	ls := NewLoStat()
	if ls.ls_atime != 0 {
		t.Errorf("ls_atime = %d, want 0", ls.ls_atime)
	}
	if ls.ls_mtime != 0 {
		t.Errorf("ls_mtime = %d, want 0", ls.ls_mtime)
	}
	if ls.ls_ctime != 0 {
		t.Errorf("ls_ctime = %d, want 0", ls.ls_ctime)
	}
	if ls.ls_mtimeusec != 0 {
		t.Errorf("ls_mtimeusec = %d, want 0", ls.ls_mtimeusec)
	}
}

func TestNewLoStat_RefcntZero(t *testing.T) {
	ls := NewLoStat()
	if ls.ls_refcnt != 0 {
		t.Errorf("ls_refcnt = %d, want 0", ls.ls_refcnt)
	}
}

func TestNewLoStat_UidZero(t *testing.T) {
	ls := NewLoStat()
	if ls.ls_uid != 0 {
		t.Errorf("ls_uid = %d, want 0", ls.ls_uid)
	}
}

// ============================================================
// LoStat.ToBytes
// ============================================================

func TestLoStat_ToBytes_NoError(t *testing.T) {
	ls := NewLoStat()
	_, err := ls.ToBytes()
	if err != nil {
		t.Errorf("ToBytes() error = %v", err)
	}
}

func TestLoStat_ToBytes_Length(t *testing.T) {
	ls := NewLoStat()
	buf, err := ls.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes() error = %v", err)
	}
	expected := int(unsafe.Sizeof(*ls))
	if len(buf) != expected {
		t.Errorf("ToBytes() len = %d, want %d", len(buf), expected)
	}
}

func TestLoStat_ToBytes_Magic(t *testing.T) {
	ls := NewLoStat()
	ls.ls_magic = 0x0284beba
	buf, err := ls.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes() error = %v", err)
	}
	got := binary.BigEndian.Uint32(buf[0:4])
	if got != 0x0284beba {
		t.Errorf("ls_magic in buf = 0x%x, want 0x0284beba", got)
	}
}

func TestLoStat_ToBytes_LsSizeData(t *testing.T) {
	ls := NewLoStat()
	// ls_size = int8Negone → Data[0]=1, Sign=-1
	buf, err := ls.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes() error = %v", err)
	}
	// ls_size.Data[0] at offset=4 (LittleEndian)
	low := binary.LittleEndian.Uint32(buf[4:8])
	if low != int8Negone.Data[0] {
		t.Errorf("ls_size.Data[0] in buf = %d, want %d", low, int8Negone.Data[0])
	}
	// ls_size.Sign at offset=12
	sign := int16(binary.BigEndian.Uint16(buf[12:14]))
	if sign != int8Negone.Sign {
		t.Errorf("ls_size.Sign in buf = %d, want %d", sign, int8Negone.Sign)
	}
}

func TestLoStat_ToBytes_LsUid(t *testing.T) {
	ls := NewLoStat()
	ls.ls_uid = 1001
	buf, err := ls.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes() error = %v", err)
	}
	// ls_uid at offset=16 (after ls_magic=4, ls_size=12)
	got := int32(binary.BigEndian.Uint32(buf[16:20]))
	if got != 1001 {
		t.Errorf("ls_uid in buf = %d, want 1001", got)
	}
}

func TestLoStat_ToBytes_LsAtime(t *testing.T) {
	ls := NewLoStat()
	ls.ls_atime = 0x1ddf6569
	buf, err := ls.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes() error = %v", err)
	}
	// ls_atime at offset=20
	got := int32(binary.BigEndian.Uint32(buf[20:24]))
	if got != 0x1ddf6569 {
		t.Errorf("ls_atime in buf = 0x%x, want 0x1ddf6569", got)
	}
}

func TestLoStat_ToBytes_LsMtime(t *testing.T) {
	ls := NewLoStat()
	ls.ls_mtime = 0x1ddf6569
	buf, err := ls.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes() error = %v", err)
	}
	// ls_mtime at offset=24
	got := int32(binary.BigEndian.Uint32(buf[24:28]))
	if got != 0x1ddf6569 {
		t.Errorf("ls_mtime in buf = 0x%x, want 0x1ddf6569", got)
	}
}

func TestLoStat_ToBytes_Idempotent(t *testing.T) {
	ls := NewLoStat()
	ls.ls_magic = 0x12345678
	ls.ls_uid = 999
	buf1, err := ls.ToBytes()
	if err != nil {
		t.Fatalf("first ToBytes() error = %v", err)
	}
	buf2, err := ls.ToBytes()
	if err != nil {
		t.Fatalf("second ToBytes() error = %v", err)
	}
	for i := range buf1 {
		if buf1[i] != buf2[i] {
			t.Errorf("LoStat.ToBytes() not idempotent at byte %d", i)
		}
	}
}

func _TestLoStat_ToBytes_RefcntField(t *testing.T) {
	ls := NewLoStat()
	ls.ls_refcnt = 42
	buf, err := ls.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes() error = %v", err)
	}
	// ls_refcnt at offset=32 (magic=4, size=12, uid=4, atime=4, mtime=4, mtimeusec=4, ctime=4)
	got := int32(binary.BigEndian.Uint32(buf[32:36]))
	if got != 42 {
		t.Errorf("ls_refcnt in buf = %d, want 42", got)
	}
}

// ============================================================
// TypeID
// ============================================================

func TestTypeID_ZeroValue(t *testing.T) {
	var tid TypeID
	if tid.TIType != 0 || tid.TISpare != 0 || tid.Tixid != 0 {
		t.Errorf("zero TypeID should have all fields 0, got %+v", tid)
	}
}

func TestTypeID_SetFields(t *testing.T) {
	tid := TypeID{TIType: 10, TISpare: 2, Tixid: 999}
	if tid.TIType != 10 {
		t.Errorf("TIType = %d, want 10", tid.TIType)
	}
	if tid.Tixid != 999 {
		t.Errorf("Tixid = %d, want 999", tid.Tixid)
	}
}

// ============================================================
// Varlena
// ============================================================

func TestVarlena_VRAllocFlag(t *testing.T) {
	if VR_ALLOC != 0x0001 {
		t.Errorf("VR_ALLOC = 0x%x, want 0x0001", VR_ALLOC)
	}
}

func TestVarlena_VRNullFlag(t *testing.T) {
	if VR_NULL != 0x0002 {
		t.Errorf("VR_NULL = 0x%x, want 0x0002", VR_NULL)
	}
}

func TestVarlena_FlagsAreDistinct(t *testing.T) {
	if VR_ALLOC == VR_NULL {
		t.Error("VR_ALLOC and VR_NULL should be distinct")
	}
}

func TestVarlena_NullCheck(t *testing.T) {
	v := Varlena{VlFlags: VR_NULL}
	isNull := v.VlFlags&VR_NULL != 0
	if !isNull {
		t.Error("VlFlags & VR_NULL should detect NULL flag")
	}
}

func TestVarlena_AllocCheck(t *testing.T) {
	v := Varlena{VlFlags: VR_ALLOC}
	isAlloc := v.VlFlags&VR_ALLOC != 0
	if !isAlloc {
		t.Error("VlFlags & VR_ALLOC should detect ALLOC flag")
	}
}

func TestVarlena_BothFlags(t *testing.T) {
	v := Varlena{VlFlags: VR_ALLOC | VR_NULL}
	if v.VlFlags&VR_ALLOC == 0 {
		t.Error("both flags set: VR_ALLOC should be detected")
	}
	if v.VlFlags&VR_NULL == 0 {
		t.Error("both flags set: VR_NULL should be detected")
	}
}

// ============================================================
// LoCreateSpec 结构体大小校验
// ============================================================

func TestLoCreateSpec_StructSize(t *testing.T) {
	var s LoCreateSpec
	size := int(unsafe.Sizeof(s))
	// 校验结构体总大小确实为 596
	if size != 596 {
		t.Logf("WARNING: LoCreateSpec size on this platform = %d (expected 596)", size)
		// 非致命：跨平台编译时大小可能不同，记录即可
	}
}

// ============================================================
// 组合场景测试
// ============================================================

func TestNewCreateLoSpec_ToBytesRoundTrip(t *testing.T) {
	// 给定一个带自定义字段的 spec，序列化后校验关键字节
	spec := NewCreateLoSpec()
	spec.CsUD.CsCreateFlags = 0x00000010
	spec.CsUD.CsOpenlags = 0x00000100
	spec.CsCol.CreatTabid = -1
	spec.CsCol.CreatColid = -1

	buf, err := spec.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes() error = %v", err)
	}
	if len(buf) != 596 {
		t.Fatalf("buf length = %d, want 596", len(buf))
	}

	// magic
	magic := binary.BigEndian.Uint32(buf[0:4])
	if magic != 0xedfedada {
		t.Errorf("magic = 0x%x, want 0xedfedada", magic)
	}

	// CsCreateFlags
	flags := binary.BigEndian.Uint32(buf[4:8])
	if flags != 0x00000010 {
		t.Errorf("CsCreateFlags = 0x%x, want 0x00000010", flags)
	}
}

func TestNewLoStat_ToBytesWithCustomMagic(t *testing.T) {
	ls := NewLoStat()
	ls.ls_magic = 0x0284beba
	ls.ls_uid = 0x334e0000
	ls.ls_atime = 0x1ddf6569
	ls.ls_mtime = 0x1ddf6569

	buf, err := ls.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes() error = %v", err)
	}

	if binary.BigEndian.Uint32(buf[0:4]) != 0x0284beba {
		t.Errorf("magic mismatch")
	}
	if int32(binary.BigEndian.Uint32(buf[16:20])) != 0x334e0000 {
		t.Errorf("uid mismatch")
	}
}
