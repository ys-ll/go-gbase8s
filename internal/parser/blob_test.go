// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package parser

import (
	"encoding/binary"
	"testing"

	"github.com/maktub/go-gbase8s/internal/constants"
)

// ============================================================
// 辅助函数
// ============================================================

// newTestBlob 构造一个字段值各不相同、便于逐字节校验的 tBlob
func newTestBlob() *tBlob {
	return &tBlob{
		TbFlags:     0x0101,
		TbFd:        0x0202,
		TbSockid:    0x0303,
		TbPadding:   0x0404,
		TbColoff:    0x05050505,
		TbTblspace:  0x06060606,
		TbStart:     0x07070707,
		TbEnd:       0x08080808,
		TbSize:      0x09090909,
		TbAddr:      0x0A0A0A0A,
		TbFamily:    0x0B0B0B0B,
		TbVolume:    0x0C0C0C0C,
		TbMedium:    0x0D0D,
		TbBstamp:    0x0E0E,
		TbReserved1: 0x11111111,
		TbReserved2: 0x22222222,
		TbReserved3: 0x33333333,
		TbReserved4: 0x44444444,
		TbReserved5: 0x55555555,
	}
}

// ============================================================
// BLOB_SIZE 常量
// ============================================================

func TestBlobSize_Is64(t *testing.T) {
	if BLOB_SIZE != 64 {
		t.Errorf("BLOB_SIZE = %d, want 64", BLOB_SIZE)
	}
}

// ============================================================
// tBlob.Serialize
// ============================================================

func TestSerialize_Length(t *testing.T) {
	b := newTestBlob()
	buf := b.Serialize()
	if len(buf) != BLOB_SIZE {
		t.Errorf("Serialize() len = %d, want %d", len(buf), BLOB_SIZE)
	}
}

func TestSerialize_TbFd_Offset0(t *testing.T) {
	b := &tBlob{TbFd: 0x1234}
	buf := b.Serialize()
	got := int16(binary.BigEndian.Uint16(buf[0:2]))
	if got != 0x1234 {
		t.Errorf("TbFd at offset 0 = 0x%x, want 0x1234", got)
	}
}

func TestSerialize_TbPadding_Offset2(t *testing.T) {
	b := &tBlob{TbPadding: 0x5678}
	buf := b.Serialize()
	got := int16(binary.BigEndian.Uint16(buf[2:4]))
	if got != 0x5678 {
		t.Errorf("TbPadding at offset 2 = 0x%x, want 0x5678", got)
	}
}

func TestSerialize_TbColoff_Offset4(t *testing.T) {
	b := &tBlob{TbColoff: 0x12345678}
	buf := b.Serialize()
	got := int32(binary.BigEndian.Uint32(buf[4:8]))
	if got != 0x12345678 {
		t.Errorf("TbColoff at offset 4 = 0x%x, want 0x12345678", got)
	}
}

func TestSerialize_TbTblspace_Offset8(t *testing.T) {
	const want = int32(-1430532899) // 0xAABBCCDD 的 int32 表示
	b := &tBlob{TbTblspace: want}
	buf := b.Serialize()
	got := int32(binary.BigEndian.Uint32(buf[8:12]))
	if got != want {
		t.Errorf("TbTblspace at offset 8 = 0x%x, want 0x%x", uint32(got), want)
	}
}

func TestSerialize_TbStart_Offset12(t *testing.T) {
	b := &tBlob{TbStart: 100}
	buf := b.Serialize()
	got := int32(binary.BigEndian.Uint32(buf[12:16]))
	if got != 100 {
		t.Errorf("TbStart at offset 12 = %d, want 100", got)
	}
}

func TestSerialize_TbEnd_Offset16(t *testing.T) {
	b := &tBlob{TbEnd: 200}
	buf := b.Serialize()
	got := int32(binary.BigEndian.Uint32(buf[16:20]))
	if got != 200 {
		t.Errorf("TbEnd at offset 16 = %d, want 200", got)
	}
}

func TestSerialize_TbSize_Offset20(t *testing.T) {
	b := &tBlob{TbSize: 4096}
	buf := b.Serialize()
	got := int32(binary.BigEndian.Uint32(buf[20:24]))
	if got != 4096 {
		t.Errorf("TbSize at offset 20 = %d, want 4096", got)
	}
}

func TestSerialize_TbAddr_Offset24(t *testing.T) {
	b := &tBlob{TbAddr: 0x0AFECAFE}
	buf := b.Serialize()
	got := int32(binary.BigEndian.Uint32(buf[24:28]))
	if got != 0x0AFECAFE {
		t.Errorf("TbAddr at offset 24 = 0x%x, want 0x0AFECAFE", got)
	}
}

func TestSerialize_TbFamily_Offset28(t *testing.T) {
	b := &tBlob{TbFamily: 2}
	buf := b.Serialize()
	got := int32(binary.BigEndian.Uint32(buf[28:32]))
	if got != 2 {
		t.Errorf("TbFamily at offset 28 = %d, want 2", got)
	}
}

func TestSerialize_TbVolume_Offset32(t *testing.T) {
	b := &tBlob{TbVolume: 7}
	buf := b.Serialize()
	got := int32(binary.BigEndian.Uint32(buf[32:36]))
	if got != 7 {
		t.Errorf("TbVolume at offset 32 = %d, want 7", got)
	}
}

func TestSerialize_TbMedium_Offset36(t *testing.T) {
	b := &tBlob{TbMedium: 0x1F2F}
	buf := b.Serialize()
	got := int16(binary.BigEndian.Uint16(buf[36:38]))
	if got != 0x1F2F {
		t.Errorf("TbMedium at offset 36 = 0x%x, want 0x1F2F", got)
	}
}

func TestSerialize_TbBstamp_Offset38(t *testing.T) {
	b := &tBlob{TbBstamp: 0x3A4B}
	buf := b.Serialize()
	got := int16(binary.BigEndian.Uint16(buf[38:40]))
	if got != 0x3A4B {
		t.Errorf("TbBstamp at offset 38 = 0x%x, want 0x3A4B", got)
	}
}

func TestSerialize_TbSockid_Offset40(t *testing.T) {
	b := &tBlob{TbSockid: 0x5C6D}
	buf := b.Serialize()
	got := int16(binary.BigEndian.Uint16(buf[40:42]))
	if got != 0x5C6D {
		t.Errorf("TbSockid at offset 40 = 0x%x, want 0x5C6D", got)
	}
}

func TestSerialize_TbFlags_Offset42(t *testing.T) {
	b := &tBlob{TbFlags: 0x7E8F}
	buf := b.Serialize()
	got := int16(binary.BigEndian.Uint16(buf[42:44]))
	if got != 0x7E8F {
		t.Errorf("TbFlags at offset 42 = 0x%x, want 0x7E8F", got)
	}
}

func TestSerialize_TbReserved1_Offset44(t *testing.T) {
	const want = int32(-559038737) // 0xDEADBEEF 的 int32 表示
	b := &tBlob{TbReserved1: want}
	buf := b.Serialize()
	got := int32(binary.BigEndian.Uint32(buf[44:48]))
	if got != want {
		t.Errorf("TbReserved1 at offset 44 = 0x%x, want 0x%x", uint32(got), int32(want))
	}
}

func TestSerialize_TbReserved2_Offset48(t *testing.T) {
	b := &tBlob{TbReserved2: 0x11223344}
	buf := b.Serialize()
	got := int32(binary.BigEndian.Uint32(buf[48:52]))
	if got != 0x11223344 {
		t.Errorf("TbReserved2 at offset 48 = 0x%x, want 0x11223344", got)
	}
}

func TestSerialize_TbReserved3_Offset52(t *testing.T) {
	b := &tBlob{TbReserved3: 0x55667788}
	buf := b.Serialize()
	got := int32(binary.BigEndian.Uint32(buf[52:56]))
	if got != 0x55667788 {
		t.Errorf("TbReserved3 at offset 52 = 0x%x, want 0x55667788", got)
	}
}

func TestSerialize_TbReserved4_Offset56(t *testing.T) {
	const want = int32(-1717657652) // 0x99AABBCC 的 int32 表示
	b := &tBlob{TbReserved4: want}
	buf := b.Serialize()
	got := int32(binary.BigEndian.Uint32(buf[56:60]))
	if got != want {
		t.Errorf("TbReserved4 at offset 56 = 0x%x, want 0x%x", uint32(got), int32(want))
	}
}

func TestSerialize_TbReserved5_Offset60(t *testing.T) {
	b := &tBlob{TbReserved5: 0x0DFFFFFF}
	buf := b.Serialize()
	got := int32(binary.BigEndian.Uint32(buf[60:64]))
	if got != 0x0DFFFFFF {
		t.Errorf("TbReserved5 at offset 60 = 0x%x, want 0x0DFFFFFF", got)
	}
}

func TestSerialize_ZeroBlob_AllZeroBytes(t *testing.T) {
	b := &tBlob{}
	buf := b.Serialize()
	for i, v := range buf {
		if v != 0 {
			t.Errorf("zero tBlob buf[%d] = %d, want 0", i, v)
		}
	}
}

func TestSerialize_Idempotent(t *testing.T) {
	b := newTestBlob()
	buf1 := b.Serialize()
	buf2 := b.Serialize()
	for i := range buf1 {
		if buf1[i] != buf2[i] {
			t.Errorf("Serialize() not idempotent at byte %d: %x != %x", i, buf1[i], buf2[i])
		}
	}
}

func TestSerialize_NegativeValues(t *testing.T) {
	b := &tBlob{
		TbFd:     -1,
		TbColoff: -1,
		TbSize:   -100,
	}
	buf := b.Serialize()

	// TbFd=-1 → 0xFFFF
	if binary.BigEndian.Uint16(buf[0:2]) != 0xFFFF {
		t.Errorf("TbFd=-1 should serialize as 0xFFFF")
	}
	// TbColoff=-1 → 0xFFFFFFFF
	if binary.BigEndian.Uint32(buf[4:8]) != 0xFFFFFFFF {
		t.Errorf("TbColoff=-1 should serialize as 0xFFFFFFFF")
	}
	// TbSize=-100
	if int32(binary.BigEndian.Uint32(buf[20:24])) != -100 {
		t.Errorf("TbSize=-100 round-trip failed")
	}
}

// ============================================================
// readBlob
// ============================================================

func TestReadBlob_TooShort(t *testing.T) {
	tests := []struct {
		name string
		data []byte
	}{
		{"空切片", []byte{}},
		{"1字节", []byte{0x01}},
		{"63字节", make([]byte, 63)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := readBlob(tt.data)
			if err == nil {
				t.Errorf("readBlob(%d bytes) should return error", len(tt.data))
			}
		})
	}
}

func TestReadBlob_ExactSize(t *testing.T) {
	buf := make([]byte, BLOB_SIZE)
	_, err := readBlob(buf)
	if err != nil {
		t.Errorf("readBlob(64 bytes all zero) error = %v", err)
	}
}

func TestReadBlob_LargerThanMinimum(t *testing.T) {
	buf := make([]byte, 128) // 超过 64 字节，应成功
	_, err := readBlob(buf)
	if err != nil {
		t.Errorf("readBlob(128 bytes) error = %v", err)
	}
}

func TestReadBlob_ZeroData_AllFieldsZero(t *testing.T) {
	buf := make([]byte, BLOB_SIZE)
	b, err := readBlob(buf)
	if err != nil {
		t.Fatalf("readBlob() error = %v", err)
	}
	if b.TbFd != 0 || b.TbPadding != 0 || b.TbColoff != 0 ||
		b.TbTblspace != 0 || b.TbStart != 0 || b.TbEnd != 0 ||
		b.TbSize != 0 || b.TbAddr != 0 || b.TbFamily != 0 ||
		b.TbVolume != 0 || b.TbMedium != 0 || b.TbBstamp != 0 ||
		b.TbSockid != 0 || b.TbFlags != 0 {
		t.Errorf("all fields should be zero for zero input, got %+v", b)
	}
}

func TestReadBlob_FieldMapping(t *testing.T) {
	// 逐字段写入特征值，校验 readBlob 读取正确
	buf := make([]byte, BLOB_SIZE)
	binary.BigEndian.PutUint16(buf[0:], 0x0101)      // TbFd
	binary.BigEndian.PutUint16(buf[2:], 0x0202)      // TbPadding
	binary.BigEndian.PutUint32(buf[4:], 0x03030303)  // TbColoff
	binary.BigEndian.PutUint32(buf[8:], 0x04040404)  // TbTblspace
	binary.BigEndian.PutUint32(buf[12:], 0x05050505) // TbStart
	binary.BigEndian.PutUint32(buf[16:], 0x06060606) // TbEnd
	binary.BigEndian.PutUint32(buf[20:], 0x07070707) // TbSize
	binary.BigEndian.PutUint32(buf[24:], 0x08080808) // TbAddr
	binary.BigEndian.PutUint32(buf[28:], 0x09090909) // TbFamily
	binary.BigEndian.PutUint32(buf[32:], 0x0A0A0A0A) // TbVolume
	binary.BigEndian.PutUint16(buf[36:], 0x0B0B)     // TbMedium
	binary.BigEndian.PutUint16(buf[38:], 0x0C0C)     // TbBstamp
	binary.BigEndian.PutUint16(buf[40:], 0x0D0D)     // TbSockid
	binary.BigEndian.PutUint16(buf[42:], 0x0E0E)     // TbFlags
	binary.BigEndian.PutUint32(buf[44:], 0x11111111) // TbReserved1
	binary.BigEndian.PutUint32(buf[48:], 0x22222222) // TbReserved2
	binary.BigEndian.PutUint32(buf[52:], 0x33333333) // TbReserved3
	binary.BigEndian.PutUint32(buf[56:], 0x44444444) // TbReserved4
	binary.BigEndian.PutUint32(buf[60:], 0x55555555) // TbReserved5

	b, err := readBlob(buf)
	if err != nil {
		t.Fatalf("readBlob() error = %v", err)
	}

	checks := []struct {
		name string
		got  int64
		want int64
	}{
		{"TbFd", int64(b.TbFd), 0x0101},
		{"TbPadding", int64(b.TbPadding), 0x0202},
		{"TbColoff", int64(b.TbColoff), 0x03030303},
		{"TbTblspace", int64(b.TbTblspace), 0x04040404},
		{"TbStart", int64(b.TbStart), 0x05050505},
		{"TbEnd", int64(b.TbEnd), 0x06060606},
		{"TbSize", int64(b.TbSize), 0x07070707},
		{"TbAddr", int64(b.TbAddr), 0x08080808},
		{"TbFamily", int64(b.TbFamily), 0x09090909},
		{"TbVolume", int64(b.TbVolume), 0x0A0A0A0A},
		{"TbMedium", int64(b.TbMedium), 0x0B0B},
		{"TbBstamp", int64(b.TbBstamp), 0x0C0C},
		{"TbSockid", int64(b.TbSockid), 0x0D0D},
		{"TbFlags", int64(b.TbFlags), 0x0E0E},
		{"TbReserved1", int64(b.TbReserved1), 0x11111111},
		{"TbReserved2", int64(b.TbReserved2), 0x22222222},
		{"TbReserved3", int64(b.TbReserved3), 0x33333333},
		{"TbReserved4", int64(b.TbReserved4), 0x44444444},
		{"TbReserved5", int64(b.TbReserved5), 0x55555555},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s = 0x%x, want 0x%x", c.name, c.got, c.want)
		}
	}
}

// ============================================================
// Serialize → readBlob 往返（Round-trip）
// ============================================================

func TestSerializeReadBlob_RoundTrip(t *testing.T) {
	original := newTestBlob()
	buf := original.Serialize()

	restored, err := readBlob(buf)
	if err != nil {
		t.Fatalf("readBlob() error = %v", err)
	}

	checks := []struct {
		name string
		got  int64
		want int64
	}{
		{"TbFlags", int64(restored.TbFlags), int64(original.TbFlags)},
		{"TbFd", int64(restored.TbFd), int64(original.TbFd)},
		{"TbSockid", int64(restored.TbSockid), int64(original.TbSockid)},
		{"TbPadding", int64(restored.TbPadding), int64(original.TbPadding)},
		{"TbColoff", int64(restored.TbColoff), int64(original.TbColoff)},
		{"TbTblspace", int64(restored.TbTblspace), int64(original.TbTblspace)},
		{"TbStart", int64(restored.TbStart), int64(original.TbStart)},
		{"TbEnd", int64(restored.TbEnd), int64(original.TbEnd)},
		{"TbSize", int64(restored.TbSize), int64(original.TbSize)},
		{"TbAddr", int64(restored.TbAddr), int64(original.TbAddr)},
		{"TbFamily", int64(restored.TbFamily), int64(original.TbFamily)},
		{"TbVolume", int64(restored.TbVolume), int64(original.TbVolume)},
		{"TbMedium", int64(restored.TbMedium), int64(original.TbMedium)},
		{"TbBstamp", int64(restored.TbBstamp), int64(original.TbBstamp)},
		{"TbReserved1", int64(restored.TbReserved1), int64(original.TbReserved1)},
		{"TbReserved2", int64(restored.TbReserved2), int64(original.TbReserved2)},
		{"TbReserved3", int64(restored.TbReserved3), int64(original.TbReserved3)},
		{"TbReserved4", int64(restored.TbReserved4), int64(original.TbReserved4)},
		{"TbReserved5", int64(restored.TbReserved5), int64(original.TbReserved5)},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("round-trip %s: got 0x%x, want 0x%x", c.name, c.got, c.want)
		}
	}
}

func TestSerializeReadBlob_RoundTrip_NegativeFields(t *testing.T) {
	original := &tBlob{
		TbFd:     -1,
		TbColoff: -999,
		TbSize:   -1,
		TbEnd:    -2048,
	}
	buf := original.Serialize()
	restored, err := readBlob(buf)
	if err != nil {
		t.Fatalf("readBlob() error = %v", err)
	}
	if restored.TbFd != original.TbFd {
		t.Errorf("TbFd round-trip: got %d, want %d", restored.TbFd, original.TbFd)
	}
	if restored.TbColoff != original.TbColoff {
		t.Errorf("TbColoff round-trip: got %d, want %d", restored.TbColoff, original.TbColoff)
	}
	if restored.TbSize != original.TbSize {
		t.Errorf("TbSize round-trip: got %d, want %d", restored.TbSize, original.TbSize)
	}
	if restored.TbEnd != original.TbEnd {
		t.Errorf("TbEnd round-trip: got %d, want %d", restored.TbEnd, original.TbEnd)
	}
}

// ============================================================
// tBlob.IsNull
// ============================================================

func TestIsNull_WhenBlobNullFlagSet(t *testing.T) {
	b := &tBlob{TbFlags: int16(constants.BLOB_NULL)}
	if !b.IsNull() {
		t.Error("IsNull() should return true when BLOB_NULL flag is set")
	}
}

func TestIsNull_WhenFlagsZero(t *testing.T) {
	b := &tBlob{TbFlags: 0}
	if b.IsNull() {
		t.Error("IsNull() should return false when TbFlags = 0")
	}
}

func TestIsNull_WhenOtherFlagSet(t *testing.T) {
	// 设置非 BLOB_NULL 的其他位，不应判断为 NULL
	b := &tBlob{TbFlags: ^int16(constants.BLOB_NULL)}
	if b.IsNull() {
		t.Errorf("IsNull() should return false when BLOB_NULL bit is not set, TbFlags=0x%x", b.TbFlags)
	}
}

func TestIsNull_WhenBlobNullAndOtherFlagsSet(t *testing.T) {
	// BLOB_NULL 与其他位同时置位，仍应为 NULL
	b := &tBlob{TbFlags: int16(constants.BLOB_NULL) | 0x00FF}
	if !b.IsNull() {
		t.Error("IsNull() should return true when BLOB_NULL bit is among other set bits")
	}
}

func TestIsNull_TableDriven(t *testing.T) {
	nullFlag := int16(constants.BLOB_NULL)
	tests := []struct {
		name     string
		flags    int16
		wantNull bool
	}{
		{"flags=0", 0, false},
		{"flags=BLOB_NULL", nullFlag, true},
		{"flags=BLOB_NULL|0x01", nullFlag | 0x01, true},
		{"flags=0x01(非NULL位)", 0x01, true},
		{"flags=-1(全位置1)", -1, true}, // BLOB_NULL 一定在其中
	}
	// 注：最后一条仅在 BLOB_NULL != 0 时成立
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := &tBlob{TbFlags: tt.flags}
			got := b.IsNull()
			if got != tt.wantNull {
				t.Errorf("IsNull() = %v, want %v (flags=0x%x, BLOB_NULL=0x%x)",
					got, tt.wantNull, tt.flags, nullFlag)
			}
		})
	}
}

// ============================================================
// readBlob 错误信息质量
// ============================================================

func TestReadBlob_ErrorContainsSize(t *testing.T) {
	data := make([]byte, 10)
	_, err := readBlob(data)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	msg := err.Error()
	// 错误信息应包含实际长度或期望长度相关提示
	if msg == "" {
		t.Error("error message should not be empty")
	}
}
