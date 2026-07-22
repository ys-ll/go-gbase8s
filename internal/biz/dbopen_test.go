// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"errors"
	"testing"
)

type mockDBOpenExecutor struct {
	executeSimpleFn func(msgs ...Message) error
}

func (m *mockDBOpenExecutor) ExecuteSimple(msgs ...Message) error {
	return m.executeSimpleFn(msgs...)
}

func (m *mockDBOpenExecutor) Execute(msgs ...Message) ([]interface{}, error) {
	return nil, nil
}

func TestNewDBOpen(t *testing.T) {
	d := NewDBOpen(nil)

	if d == nil {
		t.Fatal("expected dbopen not nil")
	}

	if d.executor == nil {
		t.Fatal("expected executor not nil")
	}
}

func TestDBOpenHandle(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mock := &mockDBOpenExecutor{
			executeSimpleFn: func(msgs ...Message) error {
				if len(msgs) != 2 {
					t.Fatalf("expected 2 messages, got %d", len(msgs))
				}
				return nil
			},
		}

		d := &DBOpen{
			executor: mock,
		}

		if err := d.Handle("testdb"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("execute_simple_error", func(t *testing.T) {
		expectedErr := errors.New("execute failed")

		mock := &mockDBOpenExecutor{
			executeSimpleFn: func(msgs ...Message) error {
				return expectedErr
			},
		}

		d := &DBOpen{
			executor: mock,
		}

		err := d.Handle("testdb")

		if err == nil {
			t.Fatal("expected error")
		}

		if !errors.Is(err, expectedErr) {
			t.Fatal("expected wrapped error")
		}
	})
}
