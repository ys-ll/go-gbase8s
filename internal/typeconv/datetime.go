// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package typeconv

import (
	"strings"
	"time"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
	"gitee.com/GBase8s/go-gbase8s/internal/util"
)

const fracStart = 11

type gDateTime struct {
	highSub int
	lowSub  int
	Length  int
}

func NewGDateTime(collength int) *gDateTime {
	// 计算 GetDTimeLength SQDTIME 或 SQLINTERVAL 的长度
	highSub := int((collength & 0xf0) >> 4)
	lowSub := int(collength & 0xf)

	// 定义长度数组（对应不同精度的存储长度）
	lengths := []int{4, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 2, 2, 4, 4, 6}

	var intlength, fraclength int
	for k := highSub; k <= lowSub; k++ {
		if k < fracStart { // DATE TIME :YEAR, MONTH, DAY HOUR, MINUTE, SECOND
			intlength += lengths[k]
		} else { // FRACTION  fractions should not repeat dot
			fraclength = lengths[k]
		}
	}
	length := (intlength+fraclength)/2 + 1
	return &gDateTime{
		Length:  length,
		highSub: highSub,
		lowSub:  lowSub,
	}
	// year =>  highSub, lowSub == 0,  4长度，如2014  decimal 4 / 2 + 1(符号位和指数位)
}

func (g *gDateTime) GetLayout() (layout string, dtstart int, dtlen int, fraclen int) {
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
	dataPositions := []int{
		0,  // 0 YEAR -> pos 0, len 4
		-1, // 1 unused
		4,  // 2 MONTH -> pos 4, len 2
		-1, // 3 unused
		6,  // 4 DAY -> pos 6, len 2
		-1, // 5 unused
		8,  // 6 HOUR -> pos 8, len 2
		-1, // 7 unused
		10, // 8 MINUTE -> pos 10, len 2
		-1, // 9 unused
		12, // 10 SECOND -> pos 12, len 2
	}
	var datetimePart, fracPart string
	dtstart = -1
	for i := g.highSub; i <= g.lowSub; i++ {
		if formats[i] == "" {
			continue
		}

		if i < fracStart { // DATE TIME :YEAR, MONTH, DAY HOUR, MINUTE, SECOND
			if dtstart == -1 {
				dtstart = dataPositions[i]
			}
			datetimePart += formats[i]
		} else { // FRACTION  fractions should not repeat dot
			fracPart = formats[i]
		}
	}

	// Build final format
	if datetimePart != "" {
		layout += datetimePart
		dtlen = len(datetimePart)
	}
	if fracPart != "" {
		layout += fracPart
		fraclen = len(fracPart) - 1
	}
	return
}

func (g *gDateTime) DeciConvDtVal(val string, dtstart int, dtlen int, fraclen int) string {
	dotIndex := strings.Index(val, ".") // 分离整数和小数部分
	var intPart, fracPart string
	if dotIndex != -1 {
		intPart, fracPart = val[:dotIndex], val[dotIndex+1:]
	} else {
		intPart = val
	}

	// 调整整数部分长度 4+2+2 + 2+2+2
	intPart = strings.Repeat("0", 14-len(intPart)) + intPart
	if dtstart < 0 {
		intPart = ""
	} else {
		// 添加边界检查防止panic
		endPos := dtstart + dtlen
		if dtstart >= len(intPart) {
			intPart = ""
		} else if endPos > len(intPart) {
			intPart = intPart[dtstart:] // 取到字符串末尾
		} else {
			intPart = intPart[dtstart:endPos]
		}
	}

	// 处理小数部分
	if fraclen > 0 {
		switch diff := len(fracPart) - fraclen; {
		case diff < 0: // 需要补零
			fracPart += strings.Repeat("0", -diff)
		case diff > 0: // 需要截断
			fracPart = fracPart[:fraclen]
		}
		fracPart = "." + fracPart
	}
	return intPart + fracPart
}

// 拆解无分隔的 DATETIME 字符串
func (g *gDateTime) SplitDatetimeField(raw string, isInterval bool) string {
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

	for i := g.highSub; i <= g.lowSub; i++ {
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
		if i >= 11 && i == g.lowSub {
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

func (g *gDateTime) FillTemplate(value string) (t time.Time, err error) {
	// 先检查是否有小数点,分开处理
	var mainPart, fracPart string
	if idx := strings.Index(value, "."); idx != -1 {
		mainPart = value[:idx]
		fracPart = value[idx+1:] // 只取小数部分数字
	} else {
		mainPart = value
	}
	// 按空格、横杠、冒号等分隔符拆分主部分
	parts := strings.FieldsFunc(mainPart, func(r rune) bool {
		return r == ' ' || r == '-' || r == ':' || r == '/'
	})

	// 定义每个字段在模板中的位置和长度
	fields := []struct {
		start  int
		length int
	}{
		{0, 4},  // 0 YEAR
		{-1, 0}, // 1 unused
		{4, 2},  // 2 MONTH
		{-1, 0}, // 3 unused
		{6, 2},  // 4 DAY
		{-1, 0}, // 5 unused
		{8, 2},  // 6 HOUR
		{-1, 0}, // 7 unused
		{10, 2}, // 8 MINUTE
		{-1, 0}, // 9 unused
		{12, 2}, // 10 SECOND
		{15, 1}, // 11 FRACTION(1)
		{15, 2}, // 12 FRACTION(2)
		{15, 3}, // 13 FRACTION(3)
		{15, 4}, // 14 FRACTION(4)
		{15, 5}, // 15 FRACTION(5)
	}
	template := []byte("00010101000000.00000")

	partIdx := 0
	for i := g.highSub; i <= g.lowSub && i < 11; i++ { // 只处理到 SECOND
		if fields[i].start == -1 {
			continue
		}
		if partIdx >= len(parts) {
			break // 允许部分缺失
		}
		fieldValue := parts[partIdx]
		fieldLen := fields[i].length

		if len(fieldValue) < fieldLen {
			fieldValue = strings.Repeat("0", fieldLen-len(fieldValue)) + fieldValue
		} else if len(fieldValue) > fieldLen {
			err = util.NewErrorf("date_fill_template", util.KindData, "field %d too long: %s", i, fieldValue)
			return
		}
		copy(template[fields[i].start:fields[i].start+fieldLen], fieldValue)
		partIdx++
	}

	// 填充小数秒部分
	if g.lowSub >= 11 && fracPart != "" {
		fracLen := fields[g.lowSub].length
		// 截取或补零到指定长度
		if len(fracPart) > fracLen {
			fracPart = fracPart[:fracLen]
		} else {
			fracPart = fracPart + strings.Repeat("0", fracLen-len(fracPart))
		}
		copy(template[15:15+fracLen], fracPart)
	}
	return time.ParseInLocation(constants.LayoutDt5, string(template), time.Local)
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
func (g *gDate) ParseDateToString(b []byte) string {
	if len(b) < 4 {
		return ""
	}
	n := int32(b[0])<<24 | int32(b[1])<<16 | int32(b[2])<<8 | int32(b[3])
	date := g.baseDate.AddDate(0, 0, int(n))
	return date.Format(time.DateOnly)
}

// 儒略日算法 历史上日期不一定是连续的
func (g *gDate) DateToDays(t time.Time) int32 {
	y, m, d := t.Date()
	jd := julianDay(y, int(m), d)
	base := julianDay(1899, 12, 31)
	return int32(jd - base)
}
func julianDay(y int, m int, d int) int {
	if m <= 2 {
		y--
		m += 12
	}
	a := y / 100
	b := 2 - a + a/4
	return int(365.25*float64(y+4716)) +
		int(30.6001*float64(m+1)) +
		d + b - 1524
}
