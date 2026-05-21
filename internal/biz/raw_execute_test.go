// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"errors"
	"testing"

	"gitee.com/GBase8s/go-gbase8s/internal/protocol"
)

type mockRawExec struct {
	fn func(msgs ...Message) ([]interface{}, error)
}

func (m *mockRawExec) Execute(msgs ...Message) ([]interface{}, error) {
	return m.fn(msgs...)
}

func (m *mockRawExec) ExecuteSimple(msgs ...Message) error {
	return nil
}

func TestNewRawExecute(t *testing.T) {
	r := NewRawExecute(nil)

	if r == nil {
		t.Fatal("expected raw execute not nil")
	}

	if r.Executor == nil {
		t.Fatal("expected executor not nil")
	}

	_, ok := r.Executor.(*Pipeline)
	if !ok {
		t.Fatalf("expected *Pipeline, got %T", r.Executor)
	}
}

func TestRawExecuteHandle(t *testing.T) {

	t.Run("success_insertdone_ref_serial", func(t *testing.T) {
		mock := &mockRawExec{
			fn: func(msgs ...Message) ([]interface{}, error) {
				return []interface{}{
					&protocol.InsertDoneResponse{
						RefSerialID: 100,
						SerialID:    10,
					},
					&protocol.DoneResponse{
						Rows:     3,
						SerialID: 50,
					},
				}, nil
			},
		}

		r := &RawExecute{Executor: mock}

		affected, id, err := r.Handle("insert sql")
		if err != nil {
			t.Fatalf("case:success_insertdone_ref_serial error: %v", err)
		}

		if affected != 3 {
			t.Fatalf("expected affected=3 got %d", affected)
		}

		if id != 100 {
			t.Fatalf("expected insertId=100 got %d", id)
		}
	})

	t.Run("success_insertdone_fallback_serial", func(t *testing.T) {
		mock := &mockRawExec{
			fn: func(msgs ...Message) ([]interface{}, error) {
				return []interface{}{
					&protocol.InsertDoneResponse{
						RefSerialID: 0,
						SerialID:    77,
					},
					&protocol.DoneResponse{
						Rows:     2,
						SerialID: 88,
					},
				}, nil
			},
		}

		r := &RawExecute{Executor: mock}

		_, id, err := r.Handle("insert sql")
		if err != nil {
			t.Fatalf("case:success_insertdone_fallback_serial1 unexpected error: %v", err)
		}

		if id != 77 {
			t.Fatalf("expected fallback insertId=77 got %d", id)
		}
	})

	t.Run("success_no_insertdone_use_done_serial", func(t *testing.T) {
		mock := &mockRawExec{
			fn: func(msgs ...Message) ([]interface{}, error) {
				return []interface{}{
					&protocol.DoneResponse{
						Rows:     5,
						SerialID: 999,
					},
				}, nil
			},
		}

		r := &RawExecute{Executor: mock}

		affected, id, err := r.Handle("update sql")
		if err != nil {
			t.Fatalf("case:success_no_insertdone_use_done_serial1 unexpected error: %v", err)
		}

		if affected != 5 {
			t.Fatalf("expected affected=5 got %d", affected)
		}

		if id != 999 {
			t.Fatalf("expected insertId=999 got %d", id)
		}
	})

	t.Run("executor_error", func(t *testing.T) {
		mock := &mockRawExec{
			fn: func(msgs ...Message) ([]interface{}, error) {
				return nil, errors.New("execute failed")
			},
		}

		r := &RawExecute{Executor: mock}

		_, _, err := r.Handle("sql")
		if err == nil {
			t.Fatal("expected error")
		}
	})
}
