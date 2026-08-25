// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package transport

import (
	"fmt"
	"net"
	"time"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
)

// + debug conn not log
type wireTraceConn struct {
	net.Conn
}

func (wtc *wireTraceConn) Write(b []byte) (n int, err error) {
	n, err = wtc.Conn.Write(b)
	if n > 0 {
		now := time.Now().Format(time.StampMilli)
		fmt.Printf("[TRACE][SEND][%s][%s] → \n", now, sqlCommandNameFromBytes(b))
		printHexDump(b)
	}
	return
}

func (wtc *wireTraceConn) Read(b []byte) (n int, err error) {
	n, err = wtc.Conn.Read(b)
	if n > 0 {
		now := time.Now().Format(time.StampMilli)
		received := b[:n]
		fmt.Printf("[TRACE][RECV][%s][%s] ← \n", now, sqlCommandNameFromBytes(b))
		printHexDump(received)
	}
	return
}

func printHexDump(data []byte) {
	if len(data) == 0 {
		fmt.Println("(empty)")
		return
	}
	const bytesPerLine = 16
	for i := 0; i < len(data); i += bytesPerLine {
		offset := i
		end := i + bytesPerLine
		if end > len(data) {
			end = len(data)
		}
		line := data[i:end]
		fmt.Printf("    %04x   ", offset)
		for j := 0; j < bytesPerLine; j++ {
			if j < len(line) {
				fmt.Printf("%02x ", line[j])
			} else {
				fmt.Print("   ")
			}
			if j == 7 {
				fmt.Print(" ")
			}
		}
		fmt.Print("  ")
		for j := 0; j < len(line); j++ {
			c := line[j]
			if c >= 32 && c <= 126 {
				fmt.Printf("%c", c)
			} else {
				fmt.Print(".")
			}
		}
		fmt.Println()
	}
}

func sqlCommandNameFromBytes(data []byte) string {
	if data == nil {
		return "INCOMPLETE SQTYPE"
	}
	if len(data) < 2 {
		return "INVALID DATA"
	}
	t := uint16(data[0])<<8 | uint16(data[1])
	return constants.SQLCommandType(t).String()
}
