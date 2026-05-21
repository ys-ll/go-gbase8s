// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package sc

import (
	"encoding/binary"
	"errors"
	"testing"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol"
)

func TestNewIdescribeResp(t *testing.T) {
	resp := NewIdescribeResp()
	if resp == nil {
		t.Fatal("expected non-nil idescribeResponse")
	}

	if resp.sqType != constants.SQ_IDESCRIBE {
		t.Fatalf("expected sqType %d, got %d", constants.SQ_IDESCRIBE, resp.sqType)
	}
}

func TestIdescribeResponseDecodeMsg(t *testing.T) {
	tests := []struct {
		name      string
		readNFunc func(n int) ([]byte, error)
		expectErr bool
		validate  func(t *testing.T, resp interface{})
	}{
		{
			name: "read header error",
			readNFunc: func(n int) ([]byte, error) {
				return nil, errors.New("read header failed")
			},
			expectErr: true,
		},
		{
			name: "field count exceeds limit",
			readNFunc: func(n int) ([]byte, error) {
				buf := make([]byte, 2)

				binary.BigEndian.PutUint16(buf, MaxFieldCount+1)

				return buf, nil
			},
			expectErr: true,
		},
		{
			name: "decode empty fields success",
			readNFunc: func(n int) ([]byte, error) {
				buf := make([]byte, 2)

				binary.BigEndian.PutUint16(buf, 0)

				return buf, nil
			},
			validate: func(t *testing.T, r interface{}) {
				resp := r.(*protocol.IdescResponse)

				if resp.FieldCnt != 0 {
					t.Fatalf("expected FieldCnt 0, got %d", resp.FieldCnt)
				}

				if len(resp.Fields) != 0 {
					t.Fatalf("expected empty Fields, got %d", len(resp.Fields))
				}
			},
		},
		{
			name: "read field type error",
			readNFunc: func() func(int) ([]byte, error) {
				callCount := 0

				return func(n int) ([]byte, error) {
					callCount++

					if callCount == 1 {
						buf := make([]byte, 2)

						binary.BigEndian.PutUint16(buf, 1)

						return buf, nil
					}

					return nil, errors.New("read field type failed")
				}
			}(),
			expectErr: true,
		},
		{
			name: "read field length error",
			readNFunc: func() func(int) ([]byte, error) {
				callCount := 0

				return func(n int) ([]byte, error) {
					callCount++

					switch callCount {
					case 1:
						buf := make([]byte, 2)
						binary.BigEndian.PutUint16(buf, 1)
						return buf, nil

					case 2:
						buf := make([]byte, 2)
						binary.BigEndian.PutUint16(buf, constants.SQLINT)
						return buf, nil
					}

					return nil, errors.New("read length failed")
				}
			}(),
			expectErr: true,
		},
		{
			name: "decode simple type success",
			readNFunc: func() func(int) ([]byte, error) {
				callCount := 0

				return func(n int) ([]byte, error) {
					callCount++

					switch callCount {
					case 1:
						buf := make([]byte, 2)
						binary.BigEndian.PutUint16(buf, 1)
						return buf, nil

					case 2:
						buf := make([]byte, 2)
						binary.BigEndian.PutUint16(buf, constants.SQLINT)
						return buf, nil

					case 3:
						buf := make([]byte, 4)
						binary.BigEndian.PutUint32(buf, 8)
						return buf, nil
					}

					return nil, errors.New("unexpected")
				}
			}(),
			validate: func(t *testing.T, r interface{}) {
				resp := r.(*protocol.IdescResponse)

				if resp.FieldCnt != 1 {
					t.Fatalf("expected FieldCnt 1, got %d", resp.FieldCnt)
				}

				if len(resp.Fields) != 1 {
					t.Fatalf("expected 1 field, got %d", len(resp.Fields))
				}

				field := resp.Fields[0]

				if field.SqlType != constants.SQLINT {
					t.Fatalf("expected SqlType %d, got %d", constants.SQLINT, field.SqlType)
				}

				if field.Length != 8 {
					t.Fatalf("expected Length 8, got %d", field.Length)
				}
			},
		},
		{
			name: "get ext info error",
			readNFunc: func() func(int) ([]byte, error) {
				callCount := 0

				return func(n int) ([]byte, error) {
					callCount++

					switch callCount {
					case 1:
						buf := make([]byte, 2)
						binary.BigEndian.PutUint16(buf, 1)
						return buf, nil

					case 2:
						buf := make([]byte, 2)
						binary.BigEndian.PutUint16(buf, 9999)
						return buf, nil
					}

					return nil, errors.New("get ext info failed")
				}
			}(),
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conn := &mockTransport{
				readNFunc: tt.readNFunc,
			}

			resp := &idescribeResponse{}

			result, err := resp.DecodeMsg(conn)

			if tt.expectErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}

				if result != nil {
					t.Fatalf("expected nil result, got %+v", result)
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if result == nil {
				t.Fatal("expected non-nil result")
			}

			if result.SqType != constants.SQ_IDESCRIBE {
				t.Fatalf("expected SqType %d, got %d", constants.SQ_IDESCRIBE, result.SqType)
			}

			if tt.validate != nil {
				tt.validate(t, result)
			}
		})
	}
}
