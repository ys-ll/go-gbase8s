// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"errors"
	"testing"

	"gitee.com/GBase8s/go-gbase8s/internal/protocol"
)

// ---------------- mock ----------------

type mockStmtExecutor struct {
	resp []any
	err  error
}

func (m *mockStmtExecutor) Execute(msgs ...Message) ([]any, error) {
	return m.resp, m.err
}

func (m *mockStmtExecutor) ExecuteSimple(msgs ...Message) error {
	return nil
}

// ---------------- tests ----------------

func TestNewStmtInput(t *testing.T) {
	conn := &mockTransport{}

	s := NewStmtInput(conn)

	if s == nil {
		t.Fatal("nil stmt input")
	}

	if s.Executor == nil {
		t.Fatal("nil executor")
	}
}

func TestStmtInputHandle(t *testing.T) {
	tests := []struct {
		name    string
		exec    PipeExecutor
		wantErr bool
	}{
		{
			name: "executor error",
			exec: &mockStmtExecutor{
				err: errors.New("pipeline err"),
			},
			wantErr: true,
		},
		{
			name: "empty response",
			exec: &mockStmtExecutor{
				resp: []any{},
			},
			wantErr: true,
		},
		{
			name: "invalid response type",
			exec: &mockStmtExecutor{
				resp: []any{
					"abc",
					123,
				},
			},
			wantErr: true,
		},
		{
			name: "nil idesc response",
			exec: &mockStmtExecutor{
				resp: []any{
					(*protocol.IdescResponse)(nil),
				},
			},
			wantErr: true,
		},
		{
			name: "single idesc response",
			exec: &mockStmtExecutor{
				resp: []any{
					&protocol.IdescResponse{},
				},
			},
			wantErr: false,
		},
		{
			name: "mixed response types",
			exec: &mockStmtExecutor{
				resp: []any{
					"noise",
					&protocol.IdescResponse{},
					456,
				},
			},
			wantErr: false,
		},
		{
			name: "multiple idesc response",
			exec: &mockStmtExecutor{
				resp: []any{
					&protocol.IdescResponse{},
					&protocol.IdescResponse{},
				},
			},
			wantErr: false,
		},
		{
			name: "idesc response not first",
			exec: &mockStmtExecutor{
				resp: []any{
					1,
					2,
					&protocol.IdescResponse{},
				},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			s := &StmtInput{
				Executor: tt.exec,
			}

			resp, err := s.Handle(1)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}

			if resp == nil {
				t.Fatal("nil response")
			}
		})
	}
}
