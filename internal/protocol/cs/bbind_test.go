// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package cs

import (
	"strings"
	"testing"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol"
)

func TestNewBBindMsg(t *testing.T) {
	idesc := &protocol.IdescResponse{}

	msg := NewBBindMsg([]any{"abc"}, idesc)

	if msg == nil {
		t.Fatal("expected non nil")
	}

	if msg.sqType != constants.SQ_BBIND {
		t.Fatalf("unexpected sqType: %v", msg.sqType)
	}

	if msg.idesc != idesc {
		t.Fatal("idesc not assigned")
	}
}

// 无占位符的 prepared statement 在 Prepare 阶段不会取 IdescResponse，
// 但 Pipeline.Send 仍会调用每个消息的 EncodeMsg，不能解引用 nil idesc。
func TestBBindMessageEncodeMsgNilOrShortArgs(t *testing.T) {
	tests := []struct {
		name string
		msg  *bbindMessage
	}{
		{
			name: "nil idesc",
			msg:  NewBBindMsg(nil, nil),
		},
		{
			name: "fewer args than fields",
			msg: NewBBindMsg([]any{"abc"}, &protocol.IdescResponse{
				Fields: []protocol.IdescField{
					{SqlType: constants.SQLTEXT},
					{SqlType: constants.SQLINT},
				},
			}),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := tt.msg.EncodeMsg()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if data != nil {
				t.Fatalf("expected nil data, got %v", data)
			}
		})
	}
}

func TestBBindMessageEncodeMsgNoBlob(t *testing.T) {
	msg := &bbindMessage{
		sqType: constants.SQ_BBIND,
		args:   []any{1, "abc"},
		idesc: &protocol.IdescResponse{
			Fields: []protocol.IdescField{
				{
					SqlType: constants.SQLINT,
				},
				{
					SqlType: constants.SQLVCHAR,
				},
			},
		},
	}

	data, err := msg.EncodeMsg()
	if err != nil {
		t.Fatalf("case:noblob unexpected error: %v", err)
	}

	if data != nil {
		t.Fatalf("expected nil data")
	}
}

func TestBBindMessageEncodeMsgWithBlob(t *testing.T) {
	msg := &bbindMessage{
		sqType: constants.SQ_BBIND,
		args: []any{
			"blob-data",
		},
		idesc: &protocol.IdescResponse{
			Fields: []protocol.IdescField{
				{
					SqlType: constants.SQLTEXT,
				},
			},
		},
	}

	data, err := msg.EncodeMsg()
	if err != nil {
		t.Fatalf("case:withblob unexpected error: %v", err)
	}

	if len(data) == 0 {
		t.Fatal("expected encoded data")
	}

	if msg.bbindCnt != 1 {
		t.Fatalf("expected bbindCnt=1 got=%d", msg.bbindCnt)
	}

	if len(msg.blobIdx) != 1 {
		t.Fatalf("expected blobIdx len=1")
	}
}

func TestBBindMessageEncodeMsgWithBytesBlob(t *testing.T) {
	msg := &bbindMessage{
		sqType: constants.SQ_BBIND,
		args: []any{
			[]byte("bytes-blob"),
		},
		idesc: &protocol.IdescResponse{
			Fields: []protocol.IdescField{
				{
					SqlType: constants.SQLBYTES,
				},
			},
		},
	}

	data, err := msg.EncodeMsg()
	if err != nil {
		t.Fatalf("case:byteblob unexpected error: %v", err)
	}

	if len(data) == 0 {
		t.Fatal("expected encoded data")
	}
}

func TestBBindMessageEncodeMsgNilBlob(t *testing.T) {
	msg := &bbindMessage{
		sqType: constants.SQ_BBIND,
		args: []any{
			nil,
		},
		idesc: &protocol.IdescResponse{
			Fields: []protocol.IdescField{
				{
					SqlType: constants.SQLTEXT,
				},
			},
		},
	}

	data, err := msg.EncodeMsg()
	if err != nil {
		t.Fatalf("case:nilblob unexpected error: %v", err)
	}

	if data != nil {
		t.Fatal("expected nil data")
	}
}

func TestBBindMessagePacketAttributesNoBlob(t *testing.T) {
	msg := &bbindMessage{
		sqType: constants.SQ_BBIND,
	}

	name, attrs := msg.PacketAttributes()

	if name == "" {
		t.Fatal("expected name")
	}

	if len(attrs) != 1 {
		t.Fatalf("unexpected attrs len: %d", len(attrs))
	}

	if attrs[0].Key != "IsSend" {
		t.Fatalf("unexpected key: %s", attrs[0].Key)
	}
}

func TestBBindMessagePacketAttributesWithBlob(t *testing.T) {
	msg := &bbindMessage{
		sqType:   constants.SQ_BBIND,
		bbindCnt: 1,
		blobIdx:  []int{0},
		args: []any{
			"hello world",
		},
	}

	name, attrs := msg.PacketAttributes()

	if name == "" {
		t.Fatal("expected name")
	}

	if len(attrs) != 2 {
		t.Fatalf("unexpected attrs len: %d", len(attrs))
	}

	if attrs[0].Key != "BlobFieldCnt" {
		t.Fatalf("unexpected key: %s", attrs[0].Key)
	}
}

func TestBBindMessagePacketAttributesLargeBlob(t *testing.T) {
	large := strings.Repeat("A", BLOB_BUF_SIZE*3)

	msg := &bbindMessage{
		sqType:   constants.SQ_BBIND,
		bbindCnt: 1,
		blobIdx:  []int{0},
		args: []any{
			large,
		},
	}

	_, attrs := msg.PacketAttributes()

	if len(attrs) != 2 {
		t.Fatalf("unexpected attrs len")
	}

	val := attrs[1].Value

	if val == nil {
		t.Fatal("expected value")
	}
}
