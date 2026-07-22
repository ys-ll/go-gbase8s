// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"errors"
	"testing"

	"gitee.com/GBase8s/go-gbase8s/internal/protocol"
	"gitee.com/GBase8s/go-gbase8s/internal/transport"
)

// ---------------- mock ----------------

type mockExecutor struct {
	resp []any
	err  error
}

func (m *mockExecutor) Execute(msgs ...Message) ([]any, error) {
	return m.resp, m.err
}

func (m *mockExecutor) ExecuteSimple(msgs ...Message) error {
	return nil
}

// ---------------- tests ----------------

func TestNewFetch(t *testing.T) {
	var conn transport.Transport = &mockTransport{}

	f := NewFetch(conn)

	if f == nil {
		t.Fatal("nil")
	}

	if f.executor == nil {
		t.Fatal("executor nil")
	}
}

func TestFetchHandle(t *testing.T) {
	type tc struct {
		name string
		f    *Fetch
		stmt uint16
		desc *protocol.DescResponse

		wantLen int
		wantErr bool
	}

	tests := []tc{
		{
			name:    "nil desc",
			f:       &Fetch{executor: &mockExecutor{}},
			desc:    nil,
			wantErr: true,
		},
		{
			name: "executor error",
			f: &Fetch{
				executor: &mockExecutor{
					err: errors.New("x"),
				},
			},
			desc: &protocol.DescResponse{
				Fields:    nil,
				TupleSize: 10,
			},
			wantErr: true,
		},
		{
			name: "no tuple response",
			f: &Fetch{
				executor: &mockExecutor{
					resp: []any{"x"},
				},
			},
			desc: &protocol.DescResponse{
				Fields:    nil,
				TupleSize: 1,
			},
			wantLen: 0,
		},
		{
			name: "tuple list nil tuples",
			f: &Fetch{
				executor: &mockExecutor{
					resp: []any{
						&protocol.TupleList{Tuples: nil},
					},
				},
			},
			desc: &protocol.DescResponse{
				Fields:    nil,
				TupleSize: 1,
			},
			wantLen: 0,
		},
		{
			name: "tuple list ok",
			f: &Fetch{
				executor: &mockExecutor{
					resp: []any{
						&protocol.TupleList{
							Tuples: []*protocol.TupleResponse{
								{},
								{},
							},
						},
					},
				},
			},
			desc: &protocol.DescResponse{
				Fields:    nil,
				TupleSize: 2,
			},
			wantLen: 2,
		},
		{
			name: "mixed responses tuple not first",
			f: &Fetch{
				executor: &mockExecutor{
					resp: []any{
						"noise",
						&protocol.TupleList{
							Tuples: []*protocol.TupleResponse{{}},
						},
					},
				},
			},
			desc: &protocol.DescResponse{
				Fields:    nil,
				TupleSize: 1,
			},
			wantLen: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.name == "nil desc" {
				_, err := tt.f.Handle(tt.stmt, tt.desc)
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}

			res, err := tt.f.Handle(tt.stmt, tt.desc)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected err")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}

			if len(res) != tt.wantLen {
				t.Fatalf("want %d got %d", tt.wantLen, len(res))
			}
		})
	}
}
