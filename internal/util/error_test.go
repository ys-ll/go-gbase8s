// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package util

import (
	"errors"
	"strings"
	"testing"
)

// --- DriverError.Error() ---

func TestDriverError_Error_WithCause(t *testing.T) {
	cause := errors.New("root cause")
	e := &DriverError{Op: "read", Kind: KindIO, Msg: "failed", Cause: cause}
	got := e.Error()
	if !strings.Contains(got, "read") || !strings.Contains(got, "failed") || !strings.Contains(got, "root cause") {
		t.Errorf("unexpected error string: %q", got)
	}
}

func TestDriverError_Error_WithoutCause(t *testing.T) {
	e := &DriverError{Op: "write", Kind: KindIO, Msg: "timeout"}
	got := e.Error()
	if !strings.Contains(got, "write") || !strings.Contains(got, "timeout") {
		t.Errorf("unexpected error string: %q", got)
	}
}

// --- DriverError.Unwrap() ---

func TestDriverError_Unwrap_ReturnsCause(t *testing.T) {
	cause := errors.New("cause")
	e := &DriverError{Cause: cause}
	if e.Unwrap() != cause {
		t.Error("Unwrap() did not return the original cause")
	}
}

func TestDriverError_Unwrap_NilCause(t *testing.T) {
	e := &DriverError{}
	if e.Unwrap() != nil {
		t.Error("Unwrap() should return nil when no cause")
	}
}

// --- errors.As 兼容性 ---

func TestDriverError_ErrorsAs(t *testing.T) {
	err := New("op", KindProtocol, "msg")
	var de *DriverError
	if !errors.As(err, &de) {
		t.Error("errors.As failed for *DriverError")
	}
}

func TestDriverError_ErrorsIs_Unwrap(t *testing.T) {
	sentinel := errors.New("sentinel")
	err := Wrap("op", KindIO, "wrap", sentinel)
	if !errors.Is(err, sentinel) {
		t.Error("errors.Is should find wrapped sentinel")
	}
}

// --- New ---

func TestNew_Fields(t *testing.T) {
	err := New("myop", KindInternal, "something went wrong")
	var de *DriverError
	if !errors.As(err, &de) {
		t.Fatal("expected *DriverError")
	}
	if de.Op != "myop" {
		t.Errorf("Op = %q, want myop", de.Op)
	}
	if de.Kind != KindInternal {
		t.Errorf("Kind = %q, want KindInternal", de.Kind)
	}
	if de.Msg != "something went wrong" {
		t.Errorf("Msg = %q", de.Msg)
	}
	if de.Cause != nil {
		t.Error("Cause should be nil")
	}
}

// --- Newf ---

func TestNewf_FormattedMsg(t *testing.T) {
	err := Newf("op", KindInvalidArg, "param %s invalid", "foo")
	var de *DriverError
	if !errors.As(err, &de) {
		t.Fatal("expected *DriverError")
	}
	if de.Msg != "param foo invalid" {
		t.Errorf("Msg = %q, want 'param foo invalid'", de.Msg)
	}
}

// --- Wrap ---

func TestWrap_HasCause(t *testing.T) {
	cause := errors.New("root")
	err := Wrap("op", KindData, "wrap msg", cause)
	var de *DriverError
	if !errors.As(err, &de) {
		t.Fatal("expected *DriverError")
	}
	if de.Cause != cause {
		t.Error("Cause not set correctly")
	}
	if de.Msg != "wrap msg" {
		t.Errorf("Msg = %q", de.Msg)
	}
}

func TestWrap_NilCause(t *testing.T) {
	err := Wrap("op", KindData, "msg", nil)
	var de *DriverError
	if !errors.As(err, &de) {
		t.Fatal("expected *DriverError")
	}
	if de.Cause != nil {
		t.Error("Cause should be nil")
	}
}

// --- PublicError ---

func TestPublicError_Nil(t *testing.T) {
	if got := PublicError(nil); got != nil {
		t.Errorf("got %v, want nil", got)
	}
}

func TestPublicError_DriverError(t *testing.T) {
	err := New("readRow", KindProtocol, "bad packet")
	got := PublicError(err)
	if got == nil {
		t.Fatal("expected non-nil error")
	}
	s := got.Error()
	if !strings.Contains(s, "readRow") || !strings.Contains(s, "bad packet") {
		t.Errorf("unexpected public error: %q", s)
	}
}

func TestPublicError_WrappedDriverError(t *testing.T) {
	// 外层包一个普通 error，里层是 DriverError
	inner := New("inner", KindTimeout, "timed out")
	outer := errors.Join(errors.New("outer wrapper"), inner)
	got := PublicError(outer)
	// PublicError unwrap 到最底层，应包含 DriverError 信息或普通错误信息
	if got == nil {
		t.Fatal("expected non-nil error")
	}
}

func TestPublicError_PlainError(t *testing.T) {
	plain := errors.New("plain error")
	got := PublicError(plain)
	if got == nil {
		t.Fatal("expected non-nil error")
	}
	if !strings.Contains(got.Error(), "plain error") {
		t.Errorf("unexpected: %q", got.Error())
	}
}

func TestPublicError_DeepWrapped(t *testing.T) {
	// 多层普通 wrap，最底层是 DriverError
	inner := New("deepOp", KindTypeMismatch, "type mismatch")
	mid := errors.Join(errors.New("mid"), inner)
	outer := errors.Join(errors.New("outer"), mid)
	got := PublicError(outer)
	if got == nil {
		t.Fatal("expected non-nil error")
	}
}

// --- Kind 常量完整性 ---

func TestKindConstants(t *testing.T) {
	kinds := []Kind{KindProtocol, KindIO, KindTimeout, KindInternal, KindInvalidArg, KindTypeMismatch, KindData}
	for _, k := range kinds {
		if k == "" {
			t.Errorf("kind constant is empty")
		}
	}
}
