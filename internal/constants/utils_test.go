// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package constants

import (
	"testing"
)

func TestMASKNONULL(t *testing.T) {
	v := SQLINT | SQLNONULL
	got := MASKNONULL(v)

	if got != SQLINT {
		t.Fatalf("case:nill want=%d got=%d", SQLINT, got)
	}
}

func TestMASKNOFLAGS(t *testing.T) {
	v := SQLINT | SQLNONULL
	got := MASKNOFLAGS(v)

	if got != SQLNONULL {
		t.Fatalf("case:noflag want=%d got=%d", SQLNONULL, got)
	}
}

func TestISSQLTYPE(t *testing.T) {
	if !ISSQLTYPE(SQLINT) {
		t.Fatal("SQLINT should be sql type")
	}

	if ISSQLTYPE(SQLMAXTYPES) {
		t.Fatal("SQLMAXTYPES should not be sql type")
	}
}

func TestIsSimpleType(t *testing.T) {
	tests := []struct {
		name string
		in   int
		want bool
	}{
		{"SQLINT", SQLINT, true},
		{"SQLBIGINT", SQLBIGINT, true},
		{"SQLBIGSERIAL", SQLBIGSERIAL, true},
		{"SQLVCHAR2", SQLVCHAR2, true},
		{"SQLNVCHAR2", SQLNVCHAR2, true},
		{"SQLUNKNOWN", SQLUNKNOWN, true},
		{"SQLROW", SQLROW, false},
		{"Distinct", SQLINT | SQLDISTINCT, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsSimpleType(tt.in)
			if got != tt.want {
				t.Fatalf("case:simletype want=%v got=%v", tt.want, got)
			}
		})
	}
}

func TestIsUdtType(t *testing.T) {
	if !IsUdtType(40) {
		t.Fatal("40 should be udt type")
	}

	if IsUdtType(SQLINT) {
		t.Fatal("SQLINT should not be udt type")
	}
}

func TestUdtConvUdtType(t *testing.T) {
	udt := 40

	tests := []struct {
		name  string
		extID uint32
		want  int
	}{
		{"LVARCHAR", 1, SQLLVARCHAR},
		{"SENDRECV", 2, SQLSENDRECV},
		{"IMPEXP", 3, SQLIMPEXP},
		{"IMPEXPBIN", 4, SQLIMPEXPBIN},
		{"BOOL", 5, SQLBOOL},
		{"BLOB", 10, SQLBLOB},
		{"CLOB", 11, SQLCLOB},
		{"JSON", 25, SQLJSON},
		{"BSON", 26, SQLBSON},
		{"LVARCHAR29", 29, SQLLVARCHAR},
		{"DEFAULT", 999, SQLUDTFIXED},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := UdtConv(udt, tt.extID)
			if got != tt.want {
				t.Fatalf("case:udt want=%d got=%d", tt.want, got)
			}
		})
	}
}

func TestUdtConvSendRecv(t *testing.T) {
	tests := []struct {
		name  string
		extID uint32
		want  int
	}{
		{"BLOB", 10, SQLBLOB},
		{"CLOB", 11, SQLCLOB},
		{"LVARCHAR", 29, SQLLVARCHAR},
		{"DEFAULT", 999, SQLUDTFIXED},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := UdtConv(SQLSENDRECV, tt.extID)
			if got != tt.want {
				t.Fatalf("case:send want=%d got=%d", tt.want, got)
			}
		})
	}
}

func TestUdtConvNormalType(t *testing.T) {
	got := UdtConv(SQLINT, 0)

	if got != SQLINT {
		t.Fatalf("case:normaltype want=%d got=%d", SQLINT, got)
	}
}

func TestTypeNameAndNullable(t *testing.T) {
	tests := []struct {
		name         string
		input        uint16
		wantType     string
		wantNullable bool
	}{
		{"INT", SQLINT, "INT", true},
		{"INT_NOT_NULL", SQLINT | SQLNONULL, "INT", false},
		{"CHAR", SQLCHAR, "CHAR", true},
		{"VARCHAR", SQLVCHAR, "VARCHAR", true},
		{"DATE", SQLDATE, "DATE", true},
		{"TEXT", SQLTEXT, "TEXT", true},
		{"BOOL", SQLBOOL, "BOOL", true},
		{"BIGSERIAL", SQLBIGSERIAL, "BIGSERIAL", true},
		{"NVARCHAR2", SQLNVCHAR2, "NVARCHAR2", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			typeName, nullable := TypeNameAndNullable(tt.input)

			if typeName != tt.wantType {
				t.Fatalf("want=%s got=%s", tt.wantType, typeName)
			}

			if nullable != tt.wantNullable {
				t.Fatalf("want=%v got=%v", tt.wantNullable, nullable)
			}
		})
	}
}

func TestTypeNameAndNullableUnknown(t *testing.T) {
	typeName, nullable := TypeNameAndNullable(128)

	if typeName == "" {
		t.Fatal("type name should not be empty")
	}

	if !nullable {
		t.Fatal("unknown type should be nullable")
	}
}

func TestTypeNameNullStr(t *testing.T) {
	got := TypeNameNullStr(SQLINT)
	want := "INT, NULLABLE"

	if got != want {
		t.Fatalf("case:nullstr want=%s got=%s", want, got)
	}
}

func TestProtocolIndex(t *testing.T) {
	if ProtocolIndex(0) != 0 {
		t.Fatal("protocol index failed")
	}

	if ProtocolIndex(15) != 1 {
		t.Fatal("protocol index failed")
	}
}

func TestProtocolBit(t *testing.T) {
	if ProtocolBit(0) != 128 {
		t.Fatalf("want=128 got=%d", ProtocolBit(0))
	}

	if ProtocolBit(7) != 1 {
		t.Fatalf("want=1 got=%d", ProtocolBit(7))
	}
}

func TestSetProtocol(t *testing.T) {
	arr := make([]ProtocolSupportType, 2)

	SetProtocol(arr, 0)

	if arr[0] != 128 {
		t.Fatalf("want=128 got=%d", arr[0])
	}
}

func TestSetServerProtocols(t *testing.T) {
	arr := make([]ProtocolSupportType, 64)

	SetServerProtocolS(arr)

	empty := true
	for _, v := range arr {
		if v != 0 {
			empty = false
			break
		}
	}

	if empty {
		t.Fatal("protocol array should not be empty")
	}
}

func TestSupportsProtocol(t *testing.T) {
	data := []byte{128}

	if !supportsProtocol(data, 0) {
		t.Fatal("protocol 0 should be supported")
	}

	if supportsProtocol(data, 1) {
		t.Fatal("protocol 1 should not be supported")
	}
}

func TestSupportsProtocolOutOfRange(t *testing.T) {
	data := []byte{0}

	if supportsProtocol(data, 100) {
		t.Fatal("out of range should be false")
	}
}

func TestClientSupportsProtocol(t *testing.T) {
	old := SendProto
	defer func() {
		SendProto = old
	}()

	SendProto = []byte{128}

	if !ClientSupportsProtocol(0) {
		t.Fatal("protocol should be supported")
	}
}

func TestServerSupportsProtocol(t *testing.T) {
	old := RecvProto
	defer func() {
		RecvProto = old
	}()

	RecvProto = []byte{128}

	if !ServerSupportsProtocol(0) {
		t.Fatal("protocol should be supported0")
	}
}

func TestGetSqName(t *testing.T) {
	data := []byte{0x00, byte(SQLINT)}

	got := GetSqName(data)

	if got == "" {
		t.Fatal("sq name should not be empty")
	}
}

func TestGetSqNameNil(t *testing.T) {
	got := GetSqName(nil)

	if got != incompleteSqutype {
		t.Fatalf("case:namenil unexpected result: %s", got)
	}
}

func TestGetSqNameInvalid(t *testing.T) {
	got := GetSqName([]byte{1})

	if got != invalidData {
		t.Fatalf("unexpected result: %s", got)
	}
}

func TestGetSqTypeName(t *testing.T) {
	got := GetSqTypeName(uint16(SQLINT))

	if got == "" {
		t.Fatal("sq type name should not be empty")
	}
}
