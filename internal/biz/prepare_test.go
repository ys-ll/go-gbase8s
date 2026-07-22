// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"errors"
	"testing"

	"gitee.com/GBase8s/go-gbase8s/internal/protocol"
)

// ---------------- mock ----------------

type mockPrepareExecutor struct {
	resp []any
	err  error
}

func (m *mockPrepareExecutor) Execute(msgs ...Message) ([]any, error) {
	return m.resp, m.err
}

func (m *mockPrepareExecutor) ExecuteSimple(msgs ...Message) error {
	return nil
}

type mockStmtInputHandler struct {
	resp *protocol.IdescResponse
	err  error
}

func (m *mockStmtInputHandler) Handle(stmtID uint16) (*protocol.IdescResponse, error) {
	return m.resp, m.err
}

// ---------------- tests ----------------

func TestNewPrepare(t *testing.T) {
	conn := &mockTransport{}

	p := NewPrepare(conn)

	if p == nil {
		t.Fatal("nil prepare")
	}

	if p.executor == nil {
		t.Fatal("nil executor")
	}

	if p.StmtInput == nil {
		t.Fatal("nil stmt input")
	}
}

func TestCountSQLPlaceholders(t *testing.T) {
	tests := []struct {
		sql  string
		want uint16
	}{
		{
			sql:  "select * from t0",
			want: 0,
		},
		{
			sql:  "select * from t where id = ?",
			want: 1,
		},
		{
			sql:  "insert into t values (?, ?, ?)",
			want: 3,
		},
		{
			sql:  "select '?' from dual where id = ?",
			want: 1,
		},
		{
			sql:  `select "?" from dual where id = ?`,
			want: 1,
		},
		{
			sql:  `select '?', "?", ?`,
			want: 1,
		},
		{
			sql:  `select 'abc?def', "xxx?", ?, ?`,
			want: 2,
		},
		{
			sql:  "",
			want: 0,
		},
	}

	for _, tt := range tests {
		got := countSQLPlaceholders(tt.sql)

		if got != tt.want {
			t.Fatalf("sql=%s want=%d got=%d", tt.sql, tt.want, got)
		}
	}
}

func TestPrepareHandle(t *testing.T) {

	descResp := &protocol.DescResponse{
		StmtID: 100,
	}

	idescResp := &protocol.IdescResponse{}

	const testSqlConst = "select * from t where id=?"
	const testSqlConst2 = "select * from t"
	tests := []struct {
		name      string
		sql       string
		exec      PipeExecutor
		stmtInput StmtInputHandler
		wantErr   bool
		wantBind  uint16
		wantIDesc bool
	}{
		{
			name: "executor error",
			sql:  testSqlConst,
			exec: &mockPrepareExecutor{
				err: errors.New("exec err"),
			},
			stmtInput: &mockStmtInputHandler{},
			wantErr:   true,
		},
		{
			name: "no desc response",
			sql:  testSqlConst2,
			exec: &mockPrepareExecutor{
				resp: []any{
					"noise",
				},
			},
			stmtInput: &mockStmtInputHandler{},
			wantErr:   true,
		},
		{
			name: "no bind params",
			sql:  testSqlConst2,
			exec: &mockPrepareExecutor{
				resp: []any{
					descResp,
				},
			},
			stmtInput: &mockStmtInputHandler{},
			wantErr:   false,
			wantBind:  0,
			wantIDesc: false,
		},
		{
			name: "with bind params success",
			sql:  "select * from t where id=? and name=?",
			exec: &mockPrepareExecutor{
				resp: []any{
					descResp,
				},
			},
			stmtInput: &mockStmtInputHandler{
				resp: idescResp,
			},
			wantErr:   false,
			wantBind:  2,
			wantIDesc: true,
		},
		{
			name: "stmt input error",
			sql:  testSqlConst,
			exec: &mockPrepareExecutor{
				resp: []any{
					descResp,
				},
			},
			stmtInput: &mockStmtInputHandler{
				err: errors.New("stmt input err"),
			},
			wantErr: true,
		},
		{
			name: "mixed response types",
			sql:  testSqlConst,
			exec: &mockPrepareExecutor{
				resp: []any{
					1,
					"abc",
					descResp,
				},
			},
			stmtInput: &mockStmtInputHandler{
				resp: idescResp,
			},
			wantErr:   false,
			wantBind:  1,
			wantIDesc: true,
		},
		{
			name: "multiple desc responses",
			sql:  testSqlConst,
			exec: &mockPrepareExecutor{
				resp: []any{
					descResp,
					descResp,
				},
			},
			stmtInput: &mockStmtInputHandler{
				resp: idescResp,
			},
			wantErr:   false,
			wantBind:  1,
			wantIDesc: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			p := &Prepare{
				executor:  tt.exec,
				StmtInput: tt.stmtInput,
			}

			desc, idesc, err := p.Handle(tt.sql)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected err")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}

			if desc == nil {
				t.Fatal("nil desc")
			}

			if desc.BindNum != tt.wantBind {
				t.Fatalf("want bind=%d got=%d", tt.wantBind, desc.BindNum)
			}

			if tt.wantIDesc && idesc == nil {
				t.Fatal("expected idesc")
			}

			if !tt.wantIDesc && idesc != nil {
				t.Fatal("unexpected idesc")
			}
		})
	}
}
