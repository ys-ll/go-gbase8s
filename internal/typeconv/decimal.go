// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package typeconv

import (
	"strings"
)

const (
	signPositive = 1  // 正数
	signNegative = 0  // 负数
	signNull     = -1 // 表示 NULL

	maxDigits  = 16
	decSignBit = 0x80 // 1000 0000
	decExpMask = 0x7F // 0111 1111
	decExpBias = 64   // exponent bias
	expMin     = -64  // 指数最小值
	expMax     = 63   // 指数最大值
)

type decimal struct {
	Exp    int    // 指数 (Base 100)
	Pos    int    // 符号: 1=正, 0=负, -1=NULL
	Ndgts  int    // 有效数字个数
	Digits []byte // 数字数组 (存 0-99 的值) base-100 digits
}

// 解析 binary → Decimal
func NewDecimal(src []byte) *decimal {
	if len(src) < 2 || (src[0] == 0 && src[1] == 0) {
		return &decimal{Pos: signNull}
	}

	var d decimal
	// 限制最大长度
	n := min(len(src), maxDigits+2)
	expByte := src[0]
	digits := src[1:n]
	isPositive := (expByte & decSignBit) != 0
	if isPositive {
		d.Pos = signPositive
	} else { // 负数：补码还原  100 补码反转
		d.Pos = signNegative
		expByte ^= decExpMask
		digits = handleNegativeDigits(digits)
	}
	exp := int(expByte&decExpMask) - decExpBias

	// 去掉前导0并调整指数，去掉尾部0
	lead := 0
	for lead < len(digits) && digits[lead] == 0 {
		lead++
	}
	exp -= lead

	// 找到有效数字的结束位置（去掉尾部0）
	tail := len(digits)
	for tail > lead && digits[tail-1] == 0 {
		tail--
	}

	// 溢出/下溢检查 服务返回的不会超过这个范围的，本来也存不了这个大的数据
	if exp < expMin {
		exp = expMin
	}
	if exp > expMax {
		exp = expMax
	}

	// 写入结果
	d.Exp = exp
	d.Ndgts = tail - lead
	d.Digits = make([]byte, d.Ndgts)
	copy(d.Digits, digits[lead:tail])
	return &d
}

func NewDecimalByStr(s string) *decimal {
	s = strings.TrimSpace(s)
	if s == "" || strings.ToLower(s) == "null" {
		return &decimal{Pos: signNull}
	}

	sign := 1 // 解析符号
	switch s[0] {
	case '-':
		sign = 0
		s = s[1:]
	case '+':
		s = s[1:]
	}

	intPart, fracPart := s, ""
	if dot := strings.IndexByte(s, '.'); dot >= 0 {
		intPart = s[:dot]
		fracPart = s[dot+1:]
	}
	intPart = strings.TrimLeft(intPart, "0")
	fracPart = strings.TrimRight(fracPart, "0")
	if intPart == "" && fracPart == "" {
		return &decimal{Pos: signPositive}
	}

	all := intPart + fracPart
	fracLen := len(fracPart)
	if fracLen%2 != 0 {
		all += "0"
		fracLen++
	}
	if len(all)%2 != 0 {
		all = "0" + all
	}
	ndgts := len(all) / 2
	exp := ndgts - fracLen/2
	digits := make([]byte, ndgts)
	for i := 0; i < ndgts; i++ {
		digits[i] = (all[i*2]-'0')*10 + (all[i*2+1] - '0')
	}

	return &decimal{
		Pos:    sign,
		Exp:    exp,
		Ndgts:  ndgts,
		Digits: digits,
	}
}

func (d *decimal) ToString() string {
	if d.Pos == signNull { //nil
		return ""
	}
	if d.Ndgts == 0 || len(d.Digits) == 0 {
		return "0"
	}

	var sb strings.Builder
	for i := 0; i < d.Ndgts; i++ {
		sb.WriteByte('0' + d.Digits[i]/10)
		sb.WriteByte('0' + d.Digits[i]%10)
	}
	s := sb.String() // 完整十进制位串

	totalDigits := len(s)      // 总十进制位数 = Ndgts * 2
	integerDigits := d.Exp * 2 // 整数部分十进制位数 = Exp * 2

	var intPart, fracPart string
	switch {
	case integerDigits <= 0:
		// 整数位 < = 0: 整数部分为 "0", 小数部分需要在 s 前补 (-integerDigits) 个 '0'
		intPart = "0"
		fracPart = strings.Repeat("0", -integerDigits) + s
	case integerDigits >= totalDigits: // 全是整数，或者需要在尾部补 0 变成更大整数
		intPart = s + strings.Repeat("0", integerDigits-totalDigits)
		fracPart = "" // 无小数
	default: // 分割成整数和小数两部分
		intPart = s[:integerDigits]
		fracPart = s[integerDigits:]
	}

	// 去掉整数部分的前导零，但至少保留一个 '0'
	intPart = strings.TrimLeft(intPart, "0")
	if intPart == "" {
		intPart = "0"
	}

	// 去掉小数部分的末尾 0 是否要去掉？
	if fracPart != "" {
		fracPart = strings.TrimRight(fracPart, "0")
	}

	var result = intPart
	if fracPart != "" {
		result += "." + fracPart
	}
	if d.Pos == signNegative {
		result = "-" + result
	}
	return result
}

func (d *decimal) ToByte() (int16, []byte) {
	if d == nil || d.Pos == signNull {
		return 2, []byte{0x00, 0x00}
	}

	if d.Ndgts == 0 {
		return 2, []byte{byte(decExpBias | decSignBit), 0x00}
	}

	// 这个其实有问题  外层入口拦截过大过小情况
	nd := d.Ndgts
	if nd > maxDigits {
		nd = maxDigits
	}
	exp := d.Exp
	if exp < expMin {
		exp = expMin
	}
	if exp > expMax {
		exp = expMax
	}

	expByte := byte(exp + decExpBias)
	digits := make([]byte, nd)
	copy(digits, d.Digits[:nd])

	if d.Pos == signNegative {
		digits = handleNegativeDigits(digits)
		expByte ^= decExpMask
	} else {
		expByte |= decSignBit
	}
	out := make([]byte, 1+nd)
	out[0] = expByte
	copy(out[1:], digits)

	return int16(1 + nd), out
}

func (d *decimal) ToPrec() (prec, scale int) {
	if d == nil || d.Ndgts == 0 || d.Pos == signNull {
		return
	}
	nd := d.Ndgts
	exp := d.Exp
	digits := d.Digits
	prec = nd * 2
	scale = (nd - exp) * 2
	last := digits[nd-1]
	if last%10 == 0 {
		prec--
		scale--
	}
	first := digits[0]
	if first/10 == 0 {
		prec--
	}

	if scale < 0 {
		prec += -scale
		scale = 0
	}
	if prec > 32 {
		prec = 32
	}
	if prec < 0 {
		prec = 0
	}
	return
}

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

// 处理负数的补码转换
func handleNegativeDigits(digits []byte) []byte {
	out := make([]byte, len(digits))
	carry := 100
	for i := len(digits) - 1; i >= 0; i-- {
		if carry == 100 && digits[i] == 0 {
			continue
		}
		out[i] = byte(carry - int(digits[i]))
		carry = 99
	}
	return out
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
