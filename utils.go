// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

import (
	"fmt"
)

func readBool(input string) (value bool, valid bool) {
	switch input {
	case "1", "true", "TRUE", "True":
		return true, true
	case "0", "false", "FALSE", "False":
		return false, true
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

// 自定义min函数（针对int类型，适配你的len场景）
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
