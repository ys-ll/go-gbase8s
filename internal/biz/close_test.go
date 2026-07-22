// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"errors"
	"testing"
)

type mockCloseExecutor struct {
	executeSimpleFn func(msgs ...Message) error
}

func (m *mockCloseExecutor) ExecuteSimple(msgs ...Message) error {
	return m.executeSimpleFn(msgs...)
}

func (m *mockCloseExecutor) Execute(msgs ...Message) ([]interface{}, error) {
	return nil, nil
}

func TestNewClose(t *testing.T) {
	c := NewClose(nil)

	if c == nil {
		t.Fatal("expected close not nil")
	}

	if c.executor == nil {
		t.Fatal("expected executor not nil")
	}
}

func TestCloseHandle(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mock := &mockCloseExecutor{
			executeSimpleFn: func(msgs ...Message) error {
				if len(msgs) != 3 {
					t.Fatalf("expected 3 messages, got %d", len(msgs))
				}
				return nil
			},
		}

		c := &Close{
			executor: mock,
		}

		if err := c.Handle(100); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("execute_simple_error", func(t *testing.T) {
		expectedErr := errors.New("execute failed")

		mock := &mockCloseExecutor{
			executeSimpleFn: func(msgs ...Message) error {
				return expectedErr
			},
		}

		c := &Close{
			executor: mock,
		}

		err := c.Handle(100)

		if err == nil {
			t.Fatal("expected error")
		}

		if !errors.Is(err, expectedErr) {
			t.Fatal("expected wrapped error")
		}
	})
}
