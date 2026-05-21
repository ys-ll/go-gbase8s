// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package util

import (
	"fmt"
	"regexp"
	"strings"
)

func ToString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case []byte:
		return string(x)
	case int, int8, int16, int32, int64:
		return fmt.Sprintf("%d", x)
	case uint, uint8, uint16, uint32, uint64:
		return fmt.Sprintf("%d", x)
	case float32, float64:
		return fmt.Sprintf("%f", x)
	case bool:
		return fmt.Sprintf("%t", x)
	default:
		return fmt.Sprintf("%v", v)
	}
}

func BoolToUInt16(b bool) uint16 {
	if b {
		return 1
	}
	return 0
}

func CompressWhitespace(s string) string {
	var whitespaceRe = regexp.MustCompile(`\s+`)
	return whitespaceRe.ReplaceAllString(strings.TrimSpace(s), " ")
}

func TruncateAny(v any, maxLen int) string {
	s := fmt.Sprintf("%v", v)
	// 安全处理：maxLen 小于等于 0，直接返回原字符串，不截断
	if maxLen <= 0 {
		return s
	}
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
