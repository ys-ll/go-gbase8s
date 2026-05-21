// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

import (
	"fmt"
	"net"
	"time"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
)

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
