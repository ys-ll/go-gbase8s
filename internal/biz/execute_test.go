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

func TestNewExecute(t *testing.T) {
	conn := transport.Transport(nil)

	writer := func(string) ([]byte, error) {
		return nil, nil
	}

	e := NewExecute(conn, writer)

	if e == nil {
		t.Fatal("expected Execute not nil")
	}

	if e.executor == nil {
		t.Fatal("expected Executor not nil")
	}

	if e.LargeWriter == nil {
		t.Fatal("expected LargeWriter not nil")
	}
}

// =======================
// mock executor
// =======================

type mockExecPipe struct {
	resp []interface{}
	err  error
}

func (m *mockExecPipe) Execute(msgs ...Message) ([]interface{}, error) {
	return m.resp, m.err
}

func (m *mockExecPipe) ExecuteSimple(msgs ...Message) error {
	return nil
}

//
// =======================
// tests
// =======================
//

func TestExecuteHandle(t *testing.T) {

	t.Run("success_insertdone_ref_serial", func(t *testing.T) {

		writer := func(s string) ([]byte, error) {
			return []byte("ok"), nil
		}

		ex := &Execute{
			executor: &mockExecPipe{
				resp: []interface{}{
					&protocol.InsertDoneResponse{
						RefSerialID: 100,
						SerialID:    10,
					},
					&protocol.DoneResponse{
						Rows:     3,
						SerialID: 50,
					},
				},
			},
			LargeWriter: writer,
		}

		affected, id, err := ex.Handle(1, &protocol.IdescResponse{}, []any{"a"})
		if err != nil {
			t.Fatalf("case:success_insertdone_ref_serial unexpected error: %v", err)
		}

		if affected != 3 {
			t.Fatalf("expected affected=3 got %d", affected)
		}

		if id != 100 {
			t.Fatalf("expected insertId=100 got %d", id)
		}
	})

	t.Run("success_fallback_serial", func(t *testing.T) {

		writer := func(s string) ([]byte, error) {
			return []byte("ok"), nil
		}

		ex := &Execute{
			executor: &mockExecPipe{
				resp: []interface{}{
					&protocol.InsertDoneResponse{
						RefSerialID: 0,
						SerialID:    77,
					},
					&protocol.DoneResponse{
						Rows:     2,
						SerialID: 88,
					},
				},
			},
			LargeWriter: writer,
		}

		affected, id, err := ex.Handle(1, &protocol.IdescResponse{}, []any{})
		if err != nil {
			t.Fatalf("case:success_fallback_serial unexpected error: %v", err)
		}

		if affected != 2 {
			t.Fatalf("expected affected=2 got %d", affected)
		}

		if id != 77 {
			t.Fatalf("expected insertId=77 got %d", id)
		}
	})

	t.Run("executor_error", func(t *testing.T) {

		ex := &Execute{
			executor: &mockExecPipe{
				err: errors.New("pipe fail"),
			},
			LargeWriter: func(s string) ([]byte, error) {
				return nil, nil
			},
		}

		_, _, err := ex.Handle(1, &protocol.IdescResponse{}, []any{})
		if err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("no_insertdone_use_done_serial", func(t *testing.T) {

		ex := &Execute{
			executor: &mockExecPipe{
				resp: []interface{}{
					&protocol.DoneResponse{
						Rows:     5,
						SerialID: 999,
					},
				},
			},
			LargeWriter: func(s string) ([]byte, error) {
				return []byte("ok"), nil
			},
		}

		affected, id, err := ex.Handle(1, &protocol.IdescResponse{}, []any{})
		if err != nil {
			t.Fatalf("case:no_insertdone_use_done_serial unexpected error: %v", err)
		}

		if affected != 5 {
			t.Fatalf("expected affected=5 got %d", affected)
		}

		if id != 999 {
			t.Fatalf("expected insertId=999 got %d", id)
		}
	})
}
