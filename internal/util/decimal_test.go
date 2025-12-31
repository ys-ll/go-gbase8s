package util

import (
	"testing"
)

func TestLDecimal(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		src  []byte
		want string
	}{

		{
			name: "test6",
			src:  []byte{66, 90, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			want: "-0.0000001",
		},

		{
			name: "test123",
			src:  []byte{195, 1, 23, 45, 60, 0}, //
			want: "12345.6",
		},
		{
			name: "test1",
			src:  []byte{197, 12, 34, 56, 78, 90}, //
			want: "1234567890",
		},

		{
			name: "test0",
			src:  []byte{128, 0, 0, 0, 0, 0}, // "0.000"
			want: "0",
		},
		{
			name: "test1",
			src:  []byte{193, 1, 0, 0, 0, 0}, //
			want: "1",
		},

		{
			name: "test-1",
			src:  []byte{62, 99, 0, 0, 0, 0},
			want: "-1",
		},

		{
			name: "test123",
			src:  []byte{195, 1, 23, 45, 60, 0}, //
			want: "12345.6",
		},
		{
			name: "test1",
			src:  []byte{197, 12, 34, 56, 78, 90}, //
			want: "1234567890",
		},
		{
			name: "test2",
			src:  []byte{195, 1, 23, 45, 67, 80}, //
			want: "12345.678",
		},
		{
			name: "test3",
			src:  []byte{60, 98, 76, 54, 32, 20}, //
			want: "-12345.678",
		},
		{
			name: "test5",
			src:  []byte{195, 9, 99, 99, 99, 90}, //
			want: "99999.999",
		},
		{
			name: "test6",
			src:  []byte{60, 90, 0, 0, 0, 10}, //
			want: "-99999.999",
		},
		{
			name: "test7",
			src:  []byte{0xc1, 01}, //
			want: "1",
		},
		{
			name: "test0",
			src:  []byte{0xe6, 0x01, 0x4f, 0x4c, 0x5d, 0x0d, 0x30, 0x3e, 0x1f, 0x39, 00, 00, 00, 00, 00, 00, 00, 00}, // 1.79769e+308
			want: "1.79769e+308",

			// 17976931348623157000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000,
			// 179769313486231570000000000000000000000000000000000000000000000000000000000
			// 1.79769e+308
		},
		{
			name: "test7",
			src:  []byte{0xc1, 00, 00, 00, 00, 00, 00, 00, 00, 0x0a}, //
			want: "0.000000000000001",
		},
		{
			name: "test001",
			src:  []byte{0xc0, 0x01, 00, 00, 00, 00}, //
			want: "0.01",
		},
		{
			name: "test-001",
			src:  []byte{0x3f, 0x63, 00, 00, 00, 00}, //
			want: "-0.01",
		},

		// c0 01 00 00 00 00
		//  0xC0 = 1100 0000 （二进制）

	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewDecimal(tt.src).ToString()
			if got != tt.want {
				t.Errorf("LDecimal() = %v, want %v", got, tt.want)
			}

		})
	}
}

/*
parser.Decimal{Exp:-64, Pos:1, Ndgts:0, Digits:[]uint8(nil)}   ===>   0
parser.Decimal{Exp:1, Pos:1, Ndgts:1, Digits:[]uint8{0x1}}   ====>   1
parser.Decimal{Exp:1, Pos:0, Ndgts:1, Digits:[]uint8{0x1}}   ===> -1




parser.Decimal{Exp:3, Pos:1, Ndgts:4, Digits:[]uint8{0x1, 0x17, 0x2d, 0x3c}}    12345.6
parser.Decimal{Exp:5, Pos:1, Ndgts:5, Digits:[]uint8{0xc, 0x22, 0x38, 0x4e, 0x5a}}  1234567890
parser.Decimal{Exp:3, Pos:1, Ndgts:5, Digits:[]uint8{0x1, 0x17, 0x2d, 0x43, 0x50}}   12345.678
parser.Decimal{Exp:3, Pos:0, Ndgts:5, Digits:[]uint8{0x1, 0x17, 0x2d, 0x43, 0x50}}   -12345.678
parser.Decimal{Exp:3, Pos:1, Ndgts:5, Digits:[]uint8{0x9, 0x63, 0x63, 0x63, 0x5a}}   99999.999
parser.Decimal{Exp:3, Pos:0, Ndgts:5, Digits:[]uint8{0x9, 0x63, 0x63, 0x63, 0x5a}} -99999.999


*/

func TestNewDecimalByStr(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		s    string
		want *decimal
	}{
		{
			name: "test7",
			s:    "1.001", //
			want: &decimal{
				Exp:    1,
				Pos:    1,
				Ndgts:  3,
				Digits: []byte{0x1, 0x0, 0x1},
			},
		},
		{
			name: "test7",
			s:    "0.01", //
			want: &decimal{
				Exp:    0,
				Pos:    1,
				Ndgts:  1,
				Digits: []byte{0x1},
			},
		},

		{
			name: "test7",
			s:    "-0.01", //
			want: &decimal{
				Exp:    0,
				Pos:    0,
				Ndgts:  1,
				Digits: []byte{0x1},
			},
		},

		{
			name: "test8",
			s:    "10000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000", //
			want: &decimal{
				Exp:    0,
				Pos:    0,
				Ndgts:  1,
				Digits: []byte{0x1},
			},
		},

		{
			name: "test9",
			s:    "0.000000000001", //
			want: &decimal{
				Exp:    -5,
				Pos:    0,
				Ndgts:  1,
				Digits: []byte{0x1},
			},
		},
		// c0 01 00 00 00 000.01
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewDecimalByStr(tt.s)
			// TODO: update the condition below to compare got with tt.want.
			if true {
				t.Errorf("NewDecimalByStr() = %#v, want %v", got, tt.want)
			}
		})
	}
}
