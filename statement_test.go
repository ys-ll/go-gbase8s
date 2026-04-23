// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

import (
	"context"
	"database/sql/driver"
	"testing"
)

// --- NumInput ---

func TestStmt_NumInput(t *testing.T) {
	s := &stmt{paramNum: 3}
	if s.NumInput() != 3 {
		t.Errorf("got %d, want 3", s.NumInput())
	}
}

// --- CheckNamedValue ---

func TestStmt_CheckNamedValue_AlwaysNil(t *testing.T) {
	s := &stmt{}
	err := s.CheckNamedValue(&driver.NamedValue{})
	if err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}

// --- Close ---

func TestStmt_Close_NilConn(t *testing.T) {
	s := &stmt{conn: nil}
	err := s.Close()
	if err != driver.ErrBadConn {
		t.Errorf("got %v, want ErrBadConn", err)
	}
}

func TestStmt_Close_ClosedConn(t *testing.T) {
	conn := &Connection{}
	conn.closed.Store(true)
	s := &stmt{conn: conn}
	err := s.Close()
	if err != driver.ErrBadConn {
		t.Errorf("got %v, want ErrBadConn", err)
	}
}

// --- prepareBindArgs ---

func TestStmt_PrepareBindArgs_NilConn(t *testing.T) {
	s := &stmt{conn: nil}
	_, err := s.prepareBindArgs(nil)
	if err != driver.ErrBadConn {
		t.Errorf("got %v, want ErrBadConn", err)
	}
}

func TestStmt_PrepareBindArgs_ClosedConn(t *testing.T) {
	conn := &Connection{}
	conn.closed.Store(true)
	s := &stmt{conn: conn}
	_, err := s.prepareBindArgs(nil)
	if err != driver.ErrBadConn {
		t.Errorf("got %v, want ErrBadConn", err)
	}
}

func TestStmt_PrepareBindArgs_CountMismatch(t *testing.T) {
	conn := &Connection{}
	conn.closed.Store(false)
	s := &stmt{conn: conn, paramNum: 2}
	_, err := s.prepareBindArgs([]driver.Value{"only_one"})
	if err == nil {
		t.Error("expected error for param count mismatch")
	}
}

func TestStmt_PrepareBindArgs_EmptyArgs(t *testing.T) {
	conn := &Connection{}
	conn.closed.Store(false)
	s := &stmt{conn: conn, paramNum: 0}
	params, err := s.prepareBindArgs([]driver.Value{})
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if params != nil {
		t.Error("expected nil params for empty args")
	}
}

func TestStmt_PrepareBindArgs_WithArgs(t *testing.T) {
	conn := &Connection{}
	conn.closed.Store(false)
	s := &stmt{conn: conn, paramNum: 2}
	params, err := s.prepareBindArgs([]driver.Value{"a", 1})
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if len(params) != 2 {
		t.Errorf("got %d params, want 2", len(params))
	}
}

// --- namedValueToValue ---

func TestNamedValueToValue_NoName(t *testing.T) {
	named := []driver.NamedValue{
		{Ordinal: 1, Value: "hello"},
		{Ordinal: 2, Value: 42},
	}
	vals, err := namedValueToValue(named)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if len(vals) != 2 {
		t.Errorf("got %d, want 2", len(vals))
	}
}

func TestNamedValueToValue_WithName_ReturnsError(t *testing.T) {
	named := []driver.NamedValue{
		{Name: "id", Ordinal: 1, Value: 1},
	}
	_, err := namedValueToValue(named)
	if err == nil {
		t.Error("expected error for named parameter")
	}
}

func TestNamedValueToValue_Empty(t *testing.T) {
	vals, err := namedValueToValue(nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if len(vals) != 0 {
		t.Errorf("got %d, want 0", len(vals))
	}
}

// --- Exec / Query (连接校验路径) ---

func TestStmt_Exec_NilConn(t *testing.T) {
	s := &stmt{conn: nil, paramNum: 0}
	_, err := s.Exec([]driver.Value{})
	if err == nil {
		t.Error("expected error for nil conn")
	}
}

func TestStmt_Query_NilConn(t *testing.T) {
	s := &stmt{conn: nil, paramNum: 0}
	_, err := s.Query([]driver.Value{})
	if err == nil {
		t.Error("expected error for nil conn")
	}
}

func TestStmt_ExecContext_NamedParam_ReturnsError(t *testing.T) {
	s := &stmt{conn: nil, paramNum: 1}
	_, err := s.ExecContext(context.TODO(), []driver.NamedValue{{Name: "x", Value: 1}})
	if err == nil {
		t.Error("expected error for named param")
	}
}

func TestStmt_QueryContext_NamedParam_ReturnsError(t *testing.T) {
	s := &stmt{conn: nil, paramNum: 1}
	_, err := s.QueryContext(context.TODO(), []driver.NamedValue{{Name: "x", Value: 1}})
	if err == nil {
		t.Error("expected error for named param")
	}
}
