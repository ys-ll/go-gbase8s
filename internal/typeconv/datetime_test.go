// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package typeconv

import (
	"testing"
	"time"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
)

func TestNewGDateTime(t *testing.T) {
	g := NewGDateTime(0x0A)

	if g == nil {
		t.Fatal("gDateTime should not be nil")
	}

	if g.highSub != 0 {
		t.Fatalf("want highSub=0 got=%d", g.highSub)
	}

	if g.lowSub != 10 {
		t.Fatalf("want lowSub=10 got=%d", g.lowSub)
	}

	if g.Length <= 0 {
		t.Fatalf("invalid length=%d", g.Length)
	}
}

func TestGetLayoutDateTime(t *testing.T) {
	g := &gDateTime{
		highSub: 0,
		lowSub:  10,
	}

	layout, dtstart, dtlen, fraclen := g.GetLayout()

	if layout != "20060102150405" {
		t.Fatalf("unexpected layout=%s", layout)
	}

	if dtstart != 0 {
		t.Fatalf("unexpected dtstart=%d", dtstart)
	}

	if dtlen != 14 {
		t.Fatalf("unexpected dtlen=%d", dtlen)
	}

	if fraclen != 0 {
		t.Fatalf("unexpected fraclen=%d", fraclen)
	}
}

func TestGetLayoutWithFraction(t *testing.T) {
	g := &gDateTime{
		highSub: 0,
		lowSub:  13,
	}

	layout, _, _, fraclen := g.GetLayout()

	if layout != "20060102150405.999" {
		t.Fatalf("unexpected layout=%s", layout)
	}

	if fraclen != 3 {
		t.Fatalf("unexpected fraclen=%d", fraclen)
	}
}

func TestDeciConvDtVal(t *testing.T) {
	g := &gDateTime{}

	got := g.DeciConvDtVal(
		"20240101112233.123",
		0,
		14,
		3,
	)

	want := "20240101112233.123"

	if got != want {
		t.Fatalf("case:dtval want=%s got=%s", want, got)
	}
}

func TestDeciConvDtValPadFraction(t *testing.T) {
	g := &gDateTime{}

	got := g.DeciConvDtVal(
		"20240101112233.1",
		0,
		14,
		3,
	)

	want := "20240101112233.100"

	if got != want {
		t.Fatalf("case:dtvalpad  want=%s got=%s", want, got)
	}
}

func TestDeciConvDtValTrimFraction(t *testing.T) {
	g := &gDateTime{}

	got := g.DeciConvDtVal(
		"20240101112233.12345",
		0,
		14,
		2,
	)

	want := "20240101112233.12"

	if got != want {
		t.Fatalf("case:dtvaltrim want=%s got=%s", want, got)
	}
}

func TestDeciConvDtValNoFraction(t *testing.T) {
	g := &gDateTime{}

	got := g.DeciConvDtVal(
		"20240101112233",
		0,
		14,
		0,
	)

	want := "20240101112233"

	if got != want {
		t.Fatalf("case:dtvalno want=%s got=%s", want, got)
	}
}

func TestDeciConvDtValDtstartNegative(t *testing.T) {
	g := &gDateTime{}

	got := g.DeciConvDtVal(
		"20240101",
		-1,
		0,
		0,
	)

	if got != "" {
		t.Fatalf("want empty got=%s", got)
	}
}

func TestSplitDatetimeField(t *testing.T) {
	g := &gDateTime{
		highSub: 0,
		lowSub:  10,
	}

	got := g.SplitDatetimeField(
		"20240101112233",
		false,
	)

	want := "2024-01-01 11:22:33"

	if got != want {
		t.Fatalf("case:dtfield want=%s got=%s", want, got)
	}
}

func TestSplitDatetimeFieldWithFraction(t *testing.T) {
	g := &gDateTime{
		highSub: 0,
		lowSub:  13,
	}

	got := g.SplitDatetimeField(
		"20240101112233123",
		false,
	)

	want := "2024-01-01 11:22:33.123"

	if got != want {
		t.Fatalf("case:dtvalwith want=%s got=%s", want, got)
	}
}

func TestSplitDatetimeFieldInterval(t *testing.T) {
	g := &gDateTime{
		highSub: 0,
		lowSub:  2,
	}

	got := g.SplitDatetimeField(
		"000101",
		true,
	)

	want := "1-1"

	if got != want {
		t.Fatalf("case:dtvalinter want=%s got=%s", want, got)
	}
}

func TestFillTemplate(t *testing.T) {
	g := &gDateTime{
		highSub: 0,
		lowSub:  10,
	}

	got, err := g.FillTemplate(
		"2024-01-02 11:22:33",
	)

	if err != nil {
		t.Fatal(err)
	}

	want := time.Date(
		2024,
		1,
		2,
		11,
		22,
		33,
		0,
		time.Local,
	)

	if !got.Equal(want) {
		t.Fatalf("case:dtvaltmp want=%v got=%v", want, got)
	}
}

func TestFillTemplateWithFraction(t *testing.T) {
	g := &gDateTime{
		highSub: 0,
		lowSub:  13,
	}

	got, err := g.FillTemplate(
		"2024-01-02 11:22:33.123",
	)

	if err != nil {
		t.Fatal(err)
	}

	if got.Nanosecond()/1e6 != 123 {
		t.Fatalf("unexpected nano=%d", got.Nanosecond())
	}
}

func TestFillTemplateFieldTooLong(t *testing.T) {
	g := &gDateTime{
		highSub: 0,
		lowSub:  10,
	}

	_, err := g.FillTemplate(
		"20245-01-01 11:22:33",
	)

	if err == nil {
		t.Fatal("expected error")
	}
}

func TestNewGDate(t *testing.T) {
	g := NewGDate()

	if g == nil {
		t.Fatal("gDate should not be nil")
	}

	if g.baseDate.Year() != 1899 {
		t.Fatalf("unexpected year=%d", g.baseDate.Year())
	}
}

func TestParseDateToString(t *testing.T) {
	g := NewGDate()

	got := g.ParseDateToString(
		[]byte{0, 0, 0, 1},
	)

	want := "1900-01-01"

	if got != want {
		t.Fatalf("case:dttostring want=%s got=%s", want, got)
	}
}

func TestParseDateToStringInvalid(t *testing.T) {
	g := NewGDate()

	got := g.ParseDateToString(
		[]byte{1},
	)

	if got != "" {
		t.Fatalf("want empty got=%s", got)
	}
}

func TestDateToDays(t *testing.T) {
	g := NewGDate()

	days := g.DateToDays(
		time.Date(
			1900,
			1,
			1,
			0,
			0,
			0,
			0,
			time.UTC,
		),
	)

	if days != 1 {
		t.Fatalf("want=1 got=%d", days)
	}
}

func TestDateToDaysRoundTrip(t *testing.T) {
	g := NewGDate()

	origin := time.Date(
		2024,
		1,
		1,
		0,
		0,
		0,
		0,
		time.UTC,
	)

	days := g.DateToDays(origin)

	buf := []byte{
		byte(days >> 24),
		byte(days >> 16),
		byte(days >> 8),
		byte(days),
	}

	str := g.ParseDateToString(buf)

	if str != "2024-01-01" {
		t.Fatalf("unexpected _ date=%s", str)
	}
}

func TestJulianDay(t *testing.T) {
	got := julianDay(1900, 1, 1)

	if got <= 0 {
		t.Fatalf("invalid julian day=%d", got)
	}
}

func TestFillTemplateParseLayout(t *testing.T) {
	g := &gDateTime{
		highSub: 0,
		lowSub:  15,
	}

	ts, err := g.FillTemplate(
		"2024-01-02 11:22:33.12345",
	)

	if err != nil {
		t.Fatal(err)
	}

	out := ts.Format(constants.LayoutDt5)

	if out == "" {
		t.Fatal("formatted result empty")
	}
}
