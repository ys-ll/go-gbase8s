// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"errors"
	"testing"
)

type mockReleaseExecutor struct {
	fn func(msgs ...Message) error
}

func (m *mockReleaseExecutor) ExecuteSimple(msgs ...Message) error {
	return m.fn(msgs...)
}

func (m *mockReleaseExecutor) Execute(msgs ...Message) ([]interface{}, error) {
	return nil, nil
}

func TestNewRelease(t *testing.T) {
	r := NewRelease(nil)

	if r == nil {
		t.Fatal("expected release not nil")
	}

	if r.executor == nil {
		t.Fatal("expected executor not nil")
	}
}

func TestReleaseHandle(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mock := &mockReleaseExecutor{
			fn: func(msgs ...Message) error {
				if len(msgs) != 3 {
					t.Fatalf("expected 3 msgs got %d", len(msgs))
				}
				return nil
			},
		}

		r := &Release{
			executor: mock,
		}

		if err := r.Handle(123); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("execute_error", func(t *testing.T) {
		expected := errors.New("execute failed")

		mock := &mockReleaseExecutor{
			fn: func(msgs ...Message) error {
				return expected
			},
		}

		r := &Release{
			executor: mock,
		}

		err := r.Handle(123)

		if err == nil {
			t.Fatal("expected error")
		}

		if !errors.Is(err, expected) {
			t.Fatal("expected wrapped error")
		}
	})
}
