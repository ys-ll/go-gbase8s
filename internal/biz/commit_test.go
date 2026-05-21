// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"errors"
	"testing"
)

type mockCommitExecutor struct {
	executeSimpleFn func(msgs ...Message) error
}

func (m *mockCommitExecutor) ExecuteSimple(msgs ...Message) error {
	return m.executeSimpleFn(msgs...)
}

func (m *mockCommitExecutor) Execute(msgs ...Message) ([]interface{}, error) {
	return nil, nil
}

func TestNewCommit(t *testing.T) {
	c := NewCommit(nil)

	if c == nil {
		t.Fatal("expected commit not nil")
	}

	if c.Executor == nil {
		t.Fatal("expected executor not nil")
	}
}

func TestCommitHandle(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mock := &mockCommitExecutor{
			executeSimpleFn: func(msgs ...Message) error {
				if len(msgs) != 2 {
					t.Fatalf("expected 2 messages, got %d", len(msgs))
				}
				return nil
			},
		}

		c := &Commit{
			Executor: mock,
		}

		if err := c.Handle(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("execute_simple_error", func(t *testing.T) {
		expectedErr := errors.New("execute failed")

		mock := &mockCommitExecutor{
			executeSimpleFn: func(msgs ...Message) error {
				return expectedErr
			},
		}

		c := &Commit{
			Executor: mock,
		}

		err := c.Handle()

		if err == nil {
			t.Fatal("expected error")
		}

		if !errors.Is(err, expectedErr) {
			t.Fatal("expected wrapped error")
		}
	})
}
