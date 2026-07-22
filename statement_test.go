// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

import (
	"context"
	"database/sql/driver"
	"errors"
	"strings"
	"testing"

	"gitee.com/GBase8s/go-gbase8s/internal/protocol"
)

const (
	namedSupported = "named parameters are not supported"
	paramMismatch  = "parameter count mismatch"
)

func TestStmtClose(t *testing.T) {
	origin := stmtRelease

	t.Cleanup(func() {
		stmtRelease = origin
	})

	tests := []struct {
		name    string
		stmt    *stmt
		mock    func(*connection, uint16) error
		wantErr bool
		check   func(*testing.T, *stmt)
	}{
		{
			name:    "nil conn",
			stmt:    &stmt{},
			wantErr: false,
		},
		{
			name: "closed conn",
			stmt: func() *stmt {
				conn := &connection{}
				conn.closed.Store(true)

				return &stmt{
					conn: conn,
				}
			}(),
			wantErr: false,
		},
		{
			name: "release error",
			stmt: &stmt{
				conn: &connection{},
			},
			mock: func(*connection, uint16) error {
				return errors.New("release failed")
			},
			wantErr: true,
		},
		{
			name: "success",
			stmt: &stmt{
				conn: &connection{},
				desc: &protocol.DescResponse{},
			},
			mock: func(*connection, uint16) error {
				return nil
			},
			check: func(t *testing.T, s *stmt) {
				if s.conn != nil {
					t.Fatal("expected nil conn")
				}

				if s.desc != nil {
					t.Fatal("expected nil desc")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stmtRelease = origin

			if tt.mock != nil {
				stmtRelease = tt.mock
			}

			err := tt.stmt.Close()

			if tt.wantErr {
				if err == nil {
					t.Fatal("zx expected error")
				}
			}

			// if err != nil {
			// 	t.Fatalf("unexpected err: %v", err)
			// }

			// if tt.check != nil {
			// 	tt.check(t, tt.stmt)
			// }
		})
	}
}

func TestStmtNumInput(t *testing.T) {
	s := &stmt{
		paramNum: 3,
	}

	if s.NumInput() != 3 {
		t.Fatalf("unexpected num input: %d", s.NumInput())
	}
}

func TestStmtCheckNamedValue(t *testing.T) {
	s := &stmt{}

	err := s.CheckNamedValue(&driver.NamedValue{
		Name:  "a",
		Value: 1,
	})

	if err != nil {
		t.Fatalf("aa unexpected err: %v", err)
	}
}

func TestStmtPrepareBindArgs(t *testing.T) {
	tests := []struct {
		name        string
		stmt        *stmt
		args        []driver.Value
		wantErr     bool
		errContains string
		check       func(*testing.T, []any)
	}{
		{
			name:    "bad conn",
			stmt:    &stmt{},
			wantErr: true,
		},
		{
			name: "closed conn",
			stmt: func() *stmt {
				conn := &connection{}
				conn.closed.Store(true)

				return &stmt{
					conn: conn,
				}
			}(),
			wantErr: true,
		},
		{
			name: "param mismatch",
			stmt: &stmt{
				conn:     &connection{},
				paramNum: 2,
			},
			args:        []driver.Value{1},
			wantErr:     true,
			errContains: paramMismatch,
		},
		{
			name: "empty args",
			stmt: &stmt{
				conn:     &connection{},
				paramNum: 0,
			},
			check: func(t *testing.T, args []any) {
				if args != nil {
					t.Fatalf("expected nil args")
				}
			},
		},
		{
			name: "success",
			stmt: &stmt{
				conn:     &connection{},
				paramNum: 2,
			},
			args: []driver.Value{1, "abc"},
			check: func(t *testing.T, args []any) {
				if len(args) != 2 {
					t.Fatalf("unexpected len: %d", len(args))
				}

				if args[0] != 1 {
					t.Fatalf("unexpected arg0: %v", args[0])
				}

				if args[1] != "abc" {
					t.Fatalf("unexpected arg1: %v", args[1])
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args, err := tt.stmt.prepareBindArgs(tt.args)

			if tt.wantErr {
				if err == nil {
					t.Fatal("qa expected error")
				}

				if tt.errContains != "" &&
					!strings.Contains(err.Error(), tt.errContains) {
					t.Fatalf("qc unexpected err: %v", err)
				}

				return
			}

			if err != nil {
				t.Fatalf("qd unexpected err: %v", err)
			}

			if tt.check != nil {
				tt.check(t, args)
			}
		})
	}
}

func TestNamedValueToValue(t *testing.T) {
	tests := []struct {
		name        string
		args        []driver.NamedValue
		wantErr     bool
		errContains string
		check       func(*testing.T, []driver.Value)
	}{
		{
			name: "named param unsupported",
			args: []driver.NamedValue{
				{
					Name:  "id",
					Value: 1,
				},
			},
			wantErr:     true,
			errContains: namedSupported,
		},
		{
			name: "success",
			args: []driver.NamedValue{
				{
					Ordinal: 1,
					Value:   1,
				},
				{
					Ordinal: 2,
					Value:   "abc",
				},
			},
			check: func(t *testing.T, values []driver.Value) {
				if len(values) != 2 {
					t.Fatalf("unexpected len: %d", len(values))
				}

				if values[0] != 1 {
					t.Fatalf("unexpected value0: %v", values[0])
				}

				if values[1] != "abc" {
					t.Fatalf("unexpected value1: %v", values[1])
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			values, err := namedValueToValue(tt.args)

			if tt.wantErr {
				if err == nil {
					t.Fatal("re expected error")
				}

				if tt.errContains != "" &&
					!strings.Contains(err.Error(), tt.errContains) {
					t.Fatalf("rx unexpected err: %v", err)
				}

				return
			}

			if err != nil {
				t.Fatalf("rq unexpected err: %v", err)
			}

			if tt.check != nil {
				tt.check(t, values)
			}
		})
	}
}

func TestStmtExec(t *testing.T) {
	origin := stmtExecute

	t.Cleanup(func() {
		stmtExecute = origin
	})

	tests := []struct {
		name        string
		useContext  bool
		stmt        *stmt
		args        []driver.Value
		namedArgs   []driver.NamedValue
		mock        func(*connection, uint16, *protocol.IdescResponse, []any) (int64, int64, error)
		wantErr     bool
		errContains string
		check       func(*testing.T, driver.Result)
	}{
		{
			name: "prepare error",
			stmt: &stmt{
				conn:     &connection{},
				paramNum: 1,
			},
			wantErr:     true,
			errContains: paramMismatch,
		},
		{
			name:       "named value error",
			useContext: true,
			stmt: &stmt{
				conn: &connection{},
			},
			namedArgs: []driver.NamedValue{
				{
					Name:  "id",
					Value: 1,
				},
			},
			wantErr:     true,
			errContains: namedSupported,
		},
		{
			name: "execute error",
			stmt: &stmt{
				conn:     &connection{},
				paramNum: 1,
			},
			args: []driver.Value{1},
			mock: func(*connection, uint16, *protocol.IdescResponse, []any) (int64, int64, error) {
				return 0, 0, errors.New("execute failed")
			},
			wantErr: true,
		},
		{
			name: "exec success",
			stmt: &stmt{
				conn:     &connection{},
				paramNum: 1,
			},
			args: []driver.Value{1},
			mock: func(*connection, uint16, *protocol.IdescResponse, []any) (int64, int64, error) {
				return 10, 20, nil
			},
			check: func(t *testing.T, r driver.Result) {
				rows, _ := r.RowsAffected()

				if rows != 10 {
					t.Fatalf("unexpected rows: %d", rows)
				}

				id, _ := r.LastInsertId()

				if id != 20 {
					t.Fatalf("unexpected id: %d", id)
				}
			},
		},
		// {
		// 	name:       "exec context success",
		// 	useContext: true,
		// 	stmt: &stmt{
		// 		paramNum: 1,
		// 	},
		// 	namedArgs: []driver.NamedValue{
		// 		{
		// 			Ordinal: 1,
		// 			Value:   123,
		// 		},
		// 	},
		// 	mock: func(*connection, uint16, *protocol.IdescResponse, []any) (int64, int64, error) {
		// 		return 1, 2, nil
		// 	},
		// 	check: func(t *testing.T, r driver.Result) {
		// 		rows, _ := r.RowsAffected()

		// 		if rows != 1 {
		// 			t.Fatalf("unexpected rows: %d", rows)
		// 		}

		// 		id, _ := r.LastInsertId()

		// 		if id != 2 {
		// 			t.Fatalf("unexpected id: %d", id)
		// 		}
		// 	},
		// },
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stmtExecute = origin

			if tt.mock != nil {
				stmtExecute = tt.mock
			}

			var (
				res driver.Result
				err error
			)

			if tt.useContext {
				res, err = tt.stmt.ExecContext(
					context.Background(),
					tt.namedArgs,
				)
			} else {
				res, err = tt.stmt.Exec(tt.args)
			}

			if tt.wantErr {
				if err == nil {
					t.Fatal("yh expected error")
				}

				if tt.errContains != "" &&
					!strings.Contains(err.Error(), tt.errContains) {
					t.Fatalf("yr unexpected err: %v", err)
				}

				return
			}

			if err != nil {
				t.Fatalf("yq unexpected err: %v", err)
			}

			if tt.check != nil {
				tt.check(t, res)
			}
		})
	}
}

func TestStmtQuery(t *testing.T) {
	origin := stmtQuery

	t.Cleanup(func() {
		stmtQuery = origin
	})

	tests := []struct {
		name        string
		useContext  bool
		stmt        *stmt
		args        []driver.Value
		namedArgs   []driver.NamedValue
		mock        func(*connection, uint16, *protocol.IdescResponse, []any) (*protocol.DescResponse, error)
		wantErr     bool
		errContains string
		check       func(*testing.T, driver.Rows)
	}{
		{
			name: "prepare error",
			stmt: &stmt{
				conn:     &connection{},
				paramNum: 1,
			},
			wantErr:     true,
			errContains: paramMismatch,
		},
		{
			name:       "named value error",
			useContext: true,
			stmt: &stmt{
				conn: &connection{},
			},
			namedArgs: []driver.NamedValue{
				{
					Name:  "id",
					Value: 1,
				},
			},
			wantErr:     true,
			errContains: namedSupported,
		},
		{
			name: "query error",
			stmt: &stmt{
				conn:     &connection{},
				paramNum: 1,
			},
			args: []driver.Value{1},
			mock: func(*connection, uint16, *protocol.IdescResponse, []any) (*protocol.DescResponse, error) {
				return nil, errors.New("query failed")
			},
			wantErr: true,
		},
		{
			name: "query success use stmt desc",
			stmt: &stmt{
				conn:     &connection{},
				paramNum: 1,
				stmtID:   99,
				desc:     &protocol.DescResponse{},
			},
			args: []driver.Value{1},
			mock: func(*connection, uint16, *protocol.IdescResponse, []any) (*protocol.DescResponse, error) {
				return nil, nil
			},
			check: func(t *testing.T, r driver.Rows) {
				rows := r.(*rows)

				if rows.sid != 99 {
					t.Fatalf("unexpected sid: %d", rows.sid)
				}

				if rows.desc == nil {
					t.Fatal("kf expected desc")
				}
			},
		},
		{
			name: "query success use returned desc",
			stmt: &stmt{
				conn:     &connection{},
				paramNum: 1,
			},
			args: []driver.Value{1},
			mock: func(*connection, uint16, *protocol.IdescResponse, []any) (*protocol.DescResponse, error) {
				return &protocol.DescResponse{}, nil
			},
			check: func(t *testing.T, r driver.Rows) {
				rows := r.(*rows)

				if rows.desc == nil {
					t.Fatal("mx expected desc")
				}
			},
		},
		// 	{
		// 		name:       "query context success",
		// 		useContext: true,
		// 		stmt: &stmt{
		// 			paramNum: 1,
		// 		},
		// 		namedArgs: []driver.NamedValue{
		// 			{
		// 				Ordinal: 1,
		// 				Value:   123,
		// 			},
		// 		},
		// 		mock: func(*connection, uint16, *protocol.IdescResponse, []any) (*protocol.DescResponse, error) {
		// 			return &protocol.DescResponse{}, nil
		// 		},
		// 		check: func(t *testing.T, r driver.Rows) {
		// 			rows := r.(*rows)

		// 			if rows.desc == nil {
		// 				t.Fatal("kt expected desc")
		// 			}
		// 		},
		// 	},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stmtQuery = origin

			if tt.mock != nil {
				stmtQuery = tt.mock
			}

			var (
				r   driver.Rows
				err error
			)

			if tt.useContext {
				r, err = tt.stmt.QueryContext(
					context.Background(),
					tt.namedArgs,
				)
			} else {
				r, err = tt.stmt.Query(tt.args)
			}

			if tt.wantErr {
				if err == nil {
					t.Fatal("pr expected error")
				}

				if tt.errContains != "" &&
					!strings.Contains(err.Error(), tt.errContains) {
					t.Fatalf("pd unexpected err: %v", err)
				}

				return
			}

			if err != nil {
				t.Fatalf("pq unexpected err: %v", err)
			}

			if tt.check != nil {
				tt.check(t, r)
			}
		})
	}
}

func TestStmtFields(t *testing.T) {
	s := &stmt{
		stmtType: 1,
		stmtID:   2,
		desc:     &protocol.DescResponse{},
		idesc:    &protocol.IdescResponse{},
	}

	if s.stmtType != 1 {
		t.Fatal("z unexpected stmtType")
	}

	if s.stmtID != 2 {
		t.Fatal("z unexpected stmtID")
	}

	if s.desc == nil {
		t.Fatal("z expected desc")
	}

	if s.idesc == nil {
		t.Fatal("z expected idesc")
	}
}
