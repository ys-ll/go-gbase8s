package util

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
	"time"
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
	Op      string                 // 操作名
	Kind    Kind                   // 错误类别
	Msg     string                 // 简短描述
	Cause   error                  // 原始错误
	Meta    map[string]interface{} // 上下文（连接ID、SQL摘要等）
	Stack   string                 // 可选堆栈
	Created time.Time              // 时间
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
		Op:      op,
		Kind:    kind,
		Msg:     msg,
		Created: time.Now(),
	}
}

func Newf(op string, kind Kind, format string, args ...interface{}) error {
	return &DriverError{
		Op:      op,
		Kind:    kind,
		Msg:     fmt.Sprintf(format, args...),
		Created: time.Now(),
	}
}

func Wrap(op string, kind Kind, msg string, cause error, capture bool, meta map[string]interface{}) error {
	e := &DriverError{
		Op:      op,
		Kind:    kind,
		Msg:     msg,
		Cause:   cause,
		Meta:    meta,
		Created: time.Now(),
	}
	if capture {
		e.Stack = captureStack(1)
	}
	return e
}
func captureStack(skip int) string {
	const max = 32
	var pcs [max]uintptr
	n := runtime.Callers(skip+2, pcs[:])
	frames := runtime.CallersFrames(pcs[:n])

	var b strings.Builder
	for {
		f, more := frames.Next()
		fmt.Fprintf(&b, "%s\n\t%s:%d\n", f.Function, f.File, f.Line)
		if !more {
			break
		}
	}
	return b.String()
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
		return fmt.Errorf("%s error: %s", de.Op, de.Msg)
	}

	return fmt.Errorf("%v", err)
}
