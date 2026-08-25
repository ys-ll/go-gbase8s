// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package protocol

import (
	"testing"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
	"gitee.com/GBase8s/go-gbase8s/internal/transport"
)

func TestEncodeMsg(t *testing.T) {
	tests := []struct {
		name        string
		sqType      constants.SQLCommandType
		expectErr   bool
		expectBytes []byte
	}{
		{
			name:        "正常编码 SQ_EOT",
			sqType:      constants.SQ_EOT,
			expectErr:   false,
			expectBytes: []byte{0x00, byte(constants.SQ_EOT)}, // uint16 大端序
		},
		{
			name:        "正常编码零值",
			sqType:      constants.SQLCommandType(0),
			expectErr:   false,
			expectBytes: []byte{0x00, 0x00},
		},
		{
			name:        "正常编码最大值",
			sqType:      constants.SQLCommandType(0xFFFF),
			expectErr:   false,
			expectBytes: []byte{0xFF, 0xFF},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := &BaseMessage{SQType: tt.sqType}

			got, err := b.EncodeMsg()

			if tt.expectErr && err == nil {
				t.Errorf("期望返回 error，但 err 为 nil")
				return
			}
			if !tt.expectErr && err != nil {
				t.Errorf("不期望 error，但得到：%v", err)
				return
			}
			if len(got) != len(tt.expectBytes) {
				t.Errorf("字节长度不匹配：期望 %d，实际 %d", len(tt.expectBytes), len(got))
				return
			}
			for i := range tt.expectBytes {
				if got[i] != tt.expectBytes[i] {
					t.Errorf("第 %d 字节不匹配：期望 0x%02X，实际 0x%02X", i, tt.expectBytes[i], got[i])
				}
			}
		})
	}
}

func TestPacketAttributes(t *testing.T) {
	tests := []struct {
		name          string
		sqType        constants.SQLCommandType
		expectedLabel string
		expectedAttrs []transport.PacketAttribute
	}{
		{
			name:          "SQ_EOT 返回正确 label 和空 attrs",
			sqType:        constants.SQ_EOT,
			expectedLabel: constants.SQ_EOT.String(),
			expectedAttrs: []transport.PacketAttribute{},
		},
		{
			name:          "零值返回对应 String() 和空 attrs",
			sqType:        constants.SQLCommandType(0),
			expectedLabel: constants.SQLCommandType(0).String(),
			expectedAttrs: []transport.PacketAttribute{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := &BaseMessage{SQType: tt.sqType}

			label, attrs := b.PacketAttributes()

			if label != tt.expectedLabel {
				t.Errorf("label 不匹配：期望 %q，实际 %q", tt.expectedLabel, label)
			}
			if len(attrs) != len(tt.expectedAttrs) {
				t.Errorf("attrs 长度不匹配：期望 %d，实际 %d", len(tt.expectedAttrs), len(attrs))
			}
		})
	}
}
