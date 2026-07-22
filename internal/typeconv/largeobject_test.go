// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.
package typeconv

import (
	"bytes"
	"encoding/binary"
	"testing"
	"unsafe"
)

func TestNewCreateLoSpec(t *testing.T) {
	s := NewCreateLoSpec()

	if s == nil {
		t.Fatal("spec is nil")
	}

	if s.CsMagic != 0xedfedada {
		t.Fatalf("case:cls unexpected magic=%x", s.CsMagic)
	}

	if s.CsUD.CsOpenlags != 0x00000100 {
		t.Fatalf("unexpected open flags=%x", s.CsUD.CsOpenlags)
	}

	if s.CsUD.ExtentSizeKbytes != -1 {
		t.Fatalf("unexpected extent size=%d", s.CsUD.ExtentSizeKbytes)
	}

	if s.CsCol.CreatTabid != -1 {
		t.Fatalf("unexpected tabid=%d", s.CsCol.CreatTabid)
	}

	if s.CsCol.CreatColid != -1 {
		t.Fatalf("unexpected colid=%d", s.CsCol.CreatColid)
	}
}

func TestLoCreateSpecToBytes(t *testing.T) {
	s := NewCreateLoSpec()

	copy(s.CsUD.Sbspace[:], "sbspace1")
	copy(s.CsCol.ColName[:], "col1")

	out, err := s.ToBytes()

	if err != nil {
		t.Fatal(err)
	}

	if len(out) != 596 {
		t.Fatalf("case:stb unexpected len=%d", len(out))
	}

	magic := binary.BigEndian.Uint32(out[0:4])

	if magic != 0xedfedada {
		t.Fatalf("case:stb unexpected magic=%x", magic)
	}
}

func TestLoCreateSpecToBytesSize(t *testing.T) {
	s := NewCreateLoSpec()
	if s == nil {
		t.Fatal("NewCreateLoSpec returned nil")
	}

	size := int(unsafe.Sizeof(*s))

	if size != 596 {
		t.Fatalf("unexpected struct size=%d", size)
	}
}

func TestLoCreateSpecToBytesContent(t *testing.T) {
	s := NewCreateLoSpec()

	copy(s.CsUD.Sbspace[:], []byte("test_sbspace"))
	copy(s.CsCol.DbspaceName[:], []byte("dbspace1"))
	copy(s.CsCol.ColName[:], []byte("blob_col"))

	s.CsCol.CreatFlags = 123

	out, err := s.ToBytes()

	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Contains(out, []byte("test_sbspace")) {
		t.Fatal("sbspace not serialized")
	}

	if !bytes.Contains(out, []byte("dbspace1")) {
		t.Fatal("dbspace not serialized")
	}

	if !bytes.Contains(out, []byte("blob_col")) {
		t.Fatal("col name not serialized")
	}
}

func TestNewLoStat(t *testing.T) {
	ls := NewLoStat()

	if ls == nil {
		t.Fatal("lostat nil")
	}

	if ls.ls_uid != 0 {
		t.Fatalf("unexpected uid=%d", ls.ls_uid)
	}

	if ls.ls_refcnt != 0 {
		t.Fatalf("unexpected refcnt=%d", ls.ls_refcnt)
	}

	if ls.ls_size.Sign != -1 {
		t.Fatalf("unexpected sign=%d", ls.ls_size.Sign)
	}
}

func TestLoStatToBytes(t *testing.T) {
	ls := NewLoStat()

	ls.ls_magic = 0x12345678
	ls.ls_uid = 100
	ls.ls_refcnt = 5

	out, err := ls.ToBytes()

	if err != nil {
		t.Fatal(err)
	}

	size := int(unsafe.Sizeof(*ls))

	if len(out) != size {
		t.Fatalf("case:lstb unexpected len=%d", len(out))
	}

	magic := binary.BigEndian.Uint32(out[0:4])

	if magic != 0x12345678 {
		t.Fatalf("case:lstb unexpected magic=%x", magic)
	}
}

func TestLoStatToBytesSize(t *testing.T) {
	ls := NewLoStat()

	out, err := ls.ToBytes()

	if err != nil {
		t.Fatal(err)
	}

	if len(out) != int(unsafe.Sizeof(*ls)) {
		t.Fatalf(
			"unexpected len=%d expected=%d",
			len(out),
			int(unsafe.Sizeof(*ls)),
		)
	}
}

func TestLoStatToBytesContent(t *testing.T) {
	ls := NewLoStat()

	ls.ls_magic = 0xabcdef
	ls.ls_uid = 99
	ls.ls_atime = 111
	ls.ls_mtime = 222
	ls.ls_refcnt = 7

	copy(
		ls.ls_create_spec.cs_ud.cs_sbspace[:],
		[]byte("sbspace_test"),
	)

	copy(
		ls.ls_create_spec.cs_col.ca_columnname[:],
		[]byte("col_test"),
	)

	out, err := ls.ToBytes()

	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Contains(out, []byte("sbspace_test")) {
		t.Fatal("sbspace not serialized")
	}

	if !bytes.Contains(out, []byte("col_test")) {
		t.Fatal("column not serialized")
	}
}

func TestParseGbsInt8(t *testing.T) {
	tests := []struct {
		name string
		in   [10]byte
		want int64
	}{
		{
			name: "positive one",
			in: [10]byte{
				1, 0, 0, 0,
				0, 0, 0, 0,
				1, 0,
			},
			want: 1,
		},
		{
			name: "positive 100",
			in: [10]byte{
				100, 0, 0, 0,
				0, 0, 0, 0,
				1, 0,
			},
			want: 100,
		},
		{
			name: "negative one",
			in: [10]byte{
				1, 0, 0, 0,
				0, 0, 0, 0,
				0, 0,
			},
			want: -1,
		},
		{
			name: "high bits",
			in: [10]byte{
				0xff, 0xff, 0xff, 0xff,
				1, 0, 0, 0,
				1, 0,
			},
			want: 8589934591,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseGbsInt8(tt.in)

			if got != tt.want {
				t.Fatalf(
					"want=%d got=%d",
					tt.want,
					got,
				)
			}
		})
	}
}

func TestParseGbsInt8Negative(t *testing.T) {
	var in [10]byte

	binary.LittleEndian.PutUint32(in[0:4], 123)
	binary.LittleEndian.PutUint32(in[4:8], 0)
	binary.LittleEndian.PutUint16(in[8:10], 0)

	got := ParseGbsInt8(in)

	if got != -123 {
		t.Fatalf("unexpected=%d", got)
	}
}

func TestGbsInt8Layout(t *testing.T) {
	size := unsafe.Sizeof(GbsInt8{})

	if size != 12 {
		t.Fatalf("case:int8lay unexpected size=%d", size)
	}
}

func TestTypeIDLayout(t *testing.T) {
	size := unsafe.Sizeof(TypeID{})

	if size != 8 {
		t.Fatalf("case:idlay unexpected size=%d", size)
	}
}

func TestVarlena(t *testing.T) {
	v := Varlena{
		VlFlags: VR_ALLOC,
		VlLen:   4,
		VlOlen:  8,
		VlDat:   []byte("test"),
	}

	if v.VlFlags != VR_ALLOC {
		t.Fatalf("case:vla unexpected flags=%d", v.VlFlags)
	}

	if v.VlLen != 4 {
		t.Fatalf("case:vla unexpected len=%d", v.VlLen)
	}

	if string(v.VlDat) != "test" {
		t.Fatalf("case:vla unexpected data=%s", string(v.VlDat))
	}
}

func TestVarlenaNull(t *testing.T) {
	v := Varlena{
		VlFlags: VR_NULL,
	}

	if v.VlFlags != VR_NULL {
		t.Fatalf("case:vlanull unexpected flags=%d", v.VlFlags)
	}
}

func TestInt8Negone(t *testing.T) {
	if int8Negone.Sign != -1 {
		t.Fatalf("case:vlanull unexpected sign=%d", int8Negone.Sign)
	}

	if int8Negone.Data[0] != 1 {
		t.Fatalf("case:vlanull unexpected data0=%d", int8Negone.Data[0])
	}
}

func TestLoStatToBytesRoundTripCheck(t *testing.T) {
	ls := NewLoStat()

	ls.ls_magic = 0x12345678
	ls.ls_uid = 0

	out, err := ls.ToBytes()

	if err != nil {
		t.Fatal(err)
	}

	gotMagic := int32(binary.BigEndian.Uint32(out[0:4]))

	if gotMagic != ls.ls_magic {
		t.Fatalf(
			"want=%x got=%x",
			ls.ls_magic,
			gotMagic,
		)
	}

	gotUID := int32(binary.BigEndian.Uint32(out[20:24]))

	if gotUID != ls.ls_uid {
		t.Fatalf(
			"want=%d got=%d",
			ls.ls_uid,
			gotUID,
		)
	}
}
