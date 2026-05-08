// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

import (
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"time"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
)

type Logger interface {
	Print(v ...any)
}

// 什么都不做 可生产环境使用
type NullLogger struct{}

func (n NullLogger) Print(...any) {
}

var defaultLogger Logger = log.New(os.Stderr, "[gbase8s] ", log.Ldate|log.Ltime)

// 自己设置日志输出 比如json格式 其他信息展示 自主可控
func SetLogger(logger Logger) error {
	if logger == nil {
		return errors.New("logger is nil")
	}
	defaultLogger = logger
	return nil
}

// + debug conn not log
type LoggingConn struct {
	net.Conn
}

func (lc *LoggingConn) Write(b []byte) (n int, err error) {
	n, err = lc.Conn.Write(b)
	if n > 0 {
		now := time.Now().Format(timeFormat)
		fmt.Printf("[TRACE][SEND][%s][%s] → %x\n", now, constants.GetSqName(b), b)
		printHexDump(b)
	}
	return
}

func (lc *LoggingConn) Read(b []byte) (n int, err error) {
	n, err = lc.Conn.Read(b)
	if n > 0 {
		now := time.Now().Format(timeFormat)
		received := b[:n]
		fmt.Printf("[TRACE][RECV][%s][%s] ← %x\n", now, constants.GetSqName(b), received)
		printHexDump(received)
	}
	return
}
