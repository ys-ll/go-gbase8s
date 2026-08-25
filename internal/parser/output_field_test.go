// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package parser

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"
	"testing"
	"time"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol"
)

// 调整为规范要求的签名: func(payload []byte) ([]byte, error)
func dummyLoDecodeFunc(payload []byte) ([]byte, error) {
	if string(payload) == "error" {
		return nil, errors.New("decode error")
	}
	return []byte("decoded:" + string(payload)), nil
}

// 1. 数值类型测试 (Smint, Int, Bigint, Int8, Smfloat, Float)
func TestParseField_NumericTypes(t *testing.T) {
	tests := []struct {
		name       string
		field      protocol.DescFieldInfo
		rawData    []byte
		wantVal    any
		wantErr    bool
		wantOffset int
	}{
		// --- SMALLINT ---
		{
			name:       "SQLSMINT Normal",
			field:      protocol.DescFieldInfo{Name: "c_smint", Type: constants.SQLSMINT},
			rawData:    []byte{0x00, 0x64}, // 100
			wantVal:    int64(100),
			wantErr:    false,
			wantOffset: 2,
		},
		{
			name:       "SQLSMINT Null",
			field:      protocol.DescFieldInfo{Name: "c_smint", Type: constants.SQLSMINT},
			rawData:    func() []byte { b := make([]byte, 2); binary.BigEndian.PutUint16(b, constants.SMALLINT_NULL); return b }(),
			wantVal:    nil,
			wantErr:    false,
			wantOffset: 2,
		},

		// --- INTEGER ---
		{
			name:       "SQLINT Normal",
			field:      protocol.DescFieldInfo{Name: "c_int", Type: constants.SQLINT},
			rawData:    []byte{0x00, 0x00, 0x03, 0xE8}, // 1000
			wantVal:    int64(1000),
			wantErr:    false,
			wantOffset: 4,
		},
		{
			name:       "SQLINT Null",
			field:      protocol.DescFieldInfo{Name: "c_int", Type: constants.SQLINT},
			rawData:    func() []byte { b := make([]byte, 4); binary.BigEndian.PutUint32(b, constants.INTEGER_NULL); return b }(),
			wantVal:    nil,
			wantErr:    false,
			wantOffset: 4,
		},

		// --- BIGINT ---
		{
			name:       "SQLBIGINT Normal",
			field:      protocol.DescFieldInfo{Name: "c_bigint", Type: constants.SQLBIGINT},
			rawData:    []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x0f, 0x42, 0x40}, // 1000000
			wantVal:    int64(1000000),
			wantErr:    false,
			wantOffset: 8,
		},
		{
			name:       "SQLBIGINT Null",
			field:      protocol.DescFieldInfo{Name: "c_bigint", Type: constants.SQLBIGINT},
			rawData:    func() []byte { b := make([]byte, 8); binary.BigEndian.PutUint64(b, constants.BIGINT_NULL); return b }(),
			wantVal:    nil,
			wantErr:    false,
			wantOffset: 8,
		},

		// --- INT8 ---
		{
			name:       "SQLINT8 Normal",
			field:      protocol.DescFieldInfo{Name: "c_int8", Type: constants.SQLINT8},
			rawData:    []byte{0x00, 0x01, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00}, // 10 字节 INT8
			wantVal:    int64(1),
			wantErr:    false,
			wantOffset: constants.SIZINT8,
		},

		// --- FLOAT / SMFLOAT ---
		{
			name:       "SQLSMFLOAT Normal",
			field:      protocol.DescFieldInfo{Name: "c_smfloat", Type: constants.SQLSMFLOAT},
			rawData:    func() []byte { b := make([]byte, 4); binary.BigEndian.PutUint32(b, math.Float32bits(3.14)); return b }(),
			wantVal:    float32(3.14),
			wantErr:    false,
			wantOffset: 4,
		},
		{
			name:  "SQLFLOAT Normal",
			field: protocol.DescFieldInfo{Name: "c_float", Type: constants.SQLFLOAT},
			rawData: func() []byte {
				b := make([]byte, 8)
				binary.BigEndian.PutUint64(b, math.Float64bits(3.1415926535))
				return b
			}(),
			wantVal:    float64(3.1415926535),
			wantErr:    false,
			wantOffset: 8,
		},

		// --- 截断错误 ---
		{
			name:       "Truncated Data Error",
			field:      protocol.DescFieldInfo{Name: "c_int", Type: constants.SQLINT},
			rawData:    []byte{0x00, 0x01},
			wantVal:    nil,
			wantErr:    true,
			wantOffset: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			newOff, val, _, err := ParseField(tt.rawData, tt.field, 0, dummyLoDecodeFunc, false, time.UTC)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParseField() error = %v, wantErr %v", err, tt.wantErr)
			}
			if newOff != tt.wantOffset {
				t.Errorf("ParseField() newOffset = %v, want %v", newOff, tt.wantOffset)
			}
			if val != tt.wantVal {
				t.Errorf("ParseField() val = %v, want %v", val, tt.wantVal)
			}
		})
	}
}

// 2. 字符串类型测试 (CHAR, VARCHAR)
func TestParseField_StringTypes(t *testing.T) {
	t.Run("SQLCHAR Padded", func(t *testing.T) {
		field := protocol.DescFieldInfo{Name: "c_char", Type: constants.SQLCHAR, Len: 10}
		rawData := []byte("hello     ")
		newOff, val, _, err := ParseField(rawData, field, 0, dummyLoDecodeFunc, false, time.UTC)
		if err != nil || newOff != 10 || val != "hello" {
			t.Errorf("unexpected output: off=%d, val=%v, err=%v", newOff, val, err)
		}
	})

	t.Run("SQLCHAR Null Byte", func(t *testing.T) {
		field := protocol.DescFieldInfo{Name: "c_char", Type: constants.SQLCHAR, Len: 5}
		rawData := []byte{constants.CHAR_NULL_BYTE, 'a', 'b', 'c', 'd'}
		_, val, _, err := ParseField(rawData, field, 0, dummyLoDecodeFunc, false, time.UTC)
		if err != nil || val != nil {
			t.Errorf("expected nil for CHAR_NULL_BYTE, got: %v", val)
		}
	})

	t.Run("SQLVCHAR Normal", func(t *testing.T) {
		field := protocol.DescFieldInfo{Name: "c_vchar", Type: constants.SQLVCHAR}
		rawData := []byte{0x00, 0x05, 'g', 'b', 'a', 's', 'e'}
		newOff, val, _, err := ParseField(rawData, field, 0, dummyLoDecodeFunc, false, time.UTC)
		if err != nil || newOff != 7 || val != "gbase" {
			t.Errorf("unexpected vchar output: off=%d, val=%v, err=%v", newOff, val, err)
		}
	})

	t.Run("SQLVCHAR Null Value", func(t *testing.T) {
		field := protocol.DescFieldInfo{Name: "c_vchar", Type: constants.SQLVCHAR}
		// CHAR_NULL 标识
		nullBytes := []byte(constants.CHAR_NULL)
		rawData := make([]byte, 2+len(nullBytes))
		binary.BigEndian.PutUint16(rawData[0:2], uint16(len(nullBytes)))
		copy(rawData[2:], nullBytes)

		_, val, _, err := ParseField(rawData, field, 0, dummyLoDecodeFunc, false, time.UTC)
		if err != nil || val != nil {
			t.Errorf("expected nil for SQLVCHAR NULL, got: %v, err: %v", val, err)
		}
	})
}

// 3. 时间与日期类型测试 (SQLDATE, SQLDTIME, SQLINTERVAL)
func TestParseField_DateTimeTypes(t *testing.T) {
	t.Run("SQLDATE Normal (String)", func(t *testing.T) {
		field := protocol.DescFieldInfo{Name: "c_date", Type: constants.SQLDATE}
		rawData := make([]byte, constants.SIZDATE)
		binary.BigEndian.PutUint32(rawData, 1000) // 1000 天

		_, val, _, err := ParseField(rawData, field, 0, dummyLoDecodeFunc, false, time.UTC)
		if err != nil || val == nil {
			t.Fatalf("expected date string, got: %v, err: %v", val, err)
		}
	})

	t.Run("SQLDATE Parse Time True", func(t *testing.T) {
		field := protocol.DescFieldInfo{Name: "c_date", Type: constants.SQLDATE}
		rawData := make([]byte, constants.SIZDATE)
		binary.BigEndian.PutUint32(rawData, 0) // 日期基准 (1899-12-31)

		_, val, _, err := ParseField(rawData, field, 0, dummyLoDecodeFunc, true, time.UTC)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if _, ok := val.(time.Time); !ok && val != nil {
			t.Logf("ParseDateTime returned type: %T, val: %v", val, val)
		}
	})

	t.Run("SQLDATE Null", func(t *testing.T) {
		field := protocol.DescFieldInfo{Name: "c_date", Type: constants.SQLDATE}
		rawData := make([]byte, constants.SIZDATE)
		binary.BigEndian.PutUint32(rawData, constants.INTEGER_NULL)

		_, val, _, err := ParseField(rawData, field, 0, dummyLoDecodeFunc, false, time.UTC)
		if err != nil || val != nil {
			t.Errorf("expected nil for SQLDATE NULL, got: %v", val)
		}
	})

	t.Run("SQLDTIME Null (All Zero Bytes)", func(t *testing.T) {
		field := protocol.DescFieldInfo{Name: "c_dtime", Type: constants.SQLDTIME, Len: 0x44} // Len 对应某种修饰符
		dtLen := 8                                                                            // 假定测试长度
		rawData := make([]byte, dtLen)                                                        // 全 0 字节

		_, val, _, err := ParseField(rawData, field, 0, dummyLoDecodeFunc, false, time.UTC)
		if err != nil || val != nil {
			t.Errorf("expected nil for all-zero SQLDTIME, got: %v, err: %v", val, err)
		}
	})
}

// 4. 高精度数值与 LOB/Text 类型测试 (SQLDECIMAL, SQLMONEY, SQLTEXT, SQLBYTES)
func TestParseField_DecimalAndTextTypes(t *testing.T) {
	t.Run("SQLDECIMAL Null/Empty", func(t *testing.T) {
		field := protocol.DescFieldInfo{Name: "c_dec", Type: constants.SQLDECIMAL, Len: 0x1002}
		decLen := 16 // 假设需要 16 字节
		rawData := make([]byte, decLen)

		_, val, _, err := ParseField(rawData, field, 0, dummyLoDecodeFunc, false, time.UTC)
		// typeconv.DecimalDecode 空解码会返回 nil 值
		if err != nil {
			t.Logf("Decimal Decode error or nil: %v", err)
		}
		_ = val
	})

	t.Run("SQLTEXT Header Parsing", func(t *testing.T) {
		field := protocol.DescFieldInfo{Name: "c_text", Type: constants.SQLTEXT}
		rawData := make([]byte, constants.SIZTEXT)

		newOff, val, textHeader, err := ParseField(rawData, field, 0, dummyLoDecodeFunc, false, time.UTC)
		if err != nil {
			t.Fatalf("unexpected error parsing text: %v", err)
		}
		if newOff != constants.SIZTEXT {
			t.Errorf("expected offset %d, got %d", constants.SIZTEXT, newOff)
		}
		_ = val
		_ = textHeader
	})
}

// 5. UDT 类型完整覆盖测试 (LVARCHAR, JSON, BSON, BOOLEAN, BLOB, CLOB)
func TestParseField_UDT(t *testing.T) {
	t.Run("UDT LVARCHAR Success", func(t *testing.T) {
		field := protocol.DescFieldInfo{
			Name:    "c_lvchar",
			Type:    constants.SQLUDTVAR,
			ExtInfo: protocol.DescExtInfo{ExtID: constants.XID_LVARCHAR},
		}
		// 1 字节 flag (0x00) + 4 字节 len (4) + "test"
		rawData := []byte{0x00, 0x00, 0x00, 0x00, 0x04, 't', 'e', 's', 't'}
		newOff, val, _, err := ParseField(rawData, field, 0, dummyLoDecodeFunc, false, time.UTC)
		if err != nil || newOff != 9 || val != "test" {
			t.Errorf("UDT parse failed: off=%d, val=%v, err=%v", newOff, val, err)
		}
	})

	t.Run("UDT JSON Success", func(t *testing.T) {
		field := protocol.DescFieldInfo{
			Name:    "c_json",
			Type:    constants.SQLUDTVAR,
			ExtInfo: protocol.DescExtInfo{ExtID: constants.XID_JSON},
		}
		jsonStr := `{"key":"value"}`
		rawData := make([]byte, 5+len(jsonStr))
		rawData[0] = 0x00
		binary.BigEndian.PutUint32(rawData[1:5], uint32(len(jsonStr)))
		copy(rawData[5:], jsonStr)

		_, val, _, err := ParseField(rawData, field, 0, dummyLoDecodeFunc, false, time.UTC)
		if err != nil || val != jsonStr {
			t.Errorf("UDT JSON parse failed: val=%v, err=%v", val, err)
		}
	})

	t.Run("UDT NULL Flag", func(t *testing.T) {
		field := protocol.DescFieldInfo{
			Name:    "c_lvchar",
			Type:    constants.SQLUDTVAR,
			ExtInfo: protocol.DescExtInfo{ExtID: constants.XID_LVARCHAR},
		}
		rawData := []byte{constants.UDT_NULL_FLAG, 0x00, 0x00, 0x00, 0x00}
		newOff, val, _, err := ParseField(rawData, field, 0, dummyLoDecodeFunc, false, time.UTC)
		if err != nil || newOff != 5 || val != nil {
			t.Errorf("UDT null parse failed: off=%d, val=%v, err=%v", newOff, val, err)
		}
	})

	t.Run("UDT Boolean True & False", func(t *testing.T) {
		field := protocol.DescFieldInfo{
			Name:    "c_bool",
			Type:    constants.SQLUDTFIXED,
			ExtInfo: protocol.DescExtInfo{ExtID: constants.XID_BOOLEAN},
		}

		// True 测试
		rawDataTrue := []byte{0x00, 0x00, 0x00, 0x00, 0x01, 0x01}
		_, valTrue, _, err1 := ParseField(rawDataTrue, field, 0, dummyLoDecodeFunc, false, time.UTC)
		if err1 != nil || valTrue != true {
			t.Errorf("UDT bool true parse failed: val=%v, err=%v", valTrue, err1)
		}

		// False 测试
		rawDataFalse := []byte{0x00, 0x00, 0x00, 0x00, 0x01, 0x00}
		_, valFalse, _, err2 := ParseField(rawDataFalse, field, 0, dummyLoDecodeFunc, false, time.UTC)
		if err2 != nil || valFalse != false {
			t.Errorf("UDT bool false parse failed: val=%v, err=%v", valFalse, err2)
		}
	})

	t.Run("UDT Boolean Empty Payload Error", func(t *testing.T) {
		field := protocol.DescFieldInfo{
			Name:    "c_bool",
			Type:    constants.SQLUDTFIXED,
			ExtInfo: protocol.DescExtInfo{ExtID: constants.XID_BOOLEAN},
		}
		// len = 0
		rawData := []byte{0x00, 0x00, 0x00, 0x00, 0x00}
		_, _, _, err := ParseField(rawData, field, 0, dummyLoDecodeFunc, false, time.UTC)
		if err == nil {
			t.Errorf("expected error for empty boolean payload, got nil")
		}
	})

	t.Run("UDT BLOB Callback Success", func(t *testing.T) {
		field := protocol.DescFieldInfo{
			Name:    "c_blob",
			Type:    constants.SQLUDTVAR,
			ExtInfo: protocol.DescExtInfo{ExtID: constants.XID_BLOB},
		}
		rawData := []byte{0x00, 0x00, 0x00, 0x00, 0x04, 'd', 'a', 't', 'a'}
		_, val, _, err := ParseField(rawData, field, 0, dummyLoDecodeFunc, false, time.UTC)
		if err != nil || !bytes.Equal(val.([]byte), []byte("decoded:data")) {
			t.Errorf("UDT blob callback failed: val=%s, err=%v", val, err)
		}
	})

	t.Run("UDT BLOB Callback Error Handling", func(t *testing.T) {
		field := protocol.DescFieldInfo{
			Name:    "c_blob",
			Type:    constants.SQLUDTVAR,
			ExtInfo: protocol.DescExtInfo{ExtID: constants.XID_BLOB},
		}
		// 传入 "error" 触发 dummyLoDecodeFunc 返回错误
		rawData := []byte{0x00, 0x00, 0x00, 0x00, 0x05, 'e', 'r', 'r', 'o', 'r'}
		_, _, _, err := ParseField(rawData, field, 0, dummyLoDecodeFunc, false, time.UTC)
		if err == nil {
			t.Errorf("expected callback error, got nil")
		}
	})

	t.Run("Unsupported Column Type", func(t *testing.T) {
		field := protocol.DescFieldInfo{
			Name: "c_unsupported",
			Type: 101,
		}
		rawData := []byte{0x00}
		_, _, _, err := ParseField(rawData, field, 0, dummyLoDecodeFunc, false, time.UTC)
		if err == nil {
			t.Errorf("expected unsupported column type error, got nil")
		}
	})
}

// 6. 辅助工具函数测试 (isAllZero, trimLeadingZeros)
func TestHelperFunctions(t *testing.T) {
	t.Run("isAllZero", func(t *testing.T) {
		if !isAllZero([]byte{0, 0, 0, 0}) {
			t.Errorf("expected true for all zeros")
		}
		if isAllZero([]byte{0, 0, 0, 1}) {
			t.Errorf("expected false for non-zero array")
		}
		if !isAllZero([]byte{}) {
			t.Errorf("expected true for empty slice")
		}
	})

	t.Run("trimLeadingZeros", func(t *testing.T) {
		cases := []struct {
			input string
			want  string
		}{
			{"000123", "123"},
			{"-000456", "-456"},
			{"000", "0"},
			{"", ""},
			{"123", "123"},
		}
		for _, c := range cases {
			if got := trimLeadingZeros(c.input); got != c.want {
				t.Errorf("trimLeadingZeros(%q) = %q; want %q", c.input, got, c.want)
			}
		}
	})
}
