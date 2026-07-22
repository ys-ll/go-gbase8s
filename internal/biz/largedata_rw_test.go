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

type mockLargeFlowExecutor struct {
	resps      [][]any
	errs       []error
	simpleErrs []error

	execIdx   int
	simpleIdx int
}

func (m *mockLargeFlowExecutor) Execute(msgs ...Message) ([]any, error) {
	if m.execIdx >= len(m.resps) {
		return nil, nil
	}

	resp := m.resps[m.execIdx]

	var err error
	if m.execIdx < len(m.errs) {
		err = m.errs[m.execIdx]
	}

	m.execIdx++
	return resp, err
}

func (m *mockLargeFlowExecutor) ExecuteSimple(msgs ...Message) error {

	var err error

	if m.simpleIdx < len(m.simpleErrs) {
		err = m.simpleErrs[m.simpleIdx]
	}

	m.simpleIdx++
	return err
}

// ---------------- tests ----------------
func TestLargeDataHandleWriteData(t *testing.T) {

	tests := []struct {
		name      string
		exec      PipeExecutor
		wantErr   bool
		wantBytes []byte
	}{
		{
			name: "success",
			exec: &mockLargeFlowExecutor{
				resps: [][]any{
					{
						&protocol.GetroutineResponse{
							Handler: 10,
						},
					},
					{
						&protocol.FproutineResponse{
							Valuser: []protocol.PrintValue{
								{
									SqType: constants.SQLINT,
									Value:  int(66),
								},
								{
									SqType: constants.SQLUDTVAR,
									Value:  []byte("final-data"),
								},
							},
						},
					},
					{
						&protocol.GetroutineResponse{
							Handler: 20,
						},
					},
				},
			},
			wantBytes: []byte("final-data"),
		},
		{
			name: "close lo error",
			exec: &mockLargeFlowExecutor{
				resps: [][]any{
					{
						&protocol.GetroutineResponse{
							Handler: 1,
						},
					},
					{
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
					{
						&protocol.GetroutineResponse{
							Handler: 2,
						},
					},
				},
				simpleErrs: []error{
					nil,
					errors.New("close lo err"),
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			LoMap = make(map[string]uint32)

			l := &LargeData{
				executor: tt.exec,
			}

			data, err := l.HandleWriteData("hello")

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected err")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}

			if !bytes.Equal(data, tt.wantBytes) {
				t.Fatalf("want=%v got=%v", tt.wantBytes, data)
			}
		})
	}
}

func TestLargeDataHandleReadData(t *testing.T) {

	okStat := make([]byte, 644)

	// ParseGbsInt8 => 5
	okStat[13] = 5

	tests := []struct {
		name      string
		exec      PipeExecutor
		wantErr   bool
		wantBytes []byte
	}{
		{
			name: "success",
			exec: &mockLargeFlowExecutor{
				resps: [][]any{
					{
						&protocol.GetroutineResponse{
							Handler: 10,
						},
					},
					{
						&protocol.FproutineResponse{
							Valuser: []protocol.PrintValue{
								{
									SqType: constants.SQLINT,
									Value:  int(100),
								},
							},
						},
					},
					{
						&protocol.GetroutineResponse{
							Handler: 20,
						},
					},
					{
						&protocol.FproutineResponse{
							Valuser: []protocol.PrintValue{
								{
									SqType: constants.SQLUDTVAR,
									Value:  okStat,
								},
							},
						},
					},
					{
						&protocol.LodataResponse{
							Data: []byte("final-read"),
						},
					},
					{
						&protocol.GetroutineResponse{
							Handler: 30,
						},
					},
				},
				simpleErrs: []error{
					nil,
				},
			},
			wantBytes: []byte("final-read"),
		},
		{
			name: "close lo error",
			exec: &mockLargeFlowExecutor{
				resps: [][]any{
					{
						&protocol.GetroutineResponse{
							Handler: 1,
						},
					},
					{
						&protocol.FproutineResponse{
							Valuser: []protocol.PrintValue{
								{
									SqType: constants.SQLINT,
									Value:  int(99),
								},
							},
						},
					},
					{
						&protocol.GetroutineResponse{
							Handler: 2,
						},
					},
					{
						&protocol.FproutineResponse{
							Valuser: []protocol.PrintValue{
								{
									SqType: constants.SQLUDTVAR,
									Value:  okStat,
								},
							},
						},
					},
					{
						&protocol.LodataResponse{
							Data: []byte("world"),
						},
					},
					{
						&protocol.GetroutineResponse{
							Handler: 3,
						},
					},
				},
				simpleErrs: []error{
					errors.New("close err"),
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			LoMap = make(map[string]uint32)

			l := &LargeData{
				executor: tt.exec,
			}

			data, err := l.HandleReadData([]byte("blob"))

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected err")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}

			if !bytes.Equal(data, tt.wantBytes) {
				t.Fatalf("want=%v got=%v", tt.wantBytes, data)
			}
		})
	}
}
