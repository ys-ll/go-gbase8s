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
// NewGetroutine
// =====================

func TestNewGetroutine(t *testing.T) {
	tests := []struct {
		name           string
		signature      string
		expectedSQType constants.SQLCommandType
		expectedFparam bool
		expectNil      bool
	}{
		{
			name:           "正常构造，SQType 应为 SQ_GETROUTINE",
			signature:      "test_signature",
			expectedSQType: constants.SQ_GETROUTINE,
			expectedFparam: false,
			expectNil:      false,
		},
		{
			name:           "空 signature",
			signature:      "",
			expectedSQType: constants.SQ_GETROUTINE,
			expectedFparam: false,
			expectNil:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewGetroutine(tt.signature)

			if tt.expectNil && g != nil {
				t.Errorf("期望返回 nil，但得到非 nil")
				return
			}
			if !tt.expectNil && g == nil {
				t.Errorf("期望返回非 nil，但得到 nil")
				return
			}
			if g.sqType != tt.expectedSQType {
				t.Errorf("SQType 不匹配：期望 %v，实际 %v", tt.expectedSQType, g.sqType)
			}
			if g.signature != tt.signature {
				t.Errorf("signature 不匹配：期望 %q，实际 %q", tt.signature, g.signature)
			}
			if g.sendFparam != tt.expectedFparam {
				t.Errorf("sendFparam 不匹配：期望 %v，实际 %v", tt.expectedFparam, g.sendFparam)
			}
		})
	}
}

// =====================
// EncodeMsg
// =====================

func TestGetroutineEncodeMsg(t *testing.T) {
	tests := []struct {
		name      string
		signature string
		expectErr bool
	}{
		{
			name:      "正常 signature 编码成功",
			signature: "test_signature",
			expectErr: false,
		},
		{
			name:      "空 signature 编码成功",
			signature: "",
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewGetroutine(tt.signature)

			got, err := g.EncodeMsg()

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
			// 校验前两字节为 SQ_GETROUTINE 的 uint16 大端序
			expectedType := uint16(constants.SQ_GETROUTINE)
			actualType := binary.BigEndian.Uint16(got[0:2])
			if actualType != expectedType {
				t.Errorf("sqType 不匹配：期望 0x%04X，实际 0x%04X", expectedType, actualType)
			}
		})
	}
}

// =====================
// PacketAttributes
// =====================

func TestGetroutinePacketAttributes(t *testing.T) {
	tests := []struct {
		name           string
		signature      string
		expectedLabel  string
		expectedSigKey string
		expectedFpKey  string
		expectedFpVal  bool
	}{
		{
			name:           "返回正确 label 和属性",
			signature:      "test_signature",
			expectedLabel:  constants.SQ_GETROUTINE.String(),
			expectedSigKey: "Signature",
			expectedFpKey:  "SendFparam",
			expectedFpVal:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewGetroutine(tt.signature)

			label, attrs := g.PacketAttributes()

			if label != tt.expectedLabel {
				t.Errorf("label 不匹配：期望 %q，实际 %q", tt.expectedLabel, label)
			}
			if len(attrs) != 2 {
				t.Errorf("attrs 长度不匹配：期望 2，实际 %d", len(attrs))
				return
			}
			if attrs[0].Key != tt.expectedSigKey {
				t.Errorf("attrs[0].Key 不匹配：期望 %q，实际 %q", tt.expectedSigKey, attrs[0].Key)
			}
			sigVal, ok := attrs[0].Value.(string)
			if !ok {
				t.Errorf("attrs[0].Value 类型断言失败，期望 string")
				return
			}
			if sigVal != tt.signature {
				t.Errorf("attrs[0].Value 不匹配：期望 %q，实际 %q", tt.signature, sigVal)
			}
			if attrs[1].Key != tt.expectedFpKey {
				t.Errorf("attrs[1].Key 不匹配：期望 %q，实际 %q", tt.expectedFpKey, attrs[1].Key)
			}
			fpVal, ok := attrs[1].Value.(bool)
			if !ok {
				t.Errorf("attrs[1].Value 类型断言失败，期望 bool")
				return
			}
			if fpVal != tt.expectedFpVal {
				t.Errorf("attrs[1].Value 不匹配：期望 %v，实际 %v", tt.expectedFpVal, fpVal)
			}
		})
	}
}

// =====================
// NewGetroutineResp
// =====================

func TestNewGetroutineResp(t *testing.T) {
	tests := []struct {
		name      string
		expectNil bool
	}{
		{
			name:      "正常构造，返回非 nil",
			expectNil: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewGetroutineResp()

			if tt.expectNil && g != nil {
				t.Errorf("期望返回 nil，但得到非 nil")
			}
			if !tt.expectNil && g == nil {
				t.Errorf("期望返回非 nil，但得到 nil")
			}
		})
	}
}

// =====================
// GetroutineResponse DecodeMsg
// =====================

func TestGetroutineRespDecodeMsg(t *testing.T) {
	tests := []struct {
		name            string
		handlerBytes    []byte
		expectedHandler uint32
		expectErr       bool
	}{
		{
			name:            "正常解码，返回正确 handler",
			handlerBytes:    []byte{0x00, 0x00, 0x00, 0x01},
			expectedHandler: 1,
			expectErr:       false,
		},
		{
			name:            "handler 为最大值",
			handlerBytes:    []byte{0xFF, 0xFF, 0xFF, 0xFF},
			expectedHandler: 0xFFFFFFFF,
			expectErr:       false,
		},
		{
			name:            "handler 为零值",
			handlerBytes:    []byte{0x00, 0x00, 0x00, 0x00},
			expectedHandler: 0,
			expectErr:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conn := &mockTransportWithData{readBuf: tt.handlerBytes}
			g := NewGetroutineResp()

			res, err := g.DecodeMsg(conn)

			if tt.expectErr && err == nil {
				t.Errorf("期望返回 error，但 err 为 nil")
				return
			}
			if !tt.expectErr && err != nil {
				t.Errorf("不期望 error，但得到：%v", err)
				return
			}
			if res.SqType != constants.SQ_GETROUTINE {
				t.Errorf("SqType 不匹配：期望 %v，实际 %v", constants.SQ_GETROUTINE, res.SqType)
			}
			if res.HandlerID != tt.expectedHandler {
				t.Errorf("Handler 不匹配：期望 %d，实际 %d", tt.expectedHandler, res.HandlerID)
			}
		})
	}
}
