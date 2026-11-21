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

func TestNewDescribeResp(t *testing.T) {
	resp := NewDescribeResp()
	if resp == nil {
		t.Fatal("expected non-nil describeResponse")
	}

	if resp.sqType != constants.SQ_DESCRIBE {
		t.Fatalf("expected sqType %d, got %d", constants.SQ_DESCRIBE, resp.sqType)
	}
}

func TestDescribeResponseDecodeMsg(t *testing.T) {
	tests := []struct {
		name      string
		readNFunc func(n int) ([]byte, error)
		expectErr bool
		validate  func(t *testing.T, resp *protocol.DescResponse)
	}{
		{
			name: "read header error",
			readNFunc: func(n int) ([]byte, error) {
				return nil, errors.New("read header failed")
			},
			expectErr: true,
		},
		{
			name: "decode no fields success",
			readNFunc: func(n int) ([]byte, error) {
				if n != 18 {
					t.Fatalf("expected read size 18, got %d", n)
				}

				buf := make([]byte, 18)

				binary.BigEndian.PutUint16(buf[0:2], 1)
				binary.BigEndian.PutUint16(buf[2:4], 2)
				binary.BigEndian.PutUint32(buf[4:8], 100)
				binary.BigEndian.PutUint32(buf[8:12], 200)
				binary.BigEndian.PutUint16(buf[12:14], 0)
				binary.BigEndian.PutUint32(buf[14:18], 0)

				return buf, nil
			},
			validate: func(t *testing.T, resp *protocol.DescResponse) {
				if resp.StmtType != 1 {
					t.Fatalf("expected StmtType 1, got %d", resp.StmtType)
				}

				if resp.StmtID != 2 {
					t.Fatalf("expected StmtID 2, got %d", resp.StmtID)
				}

				if resp.ECost != 100 {
					t.Fatalf("expected ECost 100, got %d", resp.ECost)
				}

				if resp.TupleSize != 200 {
					t.Fatalf("expected TupleSize 200, got %d", resp.TupleSize)
				}

				if resp.Output != 0 {
					t.Fatalf("expected Output 0, got %d", resp.Output)
				}
			},
		},
		{
			name: "decode simple fields success",
			readNFunc: func() func(int) ([]byte, error) {
				callCount := 0

				return func(n int) ([]byte, error) {
					callCount++

					switch callCount {

					// header
					case 1:
						buf := make([]byte, 18)

						binary.BigEndian.PutUint16(buf[0:2], 1)
						binary.BigEndian.PutUint16(buf[2:4], 10)
						binary.BigEndian.PutUint32(buf[4:8], 100)
						binary.BigEndian.PutUint32(buf[8:12], 200)

						// field count
						binary.BigEndian.PutUint16(buf[12:14], 2)

						// nameTotal = 8
						binary.BigEndian.PutUint32(buf[14:18], 8)

						return buf, nil

					// field1 desc
					case 2:
						buf := make([]byte, 10)

						// idx=3 => "id\x00"
						binary.BigEndian.PutUint32(buf[0:4], 3)
						binary.BigEndian.PutUint32(buf[4:8], 0)
						binary.BigEndian.PutUint16(buf[8:10], constants.SQLINT)

						return buf, nil

					// field1 len
					case 3:
						buf := make([]byte, 4)
						binary.BigEndian.PutUint32(buf, 4)
						return buf, nil

					// field2 desc
					case 4:
						buf := make([]byte, 10)

						// idx=8 => "name\x00"
						binary.BigEndian.PutUint32(buf[0:4], 8)
						binary.BigEndian.PutUint32(buf[4:8], 4)
						binary.BigEndian.PutUint16(buf[8:10], constants.SQLVCHAR)

						return buf, nil

					// field2 len
					case 5:
						buf := make([]byte, 4)
						binary.BigEndian.PutUint32(buf, 255)
						return buf, nil

					// field1 name
					case 6:
						return []byte{'i', 'd', 0}, nil

					// field2 name
					case 7:
						return []byte{'n', 'a', 'm', 'e', 0}, nil
					}

					return nil, errors.New("unexpected call")
				}
			}(),
			validate: func(t *testing.T, resp *protocol.DescResponse) {

				if resp.Output != 2 {
					t.Fatalf("expected Output 2, got %d", resp.Output)
				}

				if len(resp.Fields) != 2 {
					t.Fatalf("expected 2 fields, got %d", len(resp.Fields))
				}

				f1 := resp.Fields[0]

				if f1.Name != "id" {
					t.Fatalf("expected field1 name id, got %s", f1.Name)
				}

				if f1.Type != constants.SQLINT {
					t.Fatalf("expected field1 type %d, got %d", constants.SQLINT, f1.Type)
				}

				if f1.Len != 4 {
					t.Fatalf("expected field1 len 4, got %d", f1.Len)
				}

				f2 := resp.Fields[1]

				if f2.Name != "name" {
					t.Fatalf("expected field2 name name, got %s", f2.Name)
				}

				if f2.Type != constants.SQLVCHAR {
					t.Fatalf("expected field2 type %d, got %d", constants.SQLVCHAR, f2.Type)
				}

				if f2.Len != 255 {
					t.Fatalf("expected field2 len 255, got %d", f2.Len)
				}
			},
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			conn := &mockTransport{
				readNFunc: tt.readNFunc,
			}

			resp := &describeResponse{}

			result, err := resp.DecodeMsg(conn)

			if tt.expectErr {

				if err == nil {
					t.Fatal("case:rdm expected error, got nil")
				}

				return
			}

			if err != nil {
				t.Fatalf("case:rdm unexpected error: %v", err)
			}

			if result == nil {
				t.Fatal("expected non-nil result")
			}

			if result.SqType != constants.SQ_DESCRIBE {
				t.Fatalf("expected SqType %d, got %d", constants.SQ_DESCRIBE, result.SqType)
			}

			if tt.validate != nil {
				tt.validate(t, result)
			}
		})
	}
}

func TestGetPrintFields(t *testing.T) {
	tests := []struct {
		name      string
		readNFunc func(n int) ([]byte, error)
		fieldCnt  uint16
		nameTotal uint32
		expectErr bool
		validate  func(t *testing.T, fields interface{})
	}{
		{
			name:     "empty fields",
			fieldCnt: 0,
			validate: func(t *testing.T, f interface{}) {
				fields := f.([]protocol.DescFieldInfo)

				if len(fields) != 0 {
					t.Fatalf("expected empty fields, got %d", len(fields))
				}
			},
		},
		{
			name:     "read desc error",
			fieldCnt: 1,
			readNFunc: func(n int) ([]byte, error) {
				return nil, errors.New("read desc failed")
			},
			expectErr: true,
		},
		{
			name:      "success with padding",
			fieldCnt:  1,
			nameTotal: 3,
			readNFunc: func() func(int) ([]byte, error) {
				var calls int

				return func(n int) ([]byte, error) {
					calls++

					switch calls {
					case 1:
						buf := make([]byte, 10)

						binary.BigEndian.PutUint32(buf[0:4], 0)
						binary.BigEndian.PutUint32(buf[4:8], 1)
						binary.BigEndian.PutUint16(buf[8:10], constants.SQLINT)

						return buf, nil

					case 2:
						buf := make([]byte, 4)
						binary.BigEndian.PutUint32(buf, 8)

						return buf, nil

					case 3:
						return []byte("abc"), nil

					case 4:
						return []byte{0}, nil
					}

					return nil, errors.New("unexpected")
				}
			}(),
			validate: func(t *testing.T, f interface{}) {
				fields := f.([]protocol.DescFieldInfo)

				if len(fields) != 1 {
					t.Fatalf("expected 1 field, got %d", len(fields))
				}

				if fields[0].Name != "abc" {
					t.Fatalf("expected field name abc, got %s", fields[0].Name)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conn := &mockTransport{
				readNFunc: tt.readNFunc,
			}

			fields, err := getPrintFields(conn, tt.fieldCnt, tt.nameTotal)

			if tt.expectErr {
				if err == nil {
					t.Fatal("case:pf expected error, got nil")
				}

				return
			}

			if err != nil {
				t.Fatalf("case:pf unexpected error: %v", err)
			}

			if tt.validate != nil {
				tt.validate(t, fields)
			}
		})
	}
}

func TestGetTypeExtInfo(t *testing.T) {
	tests := []struct {
		name      string
		readNFunc func(n int) ([]byte, error)
		expectErr bool
		validate  func(t *testing.T, ext interface{})
	}{
		{
			name: "read ext id error",
			readNFunc: func(n int) ([]byte, error) {
				return nil, errors.New("read ext id failed")
			},
			expectErr: true,
		},
		{
			name: "read owner name len error",
			readNFunc: func() func(int) ([]byte, error) {
				var calls int

				return func(n int) ([]byte, error) {
					calls++

					switch calls {

					case 1:
						buf := make([]byte, 4)
						binary.BigEndian.PutUint32(buf, 100)
						return buf, nil
					}

					return nil, errors.New("read owner len failed")
				}
			}(),
			expectErr: true,
		},
		{
			name: "read owner name data error",
			readNFunc: func() func(int) ([]byte, error) {
				var calls int

				return func(n int) ([]byte, error) {
					calls++

					switch calls {

					case 1:
						buf := make([]byte, 4)
						binary.BigEndian.PutUint32(buf, 100)
						return buf, nil

					case 2:
						buf := make([]byte, 2)
						binary.BigEndian.PutUint16(buf, 5)
						return buf, nil
					}

					return nil, errors.New("read owner data failed")
				}
			}(),
			expectErr: true,
		},
		{
			name: "read ext type len error",
			readNFunc: func() func(int) ([]byte, error) {
				var calls int

				return func(n int) ([]byte, error) {
					calls++

					switch calls {

					case 1:
						buf := make([]byte, 4)
						binary.BigEndian.PutUint32(buf, 100)
						return buf, nil

					case 2:
						buf := make([]byte, 2)
						binary.BigEndian.PutUint16(buf, 5)
						return buf, nil

					case 3:
						return []byte("owner"), nil
					}

					return nil, errors.New("read ext type len failed")
				}
			}(),
			expectErr: true,
		},
		{
			name: "read ext type data error",
			readNFunc: func() func(int) ([]byte, error) {
				var calls int

				return func(n int) ([]byte, error) {
					calls++

					switch calls {

					case 1:
						buf := make([]byte, 4)
						binary.BigEndian.PutUint32(buf, 100)
						return buf, nil

					case 2:
						buf := make([]byte, 2)
						binary.BigEndian.PutUint16(buf, 5)
						return buf, nil

					case 3:
						return []byte("owner"), nil

					case 4:
						buf := make([]byte, 2)
						binary.BigEndian.PutUint16(buf, 4)
						return buf, nil
					}

					return nil, errors.New("read ext type data failed")
				}
			}(),
			expectErr: true,
		},
		{
			name: "read pass by ref error",
			readNFunc: func() func(int) ([]byte, error) {
				var calls int

				return func(n int) ([]byte, error) {
					calls++

					switch calls {

					case 1:
						buf := make([]byte, 4)
						binary.BigEndian.PutUint32(buf, 100)
						return buf, nil

					case 2:
						buf := make([]byte, 2)
						binary.BigEndian.PutUint16(buf, 5)
						return buf, nil

					case 3:
						return []byte("owner"), nil

					case 4:
						buf := make([]byte, 2)
						binary.BigEndian.PutUint16(buf, 4)
						return buf, nil

					case 5:
						return []byte("type"), nil
					}

					return nil, errors.New("read pass by ref failed")
				}
			}(),
			expectErr: true,
		},
		{
			name: "read alignment error",
			readNFunc: func() func(int) ([]byte, error) {
				var calls int

				return func(n int) ([]byte, error) {
					calls++

					switch calls {

					case 1:
						buf := make([]byte, 4)
						binary.BigEndian.PutUint32(buf, 100)
						return buf, nil

					case 2:
						buf := make([]byte, 2)
						binary.BigEndian.PutUint16(buf, 5)
						return buf, nil

					case 3:
						return []byte("owner"), nil

					case 4:
						buf := make([]byte, 2)
						binary.BigEndian.PutUint16(buf, 4)
						return buf, nil

					case 5:
						return []byte("type"), nil

					case 6:
						buf := make([]byte, 2)
						binary.BigEndian.PutUint16(buf, 1)
						return buf, nil
					}

					return nil, errors.New("read alignment failed")
				}
			}(),
			expectErr: true,
		},
		{
			name: "read source type error",
			readNFunc: func() func(int) ([]byte, error) {
				var calls int

				return func(n int) ([]byte, error) {
					calls++

					switch calls {

					case 1:
						buf := make([]byte, 4)
						binary.BigEndian.PutUint32(buf, 100)
						return buf, nil

					case 2:
						buf := make([]byte, 2)
						binary.BigEndian.PutUint16(buf, 5)
						return buf, nil

					case 3:
						return []byte("owner"), nil

					case 4:
						buf := make([]byte, 2)
						binary.BigEndian.PutUint16(buf, 4)
						return buf, nil

					case 5:
						return []byte("type"), nil

					case 6:
						buf := make([]byte, 2)
						binary.BigEndian.PutUint16(buf, 1)
						return buf, nil

					case 7:
						buf := make([]byte, 2)
						binary.BigEndian.PutUint16(buf, 2)
						return buf, nil
					}

					return nil, errors.New("read source type failed")
				}
			}(),
			expectErr: true,
		},
		{
			name: "success",
			readNFunc: func() func(int) ([]byte, error) {
				var calls int

				return func(n int) ([]byte, error) {
					calls++

					switch calls {

					// extID
					case 1:
						buf := make([]byte, 4)
						binary.BigEndian.PutUint32(buf, 100)
						return buf, nil

					// owner len
					case 2:
						buf := make([]byte, 2)
						binary.BigEndian.PutUint16(buf, 5)
						return buf, nil

					// owner data
					case 3:
						return []byte("owner"), nil

					// extType len
					case 4:
						buf := make([]byte, 2)
						binary.BigEndian.PutUint16(buf, 4)
						return buf, nil

					// extType data
					case 5:
						return []byte("type"), nil

					// passByRefFlag
					case 6:
						buf := make([]byte, 2)
						binary.BigEndian.PutUint16(buf, 1)
						return buf, nil

					// alignment
					case 7:
						buf := make([]byte, 2)
						binary.BigEndian.PutUint16(buf, 2)
						return buf, nil

					// sourceType
					case 8:
						buf := make([]byte, 4)
						binary.BigEndian.PutUint32(buf, 3)
						return buf, nil
					}

					return nil, errors.New("unexpected")
				}
			}(),
			validate: func(t *testing.T, e interface{}) {
				ext := e.(protocol.DescExtInfo)

				if ext.ExtID != 100 {
					t.Fatalf("expected ExtID 100, got %d", ext.ExtID)
				}

				if ext.OwnerName != "owner" {
					t.Fatalf("expected OwnerName owner, got %s", ext.OwnerName)
				}

				if ext.ExtTypeName != "type" {
					t.Fatalf("expected ExtTypeName type, got %s", ext.ExtTypeName)
				}

				if ext.PassByRefFlag != 1 {
					t.Fatalf("expected PassByRefFlag 1, got %d", ext.PassByRefFlag)
				}

				if ext.Alignment != 2 {
					t.Fatalf("expected Alignment 2, got %d", ext.Alignment)
				}

				if ext.SourceType != 3 {
					t.Fatalf("expected SourceType 3, got %d", ext.SourceType)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			conn := &mockTransport{
				readNFunc: tt.readNFunc,
			}

			ext, err := getTypeExtInfo(conn)

			if tt.expectErr {

				if err == nil {
					t.Fatal("case:ei expected error, got nil")
				}

				return
			}

			if err != nil {
				t.Fatalf("case:ei unexpected error: %v", err)
			}

			if tt.validate != nil {
				tt.validate(t, ext)
			}
		})
	}
}

// 字段 Idx 超过 nameTotal 时，uint32 相减会下溢成近 4G 的读取长度。
func TestGetPrintFieldsRejectsInvalidNameOffset(t *testing.T) {
	var maxRead int
	calls := 0
	conn := &mockTransport{readNFunc: func(n int) ([]byte, error) {
		if n > maxRead {
			maxRead = n
		}
		if n > 1024 {
			return nil, errors.New("oversized read")
		}
		calls++
		switch calls {
		case 1, 3: // 两个字段的描述，各 10 字节
			b := make([]byte, 10)
			if calls == 3 {
				binary.BigEndian.PutUint32(b[0:4], 100) // Idx 大于 nameTotal
			}
			binary.BigEndian.PutUint16(b[8:10], constants.SQLINT)
			return b, nil
		default: // 字段长度，4 字节
			return make([]byte, n), nil
		}
	}}

	if _, err := getPrintFields(conn, 2, 10); err == nil {
		t.Fatal("expected protocol error for invalid field name offsets")
	}
	if maxRead > 1024 {
		t.Fatalf("attempted oversized read of %d bytes", maxRead)
	}
}
