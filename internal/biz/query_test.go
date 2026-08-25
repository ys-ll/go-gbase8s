// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"errors"
	"testing"

	"gitee.com/GBase8s/go-gbase8s/internal/parser"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol"
)

// ---------------- mocks ----------------

type mockQueryExec struct {
	resp []any
	err  error
}

func (m *mockQueryExec) Execute(msgs ...Message) ([]any, error) {
	return m.resp, m.err
}

func (m *mockQueryExec) ExecuteSimple(msgs ...Message) error {
	return nil
}

// ---------------- tests ----------------

func TestNewQuery(t *testing.T) {
	conn := &mockTransport{}

	writer := parser.LoEncodeFunc(func(s string) ([]byte, error) {
		return []byte("ok"), nil
	})

	q := NewQuery(conn, writer)

	if q == nil {
		t.Fatal("nil")
	}
	if q.executor == nil {
		t.Fatal("executor nil")
	}
	if q.LargeWriter == nil {
		t.Fatal("writer nil")
	}
}

func TestQueryHandle(t *testing.T) {
	writerOK := parser.LoEncodeFunc(func(s string) ([]byte, error) {
		return []byte("data"), nil
	})

	writerErr := parser.LoEncodeFunc(func(s string) ([]byte, error) {
		return nil, errors.New("write err")
	})

	tests := []struct {
		name   string
		q      *Query
		desc   *protocol.IdescResponse
		args   []any
		err    bool
		descOK bool
	}{
		{
			name: "executor error",
			q: &Query{
				executor: &mockQueryExec{
					err: errors.New("x"),
				},
				LargeWriter: writerOK,
			},
			desc: &protocol.IdescResponse{},
			err:  true,
		},
		{
			name: "no desc response",
			q: &Query{
				executor: &mockQueryExec{
					resp: []any{"noise"},
				},
				LargeWriter: writerOK,
			},
			desc: &protocol.IdescResponse{},
			err:  false,
		},
		{
			name: "valid desc response",
			q: &Query{
				executor: &mockQueryExec{
					resp: []any{
						&protocol.DescResponse{},
					},
				},
				LargeWriter: writerOK,
			},
			desc:   &protocol.IdescResponse{},
			err:    false,
			descOK: true,
		},
		{
			name: "mixed responses",
			q: &Query{
				executor: &mockQueryExec{
					resp: []any{
						"noise",
						&protocol.DescResponse{},
						123,
					},
				},
				LargeWriter: writerOK,
			},
			desc:   &protocol.IdescResponse{},
			err:    false,
			descOK: true,
		},
		{
			name: "writer still works",
			q: &Query{
				executor: &mockQueryExec{
					resp: []any{
						&protocol.DescResponse{},
					},
				},
				LargeWriter: writerErr,
			},
			desc:   &protocol.IdescResponse{},
			err:    false,
			descOK: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			_, err := tt.q.Handle(1, tt.desc, []any{"a", "b"})

			if tt.err {
				if err == nil {
					t.Fatal("expected err")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}
		})
	}
}
