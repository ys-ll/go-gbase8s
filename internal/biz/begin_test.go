// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"errors"
	"testing"
)

type mockBeginExecutor struct {
	executeSimpleFn func(msgs ...Message) error
}

func (m *mockBeginExecutor) ExecuteSimple(msgs ...Message) error {
	return m.executeSimpleFn(msgs...)
}

func (m *mockBeginExecutor) Execute(msgs ...Message) ([]interface{}, error) {
	return nil, nil
}

func TestNewBegin(t *testing.T) {
	b := NewBegin(nil)

	if b == nil {
		t.Fatal("expected begin not nil")
	}

	if b.executor == nil {
		t.Fatal("expected executor not nil")
	}
}

func TestBeginHandle(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mock := &mockBeginExecutor{
			executeSimpleFn: func(msgs ...Message) error {
				if len(msgs) != 2 {
					t.Fatalf("expected 2 messages, got %d", len(msgs))
				}
				return nil
			},
		}

		b := &Begin{
			executor: mock,
		}

		if err := b.Handle(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("execute_simple_error", func(t *testing.T) {
		expectedErr := errors.New("execute failed")

		mock := &mockBeginExecutor{
			executeSimpleFn: func(msgs ...Message) error {
				return expectedErr
			},
		}

		b := &Begin{
			executor: mock,
		}

		err := b.Handle()

		if err == nil {
			t.Fatal("expected error")
		}

		if !errors.Is(err, expectedErr) {
			t.Fatal("expected wrapped error")
		}
	})
}
