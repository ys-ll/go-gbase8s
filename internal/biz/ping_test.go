// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"encoding/binary"
	"errors"
	"testing"
)

type mockPingQuery struct {
	fn func(sql string) ([][]byte, error)
}

func (m *mockPingQuery) Handle(sql string) ([][]byte, error) {
	return m.fn(sql)
}

func TestNewPing(t *testing.T) {
	p := NewPing(nil)

	if p == nil {
		t.Fatal("expected ping not nil")
	}

	if p.Query == nil {
		t.Fatal("expected query not nil")
	}

	// 关键：确保是 RawQuery 类型（避免未来被改坏）
	_, ok := p.Query.(*RawQuery)
	if !ok {
		t.Fatalf("expected *RawQuery, got %T", p.Query)
	}
}

func TestPingHandle(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		buf := make([]byte, 4)
		binary.BigEndian.PutUint32(buf, 1)

		p := &Ping{
			Query: &mockPingQuery{
				fn: func(sql string) ([][]byte, error) {
					if sql != pingMsg {
						t.Fatalf("expected pingMsg got %s", sql)
					}
					return [][]byte{buf}, nil
				},
			},
		}

		if err := p.Handle(); err != nil {
			t.Fatalf("success unexpected error: %v", err)
		}
	})

	t.Run("query_error", func(t *testing.T) {
		expected := errors.New("query failed")

		p := &Ping{
			Query: &mockPingQuery{
				fn: func(sql string) ([][]byte, error) {
					return nil, expected
				},
			},
		}

		err := p.Handle()
		if err == nil {
			t.Fatal("query_error expected error")
		}
		if !errors.Is(err, expected) {
			t.Fatal("expected wrapped error")
		}
	})

	t.Run("invalid_response_length", func(t *testing.T) {
		buf := make([]byte, 4)
		binary.BigEndian.PutUint32(buf, 1)

		p := &Ping{
			Query: &mockPingQuery{
				fn: func(sql string) ([][]byte, error) {
					return [][]byte{}, nil
				},
			},
		}

		if err := p.Handle(); err == nil {
			t.Fatal("invalid_response_length expected error")
		}
	})

	t.Run("invalid_value", func(t *testing.T) {
		buf := make([]byte, 4)
		binary.BigEndian.PutUint32(buf, 0)

		p := &Ping{
			Query: &mockPingQuery{
				fn: func(sql string) ([][]byte, error) {
					return [][]byte{buf}, nil
				},
			},
		}

		if err := p.Handle(); err == nil {
			t.Fatal("invalid_value expected error")
		}
	})
}
