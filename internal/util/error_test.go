// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package util

import (
	"errors"
	"fmt"
	"testing"
)

func TestDriverError_Error(t *testing.T) {

	tests := []struct {
		name string
		err  DriverError
		want string
	}{
		{
			name: "only message",
			err: DriverError{
				Msg: "failed",
			},
			want: "failed",
		},

		{
			name: "with op",
			err: DriverError{
				Op:  "connect",
				Msg: "failed",
			},
			want: "connect: failed",
		},

		{
			name: "with code",
			err: DriverError{
				Op:   "query",
				Code: 1803,
				Msg:  "connection lost",
			},
			want: "query: [1803] connection lost",
		},

		{
			name: "with cause",
			err: DriverError{
				Op:    "read",
				Msg:   "read packet",
				Cause: errors.New("EOF"),
			},
			want: "read: read packet: EOF",
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			got :=
				tt.err.Error()

			if got != tt.want {

				t.Fatalf(
					"got=%q want=%q",
					got,
					tt.want,
				)
			}
		})
	}
}

func TestDriverError_Unwrap(t *testing.T) {

	cause :=
		errors.New("root error")

	err :=
		&DriverError{
			Msg:   "wrapper",
			Cause: cause,
		}

	got :=
		err.Unwrap()

	if got != cause {

		t.Fatalf(
			"unexpected unwrap result",
		)
	}
}

func TestNewError(t *testing.T) {

	err :=
		NewError(
			"connect",
			KindNetwork,
			"failed",
		)

	if err.Op != "connect" {

		t.Fatalf(
			"unexpected op: %s",
			err.Op,
		)
	}

	if err.Kind != KindNetwork {

		t.Fatalf(
			"unexpected kind: %s",
			err.Kind,
		)
	}

	if err.Msg != "failed" {

		t.Fatalf(
			"unexpected msg: %s",
			err.Msg,
		)
	}
}

func TestNewErrorf(t *testing.T) {

	err :=
		NewErrorf(
			"query",
			KindProtocol,
			"invalid field %d",
			10,
		)

	if err.Msg != "invalid field 10" {

		t.Fatalf(
			"unexpected msg: %s",
			err.Msg,
		)
	}

	if err.Op != "query" {

		t.Fatalf(
			"unexpected op: %s",
			err.Op,
		)
	}
}

func TestNewErrorWithCodef(t *testing.T) {

	err :=
		NewErrorWithCodef(
			"read",
			KindIO,
			ErrCodeConnLost,
			"server closed",
		)

	if err.Code != ErrCodeConnLost {

		t.Fatalf(
			"unexpected code: %d",
			err.Code,
		)
	}

	if err.Msg != "server closed" {

		t.Fatalf(
			"unexpected msg: %s",
			err.Msg,
		)
	}
}

func TestWrapError(t *testing.T) {

	cause :=
		errors.New("network failed")

	err :=
		WrapError(
			"connect",
			KindNetwork,
			"connect error",
			cause,
		)

	if err.Cause != cause {

		t.Fatal(
			"cause mismatch",
		)
	}

	if !errors.Is(err, cause) {

		t.Fatal(
			"errors.Is should find cause",
		)
	}
}

func TestIsBadConnCode(t *testing.T) {

	if !IsBadConnCode(
		ErrCodeConnLost,
	) {

		t.Fatal(
			"expected bad connection code",
		)
	}

	if IsBadConnCode(
		9999,
	) {

		t.Fatal(
			"unexpected bad connection code",
		)
	}
}

func TestPublicError(t *testing.T) {

	tests := []struct {
		name string
		err  error
		want string
	}{
		{
			name: "nil",
			err:  nil,
			want: "",
		},

		{
			name: "driver error",
			err: &DriverError{
				Op:  "query",
				Msg: "failed",
			},
			want: "op: query; msg: failed",
		},

		{
			name: "normal error",
			err: errors.New(
				"normal",
			),
			want: "normal",
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			got :=
				PublicError(tt.err)

			if tt.want == "" {

				if got != nil {

					t.Fatalf(
						"expected nil, got=%v",
						got,
					)
				}

				return
			}

			if got == nil {

				t.Fatal(
					"expected error",
				)
			}

			if got.Error() != tt.want {

				t.Fatalf(
					"got=%q want=%q",
					got.Error(),
					tt.want,
				)
			}
		})
	}
}

func TestPublicError_WrappedDriverError(t *testing.T) {

	root :=
		NewError(
			"auth",
			KindAuth,
			"password invalid",
		)

	err :=
		fmt.Errorf(
			"outer: %w",
			root,
		)

	got :=
		PublicError(err)

	want :=
		"op: auth; msg: password invalid"

	if got.Error() != want {

		t.Fatalf(
			"got=%q want=%q",
			got.Error(),
			want,
		)
	}
}
