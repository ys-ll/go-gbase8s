// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package parser

import (
	"bytes"
	"errors"
	"testing"
	"time"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol"
)

func dummyLoEncodeFunc(s string) ([]byte, error) {
	if s == "error" {
		return nil, errors.New("encode error")
	}
	return []byte("encoded:" + s), nil
}

func TestNormalize(t *testing.T) {
	now := time.Now()
	valInt := 123
	var ptrNil *int

	tests := []struct {
		name     string
		input    any
		wantKind valueKind
		wantErr  bool
	}{
		{"Nil Input", nil, kindNull, false},
		{"Typed Pointer Nil", ptrNil, kindNull, false},
		{"Pointer To Int", &valInt, kindInt, false},
		{"Int Types", int32(42), kindInt, false},
		{"Uint Types", uint64(100), kindInt, false},
		{"Float Types", float64(3.14), kindFloat, false},
		{"Bool Type", true, kindBool, false},
		{"String Type", "gbase", kindString, false},
		{"Bytes Slice", []byte("bytes"), kindBytes, false},
		{"Time Type", now, kindTime, false},
		{"Unsupported Struct", struct{ Name string }{"test"}, kindNull, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bv, err := normalize(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("normalize() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && bv.kind != tt.wantKind {
				t.Errorf("normalize() kind = %v, want %v", bv.kind, tt.wantKind)
			}
		})
	}
}

func TestBindValue_Converters(t *testing.T) {
	t.Run("toString", func(t *testing.T) {
		now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
		tests := []struct {
			bv   bindValue
			want string
		}{
			{bindValue{kind: kindString, strVal: "str"}, "str"},
			{bindValue{kind: kindBytes, bytesVal: []byte("bin")}, "bin"},
			{bindValue{kind: kindInt, intVal: 100}, "100"},
			{bindValue{kind: kindFloat, floatVal: 3.14}, "3.14"},
			{bindValue{kind: kindBool, boolVal: true}, "true"},
			{bindValue{kind: kindTime, timeVal: now}, now.Format(constants.LayoutDt5)},
			{bindValue{kind: kindNull}, ""},
		}
		for _, tt := range tests {
			if got := tt.bv.toString(); got != tt.want {
				t.Errorf("toString() = %v, want %v", got, tt.want)
			}
		}
	})

	t.Run("toInt64", func(t *testing.T) {
		bvInt := bindValue{kind: kindInt, intVal: 50}
		if v, err := bvInt.toInt64(); err != nil || v != 50 {
			t.Errorf("toInt64() failed: %v, %v", v, err)
		}

		bvStr := bindValue{kind: kindString, strVal: "100"}
		if v, err := bvStr.toInt64(); err != nil || v != 100 {
			t.Errorf("toInt64() string parse failed: %v, %v", v, err)
		}

		bvInvalid := bindValue{kind: kindBool, boolVal: true}
		if _, err := bvInvalid.toInt64(); err == nil {
			t.Error("expected error for bool to int64")
		}
	})

	t.Run("toFloat64", func(t *testing.T) {
		bvFloat := bindValue{kind: kindFloat, floatVal: 2.718}
		if v, err := bvFloat.toFloat64(); err != nil || v != 2.718 {
			t.Errorf("toFloat64() failed: %v, %v", v, err)
		}

		bvInvalid := bindValue{kind: kindTime}
		if _, err := bvInvalid.toFloat64(); err == nil {
			t.Error("expected error for time to float64")
		}
	})

	t.Run("toBool", func(t *testing.T) {
		bvBool := bindValue{kind: kindBool, boolVal: true}
		if v, err := bvBool.toBool(); err != nil || !v {
			t.Errorf("toBool() failed: %v, %v", v, err)
		}

		bvInt := bindValue{kind: kindInt, intVal: 1}
		if v, err := bvInt.toBool(); err != nil || !v {
			t.Errorf("toBool() int failed: %v, %v", v, err)
		}

		bvStr := bindValue{kind: kindString, strVal: "true"}
		if v, err := bvStr.toBool(); err != nil || !v {
			t.Errorf("toBool() str failed: %v, %v", v, err)
		}

		bvInvalid := bindValue{kind: kindTime}
		if _, err := bvInvalid.toBool(); err == nil {
			t.Error("expected error for time to bool")
		}
	})
}

func TestInputField_NumericAndBasicTypes(t *testing.T) {
	tests := []struct {
		name    string
		val     any
		sqlType uint16
		wantErr bool
	}{
		{"NULL Value", nil, constants.SQLINT, false},
		{"SQLSMINT", int16(10), constants.SQLSMINT, false},
		{"SQLINT", int32(1000), constants.SQLINT, false},
		{"SQLINT8", int64(100000), constants.SQLINT8, false},
		{"SQLBIGINT", int64(9999999), constants.SQLBIGINT, false},
		{"SQLSMFLOAT", float32(1.23), constants.SQLSMFLOAT, false},
		{"SQLFLOAT", float64(1.2345678), constants.SQLFLOAT, false},
		{"SQLCHAR String", "test_char", constants.SQLCHAR, false},
		{"SQLTEXT", "text_payload", constants.SQLTEXT, false},
		{"Invalid Int Conversion", "not_a_number", constants.SQLINT, true},
		{"Unsupported Type", 123, 101, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := &bytes.Buffer{}
			field := protocol.IdescField{SqlType: tt.sqlType, Length: 10}
			err := InputField(buf, tt.val, field, time.UTC, dummyLoEncodeFunc)
			if (err != nil) != tt.wantErr {
				t.Fatalf("InputField() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && buf.Len() == 0 {
				t.Error("expected written bytes in buffer, got empty")
			}
		})
	}
}

func TestInputField_DateAndDateTime(t *testing.T) {
	now := time.Now()

	t.Run("SQLDATE from Time", func(t *testing.T) {
		buf := &bytes.Buffer{}
		field := protocol.IdescField{SqlType: constants.SQLDATE}
		if err := InputField(buf, now, field, time.UTC, dummyLoEncodeFunc); err != nil {
			t.Fatalf("SQLDATE time bind failed: %v", err)
		}
	})

	t.Run("SQLDATE from String", func(t *testing.T) {
		buf := &bytes.Buffer{}
		field := protocol.IdescField{SqlType: constants.SQLDATE}
		if err := InputField(buf, "2026-08-10", field, time.UTC, dummyLoEncodeFunc); err != nil {
			t.Fatalf("SQLDATE string bind failed: %v", err)
		}
	})

	t.Run("SQLDATE Invalid Kind", func(t *testing.T) {
		buf := &bytes.Buffer{}
		field := protocol.IdescField{SqlType: constants.SQLDATE}
		if err := InputField(buf, 12345, field, time.UTC, dummyLoEncodeFunc); err == nil {
			t.Error("expected error for invalid date input type")
		}
	})

	t.Run("SQLDTIME from Time", func(t *testing.T) {
		buf := &bytes.Buffer{}
		field := protocol.IdescField{SqlType: constants.SQLDTIME}
		if err := InputField(buf, now, field, time.UTC, dummyLoEncodeFunc); err != nil {
			t.Fatalf("SQLDTIME time bind failed: %v", err)
		}
	})
}

func TestInputField_UDTAndSendRecv(t *testing.T) {
	t.Run("UDT LVARCHAR/JSON/BSON", func(t *testing.T) {
		buf := &bytes.Buffer{}
		field := protocol.IdescField{
			SqlType: constants.SQLUDTVAR,
			ExtInfo: protocol.DescExtInfo{
				ExtID:       constants.XID_LVARCHAR,
				OwnerName:   "informix",
				ExtTypeName: "lvarchar",
			},
		}
		if err := InputField(buf, "lvarchar_data", field, time.UTC, dummyLoEncodeFunc); err != nil {
			t.Fatalf("UDT LVARCHAR bind failed: %v", err)
		}
	})

	t.Run("UDT BOOLEAN Success", func(t *testing.T) {
		buf := &bytes.Buffer{}
		field := protocol.IdescField{
			SqlType: constants.SQLUDTFIXED,
			ExtInfo: protocol.DescExtInfo{ExtID: constants.XID_BOOLEAN},
		}
		if err := InputField(buf, true, field, time.UTC, dummyLoEncodeFunc); err != nil {
			t.Fatalf("UDT BOOLEAN bind failed: %v", err)
		}
	})

	t.Run("UDT BOOLEAN Error", func(t *testing.T) {
		buf := &bytes.Buffer{}
		field := protocol.IdescField{
			SqlType: constants.SQLUDTFIXED,
			ExtInfo: protocol.DescExtInfo{ExtID: constants.XID_BOOLEAN},
		}
		if err := InputField(buf, "invalid_bool", field, time.UTC, dummyLoEncodeFunc); err == nil {
			t.Error("expected error for invalid bool string")
		}
	})

	t.Run("UDT BLOB Callback Success", func(t *testing.T) {
		buf := &bytes.Buffer{}
		field := protocol.IdescField{
			SqlType: constants.SQLUDTVAR,
			ExtInfo: protocol.DescExtInfo{ExtID: constants.XID_BLOB},
		}
		if err := InputField(buf, "blob_content", field, time.UTC, dummyLoEncodeFunc); err != nil {
			t.Fatalf("UDT BLOB bind failed: %v", err)
		}
	})

	t.Run("UDT BLOB Missing Handler", func(t *testing.T) {
		buf := &bytes.Buffer{}
		field := protocol.IdescField{
			SqlType: constants.SQLUDTVAR,
			ExtInfo: protocol.DescExtInfo{ExtID: constants.XID_BLOB},
		}
		if err := InputField(buf, "blob_content", field, time.UTC, nil); err == nil {
			t.Error("expected error when no callback handler is provided")
		}
	})

	t.Run("UDT Unsupported ExtID", func(t *testing.T) {
		buf := &bytes.Buffer{}
		field := protocol.IdescField{
			SqlType: constants.SQLUDTVAR,
			ExtInfo: protocol.DescExtInfo{ExtID: 99999},
		}
		if err := InputField(buf, "data", field, time.UTC, dummyLoEncodeFunc); err == nil {
			t.Error("expected error for unsupported UDT ExtID")
		}
	})

	t.Run("SQLSENDRECV Success", func(t *testing.T) {
		buf := &bytes.Buffer{}
		field := protocol.IdescField{
			SqlType: constants.SQLSENDRECV,
			ExtInfo: protocol.DescExtInfo{ExtID: constants.XID_IFX_LO_SPEC},
		}
		if err := InputField(buf, "lo_spec_data", field, time.UTC, dummyLoEncodeFunc); err != nil {
			t.Fatalf("SQLSENDRECV bind failed: %v", err)
		}
	})
}

func TestResolveDynamicType(t *testing.T) {
	tests := []struct {
		sqtype   uint16
		kind     valueKind
		expected uint16
	}{
		{constants.SQLUNKNOWN, kindInt, constants.SQLBIGINT},
		{constants.SQLUNKNOWN, kindFloat, constants.SQLFLOAT},
		// {constants.SQLUNKNOWN, kindBool, constants.SQLBOOL},
		{constants.SQLUNKNOWN, kindTime, constants.SQLDTIME},
		{constants.SQLUNKNOWN, kindBytes, constants.SQLBYTES},
		{constants.SQLUNKNOWN, kindString, constants.SQLVCHAR},
	}

	for _, tt := range tests {
		got, _ := resolveDynamicType(tt.kind, protocol.DescExtInfo{ExtID: 0})
		if got != tt.expected {
			t.Errorf("resolveDynamicType(%d, %v) = %d; want %d", tt.sqtype, tt.kind, got, tt.expected)
		}
	}
}

func TestEncodePrecisionField(t *testing.T) {
	// precision=10 (0x0A), scale=2 (0x02) => 0x0A02 = 2562
	got := encodePrecisionField(10, 2)
	want := uint16(0x0A02)
	if got != want {
		t.Errorf("encodePrecisionField(10, 2) = 0x%X; want 0x%X", got, want)
	}
}
