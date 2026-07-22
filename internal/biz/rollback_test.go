// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"errors"
	"testing"
)

type mockRollbackExecutor struct {
	executeSimpleFn func(msgs ...Message) error
}

func (m *mockRollbackExecutor) ExecuteSimple(msgs ...Message) error {
	return m.executeSimpleFn(msgs...)
}

func (m *mockRollbackExecutor) Execute(msgs ...Message) ([]interface{}, error) {
	return nil, nil
}

func TestNewRollback(t *testing.T) {
	r := NewRollback(nil)

	if r == nil {
		t.Fatal("expected rollback not nil")
	}

	if r.executor == nil {
		t.Fatal("expected executor not nil")
	}
}

func TestRollbackHandle(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mock := &mockRollbackExecutor{
			executeSimpleFn: func(msgs ...Message) error {
				if len(msgs) != 2 {
					t.Fatalf("expected 2 messages, got %d", len(msgs))
				}
				return nil
			},
		}

		r := &Rollback{
			executor: mock,
		}

		if err := r.Handle(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("execute_simple_error", func(t *testing.T) {
		expectedErr := errors.New("execute failed")

		mock := &mockRollbackExecutor{
			executeSimpleFn: func(msgs ...Message) error {
				return expectedErr
			},
		}

		r := &Rollback{
			executor: mock,
		}

		err := r.Handle()
		if err == nil {
			t.Fatal("expected error")
		}

		if !errors.Is(err, expectedErr) {
			t.Fatalf("expected wrapped error")
		}
	})
}
