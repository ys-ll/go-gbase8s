// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package bidir

import (
	"testing"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
)

func TestNewExit(t *testing.T) {
	tests := []struct {
		name           string
		expectedSQType constants.SQLCommandType
		expectNil      bool
	}{
		{
			name:           "正常构造，SQType 应为 SQ_EXIT",
			expectedSQType: constants.SQ_EXIT,
			expectNil:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := NewExit()

			if tt.expectNil && e != nil {
				t.Errorf("期望返回 nil，但得到非 nil")
				return
			}
			if !tt.expectNil && e == nil {
				t.Errorf("期望返回非 nil，但得到 nil")
				return
			}
			if e.SQType != tt.expectedSQType {
				t.Errorf("SQType 不匹配：期望 %v，实际 %v", tt.expectedSQType, e.SQType)
			}
		})
	}
}

func TestExitDecodeMsg(t *testing.T) {
	tests := []struct {
		name         string
		conn         *mockTransport
		expectedName string
		expectErr    bool
		expectNil    bool
	}{
		{
			name:         "正常 conn，返回正确 Name",
			conn:         &mockTransport{},
			expectedName: constants.SQ_EXIT.String(),
			expectErr:    false,
			expectNil:    false,
		},
		{
			name:         "conn 为 nil，实现未使用 conn 应正常返回",
			conn:         nil,
			expectedName: constants.SQ_EXIT.String(),
			expectErr:    false,
			expectNil:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := NewExit()

			res, err := e.DecodeMsg(tt.conn)

			if tt.expectErr && err == nil {
				t.Errorf("期望返回 error，但 err 为 nil")
				return
			}
			if !tt.expectErr && err != nil {
				t.Errorf("不期望 error，但得到：%v", err)
				return
			}
			if tt.expectNil && res != nil {
				t.Errorf("期望返回 nil，但得到非 nil")
				return
			}
			if !tt.expectNil && res == nil {
				t.Errorf("期望返回非 nil，但得到 nil")
				return
			}
			if res.Name != tt.expectedName {
				t.Errorf("Name 不匹配：期望 %q，实际 %q", tt.expectedName, res.Name)
			}
		})
	}
}
