// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package util

import (
	"errors"
	"fmt"
	"strings"
)

type Kind string

const (
	KindProtocol     Kind = "protocol"         // 协议错误
	KindIO           Kind = "conn_read_write"  // IO读写错误
	KindInternal     Kind = "internal"         // 内部错误
	KindInvalidArg   Kind = "invalid_argument" // 参数无效
	KindTypeMismatch Kind = "type_mismatch"    // 类型不匹配
	KindData         Kind = "data_error"       // 数据错误
	KindNetwork      Kind = "network"          // 网络错误
	KindTimeout      Kind = "timeout"          // 超时错误
	KindAuth         Kind = "auth"             // 认证错误
)

type ServerCode int

const (
	ErrCodeConnLost ServerCode = 1803
	// 后续陆续补充其他已知 server 错误码...
)

// driver.ErrBadConn => codes
var badConnCodes = map[ServerCode]struct{}{
	ErrCodeConnLost: {},
}

type DriverError struct {
	Op    string
	Kind  Kind
	Code  ServerCode
	Msg   string
	Cause error // 原始错误
}

func (e *DriverError) Error() string {
	var sb strings.Builder
	if e.Op != "" {
		sb.WriteString(e.Op)
		sb.WriteString(": ")
	}
	if e.Code != 0 {
		fmt.Fprintf(&sb, "[%d] ", e.Code)
	}
	if e.Msg != "" {
		sb.WriteString(e.Msg)
	}
	if e.Cause != nil {
		if e.Msg != "" || e.Op != "" {
			sb.WriteString(": ")
		}
		sb.WriteString(e.Cause.Error())
	}
	return sb.String()
}

func (e *DriverError) Unwrap() error {
	return e.Cause
}

func NewError(op string, kind Kind, msg string) *DriverError {
	return &DriverError{
		Op:   op,
		Kind: kind,
		Msg:  msg,
	}
}

func NewErrorf(op string, kind Kind, format string, args ...interface{}) *DriverError {
	return &DriverError{
		Op:   op,
		Kind: kind,
		Msg:  fmt.Sprintf(format, args...),
	}
}

func NewErrorWithCodef(op string, kind Kind, code ServerCode, format string, args ...interface{}) *DriverError {
	return &DriverError{
		Op:   op,
		Kind: kind,
		Code: code,
		Msg:  fmt.Sprintf(format, args...),
	}
}

func WrapError(op string, kind Kind, msg string, cause error) *DriverError {
	return &DriverError{
		Op:    op,
		Kind:  kind,
		Msg:   msg,
		Cause: cause,
	}
}

func IsBadConnCode(code ServerCode) bool {
	_, ok := badConnCodes[code]
	return ok
}

func PublicError(err error) error {
	if err == nil {
		return nil
	}

	for {
		if unwrapped := errors.Unwrap(err); unwrapped != nil {
			err = unwrapped
		} else {
			break
		}
	}

	var de *DriverError
	if errors.As(err, &de) {
		return fmt.Errorf("op: %s; msg: %s", de.Op, de.Msg)
	}

	return fmt.Errorf("%v", err)
}
