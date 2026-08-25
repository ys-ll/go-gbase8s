// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package util

import (
	"errors"
	"strings"
	"testing"
)

func TestOp(t *testing.T) {
	e := Op("Connect")
	if e.op != "Connect" {
		t.Fatalf("Op(%q).op = %q, want %q", "Connect", e.op, "Connect")
	}
}

func TestErrCtx_Wrap(t *testing.T) {
	e := Op("Dial")

	if err := e.Wrap(Kind("0"), "dial failed", nil); err != nil {
		t.Errorf("nil cause: Wrap() = %v, want nil", err)
	}

	cause := errors.New("connection refused")
	err := e.Wrap(Kind("0"), "dial failed", cause)
	if err == nil {
		t.Fatal("non-nil cause: Wrap() = nil, want error")
	}
	got := err.Error()
	for _, want := range []string{"Dial", "dial failed", "connection refused"} {
		if !strings.Contains(got, want) {
			t.Errorf("err.Error() = %q, want it to contain %q", got, want)
		}
	}

	// ASSUMPTION: 如果 WrapError 未实现 errors.Unwrap，删掉下面这段。
	// if !errors.Is(err, cause) {
	// 	t.Errorf("errors.Is(err, cause) = false, want true")
	// }
}

func TestErrCtx_New(t *testing.T) {
	e1 := Op("Parse")
	err := e1.New(Kind("0"), "invalid syntax")
	if err == nil {
		t.Fatal("New() = nil, want error")
	}
	got := err.Error()
	for _, want := range []string{"Parse", "invalid syntax"} {
		if !strings.Contains(got, want) {
			t.Errorf("err.Error() = %q, want it to contain %q", got, want)
		}
	}

	// 不同 op 应产生不同上下文
	e2 := Op("Other")
	err2 := e2.New(Kind("0"), "invalid syntax")
	if err.Error() == err2.Error() {
		t.Errorf("errors from different ops should differ, both = %q", err.Error())
	}
}

func TestErrCtx_Newf(t *testing.T) {
	e := Op("Parse")

	err := e.Newf(Kind("0"), "invalid token %q at pos %d", "SELECT", 10)
	if err == nil {
		t.Fatal("Newf() = nil, want error")
	}
	got := err.Error()
	for _, want := range []string{"Parse", `invalid token "SELECT" at pos 10`} {
		if !strings.Contains(got, want) {
			t.Errorf("err.Error() = %q, want it to contain %q", got, want)
		}
	}

	// 无格式参数时不应产生 %! 错误标记
	if plain := e.Newf(Kind("0"), "plain message"); strings.Contains(plain.Error(), "%!") {
		t.Errorf("Newf without args produced malformed output: %q", plain.Error())
	}
}

func TestErrCtx_NewCodef(t *testing.T) {
	e := Op("Exec")
	err := e.NewCodef(Kind("0"), ServerCode(0), "server error %d", 500)
	if err == nil {
		t.Fatal("NewCodef() = nil, want error")
	}
	got := err.Error()
	for _, want := range []string{"Exec", "server error 500"} {
		if !strings.Contains(got, want) {
			t.Errorf("err.Error() = %q, want it to contain %q", got, want)
		}
	}
}
