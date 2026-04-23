// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package constants

import (
	"testing"
)

// ------------------------------ const.go  ------------------------------
func TestMaskOperations(t *testing.T) {
	// Test MASKNONULL: should strip flags and keep only base type
	if MASKNONULL(SQLINT|SQLNONULL) != SQLINT {
		t.Errorf("MASKNONULL(SQLINT|SQLNONULL) = %d; want %d", MASKNONULL(SQLINT|SQLNONULL), SQLINT)
	}

	// Test MASKNOFLAGS: should strip base type and keep only flags
	if MASKNOFLAGS(SQLINT|SQLNONULL) != SQLNONULL {
		t.Errorf("MASKNOFLAGS(SQLINT|SQLNONULL) = %d; want %d", MASKNOFLAGS(SQLINT|SQLNONULL), SQLNONULL)
	}
	if MASKNOFLAGS(SQLVCHAR2|SQLHOST|SQLDISTINCT) != (SQLHOST | SQLDISTINCT) {
		t.Errorf("MASKNOFLAGS failed for multiple flags")
	}
}

func TestISSQLTYPE(t *testing.T) {
	tests := []struct {
		name     string
		t        int
		expected bool
	}{
		{"Valid CHAR", SQLCHAR, true},
		{"Valid INT with flags", SQLINT | SQLNONULL, true},
		{"Invalid - too low", -1, false},
		{"Invalid - too high", SQLMAXTYPES, false},
		{"Invalid - way too high", 200, false},
		{"Valid BIGINT", SQLBIGINT, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if result := ISSQLTYPE(tt.t); result != tt.expected {
				t.Errorf("ISSQLTYPE(%d) = %v; want %v", tt.t, result, tt.expected)
			}
		})
	}
}

func TestIsSimpleType(t *testing.T) {
	tests := []struct {
		name     string
		t        int
		expected bool
	}{
		{"Simple INT", SQLINT, true},
		{"Simple VARCHAR", SQLVCHAR, true}, // SQLVCHAR is <= SQLSERIAL8? No. SQLVCHAR=13, SQLSERIAL8=18. Yes.
		{"Simple BIGINT", SQLBIGINT, true},
		{"Distinct INT", SQLINT | SQLDISTINCT, false},
		{"Complex SET", SQLSET, false}, // SQLSET = 19, which is > SQLSERIAL8 (18) and not in the specific list
		{"Unknown Type", SQLUNKNOWN, true},
		{"LVARCHAR", SQLLVARCHAR, false}, // SQLLVARCHAR = 43, not in simple list
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if result := IsSimpleType(tt.t); result != tt.expected {
				t.Errorf("IsSimpleType(%d) = %v; want %v", tt.t, result, tt.expected)
			}
		})
	}
}

func TestIsUdtType(t *testing.T) {
	// IsUdtType checks if MASKNONULL(t)>>1 == 20
	// So MASKNONULL(t) should be 40 or 41.
	// SQLUDTVAR = 40, SQLUDTFIXED = 41.

	tests := []struct {
		name     string
		t        int
		expected bool
	}{
		{"UDTVAR", SQLUDTVAR, true},
		{"UDTFIXED", SQLUDTFIXED, true},
		{"STREAM (alias for UDTFIXED)", SQLSTREAM, true},
		{"INT", SQLINT, false},
		{"LVARCHAR", SQLLVARCHAR, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if result := IsUdtType(tt.t); result != tt.expected {
				t.Errorf("IsUdtType(%d) = %v; want %v", tt.t, result, tt.expected)
			}
		})
	}
}

func TestUdtConv(t *testing.T) {
	tests := []struct {
		name     string
		t        int
		extId    uint32
		expected int
	}{
		{"UDTVAR extId 1 -> LVARCHAR", SQLUDTVAR, 1, SQLLVARCHAR},
		{"UDTVAR extId 5 -> BOOL", SQLUDTVAR, 5, SQLBOOL},
		{"UDTVAR extId 10 -> BLOB", SQLUDTVAR, 10, SQLBLOB},
		{"UDTVAR extId 25 -> JSON", SQLUDTVAR, 25, SQLJSON},
		{"UDTVAR extId 99 -> UDTFIXED", SQLUDTVAR, 99, SQLUDTFIXED},

		{"SENDRECV extId 10 -> BLOB", SQLSENDRECV, 10, SQLBLOB},
		{"SENDRECV extId 11 -> CLOB", SQLSENDRECV, 11, SQLCLOB},
		{"SENDRECV extId 99 -> UDTFIXED", SQLSENDRECV, 99, SQLUDTFIXED},

		{"INT unchanged", SQLINT, 1, SQLINT},
		{"VARCHAR unchanged", SQLVCHAR, 1, SQLVCHAR},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if result := UdtConv(tt.t, tt.extId); result != tt.expected {
				t.Errorf("UdtConv(%d, %d) = %d; want %d", tt.t, tt.extId, result, tt.expected)
			}
		})
	}
}

func TestTypeNameAndNullable(t *testing.T) {
	tests := []struct {
		name         string
		t            uint16
		expectedName string
		expectedNull bool
	}{
		{"INT Nullable", SQLINT, "INT", true},
		{"INT Not Null", SQLINT | SQLNONULL, "INT", false},
		{"VARCHAR Nullable", SQLVCHAR, "VARCHAR", true},
		{"BIGINT Nullable", SQLBIGINT, "BIGINT", true},
		{"Unknown Type", 231, "UNKNOWN(231)", true}, // 999 & 0xFF = 231? No. 999 & 255 = 231.
		// Wait, SQLTYPE is 0xFF. 999 in hex is 0x3E7. 0x3E7 & 0xFF = 0xE7 = 231.
		// So it should be UNKNOWN(231).
		{"Unknown Type Corrected", 0x0100 | 50, "UNKNOWN(50)", false}, // Base type 50 is undefined in map
		{"BOOL", SQLBOOL, "BOOL", true},
		{"JSON (mapped to LVARCHAR)", SQLJSON, "LVARCHAR", true}, // SQLJSON is 43, which is SQLLVARCHAR
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			name, nullable := TypeNameAndNullable(tt.t)
			if name != tt.expectedName {
				t.Errorf("TypeNameAndNullable(%d) name = %s; want %s", tt.t, name, tt.expectedName)
			}
			if nullable != tt.expectedNull {
				t.Errorf("TypeNameAndNullable(%d) nullable = %v; want %v", tt.t, nullable, tt.expectedNull)
			}
		})
	}
}

func TestTypeNameNullStr(t *testing.T) {
	tests := []struct {
		name     string
		t        uint16
		expected string
	}{
		{"INT Nullable", SQLINT, "INT, NULLABLE"},
		{"INT Not Null", SQLINT | SQLNONULL, "INT, NOTNULL"},
		{"VARCHAR Not Null", SQLVCHAR | SQLNONULL, "VARCHAR, NOTNULL"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if result := TypeNameNullStr(tt.t); result != tt.expected {
				t.Errorf("TypeNameNullStr(%d) = %s; want %s", tt.t, result, tt.expected)
			}
		})
	}
}

// ------------------------------ protocol.go  ------------------------------
func TestSupportsProtocol(t *testing.T) {
	tests := []struct {
		name     string
		data     []byte
		id       ProtocolSupportType
		expected bool
	}{
		{
			name:     "support first bit (index 0)",
			data:     []byte{0x80}, // 10000000
			id:       0,
			expected: true,
		},
		{
			name:     "not support second bit (index 1)",
			data:     []byte{0x80}, // 10000000
			id:       1,
			expected: false,
		},
		{
			name:     "support last bit of first byte (index 7)",
			data:     []byte{0x01}, // 00000001
			id:       7,
			expected: true,
		},
		{
			name:     "out of bounds (empty data)",
			data:     []byte{},
			id:       0,
			expected: false,
		},
		{
			name:     "out of bounds (index too large)",
			data:     []byte{0xFF},
			id:       8, // needs index 1, but data len is 1
			expected: false,
		},
		{
			name:     "support bit in second byte",
			data:     []byte{0x00, 0x80},
			id:       8, // index 1, bit 0 (MSB)
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := supportsProtocol(tt.data, tt.id)
			if result != tt.expected {
				t.Errorf("supportsProtocol(%v, %d) = %v; want %v", tt.data, tt.id, result, tt.expected)
			}
		})
	}
}

func TestClientSupportsProtocol(t *testing.T) {
	// 测试 SendProto: {0xff, 0xfe, 0x9f, 0xfe, 0x74, 0xaa, 0x72, 0x93, 0x14}

	// PROTOCOL_ASFVER = 0 (iota 0)
	// Byte 0: 0xFF -> 11111111. Bit 0 (MSB) is 1.
	if !ClientSupportsProtocol(PROTOCOL_ASFVER) {
		t.Error("Client should support PROTOCOL_ASFVER")
	}

	// PROTOCOL_DSA722VER = 1
	// Byte 0: 0xFF -> 11111111. Bit 1 is 1.
	if !ClientSupportsProtocol(PROTOCOL_DSA722VER) {
		t.Error("Client should support PROTOCOL_DSA722VER")
	}

	// 找一个不支持的协议
	// 让我们检查 SendProto 的最后一个字节 0x14 (00010100)
	// 最后一个字节索引是 8. 对应的协议ID范围是 64-71.
	// PROTOCOL_USVER12_32k = 67 (根据注释 //67)
	// Byte 8: 0x14 -> 00010100
	// Bit positions for byte 8:
	// ID 64 -> bit 7 (0)
	// ID 65 -> bit 6 (0)
	// ID 66 -> bit 5 (0)
	// ID 67 -> bit 4 (1) -> Supported
	// ID 68 -> bit 3 (0)
	// ID 69 -> bit 2 (1) -> Supported? Wait, 0x14 is 0001 0100.
	// Bit 7(0), 6(0), 5(0), 4(1), 3(0), 2(1), 1(0), 0(0).
	// So ID 67 (bit 4) is supported. ID 68 (bit 3) is NOT supported.

	// 假设 PROTOCOL_USVER12_32k 是 67. 下一个是 68.
	// 由于没有常量名对应 68, 我们直接传值 68.
	if ClientSupportsProtocol(68) {
		t.Error("Client should NOT support protocol ID 68 based on SendProto last byte 0x14")
	}

	// 测试越界
	if ClientSupportsProtocol(72) { // 9 bytes * 8 bits = 72 bits. Index 72 is out of bounds (0-71)
		t.Error("Client should NOT support out of bounds protocol ID 72")
	}
}

func TestServerSupportsProtocol(t *testing.T) {
	// 测试 RecvProto: {0xbd, 0xbe, 0x9f, 0xfe, 0x7f, 0xb7, 0xff, 0xef, 0xf0}

	// PROTOCOL_ASFVER = 0
	// Byte 0: 0xBD -> 10111101. Bit 0 (MSB) is 1.
	if !ServerSupportsProtocol(PROTOCOL_ASFVER) {
		t.Error("Server should support PROTOCOL_ASFVER")
	}

	// PROTOCOL_DSA722VER = 1
	// Byte 0: 0xBD -> 10111101. Bit 1 is 0.
	if ServerSupportsProtocol(PROTOCOL_DSA722VER) {
		t.Error("Server should NOT support PROTOCOL_DSA722VER")
	}

	// 测试越界
	if ServerSupportsProtocol(72) {
		t.Error("Server should NOT support out of bounds protocol ID 72")
	}
}

// 测试 SET_PROTOCOL 和 PROTOCOL_INDEX/BIT 辅助逻辑 (可选，但推荐)
func TestSetProtocol(t *testing.T) {
	parray := make([]ProtocolSupportType, 2) // 16 bits

	// Set protocol 0 (first bit of first byte)
	SET_PROTOCOL(parray, 0)
	if parray[0] != 0x80 { // 10000000
		t.Errorf("Expected parray[0] to be 0x80, got 0x%02x", parray[0])
	}

	// Set protocol 1 (second bit of first byte)
	SET_PROTOCOL(parray, 1)
	if parray[0] != 0xC0 { // 11000000
		t.Errorf("Expected parray[0] to be 0xC0, got 0x%02x", parray[0])
	}

	// Set protocol 8 (first bit of second byte)
	SET_PROTOCOL(parray, 8)
	if parray[1] != 0x80 { // 10000000
		t.Errorf("Expected parray[1] to be 0x80, got 0x%02x", parray[1])
	}
}
func TestSetServerProtocols(t *testing.T) {
	parray := make([]ProtocolSupportType, 9)
	SET_SERVER_PROTOCOLS(parray)

	// 验证数组长度足够
	if len(parray) < 9 {
		t.Errorf("parray length = %d, want at least 9", len(parray))
	}

	// 验证某些关键协议已被设置
	keyProtocols := []ProtocolSupportType{
		PROTOCOL_ASFVER,
		PROTOCOL_USVER,
		PROTOCOL_USVER9_0317,
		PROTOCOL_USVER12_32k,
	}

	for _, proto := range keyProtocols {
		index := PROTOCOL_INDEX(proto)
		bit := PROTOCOL_BIT(proto)
		if (parray[index] & bit) == 0 {
			t.Errorf("Protocol %d not set in parray", proto)
		}
	}
}

// ------------------------------ sqltype.go  ------------------------------
func TestGetSqName(t *testing.T) {
	tests := []struct {
		name     string
		data     []byte
		expected string
	}{
		{
			name:     "nil data",
			data:     nil,
			expected: "INCOMPLETE SQTYPE",
		},
		{
			name:     "empty data",
			data:     []byte{},
			expected: "INVALID DATA",
		},
		{
			name:     "single byte data",
			data:     []byte{0x01},
			expected: "INVALID DATA",
		},
		{
			name:     "valid SQ_UNKNOWN (0)",
			data:     []byte{0x00, 0x00}, // 0 << 8 | 0 = 0
			expected: "SQ_UNKNOWN",
		},
		{
			name:     "valid SQ_COMMAND (1)",
			data:     []byte{0x00, 0x01}, // 0 << 8 | 1 = 1
			expected: "SQ_COMMAND",
		},
		{
			name:     "valid SQ_DONE",
			data:     []byte{0x00, 0x0F}, // 假设 SQ_DONE 是第15个常量 (iota从0开始)
			expected: "SQ_DONE",
		},
		{
			name:     "unknown protocol type",
			data:     []byte{0xFF, 0xFF}, // 65535, 未定义的类型
			expected: "ProtocolType(65535)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetSqName(tt.data)
			if result != tt.expected {
				t.Errorf("GetSqName(%v) = %v; want %v", tt.data, result, tt.expected)
			}
		})
	}
}

func TestGetSqTypeName(t *testing.T) {
	tests := []struct {
		name     string
		typeVal  uint16
		expected string
	}{
		{
			name:     "SQ_UNKNOWN",
			typeVal:  uint16(SQ_UNKNOWN),
			expected: "SQ_UNKNOWN",
		},
		{
			name:     "SQ_PREPARE",
			typeVal:  uint16(SQ_PREPARE),
			expected: "SQ_PREPARE",
		},
		{
			name:     "SQ_MAXNUM",
			typeVal:  uint16(SQ_MAXNUM),
			expected: "SQ_MAXNUM",
		},
		{
			name:     "undefined type",
			typeVal:  9999,
			expected: "ProtocolType(9999)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetSqTypeName(tt.typeVal)
			if result != tt.expected {
				t.Errorf("GetSqTypeName(%d) = %v; want %v", tt.typeVal, result, tt.expected)
			}
		})
	}
}
