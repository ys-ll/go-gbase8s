// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package typeconv

import (
	"testing"
	"time"
)

func TestParseDateToString(t *testing.T) {
	tests := []struct {
		name      string
		input     []byte
		want      string
		expectErr bool
	}{
		{
			name:      "基准日期 (0)",
			input:     []byte{0x00, 0x00, 0x00, 0x00}, // 0
			want:      "1899-12-31",
			expectErr: false,
		},
		{
			name:      "基准日期后一天 (1)",
			input:     []byte{0x00, 0x00, 0x00, 0x01}, // 1
			want:      "1900-01-01",
			expectErr: false,
		},
		{
			name:      "基准日期前一天 (-1)",
			input:     []byte{0xFF, 0xFF, 0xFF, 0xFF}, // -1 (BigEndian Two's Complement)
			want:      "1899-12-30",
			expectErr: false,
		},
		{
			name: "较远的未来日期 (例如 2024-01-01)",
			// 45291 = 0x0000B0EB
			input:     []byte{0x00, 0x00, 0xB0, 0xEB},
			want:      "2024-01-01",
			expectErr: false,
		},
		{
			name:      "输入长度不足",
			input:     []byte{0x00, 0x00},
			want:      "",
			expectErr: true,
		},
		{
			name:      "空输入",
			input:     []byte{},
			want:      "",
			expectErr: true,
		},
		{
			name:      "标准日期",
			input:     []byte{0x00, 0x00, 0xb4, 0x9f},
			want:      "2026-08-06",
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := DateDecode(tt.input)
			if (err != nil) != tt.expectErr {
				t.Errorf("ParseDateToString() error = %v, expectErr %v", err, tt.expectErr)
				return
			}
			if got != tt.want {
				t.Errorf("ParseDateToString() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDateToDays(t *testing.T) {
	tests := []struct {
		name string
		date time.Time
		want int32
	}{
		{
			name: "基准日期",
			date: time.Date(1899, 12, 31, 0, 0, 0, 0, time.UTC),
			want: 0,
		},
		{
			name: "基准日期后一天",
			date: time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC),
			want: 1,
		},
		{
			name: "基准日期前一天",
			date: time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC),
			want: -1,
		},
		{
			name: "跨世纪年份 (2000-01-01)",
			// 1900年不是闰年，2000年是闰年。
			// 从 1899-12-31 到 2000-01-01 共 36522 天
			date: time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC),
			want: 36525,
		},
		{
			name: "带时间的日期应忽略时间部分",
			// 即使是晚上23点，只要日期是 1900-01-02，结果应为 2
			date: time.Date(1900, 1, 2, 23, 59, 59, 0, time.UTC),
			want: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DateEncode(tt.date)
			if got != tt.want {
				t.Errorf("DateToDays(%v) = %v, want %v", tt.date.Format("2006-01-02"), got, tt.want)
			}
		})
	}
}
