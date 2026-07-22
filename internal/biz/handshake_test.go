// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"errors"
	"testing"
)

type mockHandshakeExecutor struct {
	calls int

	fn func(call int, msgs ...Message) error
}

func (m *mockHandshakeExecutor) ExecuteSimple(msgs ...Message) error {
	m.calls++
	if m.fn != nil {
		return m.fn(m.calls, msgs...)
	}
	return nil
}

func (m *mockHandshakeExecutor) Execute(msgs ...Message) ([]interface{}, error) {
	return nil, nil
}

func TestNewHandshake(t *testing.T) {
	h := NewHandshake(nil)

	if h == nil {
		t.Fatal("expected handshake not nil")
	}

	if h.executor == nil {
		t.Fatal("expected executor not nil")
	}

	_, ok := h.executor.(*Pipeline)
	if !ok {
		t.Fatalf("expected *Pipeline, got %T", h.executor)
	}
}

func TestHandshakeHandle(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mock := &mockHandshakeExecutor{
			fn: func(call int, msgs ...Message) error {
				switch call {
				case 1:
					if len(msgs) != 2 {
						t.Fatalf("step1 expect 2 msgs got %d", len(msgs))
					}
				case 2:
					if len(msgs) != 2 {
						t.Fatalf("step2 expect 2 msgs got %d", len(msgs))
					}
				}
				return nil
			},
		}

		h := &Handshake{executor: mock}

		if err := h.Handle(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if mock.calls != 2 {
			t.Fatalf("expected 2 calls got %d", mock.calls)
		}
	})

	t.Run("first_step_error", func(t *testing.T) {
		expected := errors.New("step1 fail")

		mock := &mockHandshakeExecutor{
			fn: func(call int, msgs ...Message) error {
				return expected
			},
		}

		h := &Handshake{executor: mock}

		err := h.Handle()
		if err == nil {
			t.Fatal("expected error")
		}
		if !errors.Is(err, expected) {
			t.Fatal("expected wrapped error")
		}
	})

	t.Run("second_step_error", func(t *testing.T) {
		expected := errors.New("step2 fail")

		mock := &mockHandshakeExecutor{
			fn: func(call int, msgs ...Message) error {
				if call == 1 {
					return nil
				}
				return expected
			},
		}

		h := &Handshake{executor: mock}

		err := h.Handle()
		if err == nil {
			t.Fatal("expected error")
		}
		if !errors.Is(err, expected) {
			t.Fatal("expected wrapped error")
		}
	})
}
