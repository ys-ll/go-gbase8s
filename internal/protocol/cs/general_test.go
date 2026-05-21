// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package cs

import (
	"testing"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
)

func TestNewNdescribeMsg(t *testing.T) {
	msg := NewNdescribeMsg()

	if msg == nil {
		t.Fatal("case:nd expected non nil")
	}

	if msg.SQType != constants.SQ_NDESCRIBE {
		t.Fatalf("case:nd unexpected sqtype: %v", msg.SQType)
	}
}

func TestNewWantdoneMsg(t *testing.T) {
	msg := NewWantdoneMsg()

	if msg == nil {
		t.Fatal("case:wd expected non nil")
	}

	if msg.SQType != constants.SQ_WANTDONE {
		t.Fatalf("case:wd unexpected sqtype: %v", msg.SQType)
	}
}

func TestNewExecuteMsg(t *testing.T) {
	msg := NewExecuteMsg()

	if msg == nil {
		t.Fatal("case:em expected non nil")
	}

	if msg.SQType != constants.SQ_EXECUTE {
		t.Fatalf("case:em unexpected sqtype: %v", msg.SQType)
	}
}

func TestNewReleaseMsg(t *testing.T) {
	msg := NewReleaseMsg()

	if msg == nil {
		t.Fatal("case:rm expected non nil")
	}

	if msg.SQType != constants.SQ_RELEASE {
		t.Fatalf("case:rm unexpected sqtype: %v", msg.SQType)
	}
}

func TestNewCloseMsg(t *testing.T) {
	msg := NewCloseMsg()

	if msg == nil {
		t.Fatal("case:cm expected non nil")
	}

	if msg.SQType != constants.SQ_CLOSE {
		t.Fatalf("case:cm unexpected sqtype: %v", msg.SQType)
	}
}

func TestNewCidescribeMsg(t *testing.T) {
	msg := NewCidescribeMsg()

	if msg == nil {
		t.Fatal("case:ncm expected non nil")
	}

	if msg.SQType != constants.SQ_CIDESCRIBE {
		t.Fatalf("case:ncm unexpected sqtype: %v", msg.SQType)
	}
}

func TestNewOpenMsg(t *testing.T) {
	msg := NewOpenMsg()

	if msg == nil {
		t.Fatal("case:om expected non nil")
	}

	if msg.SQType != constants.SQ_OPEN {
		t.Fatalf("case:om unexpected sqtype: %v", msg.SQType)
	}
}

func TestNewBeginMsg(t *testing.T) {
	msg := NewBeginMsg()

	if msg == nil {
		t.Fatal("case:bm expected non nil")
	}

	if msg.SQType != constants.SQ_BEGIN {
		t.Fatalf("case:bm unexpected sqtype: %v", msg.SQType)
	}
}

func TestNewCmmtworkMsg(t *testing.T) {
	msg := NewCmmtworkMsg()

	if msg == nil {
		t.Fatal("case:ncm expected non nil")
	}

	if msg.SQType != constants.SQ_CMMTWORK {
		t.Fatalf("case:ncm unexpected sqtype: %v", msg.SQType)
	}
}

func TestNewExselectMsg(t *testing.T) {
	msg := NewExselectMsg()

	if msg == nil {
		t.Fatal("case:em expected non nil")
	}

	if msg.SQType != constants.SQ_EXSELECT {
		t.Fatalf("case:em unexpected sqtype: %v", msg.SQType)
	}
}
