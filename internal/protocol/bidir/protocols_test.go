// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package bidir

import (
	"encoding/binary"
	"testing"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
)

// =====================
// NewProtocols
// =====================

func TestNewProtocols(t *testing.T) {
	tests := []struct {
		name           string
		expectedSQType constants.SQLCommandType
		expectNil      bool
	}{
		{
			name:           "正常构造，SQType 应为 SQ_PROTOCOLS",
			expectedSQType: constants.SQ_PROTOCOLS,
			expectNil:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := NewProtocols()

			if tt.expectNil && p != nil {
				t.Errorf("期望返回 nil，但得到非 nil")
				return
			}
			if !tt.expectNil && p == nil {
				t.Errorf("期望返回非 nil，但得到 nil")
				return
			}
			if p.sqType != tt.expectedSQType {
				t.Errorf("SQType 不匹配：期望 %v，实际 %v", tt.expectedSQType, p.sqType)
			}
			if string(p.sendProto) != string(sendProto) {
				t.Errorf("sendProto 不匹配：期望 %v，实际 %v", sendProto, p.sendProto)
			}
		})
	}
}

// =====================
// EncodeMsg
// =====================

func TestProtocolsEncodeMsg(t *testing.T) {
	tests := []struct {
		name      string
		expectErr bool
	}{
		{
			name:      "正常编码，返回非空字节",
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := NewProtocols()

			got, err := p.EncodeMsg()

			if tt.expectErr && err == nil {
				t.Errorf("期望返回 error，但 err 为 nil")
				return
			}
			if !tt.expectErr && err != nil {
				t.Errorf("不期望 error，但得到：%v", err)
				return
			}
			if len(got) < 2 {
				t.Errorf("编码结果过短：长度 %d", len(got))
				return
			}
			// 校验前两字节为 SQ_PROTOCOLS 的 uint16 大端序
			expectedType := uint16(constants.SQ_PROTOCOLS)
			actualType := binary.BigEndian.Uint16(got[0:2])
			if actualType != expectedType {
				t.Errorf("sqType 不匹配：期望 0x%04X，实际 0x%04X", expectedType, actualType)
			}
		})
	}
}

// =====================
// DecodeMsg
// =====================

// mockTransportWithData 可控制返回内容的 mock
type mockTransportWithData struct {
	mockTransport
	readBuf []byte
	readPos int
}

func (m *mockTransportWithData) ReadN(n int) ([]byte, error) {
	end := m.readPos + n
	if end > len(m.readBuf) {
		end = len(m.readBuf)
	}
	data := m.readBuf[m.readPos:end]
	m.readPos = end
	return data, nil
}

func newMockWithData(strLen uint16, payload []byte) *mockTransportWithData {
	header := make([]byte, 2)
	binary.BigEndian.PutUint16(header, strLen)
	buf := append(header, payload...)
	return &mockTransportWithData{readBuf: buf}
}

func TestProtocolsDecodeMsg(t *testing.T) {
	tests := []struct {
		name           string
		conn           *mockTransportWithData
		expectedSqType constants.SQLCommandType
		expectedLen    uint16
		expectedData   []byte
		expectErr      bool
	}{
		{
			name:           "正常解码，返回正确响应",
			conn:           newMockWithData(4, []byte{0x01, 0x02, 0x03, 0x04, 0x00}),
			expectedSqType: constants.SQ_PROTOCOLS,
			expectedLen:    4,
			expectedData:   []byte{0x01, 0x02, 0x03, 0x04, 0x00},
			expectErr:      false,
		},
		{
			name:           "payload 为空（strLen=0）",
			conn:           newMockWithData(0, []byte{0x00}),
			expectedSqType: constants.SQ_PROTOCOLS,
			expectedLen:    0,
			expectedData:   []byte{0x00},
			expectErr:      false,
		},
		{
			// strLen+1 在 uint16 上运算时 0xFFFF 会回绕成 0，导致响应体一个字节都不读
			name:           "strLen=0xFFFF 不回绕",
			conn:           newMockWithData(0xFFFF, make([]byte, 65536)),
			expectedSqType: constants.SQ_PROTOCOLS,
			expectedLen:    0xFFFF,
			expectedData:   make([]byte, 65536),
			expectErr:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := NewProtocols()

			res, err := p.DecodeMsg(tt.conn)

			if tt.expectErr && err == nil {
				t.Errorf("期望返回 error，但 err 为 nil")
				return
			}
			if !tt.expectErr && err != nil {
				t.Errorf("不期望 error，但得到：%v", err)
				return
			}
			if res.SqType != tt.expectedSqType {
				t.Errorf("SqType 不匹配：期望 %v，实际 %v", tt.expectedSqType, res.SqType)
			}
			if res.Len != tt.expectedLen {
				t.Errorf("Len 不匹配：期望 %d，实际 %d", tt.expectedLen, res.Len)
			}
			if len(res.Data) != len(tt.expectedData) {
				t.Errorf("Data 长度不匹配：期望 %d，实际 %d", len(tt.expectedData), len(res.Data))
			}
		})
	}
}

// =====================
// PacketAttributes
// =====================

func TestProtocolsPacketAttributes(t *testing.T) {
	tests := []struct {
		name          string
		expectedLabel string
		expectedKey   string
		expectedValue []byte
	}{
		{
			name:          "返回正确 label 和 SendProtocol 属性",
			expectedLabel: constants.SQ_PROTOCOLS.String(),
			expectedKey:   "SendProtocol",
			expectedValue: sendProto,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := NewProtocols()

			label, attrs := p.PacketAttributes()

			if label != tt.expectedLabel {
				t.Errorf("label 不匹配：期望 %q，实际 %q", tt.expectedLabel, label)
			}
			if len(attrs) != 1 {
				t.Errorf("attrs 长度不匹配：期望 1，实际 %d", len(attrs))
				return
			}
			if attrs[0].Key != tt.expectedKey {
				t.Errorf("attrs[0].Key 不匹配：期望 %q，实际 %q", tt.expectedKey, attrs[0].Key)
			}

			attr, ok := attrs[0].Value.([]byte)
			if !ok {
				t.Errorf("attrs[0].Value 类型断言失败，期望 []byte")
				return
			}
			if string(attr) != string(tt.expectedValue) {
				t.Errorf("attrs[0].Value 不匹配：期望 %v，实际 %v", tt.expectedValue, attr)
			}
		})
	}
}
