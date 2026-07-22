// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"errors"
	"testing"
)

type mockExitsExecutor struct {
	executeSimpleFn func(msgs ...Message) error
}

func (m *mockExitsExecutor) ExecuteSimple(msgs ...Message) error {
	return m.executeSimpleFn(msgs...)
}

func (m *mockExitsExecutor) Execute(msgs ...Message) ([]interface{}, error) {
	return nil, nil
}

func TestNewExits(t *testing.T) {
	e := NewExits(nil)

	if e == nil {
		t.Fatal("expected exits not nil")
	}

	if e.executor == nil {
		t.Fatal("expected executor not nil")
	}
}

func TestExitsHandle(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mock := &mockExitsExecutor{
			executeSimpleFn: func(msgs ...Message) error {
				if len(msgs) != 1 {
					t.Fatalf("expected 1 message, got %d", len(msgs))
				}

				return nil
			},
		}

		e := &Exits{
			executor: mock,
		}

		if err := e.Handle(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("execute_simple_error", func(t *testing.T) {
		expectedErr := errors.New("execute failed")

		mock := &mockExitsExecutor{
			executeSimpleFn: func(msgs ...Message) error {
				return expectedErr
			},
		}

		e := &Exits{
			executor: mock,
		}

		err := e.Handle()

		if err == nil {
			t.Fatal("expected error")
		}

		if !errors.Is(err, expectedErr) {
			t.Fatal("expected wrapped error")
		}
	})
}
