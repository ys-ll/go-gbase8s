// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"bytes"
	"errors"
	"testing"

	"gitee.com/GBase8s/go-gbase8s/internal/protocol"
)

// ---------------- mock ----------------

type mockFetchBlobExecutor struct {
	resp []any
	err  error
}

func (m *mockFetchBlobExecutor) Execute(msgs ...Message) ([]any, error) {
	return m.resp, m.err
}

func (m *mockFetchBlobExecutor) ExecuteSimple(msgs ...Message) error {
	return nil
}

// ---------------- tests ----------------

func TestNewFetchBlob(t *testing.T) {
	conn := &mockTransport{}

	f := NewFetchBlob(conn)

	if f == nil {
		t.Fatal("nil fetch blob")
	}

	if f.Executor == nil {
		t.Fatal("nil executor")
	}
}

func TestFetchBlobHandle(t *testing.T) {

	tests := []struct {
		name      string
		exec      PipeExecutor
		wantErr   bool
		wantBytes []byte
	}{
		{
			name: "executor error",
			exec: &mockFetchBlobExecutor{
				err: errors.New("execute err"),
			},
			wantErr: true,
		},
		{
			name: "empty response",
			exec: &mockFetchBlobExecutor{
				resp: []any{},
			},
			wantErr: true,
		},
		{
			name: "invalid response type",
			exec: &mockFetchBlobExecutor{
				resp: []any{
					"abc",
					123,
				},
			},
			wantErr: true,
		},
		{
			name: "nil blob response",
			exec: &mockFetchBlobExecutor{
				resp: []any{
					(*protocol.BlobResponse)(nil),
				},
			},
			wantErr: true,
		},
		{
			name: "success",
			exec: &mockFetchBlobExecutor{
				resp: []any{
					&protocol.BlobResponse{
						Data: []byte("hello"),
					},
				},
			},
			wantErr:   false,
			wantBytes: []byte("hello"),
		},
		{
			name: "mixed responses",
			exec: &mockFetchBlobExecutor{
				resp: []any{
					"noise",
					&protocol.BlobResponse{
						Data: []byte("blob-data"),
					},
					456,
				},
			},
			wantErr:   false,
			wantBytes: []byte("blob-data"),
		},
		{
			name: "multiple blob responses",
			exec: &mockFetchBlobExecutor{
				resp: []any{
					&protocol.BlobResponse{
						Data: []byte("a"),
					},
					&protocol.BlobResponse{
						Data: []byte("b"),
					},
				},
			},
			wantErr:   false,
			wantBytes: []byte("b"),
		},
		{
			name: "empty blob data",
			exec: &mockFetchBlobExecutor{
				resp: []any{
					&protocol.BlobResponse{
						Data: []byte{},
					},
				},
			},
			wantErr:   false,
			wantBytes: []byte{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			f := &FetchBlob{
				Executor: tt.exec,
			}

			res, err := f.Handle(1, []byte("blob-header"))

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected err")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}

			if !bytes.Equal(res, tt.wantBytes) {
				t.Fatalf("want=%v got=%v", tt.wantBytes, res)
			}
		})
	}
}
