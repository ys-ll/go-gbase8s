// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package util

import (
	"errors"
	"fmt"
)

type Kind string

const (
	KindProtocol     Kind = "protocol"
	KindIO           Kind = "conn_read_write"
	KindTimeout      Kind = "timeout"
	KindInternal     Kind = "internal"
	KindInvalidArg   Kind = "invalid_argument"
	KindTypeMismatch Kind = "type_mismatch"
	KindData         Kind = "data_error"
)

type DriverError struct {
	Op    string // 操作名
	Kind  Kind   // 错误类别
	Msg   string // 简短描述
	Cause error  // 原始错误
}

func (e *DriverError) Error() string {
	if e.Cause == nil {
		return fmt.Sprintf("%s: %s", e.Op, e.Msg)
	}
	return fmt.Sprintf("%s: %s: %v", e.Op, e.Msg, e.Cause)
}

func (e *DriverError) Unwrap() error { return e.Cause }

func New(op string, kind Kind, msg string) error {
	return &DriverError{
		Op:   op,
		Kind: kind,
		Msg:  msg,
	}
}

func Newf(op string, kind Kind, format string, args ...interface{}) error {
	return &DriverError{
		Op:   op,
		Kind: kind,
		Msg:  fmt.Sprintf(format, args...),
	}
}

func Wrap(op string, kind Kind, msg string, cause error) error {
	return &DriverError{
		Op:    op,
		Kind:  kind,
		Msg:   msg,
		Cause: cause,
	}
}

func PublicError(err error) error {
	if err == nil {
		return nil
	}

	// 从最外层开始，一直 unwrap 到最底层
	for {
		if unwrapped := errors.Unwrap(err); unwrapped != nil {
			err = unwrapped
		} else {
			break
		}
	}

	// 尝试将最底层错误转为 *DriverError
	var de *DriverError
	if errors.As(err, &de) {
		return fmt.Errorf("op: %s; msg: %s.", de.Op, de.Msg)
	}

	return fmt.Errorf("%v", err)
}
