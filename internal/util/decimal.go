package util

import (
	"fmt"
	"strings"
)

const (
	signPositive = 1  // 正数
	signNegative = 0  // 负数
	signNull     = -1 // 表示 NULL
)

func GetDecimalLength(collength int) (len int, precision int, scale int) {
	scale = collength & 0xFF
	precision = collength >> 8
	if scale%2 == 0 {
		len = (precision + 3) / 2
	} else {
		len = (precision + 4) / 2
	}
	return
}

type Decimal struct {
	Exp    int    // 指数 (Base 100)
	Pos    int    // 符号: 1=正, 0=负, -1=NULL
	Ndgts  int    // 有效数字个数
	Digits []byte // 数字数组 (存 0-99 的值) base-100 digits
}

// 解析 binary → Decimal
func NewDecimal(src []byte) Decimal {
	const decSize = 16
	var d Decimal
	if len(src) < 2 || (src[0] == 0 && src[1] == 0) {
		d.Pos = signNull
		return d
	}

	// 限制最大长度
	n := min(len(src), decSize+2)

	expByte := src[0]
	digits := src[1:n]
	if (expByte & 0x80) != 0 {
		d.Pos = signPositive
	} else {
		d.Pos = signNegative
		// 负数：补码还原  100 补码反转
		digit := 100
		tmp := make([]byte, len(digits))
		for i := len(digits) - 1; i >= 0; i-- {
			if digits[i] == 0 && digit == 100 {
				continue
			}
			tmp[i] = byte(digit - int(digits[i]))
			digit = 99
		}
		digits = tmp
		expByte ^= 0x7F
	}

	exp := int(expByte&0x7F) - 64

	// 去掉前导0并调整指数，去掉尾部0
	start, end := 0, len(digits)
	for start < end && digits[start] == 0 {
		exp--
		start++
	}
	for end > start && digits[end-1] == 0 {
		end--
	}
	digits = digits[start:end]

	// 溢出/下溢检查
	if exp < -64 {
		exp = -64
	}
	if exp > 63 {
		exp = 63
	}

	// 写入结果
	d.Exp = exp
	d.Ndgts = len(digits)
	d.Digits = make([]byte, len(digits))
	copy(d.Digits, digits)
	return d
}

func (d Decimal) ToString() string {
	if d.Pos == signNull { //nil
		return ""
	}
	if d.Ndgts == 0 || len(d.Digits) == 0 {
		return "0"
	}

	// 1) 拼接所有 base100 digits -> 每个 "%02d"
	var sb strings.Builder
	for i := 0; i < d.Ndgts; i++ {
		sb.WriteString(fmt.Sprintf("%02d", d.Digits[i]))
	}
	s := sb.String() // 完整十进制位串，不去掉任何前置零

	totalDigits := len(s)      // 总十进制位数 = Ndgts * 2
	integerDigits := d.Exp * 2 // 整数部分十进制位数 = Exp * 2

	var intPart, fracPart string
	switch {
	case integerDigits <= 0:
		// 整数位 < = 0: 整数部分为 "0", 小数部分需要在 s 前补 (-integerDigits) 个 '0'
		intPart = "0"
		fracPart = strings.Repeat("0", -integerDigits) + s
	case integerDigits >= totalDigits:
		// 全是整数，或者需要在尾部补 0 变成更大整数
		intPart = s + strings.Repeat("0", integerDigits-totalDigits)
		fracPart = "" // 无小数
	default:
		// 分割成整数和小数两部分
		intPart = s[:integerDigits]
		fracPart = s[integerDigits:]
	}

	// 去掉整数部分的前导零，但至少保留一个 '0'
	intPart = strings.TrimLeft(intPart, "0")
	if intPart == "" {
		intPart = "0"
	}

	// 去掉小数部分的末尾 0
	if fracPart != "" {
		fracPart = strings.TrimRight(fracPart, "0")
	}

	var result string
	if fracPart == "" {
		result = intPart
	} else {
		result = intPart + "." + fracPart
	}
	if d.Pos == signNegative {
		result = "-" + result
	}
	return result
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
