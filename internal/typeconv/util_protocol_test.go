// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package typeconv

import (
	"testing"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
)

// pt 是 constants.ProtocolSupportType 的简写构造函数，让测试用例里的数字更紧凑。
func pt(v int) constants.ProtocolSupportType {
	return constants.ProtocolSupportType(v)
}

// TestProtocolIndex 覆盖：整除、边界（8 的倍数刚好进位到下一个字节）等情况。
func TestProtocolIndex(t *testing.T) {
	cases := []struct {
		name     string
		protocol constants.ProtocolSupportType
		want     constants.ProtocolSupportType
	}{
		{"id 0 -> byte 0", pt(0), pt(0)},
		{"id 7 -> still byte 0 (last bit of byte0)", pt(7), pt(0)},
		{"id 8 -> byte 1 (first bit of byte1)", pt(8), pt(1)},
		{"id 15 -> still byte 1", pt(15), pt(1)},
		{"id 16 -> byte 2", pt(16), pt(2)},
		{"id 71 -> byte 8 (last byte of a 9-byte array)", pt(71), pt(8)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := ProtocolIndex(c.protocol); got != c.want {
				t.Errorf("ProtocolIndex(%d) = %d, want %d", c.protocol, got, c.want)
			}
		})
	}
}

// TestProtocolBit 覆盖：每个字节内 8 个 bit 位置从 MSB 到 LSB 的正确映射。
func TestProtocolBit(t *testing.T) {
	cases := []struct {
		name     string
		protocol constants.ProtocolSupportType
		want     constants.ProtocolSupportType
	}{
		{"id%8==0 -> MSB (0x80)", pt(0), pt(0x80)},
		{"id%8==1 -> 0x40", pt(1), pt(0x40)},
		{"id%8==2 -> 0x20", pt(2), pt(0x20)},
		{"id%8==3 -> 0x10", pt(3), pt(0x10)},
		{"id%8==4 -> 0x08", pt(4), pt(0x08)},
		{"id%8==5 -> 0x04", pt(5), pt(0x04)},
		{"id%8==6 -> 0x02", pt(6), pt(0x02)},
		{"id%8==7 -> LSB (0x01)", pt(7), pt(0x01)},
		{"id 8 wraps back to MSB of next byte", pt(8), pt(0x80)},
		{"id 15 wraps to LSB", pt(15), pt(0x01)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := ProtocolBit(c.protocol); got != c.want {
				t.Errorf("ProtocolBit(%d) = 0x%02X, want 0x%02X", c.protocol, got, c.want)
			}
		})
	}
}

// TestSetProtocol 覆盖：单个 bit 置位、同一字节内多次置位互不覆盖（OR 语义）、
// 跨字节置位互不影响。
func TestSetProtocol(t *testing.T) {
	t.Run("sets a single bit at byte 0", func(t *testing.T) {
		parray := make([]constants.ProtocolSupportType, 4)
		SetProtocol(parray, pt(0))
		if parray[0] != pt(0x80) {
			t.Errorf("parray[0] = 0x%02X, want 0x80", parray[0])
		}
	})

	t.Run("multiple bits in same byte accumulate via OR, do not clobber each other", func(t *testing.T) {
		parray := make([]constants.ProtocolSupportType, 4)
		SetProtocol(parray, pt(0)) // MSB: 0x80
		SetProtocol(parray, pt(2)) // 0x20
		SetProtocol(parray, pt(7)) // LSB: 0x01
		want := pt(0x80 | 0x20 | 0x01)
		if parray[0] != want {
			t.Errorf("parray[0] = 0x%02X, want 0x%02X", parray[0], want)
		}
	})

	t.Run("bits in different bytes do not affect each other", func(t *testing.T) {
		parray := make([]constants.ProtocolSupportType, 4)
		SetProtocol(parray, pt(0))  // byte 0
		SetProtocol(parray, pt(16)) // byte 2
		if parray[0] != pt(0x80) {
			t.Errorf("parray[0] = 0x%02X, want 0x80", parray[0])
		}
		if parray[1] != pt(0) {
			t.Errorf("parray[1] = 0x%02X, want 0x00 (untouched)", parray[1])
		}
		if parray[2] != pt(0x80) {
			t.Errorf("parray[2] = 0x%02X, want 0x80", parray[2])
		}
	})

	t.Run("setting same protocol twice is idempotent", func(t *testing.T) {
		parray := make([]constants.ProtocolSupportType, 4)
		SetProtocol(parray, pt(5))
		SetProtocol(parray, pt(5))
		if parray[0] != pt(0x04) {
			t.Errorf("parray[0] = 0x%02X, want 0x04", parray[0])
		}
	})
}

// TestSetServerProtocolS 验证：函数在传入足够大的数组时不会 panic，
// 且函数体内列出的协议常量（首、中、尾各取样）在调用后确实被置位。
//
// 注意：SetProtocol/SetServerProtocolS 均未做数组边界检查，如果调用方传入的
// parray 长度小于 (最大协议常量值/8 + 1)，会直接 panic (index out of range)。
// 这里用一个足够宽裕的数组规避该风险，但建议源码层面补一个显式的长度校验，
// 而不是依赖调用方"猜"一个足够大的长度。
func TestSetServerProtocolS(t *testing.T) {
	const arraySize = 32 // 32*8=256 位，足够覆盖当前列出的所有协议常量
	parray := make([]constants.ProtocolSupportType, arraySize)

	SetServerProtocolS(parray) // 不应 panic

	// 抽样校验函数体内实际调用过 SetProtocol 的几个协议常量：
	// 取列表中第一个、中间附近一个、最后一个，覆盖"位于同一字节的不同协议
	// 是否都被正确置位"这一点，而不需要逐一列出全部 50+ 个常量。
	sample := []constants.ProtocolSupportType{
		constants.PROTOCOL_ASFVER,      // 列表首个
		constants.PROTOCOL_USVER9_0320, // 列表中段
		constants.PROTOCOL_USVER12_32k, // 列表最后一个
	}

	for _, protocol := range sample {
		idx := ProtocolIndex(protocol)
		bit := ProtocolBit(protocol)
		if int(idx) >= len(parray) {
			t.Fatalf("protocol %d maps to byte index %d, exceeds test array size %d; "+
				"increase arraySize in this test", protocol, idx, arraySize)
		}
		if parray[idx]&bit == 0 {
			t.Errorf("protocol %d (byte %d, bit 0x%02X) was not set by SetServerProtocolS", protocol, idx, bit)
		}
	}
}

// TestClientSupportsProtocol 基于 SendProto 硬编码字节，手工反推出的期望值
// (不复用 ProtocolIndex/ProtocolBit 的位运算公式，避免用被测函数验证自己)。
//
// SendProto[4] = 0x74 = 0111_0100，按 MSB→LSB 顺序对应 id 32..39：
// id32=0 id33=1 id34=1 id35=1 id36=0 id37=1 id38=0 id39=0
func TestClientSupportsProtocol(t *testing.T) {
	cases := []struct {
		name string
		id   constants.ProtocolSupportType
		want bool
	}{
		{"id 32 (byte4 bit7) unset", pt(32), false},
		{"id 33 (byte4 bit6) set", pt(33), true},
		{"id 34 (byte4 bit5) set", pt(34), true},
		{"id 35 (byte4 bit4) set", pt(35), true},
		{"id 36 (byte4 bit3) unset", pt(36), false},
		{"id 37 (byte4 bit2) set", pt(37), true},
		{"id 38 (byte4 bit1) unset", pt(38), false},
		{"id 39 (byte4 bit0) unset", pt(39), false},
		{"id 71 last valid bit in 9-byte array", pt(71), (0x14>>0)&1 == 1}, // SendProto[8]=0x14=0001_0100, bit0=0
		{"id 72 out of range returns false", pt(72), false},
		{"id far out of range returns false", pt(1000), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := ClientSupportsProtocol(c.id); got != c.want {
				t.Errorf("ClientSupportsProtocol(%d) = %v, want %v", c.id, got, c.want)
			}
		})
	}
}

// TestServerSupportsProtocol 基于 RecvProto 硬编码字节，手工反推出的期望值。
//
// RecvProto[4] = 0x7f = 0111_1111，按 MSB→LSB 顺序对应 id 32..39：
// id32=0，id33..39 全部为 1
func TestServerSupportsProtocol(t *testing.T) {
	cases := []struct {
		name string
		id   constants.ProtocolSupportType
		want bool
	}{
		{"id 32 (byte4 bit7) unset", pt(32), false},
		{"id 33 (byte4 bit6) set", pt(33), true},
		{"id 34 (byte4 bit5) set", pt(34), true},
		{"id 35 (byte4 bit4) set", pt(35), true},
		{"id 36 (byte4 bit3) set", pt(36), true},
		{"id 37 (byte4 bit2) set", pt(37), true},
		{"id 38 (byte4 bit1) set", pt(38), true},
		{"id 39 (byte4 bit0) set", pt(39), true},
		{"id 72 out of range returns false", pt(72), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := ServerSupportsProtocol(c.id); got != c.want {
				t.Errorf("ServerSupportsProtocol(%d) = %v, want %v", c.id, got, c.want)
			}
		})
	}
}

// TestSupportsProtocol 直接测试未导出的边界检查逻辑：
// 空切片、恰好等于数组长度*8 的边界值、nil 切片。
func TestSupportsProtocol(t *testing.T) {
	t.Run("empty data always returns false", func(t *testing.T) {
		if supportsProtocol([]byte{}, pt(0)) {
			t.Error("supportsProtocol with empty data should return false")
		}
	})

	t.Run("nil data always returns false", func(t *testing.T) {
		if supportsProtocol(nil, pt(0)) {
			t.Error("supportsProtocol with nil data should return false")
		}
	})

	t.Run("id exactly at len(data)*8 is out of range", func(t *testing.T) {
		data := []byte{0xff} // 1 byte, 有效 id 范围 0..7
		if supportsProtocol(data, pt(8)) {
			t.Error("supportsProtocol(id=8) with 1-byte data should be out of range (false)")
		}
	})

	t.Run("id at last valid bit of data is in range", func(t *testing.T) {
		data := []byte{0x01} // LSB set: bit0=1
		if !supportsProtocol(data, pt(7)) {
			t.Error("supportsProtocol(id=7) with data={0x01} should be true (LSB set)")
		}
	})
}
