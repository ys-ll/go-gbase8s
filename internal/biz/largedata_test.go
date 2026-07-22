// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"bytes"
	"errors"
	"testing"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol"
)

// ---------------- mock ----------------

type mockLargeExecutor struct {
	resp []any
	err  error

	simpleErr error
}

func (m *mockLargeExecutor) Execute(msgs ...Message) ([]any, error) {
	return m.resp, m.err
}

func (m *mockLargeExecutor) ExecuteSimple(msgs ...Message) error {
	return m.simpleErr
}

// ---------------- tests ----------------

func TestNewLargeData(t *testing.T) {
	conn := &mockTransport{}

	l := NewLargeData(conn)

	if l == nil {
		t.Fatal("nil")
	}

	if l.executor == nil {
		t.Fatal("nil executor")
	}
}

func TestLargeDataHanderID(t *testing.T) {

	LoMap = make(map[string]uint32)

	tests := []struct {
		name    string
		sign    string
		exec    PipeExecutor
		want    uint32
		wantErr bool
	}{
		{
			name: "from cache",
			sign: "cached",
			exec: &mockLargeExecutor{},
			want: 99,
		},
		{
			name: "execute error abc",
			sign: "err",
			exec: &mockLargeExecutor{
				err: errors.New("exec errx err"),
			},
			wantErr: true,
		},
		{
			name: "empty response3",
			sign: "empty",
			exec: &mockLargeExecutor{
				resp: []any{},
			},
			want: 0,
		},
		{
			name: "success",
			sign: "ok",
			exec: &mockLargeExecutor{
				resp: []any{
					&protocol.GetroutineResponse{
						Handler: 123,
					},
				},
			},
			want: 123,
		},
		{
			name: "mixed responses5",
			sign: "mixed",
			exec: &mockLargeExecutor{
				resp: []any{
					"noise",
					&protocol.GetroutineResponse{
						Handler: 456,
					},
				},
			},
			want: 456,
		},
	}

	LoMap["cached"] = 99

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			l := &LargeData{
				executor: tt.exec,
			}

			got, err := l.handerID(tt.sign)

			if tt.wantErr {
				if err == nil {
					t.Fatal("gr expected err")
				}
				return
			}

			if err != nil {
				t.Fatalf("ih unexpected err: %v", err)
			}

			if got != tt.want {
				t.Fatalf("ik want=%d got=%d", tt.want, got)
			}
		})
	}
}

func TestLargeDataCreateLoSpec(t *testing.T) {

	tests := []struct {
		name      string
		exec      PipeExecutor
		wantFd    int16
		wantBytes []byte
		wantErr   bool
	}{
		{
			name: "execute error bcd",
			exec: &mockLargeExecutor{
				err: errors.New("exec x error"),
			},
			wantErr: true,
		},
		{
			name: "empty response1",
			exec: &mockLargeExecutor{
				resp: []any{},
			},
		},
		{
			name: "success",
			exec: &mockLargeExecutor{
				resp: []any{
					&protocol.FproutineResponse{
						Valuser: []protocol.PrintValue{
							{
								SqType: constants.SQLINT,
								Value:  int(88),
							},
							{
								SqType: constants.SQLUDTVAR,
								Value:  []byte("blob-data"),
							},
						},
					},
				},
			},
			wantFd:    88,
			wantBytes: []byte("blob-data"),
		},
		{
			name: "mixed responses1",
			exec: &mockLargeExecutor{
				resp: []any{
					"noise",
					&protocol.FproutineResponse{
						Valuser: []protocol.PrintValue{
							{
								SqType: constants.SQLINT,
								Value:  int(66),
							},
							{
								SqType: constants.SQLUDTVAR,
								Value:  []byte("abc"),
							},
						},
					},
				},
			},
			wantFd:    66,
			wantBytes: []byte("abc"),
		},
		{
			name: "invalid type assertion",
			exec: &mockLargeExecutor{
				resp: []any{
					&protocol.FproutineResponse{
						Valuser: []protocol.PrintValue{
							{
								SqType: constants.SQLINT,
								Value:  "bad",
							},
							{
								SqType: constants.SQLUDTVAR,
								Value:  123,
							},
						},
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			l := &LargeData{
				executor: tt.exec,
			}

			fd, data, err := l.createLoSpec(1)

			if tt.wantErr {
				if err == nil {
					t.Fatal("rte expected err")
				}
				return
			}

			if err != nil {
				t.Fatalf("ggf unexpected err: %v", err)
			}

			if fd != tt.wantFd {
				t.Fatalf("fgf want fd=%d got=%d", tt.wantFd, fd)
			}

			if !bytes.Equal(data, tt.wantBytes) {
				t.Fatalf("dfd want=%v got=%v", tt.wantBytes, data)
			}
		})
	}
}

func TestLargeDataOpenLoSpec(t *testing.T) {

	tests := []struct {
		name    string
		exec    PipeExecutor
		wantFd  int16
		wantErr bool
	}{
		{
			name: "execute error efg",
			exec: &mockLargeExecutor{
				err: errors.New("exec errors"),
			},
			wantErr: true,
		},
		{
			name: "empty response0",
			exec: &mockLargeExecutor{
				resp: []any{},
			},
		},
		{
			name: "success",
			exec: &mockLargeExecutor{
				resp: []any{
					&protocol.FproutineResponse{
						Valuser: []protocol.PrintValue{
							{
								SqType: constants.SQLINT,
								Value:  int(77),
							},
						},
					},
				},
			},
			wantFd: 77,
		},
		{
			name: "mixed responses2",
			exec: &mockLargeExecutor{
				resp: []any{
					1,
					&protocol.FproutineResponse{
						Valuser: []protocol.PrintValue{
							{
								SqType: constants.SQLINT,
								Value:  int(33),
							},
						},
					},
				},
			},
			wantFd: 33,
		},
		{
			name: "invalid int type",
			exec: &mockLargeExecutor{
				resp: []any{
					&protocol.FproutineResponse{
						Valuser: []protocol.PrintValue{
							{
								SqType: constants.SQLINT,
								Value:  "bad",
							},
						},
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			l := &LargeData{
				executor: tt.exec,
			}

			fd, err := l.openLoSpec(1, []byte("blob"))

			if tt.wantErr {
				if err == nil {
					t.Fatal("xxs expected err")
				}
				return
			}

			if err != nil {
				t.Fatalf("grd unexpected err: %v", err)
			}

			if fd != tt.wantFd {
				t.Fatalf("fre want=%d got=%d", tt.wantFd, fd)
			}
		})
	}
}

func TestLargeDataStatLoSpec(t *testing.T) {

	okData := make([]byte, 644)

	tests := []struct {
		name      string
		exec      PipeExecutor
		wantErr   bool
		wantBytes []byte
	}{
		{
			name: "execute err fg",
			exec: &mockLargeExecutor{
				err: errors.New("exec err error"),
			},
			wantErr: true,
		},
		{
			name: "invalid data len",
			exec: &mockLargeExecutor{
				resp: []any{
					&protocol.FproutineResponse{
						Valuser: []protocol.PrintValue{
							{
								SqType: constants.SQLUDTVAR,
								Value:  []byte("abc"),
							},
						},
					},
				},
			},
			wantErr: true,
		},
		{
			name: "success",
			exec: &mockLargeExecutor{
				resp: []any{
					&protocol.FproutineResponse{
						Valuser: []protocol.PrintValue{
							{
								SqType: constants.SQLUDTVAR,
								Value:  okData,
							},
						},
					},
				},
			},
			wantBytes: okData,
		},
		{
			name: "mixed responses3",
			exec: &mockLargeExecutor{
				resp: []any{
					"noise",
					&protocol.FproutineResponse{
						Valuser: []protocol.PrintValue{
							{
								SqType: constants.SQLUDTVAR,
								Value:  okData,
							},
						},
					},
				},
			},
			wantBytes: okData,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			l := &LargeData{
				executor: tt.exec,
			}

			data, err := l.statLoSpec(1, 1)

			if tt.wantErr {
				if err == nil {
					t.Fatal("red expected err")
				}
				return
			}

			if err != nil {
				t.Fatalf("gre unexpected err: %v", err)
			}

			if !bytes.Equal(data, tt.wantBytes) {
				t.Fatalf("oiufg want=%v got=%v", tt.wantBytes, data)
			}
		})
	}
}

func TestLargeDataWriteLo(t *testing.T) {

	tests := []struct {
		name    string
		exec    PipeExecutor
		wantErr bool
	}{
		{
			name: "success",
			exec: &mockLargeExecutor{},
		},
		{
			name: "execute simple error",
			exec: &mockLargeExecutor{
				simpleErr: errors.New("simple err"),
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			l := &LargeData{
				executor: tt.exec,
			}

			err := l.writeLo(1, 1, "abc")

			if tt.wantErr {
				if err == nil {
					t.Fatal("ofr expected err")
				}
				return
			}

			if err != nil {
				t.Fatalf("khg unexpected err: %v", err)
			}
		})
	}
}

func TestLargeDataReadLo(t *testing.T) {

	tests := []struct {
		name      string
		exec      PipeExecutor
		wantErr   bool
		wantBytes []byte
	}{
		{
			name: "execute err rt",
			exec: &mockLargeExecutor{
				err: errors.New("exec erres"),
			},
			wantErr: true,
		},
		{
			name: "empty response2",
			exec: &mockLargeExecutor{
				resp: []any{},
			},
		},
		{
			name: "success",
			exec: &mockLargeExecutor{
				resp: []any{
					&protocol.LodataResponse{
						Data: []byte("hello"),
					},
				},
			},
			wantBytes: []byte("hello"),
		},
		{
			name: "mixed responses4",
			exec: &mockLargeExecutor{
				resp: []any{
					1,
					&protocol.LodataResponse{
						Data: []byte("world"),
					},
				},
			},
			wantBytes: []byte("world"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			l := &LargeData{
				executor: tt.exec,
			}

			data, err := l.readLo(1, 1, 10)

			if tt.wantErr {
				if err == nil {
					t.Fatal("sd expected err")
				}
				return
			}

			if err != nil {
				t.Fatalf("ew unexpected err: %v", err)
			}

			if !bytes.Equal(data, tt.wantBytes) {
				t.Fatalf("gr want=%v got=%v", tt.wantBytes, data)
			}
		})
	}
}

func TestLargeDataCloseLo(t *testing.T) {

	tests := []struct {
		name    string
		exec    PipeExecutor
		wantErr bool
	}{
		{
			name: "success",
			exec: &mockLargeExecutor{},
		},
		{
			name: "execute simple error",
			exec: &mockLargeExecutor{
				simpleErr: errors.New("close err"),
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			l := &LargeData{
				executor: tt.exec,
			}

			err := l.closeLo(1, 1)

			if tt.wantErr {
				if err == nil {
					t.Fatal("tre expected err")
				}
				return
			}

			if err != nil {
				t.Fatalf("frd unexpected err: %v", err)
			}
		})
	}
}
