// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package typeconv

import (
	"testing"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
)

func TestMASKNONULL(t *testing.T) {
	v := constants.SQLINT | constants.SQLNONULL
	got := MASKNONULL(v)

	if got != constants.SQLINT {
		t.Fatalf("case:nill want=%d got=%d", constants.SQLINT, got)
	}
}

func TestMASKNOFLAGS(t *testing.T) {
	v := constants.SQLINT | constants.SQLNONULL
	got := MASKNOFLAGS(v)

	if got != constants.SQLNONULL {
		t.Fatalf("case:noflag want=%d got=%d", constants.SQLNONULL, got)
	}
}

func TestISSQLTYPE(t *testing.T) {
	if !ISSQLTYPE(constants.SQLINT) {
		t.Fatal("SQLINT should be sql type")
	}

	if ISSQLTYPE(constants.SQLMAXTYPES) {
		t.Fatal("SQLMAXTYPES should not be sql type")
	}
}

func TestIsSimpleType(t *testing.T) {
	tests := []struct {
		name string
		in   int
		want bool
	}{
		{"SQLINT", constants.SQLINT, true},
		{"SQLBIGINT", constants.SQLBIGINT, true},
		{"SQLBIGSERIAL", constants.SQLBIGSERIAL, true},
		{"SQLVCHAR2", constants.SQLVCHAR2, true},
		{"SQLNVCHAR2", constants.SQLNVCHAR2, true},
		{"SQLUNKNOWN", constants.SQLUNKNOWN, true},
		{"SQLROW", constants.SQLROW, false},
		{"Distinct", constants.SQLINT | constants.SQLDISTINCT, false},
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

	if IsUdtType(constants.SQLINT) {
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
		{"LVARCHAR", 1, constants.SQLLVARCHAR},
		{"SENDRECV", 2, constants.SQLSENDRECV},
		{"IMPEXP", 3, constants.SQLIMPEXP},
		{"IMPEXPBIN", 4, constants.SQLIMPEXPBIN},
		{"BOOL", 5, constants.SQLBOOL},
		{"BLOB", 10, constants.SQLBLOB},
		{"CLOB", 11, constants.SQLCLOB},
		{"JSON", 25, constants.SQLJSON},
		{"BSON", 26, constants.SQLBSON},
		{"LVARCHAR29", 29, constants.SQLLVARCHAR},
		{"DEFAULT", 999, constants.SQLUDTFIXED},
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
		{"BLOB", 10, constants.SQLBLOB},
		{"CLOB", 11, constants.SQLCLOB},
		{"LVARCHAR", 29, constants.SQLLVARCHAR},
		{"DEFAULT", 999, constants.SQLUDTFIXED},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := UdtConv(constants.SQLSENDRECV, tt.extID)
			if got != tt.want {
				t.Fatalf("case:send want=%d got=%d", tt.want, got)
			}
		})
	}
}

func TestUdtConvNormalType(t *testing.T) {
	got := UdtConv(constants.SQLINT, 0)

	if got != constants.SQLINT {
		t.Fatalf("case:normaltype want=%d got=%d", constants.SQLINT, got)
	}
}

func TestTypeNameAndNullable(t *testing.T) {
	tests := []struct {
		name         string
		input        uint16
		wantType     string
		wantNullable bool
	}{
		{"INT", constants.SQLINT, "INT", true},
		{"INT_NOT_NULL", constants.SQLINT | constants.SQLNONULL, "INT", false},
		{"CHAR", constants.SQLCHAR, "CHAR", true},
		{"VARCHAR", constants.SQLVCHAR, "VARCHAR", true},
		{"DATE", constants.SQLDATE, "DATE", true},
		{"TEXT", constants.SQLTEXT, "TEXT", true},
		{"BOOL", constants.SQLBOOL, "BOOL", true},
		{"BIGSERIAL", constants.SQLBIGSERIAL, "BIGSERIAL", true},
		{"NVARCHAR2", constants.SQLNVCHAR2, "NVARCHAR2", true},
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
	got := TypeNameNullStr(constants.SQLINT)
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
	arr := make([]constants.ProtocolSupportType, 2)

	SetProtocol(arr, 0)

	if arr[0] != 128 {
		t.Fatalf("want=128 got=%d", arr[0])
	}
}

func TestSetServerProtocols(t *testing.T) {
	arr := make([]constants.ProtocolSupportType, 64)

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
	data := []byte{0x00, byte(constants.SQLINT)}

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
	got := GetSqTypeName(uint16(constants.SQLINT))

	if got == "" {
		t.Fatal("sq type name should not be empty")
	}
}
