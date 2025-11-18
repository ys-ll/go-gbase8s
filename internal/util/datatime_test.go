package util

import (
	"testing"
)

func TestGDateTime_DeciConvDtVal(t *testing.T) {
	gdt := GDateTime{}

	tests := []struct {
		name    string
		val     string
		dtpos   int
		fracpos int
		want    string
	}{
		{
			name:    "无小数点-补齐整数位数-添加小数",
			val:     "123",
			dtpos:   4,
			fracpos: 2,
			want:    "0123.00",
		},
		{
			name:    "有小数点-补齐整数位数-补齐小数位数",
			val:     "12.34",
			dtpos:   4,
			fracpos: 3,
			want:    "0012.340",
		},
		{
			name:    "有小数点-截断整数-保持小数",
			val:     "12345.67",
			dtpos:   4,
			fracpos: 2,
			want:    "0123.67",
		},
		{
			name:    "有小数点-保持整数-截断小数",
			val:     "12.3456",
			dtpos:   2,
			fracpos: 2,
			want:    "12.34",
		},
		{
			name:    "奇数长度整数-转偶数后补齐",
			val:     "123",
			dtpos:   4,
			fracpos: 0,
			want:    "0123",
		},
		{
			name:    "只有整数部分-补齐位数",
			val:     "12",
			dtpos:   4,
			fracpos: 0,
			want:    "0012",
		},
		{
			name:    "空字符串-全部补齐",
			val:     "",
			dtpos:   2,
			fracpos: 2,
			want:    "00.00",
		},
		{
			name:    "零值-标准化处理",
			val:     "0",
			dtpos:   2,
			fracpos: 2,
			want:    "00.00",
		},
		{
			name:    "小数部分为空-初始化小数点",
			val:     "12",
			dtpos:   2,
			fracpos: 3,
			want:    "12.000",
		},
		{
			name:    "整数部分过长需要截断-小数位为0",
			val:     "123456",
			dtpos:   4,
			fracpos: 0,
			want:    "1234",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := gdt.DeciConvDtVal(tt.val, tt.dtpos, tt.fracpos); got != tt.want {
				t.Errorf("GDateTime.DeciConvDtVal() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestGDateTime_DeciConvDtVal_ExtremeCases 极端情况测试
func TestGDateTime_DeciConvDtVal_ExtremeCases(t *testing.T) {
	gdt := GDateTime{}

	extremeTests := []struct {
		name    string
		val     string
		dtpos   int
		fracpos int
		want    string
	}{
		{
			name:    "负数处理",
			val:     "-123",
			dtpos:   4,
			fracpos: 2,
			want:    "0-1.23", // 注意：原函数对负号处理可能不符合预期
		},
		{
			name:    "超长小数部分",
			val:     "1.23456789012345",
			dtpos:   2,
			fracpos: 5,
			want:    "01.23456",
		},
		{
			name:    "dtpos为0的情况",
			val:     "123",
			dtpos:   0,
			fracpos: 2,
			want:    ".00", // 整数部分被截断为空
		},
	}

	for _, tt := range extremeTests {
		t.Run(tt.name, func(t *testing.T) {
			if got := gdt.DeciConvDtVal(tt.val, tt.dtpos, tt.fracpos); got != tt.want {
				t.Errorf("GDateTime.DeciConvDtVal() = %v, want %v", got, tt.want)
			}
		})
	}
}
