// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package typeconv

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"
)

func TestGbsInt8_writeTo(t *testing.T) {
	v := GbsInt8{
		dataLow:  0x11223344,
		dataHigh: 0x55667788,
		Sign:     1,
	}

	buf := make([]byte, 12)

	offset := v.writeTo(buf, 0)

	if offset != 12 {
		t.Fatalf("unexpected offset: got=%d want=12", offset)
	}

	expected := []byte{
		0x44, 0x33, 0x22, 0x11, // low
		0x88, 0x77, 0x66, 0x55, // high
		0x01, 0x00, // sign
		0x00, 0x00, // padding
	}

	if !bytes.Equal(buf, expected) {
		t.Fatalf(
			"unexpected bytes:\n got=%x\nwant=%x",
			buf,
			expected,
		)
	}
}

func TestParseGbsInt8Bytes(t *testing.T) {

	tests := []struct {
		name string
		data [10]byte
		want int64
	}{
		{
			name: "positive",
			data: func() [10]byte {
				var data [10]byte

				binary.LittleEndian.PutUint32(
					data[0:4],
					100,
				)

				binary.LittleEndian.PutUint16(
					data[8:10],
					1,
				)

				return data
			}(),
			want: 100,
		},

		{
			name: "null",
			data: func() [10]byte {
				return [10]byte{}
			}(),
			want: 0,
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			got, err :=
				ParseGbsInt8Bytes(tt.data)

			if err != nil {
				t.Fatalf(
					"unexpected error: %v",
					err,
				)
			}

			if got != tt.want {
				t.Fatalf(
					"got=%d want=%d",
					got,
					tt.want,
				)
			}
		})
	}
}

func TestParseGbsInt8Bytes_InvalidSign(t *testing.T) {

	var data [10]byte

	binary.LittleEndian.PutUint16(
		data[8:10],
		2,
	)

	_, err :=
		ParseGbsInt8Bytes(data)

	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestDecodeInt8(t *testing.T) {

	tests := []struct {
		name string
		raw  []byte
		want any
	}{
		{
			name: "positive",
			raw: func() []byte {

				buf := make([]byte, 10)

				binary.BigEndian.PutUint16(
					buf[0:2],
					1,
				)

				binary.BigEndian.PutUint32(
					buf[2:6],
					100,
				)

				return buf
			}(),
			want: int64(100),
		},

		{
			name: "negative",
			raw: func() []byte {

				buf := make([]byte, 10)

				binary.BigEndian.PutUint16(
					buf[0:2],
					0xffff,
				)

				binary.BigEndian.PutUint32(
					buf[2:6],
					100,
				)

				return buf
			}(),
			want: int64(-100),
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			got, _ := DecodeInt8(tt.raw)

			if got != tt.want {

				t.Fatalf(
					"got=%v want=%v",
					got,
					tt.want,
				)
			}
		})
	}
}

func TestEncodeInt8(t *testing.T) {

	tests := []struct {
		name  string
		value int64
	}{
		{
			name:  "zero",
			value: 0,
		},

		{
			name:  "positive",
			value: 123456,
		},

		{
			name:  "negative",
			value: -123456,
		},

		{
			name:  "max_int64",
			value: math.MaxInt64,
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			raw :=
				EncodeInt8(tt.value)

			got, _ :=
				DecodeInt8(raw)

			if got != tt.value {

				t.Fatalf(
					"value=%d got=%v",
					tt.value,
					got,
				)
			}
		})
	}
}

func TestEncodeInt8_Length(t *testing.T) {

	raw :=
		EncodeInt8(100)

	if len(raw) != 10 {

		t.Fatalf(
			"unexpected encoded length: got=%d want=10",
			len(raw),
		)
	}
}

func TestEncodeInt8_NegativeFormat(t *testing.T) {

	raw :=
		EncodeInt8(-1)

	sign :=
		binary.BigEndian.Uint16(raw[0:2])

	if sign != 0xffff {

		t.Fatalf(
			"unexpected negative sign: got=%x want=ffff",
			sign,
		)
	}
}
