// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"bytes"
	"errors"
	"testing"

	"gitee.com/GBase8s/go-gbase8s/internal/protocol"
)

// ---------------- mock ----------------

type mockRawExecutor struct {
	resp []any
	err  error
}

func (m *mockRawExecutor) Execute(msgs ...Message) ([]interface{}, error) {
	return m.resp, m.err
}

func (m *mockRawExecutor) ExecuteSimple(msgs ...Message) error {
	return nil
}

// ---------------- tests ----------------

func TestNewRawQuery(t *testing.T) {
	conn := &mockTransport{}

	r := NewRawQuery(conn)

	if r == nil {
		t.Fatal("nil raw query")
	}

	if r.executor == nil {
		t.Fatal("nil executor")
	}
}

func TestRawQueryHandle(t *testing.T) {
	desc := &protocol.DescResponse{
		Fields: []protocol.DescFieldInfo{
			{
				Offset: 0,
				Len:    3,
			},
			{
				Offset: 3,
				Len:    3,
			},
		},
	}

	tuple := &protocol.TupleList{
		Tuples: []*protocol.TupleResponse{
			{
				FieldsData: []byte("abcdef"),
			},
		},
	}

	tests := []struct {
		name      string
		exec      PipeExecutor
		wantErr   bool
		wantCount int
	}{
		{
			name: "executor error",
			exec: &mockRawExecutor{
				err: errors.New("execute err"),
			},
			wantErr: true,
		},
		{
			name: "empty response",
			exec: &mockRawExecutor{
				resp: []any{},
			},
			wantErr: true,
		},
		{
			name: "only desc response",
			exec: &mockRawExecutor{
				resp: []any{
					desc,
				},
			},
			wantErr: true,
		},
		{
			name: "only tuple response",
			exec: &mockRawExecutor{
				resp: []any{
					tuple,
				},
			},
			wantErr: true,
		},
		{
			name: "invalid response types",
			exec: &mockRawExecutor{
				resp: []any{
					1,
					"abc",
				},
			},
			wantErr: true,
		},
		{
			name: "success",
			exec: &mockRawExecutor{
				resp: []any{
					desc,
					tuple,
				},
			},
			wantErr:   false,
			wantCount: 2,
		},
		{
			name: "mixed responses",
			exec: &mockRawExecutor{
				resp: []any{
					"noise",
					desc,
					123,
					tuple,
				},
			},
			wantErr:   false,
			wantCount: 2,
		},
		{
			name: "field offset out of range",
			exec: &mockRawExecutor{
				resp: []any{
					&protocol.DescResponse{
						Fields: []protocol.DescFieldInfo{{Offset: 4, Len: 10}},
					},
					&protocol.TupleList{
						Tuples: []*protocol.TupleResponse{{FieldsData: []byte("abcdef")}},
					},
				},
			},
			wantErr: true,
		},
		{
			name: "empty tuple list",
			exec: &mockRawExecutor{
				resp: []any{
					desc,
					&protocol.TupleList{},
				},
			},
			wantErr: true,
		},
		{
			name: "multiple desc and tuple",
			exec: &mockRawExecutor{
				resp: []any{
					desc,
					tuple,
					desc,
					tuple,
				},
			},
			wantErr:   false,
			wantCount: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			r := &RawQuery{
				executor: tt.exec,
			}

			res, err := r.Handle("select 1")

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected err")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}

			if len(res) != tt.wantCount {
				t.Fatalf("want %d got %d", tt.wantCount, len(res))
			}

			if !bytes.Equal(res[0], []byte("abc")) {
				t.Fatalf("unexpected first field: %s", string(res[0]))
			}

			if !bytes.Equal(res[1], []byte("def")) {
				t.Fatalf("unexpected second field: %s", string(res[1]))
			}
		})
	}
}
