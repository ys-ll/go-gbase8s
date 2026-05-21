// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package util

import (
	"errors"
	"fmt"
	"testing"
)

func TestDriverErrorError(t *testing.T) {
	tests := []struct {
		name string
		err  *DriverError
		want string
	}{
		{
			name: "无Cause",
			err:  &DriverError{Op: "query", Kind: KindInternal, Msg: "syntax error"},
			want: "query: syntax error",
		},
		{
			name: "有Cause",
			err:  &DriverError{Op: "connect", Kind: KindIO, Msg: "read failed", Cause: errors.New("EOF")},
			want: "connect: read failed: EOF",
		},
		{
			name: "Op为空",
			err:  &DriverError{Op: "", Kind: KindTimeout, Msg: "timeout"},
			want: ": timeout",
		},
		{
			name: "Msg为空",
			err:  &DriverError{Op: "ping", Kind: KindData, Msg: ""},
			want: "ping: ",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.err.Error()
			if got != tc.want {
				t.Errorf("case:error got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestNew(t *testing.T) {
	tests := []struct {
		name string
		op   string
		kind Kind
		msg  string
	}{
		{"正常创建", "exec", KindInternal, "something wrong"},
		{"空参数", "", KindProtocol, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := New(tc.op, tc.kind, tc.msg)
			de, ok := err.(*DriverError)
			if !ok {
				t.Fatal("not *DriverError")
			}
			if de.Op != tc.op || de.Kind != tc.kind || de.Msg != tc.msg || de.Cause != nil {
				t.Errorf("fields mismatch")
			}
		})
	}
}

func TestNewf(t *testing.T) {
	tests := []struct {
		name   string
		op     string
		kind   Kind
		format string
		args   []interface{}
		want   string
	}{
		{"格式化字符串", "read", KindIO, "offset %d exceed %d", []interface{}{10, 5}, "offset 10 exceed 5"},
		{"无参数", "test", KindData, "no args", nil, "no args"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := Newf(tc.op, tc.kind, tc.format, tc.args...)
			de := err.(*DriverError)
			if de.Msg != tc.want {
				t.Errorf("case:newf got %q, want %q", de.Msg, tc.want)
			}
		})
	}
}

func TestWrap(t *testing.T) {
	cause := errors.New("EOF")
	err := Wrap("read", KindIO, "failed", cause)
	de := err.(*DriverError)
	if de.Op != "read" || de.Kind != KindIO || de.Msg != "failed" || de.Cause != cause {
		t.Error("fields mismatch")
	}
	if !errors.Is(err, cause) {
		t.Error("errors.Is should be true")
	}
}

func TestDriverErrorUnwrap(t *testing.T) {
	cause := errors.New("root cause")
	de := &DriverError{Op: "op", Cause: cause}
	if de.Unwrap() != cause {
		t.Error("Unwrap mismatch")
	}

	deNoCause := &DriverError{Op: "op"}
	if deNoCause.Unwrap() != nil {
		t.Error("Unwrap should be nil")
	}
}

func TestPublicError(t *testing.T) {
	tests := []struct {
		name    string
		err     error
		want    string
		wantNil bool
	}{
		// nil
		{"nil输入", nil, "", true},

		// 直接 DriverError
		{"单层DriverError", &DriverError{Op: "open", Msg: "not found"}, "op: open; msg: not found.", false},

		// 一层 Wrap
		{"一层Wrap", Wrap("outer", KindData, "wrapped", &DriverError{Op: "inner", Msg: "fail"}),
			"op: inner; msg: fail.", false},

		// 多层 Wrap
		{"两层Wrap", Wrap("l2", KindIO, "w2", Wrap("l1", KindProtocol, "w1", &DriverError{Op: "base", Msg: "err"})),
			"op: base; msg: err.", false},

		// 普通 error
		{"普通error", errors.New("plain"), "plain", false},
		{"Wrap包裹普通error", Wrap("op", KindInternal, "msg", errors.New("inner")), "inner", false},

		// fmt.Errorf %w
		{"fmtErrorf包裹", fmt.Errorf("ctx: %w", &DriverError{Op: "fmt", Msg: "wrapped"}), "op: fmt; msg: wrapped.", false},
		{"fmtErrorf多层", fmt.Errorf("l2: %w", fmt.Errorf("l1: %w", &DriverError{Op: "deep", Msg: "err"})),
			"op: deep; msg: err.", false},

		// 边界
		{"Op和Msg为空", &DriverError{Op: "", Msg: ""}, "op: ; msg: .", false},
		{"仅Msg为空", &DriverError{Op: "test", Msg: ""}, "op: test; msg: .", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := PublicError(tc.err)
			if tc.wantNil {
				if got != nil {
					t.Errorf("expected nil, got %v", got)
				}
				return
			}
			if got == nil {
				t.Fatal("expected non-nil")
			}
			if got.Error() != tc.want {
				t.Errorf("case:publicerror got %q, want %q", got.Error(), tc.want)
			}
		})
	}
}
