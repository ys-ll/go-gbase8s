package util

import (
	"strings"
	"time"
)

type GDateTime struct {
}

// 计算 SQDTIME 或 SQLINTERVAL 的长度
func GetDTimeLength(collength int) (int, int, int) {
	highSub := int((collength & 0xf0) >> 4)
	lowSub := int(collength & 0xf)

	// 定义长度数组（对应不同精度的存储长度）
	lengths := []int{4, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 2, 2, 4, 4, 6}

	var length int
	for k := highSub; k <= lowSub; k++ {
		length += lengths[k]
	}
	return length, highSub, lowSub
}

func (g GDateTime) DeciConvDtVal(val string, dtpos int, fracpos int) string {
	dotIndex := strings.Index(val, ".") // 分离整数和小数部分
	var intPart, fracPart string
	if dotIndex != -1 {
		intPart, fracPart = val[:dotIndex], val[dotIndex+1:]
	} else {
		intPart = val
	}

	// 处理整数部分 - 确保偶数长度 日期日期时间必须是偶数
	// year month to month  [197,7] ==> (exp 5*2)  "7 0000 0000" (07000 0000 00)   2, 0 导致得到了70  应该是 (07)
	if len(intPart)%2 != 0 {
		intPart = "0" + intPart
	}

	// 调整整数部分长度
	switch diff := len(intPart) - dtpos; {
	case diff < 0: // 需要补零
		intPart = strings.Repeat("0", -diff) + intPart
	case diff > 0: // 需要截断
		intPart = intPart[:dtpos]
	}
	// 处理小数部分
	if fracpos > 0 {
		switch diff := len(fracPart) - fracpos; {
		case diff < 0: // 需要补零
			fracPart += strings.Repeat("0", -diff)
		case diff > 0: // 需要截断
			fracPart = fracPart[:fracpos]
		}
		fracPart = "." + fracPart
	}
	return intPart + fracPart
}

func (g GDateTime) GetLayout(highSub, lowSub int) (layout string, dtpos int, fracpos int) {
	formats := []string{
		"2006",   // 0 YEAR
		"",       // 1 unused
		"01",     // 2 MONTH
		"",       // 3 unused
		"02",     // 4 DAY
		"",       // 5 unused
		"15",     // 6 HOUR
		"",       // 7 unused
		"04",     // 8 MINUTE
		"",       // 9 unused
		"05",     // 10 SECOND
		".9",     // 11 FRACTION(1)
		".99",    // 12 FRACTION(2)
		".999",   // 13 FRACTION(3)
		".9999",  // 14 FRACTION(4)
		".99999", // 15 FRACTION(5)
	}
	var datetimePart string
	var fracPart string
	for i := highSub; i <= lowSub; i++ {
		if formats[i] == "" {
			continue
		}
		// DATE TIME fields
		if i <= 10 { // YEAR, MONTH, DAY HOUR, MINUTE, SECOND
			datetimePart += formats[i]
			continue
		}
		// FRACTION
		if i >= 11 {
			fracPart = formats[i] // fractions should not repeat dot
		}
	}

	// Build final format
	if datetimePart != "" {
		layout += datetimePart
		dtpos = len(datetimePart)
	}
	if fracPart != "" {
		layout += fracPart
		fracpos = len(fracPart) - 1
	}
	return
}

// 拆解无分隔的 Informix DATETIME 字符串
func (g GDateTime) SplitDatetimeField(highSub, lowSub int, raw string, isInterval bool) string {
	fieldLens := map[int]int{
		0:  4, // YEAR
		2:  2, // MONTH
		4:  2, // DAY
		6:  2, // HOUR
		8:  2, // MINUTE
		10: 2, // SECOND
		11: 1, // FRACTION(1)
		12: 2, // FRACTION(2)
		13: 3, // FRACTION(3)
		14: 4, // FRACTION(4)
		15: 5, // FRACTION(5)
	}

	pos := 0
	dateParts := []string{}
	timeParts := []string{}
	var fraction string

	for i := highSub; i <= lowSub; i++ {
		length := fieldLens[i]
		// 日期部分 时间部分
		if i == 0 || i == 2 || i == 4 || i == 6 || i == 8 || i == 10 {
			part := raw[pos : pos+length]
			if isInterval {
				part = strings.TrimLeft(part, "0")
			}
			if i == 0 || i == 2 || i == 4 {
				dateParts = append(dateParts, part)
			} else {
				timeParts = append(timeParts, part)
			}
			pos += length
			continue
		}

		// FRACTION 部分  只处理最后一个 FRACTION
		if i >= 11 && i == lowSub {
			if strings.HasPrefix(raw[pos:], ".") {
				pos++
			} else if strings.HasPrefix(raw[pos:], "0.") {
				pos += 2
			}
			if pos+length <= len(raw) {
				fraction = raw[pos : pos+length]
			}
		}
	}

	output := ""
	if len(dateParts) > 0 {
		output = strings.Join(dateParts, "-")
	}
	if len(timeParts) > 0 {
		if output != "" {
			output += " "
		}
		output += strings.Join(timeParts, ":")
	}
	if fraction != "" {
		output += "." + fraction
	}
	return output
}

type gDate struct {
	baseDate time.Time // GBase 8s 日期基准日: 1899-12-31
}

func NewGDate() *gDate {
	return &gDate{
		// 1 1900-01-01 00:00:00
		// 0 1899-12-31 00:00:00
		// -1 1899-12-30 00:00:00
		baseDate: time.Date(1899, 12, 31, 0, 0, 0, 0, time.UTC),
	}
}

func (g *gDate) ParseDate(b []byte) time.Time {
	if len(b) < 4 {
		return time.Time{}
	}
	n := int32(b[0])<<24 | int32(b[1])<<16 | int32(b[2])<<8 | int32(b[3])
	return g.baseDate.AddDate(0, 0, int(n))
}

func (g *gDate) DateToDays(t time.Time) int32 {
	baseDate := g.baseDate.In(t.Location())
	return int32(t.Sub(baseDate).Hours() / 24)
}
