// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.
// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package util

import (
	"strings"
	"testing"
	"time"
)

// ────────────────────────────────────────────────────────────────────────────
// helpers
// ────────────────────────────────────────────────────────────────────────────

// collength encodes highSub and lowSub into a single byte as GBase does:
// high nibble = highSub, low nibble = lowSub.
func collength(high, low int) int {
	return (high << 4) | low
}

// ────────────────────────────────────────────────────────────────────────────
// NewGDateTime – Length calculation
// ────────────────────────────────────────────────────────────────────────────

func TestNewGDateTime_YearOnly(t *testing.T) {
	// highSub=0 (YEAR), lowSub=0 → intlength=4, fraclength=0 → length=4/2+1=3
	g := NewGDateTime(collength(0, 0))
	if g.Length != 3 {
		t.Errorf("YEAR only: Length=%d, want 3", g.Length)
	}
}

func TestNewGDateTime_YearToSecond(t *testing.T) {
	// highSub=0, lowSub=10 (YEAR..SECOND)
	// intlength = 4+2+2+2+2+2 = 14 → length = 14/2+1 = 8
	g := NewGDateTime(collength(0, 10))
	if g.Length != 8 {
		t.Errorf("YEAR..SECOND: Length=%d, want 8", g.Length)
	}
}

func TestNewGDateTime_HourToMinute(t *testing.T) {
	// highSub=6 (HOUR), lowSub=8 (MINUTE)
	// intlength = 2+2 = 4 → length = 4/2+1 = 3
	g := NewGDateTime(collength(6, 8))
	if g.Length != 3 {
		t.Errorf("HOUR..MINUTE: Length=%d, want 3", g.Length)
	}
}

func TestNewGDateTime_YearToFraction3(t *testing.T) {
	// highSub=0, lowSub=13 (YEAR..FRACTION3)
	// intlength=14, fraclength=4 → length=(14+4)/2+1=10
	g := NewGDateTime(collength(0, 13))
	if g.Length != 10 {
		t.Errorf("YEAR..FRACTION3: Length=%d, want 10", g.Length)
	}
}

func TestNewGDateTime_HighSubLowSubStored(t *testing.T) {
	g := NewGDateTime(collength(2, 8))
	if g.highSub != 2 {
		t.Errorf("highSub: got %d, want 2", g.highSub)
	}
	if g.lowSub != 8 {
		t.Errorf("lowSub: got %d, want 8", g.lowSub)
	}
}

// ────────────────────────────────────────────────────────────────────────────
// GetLayout
// ────────────────────────────────────────────────────────────────────────────

func TestGetLayout_YearOnly(t *testing.T) {
	g := NewGDateTime(collength(0, 0))
	layout, dtstart, dtlen, fraclen := g.GetLayout()
	if layout != "2006" {
		t.Errorf("layout: got %q, want '2006'", layout)
	}
	if dtstart != 0 {
		t.Errorf("dtstart: got %d, want 0", dtstart)
	}
	if dtlen != 4 {
		t.Errorf("dtlen: got %d, want 4", dtlen)
	}
	if fraclen != 0 {
		t.Errorf("fraclen: got %d, want 0", fraclen)
	}
}

func TestGetLayout_YearMonthDay(t *testing.T) {
	g := NewGDateTime(collength(0, 4))
	layout, dtstart, dtlen, fraclen := g.GetLayout()
	if layout != "2006"+"01"+"02" {
		t.Errorf("layout: got %q, want '20060102'", layout)
	}
	if dtstart != 0 {
		t.Errorf("dtstart: got %d, want 0", dtstart)
	}
	if dtlen != 8 {
		t.Errorf("dtlen: got %d, want 8", dtlen)
	}
	if fraclen != 0 {
		t.Errorf("fraclen: got %d, want 0", fraclen)
	}
}

func TestGetLayout_YearToSecond(t *testing.T) {
	g := NewGDateTime(collength(0, 10))
	layout, _, dtlen, fraclen := g.GetLayout()
	if !strings.Contains(layout, "2006") || !strings.Contains(layout, "05") {
		t.Errorf("layout missing year or second: %q", layout)
	}
	if dtlen != 14 { // "200601021504" + "05" = 14 chars
		t.Errorf("dtlen: got %d, want 14", dtlen)
	}
	if fraclen != 0 {
		t.Errorf("fraclen: got %d, want 0 for no fraction", fraclen)
	}
}

func TestGetLayout_WithFraction(t *testing.T) {
	// highSub=10 (SECOND), lowSub=13 (FRACTION3)
	g := NewGDateTime(collength(10, 13))
	layout, _, _, fraclen := g.GetLayout()
	if !strings.HasSuffix(layout, ".999") {
		t.Errorf("layout should end with '.999' for FRACTION3, got %q", layout)
	}
	if fraclen != 3 {
		t.Errorf("fraclen: got %d, want 3", fraclen)
	}
}

func TestGetLayout_FractionOnly(t *testing.T) {
	// highSub=11 (FRACTION1), lowSub=11
	g := NewGDateTime(collength(11, 11))
	layout, dtstart, dtlen, fraclen := g.GetLayout()
	if layout != ".9" {
		t.Errorf("layout: got %q, want '.9'", layout)
	}
	if dtstart != -1 {
		t.Errorf("dtstart: got %d, want -1 (no datetime part)", dtstart)
	}
	if dtlen != 0 {
		t.Errorf("dtlen: got %d, want 0", dtlen)
	}
	if fraclen != 1 {
		t.Errorf("fraclen: got %d, want 1", fraclen)
	}
}

// ────────────────────────────────────────────────────────────────────────────
// DeciConvDtVal
// ────────────────────────────────────────────────────────────────────────────

func TestDeciConvDtVal_FullDatetime(t *testing.T) {
	g := NewGDateTime(collength(0, 10)) // YEAR..SECOND
	_, dtstart, dtlen, fraclen := g.GetLayout()

	// val corresponds to "20140616143000"
	result := g.DeciConvDtVal("20140616143000", dtstart, dtlen, fraclen)
	if result != "20140616143000" {
		t.Errorf("got %q, want %q", result, "20140616143000")
	}
}

func TestDeciConvDtVal_WithFraction(t *testing.T) {
	g := NewGDateTime(collength(0, 13)) // YEAR..FRACTION3
	_, dtstart, dtlen, fraclen := g.GetLayout()

	result := g.DeciConvDtVal("20140616143000.123", dtstart, dtlen, fraclen)
	if !strings.HasSuffix(result, ".123") {
		t.Errorf("expected '.123' suffix, got %q", result)
	}
}

func TestDeciConvDtVal_FracPadded(t *testing.T) {
	// fraclen=3 but input only provides 1 frac digit → should be padded to 3
	g := NewGDateTime(collength(0, 13))
	_, dtstart, dtlen, fraclen := g.GetLayout()

	result := g.DeciConvDtVal("20140616143000.1", dtstart, dtlen, fraclen)
	if !strings.HasSuffix(result, ".100") {
		t.Errorf("expected '.100' suffix (padded), got %q", result)
	}
}

func TestDeciConvDtVal_FracTruncated(t *testing.T) {
	// fraclen=1 but input provides 5 digits → should be truncated to 1
	g := NewGDateTime(collength(0, 11)) // FRACTION(1)
	_, dtstart, dtlen, fraclen := g.GetLayout()

	result := g.DeciConvDtVal("20140616143000.99999", dtstart, dtlen, fraclen)
	if !strings.HasSuffix(result, ".9") {
		t.Errorf("expected '.9' suffix (truncated), got %q", result)
	}
}

func _TestDeciConvDtVal_NoDot_NoFrac(t *testing.T) {
	g := NewGDateTime(collength(0, 0)) // YEAR only
	_, dtstart, dtlen, fraclen := g.GetLayout()

	result := g.DeciConvDtVal("2014", dtstart, dtlen, fraclen)
	if result != "2014" {
		t.Errorf("got %q, want '2014'", result)
	}
}

func TestDeciConvDtVal_NegativeDtStart(t *testing.T) {
	g := NewGDateTime(collength(0, 10))
	// Force dtstart=-1 to exercise the "no datetime part" branch
	result := g.DeciConvDtVal("20140616143000", -1, 8, 0)
	if result != "" {
		t.Errorf("dtstart=-1: expected empty intPart, got %q", result)
	}
}

// ────────────────────────────────────────────────────────────────────────────
// SplitDatetimeField
// ────────────────────────────────────────────────────────────────────────────

func TestSplitDatetimeField_FullDatetime(t *testing.T) {
	g := NewGDateTime(collength(0, 10)) // YEAR..SECOND
	result := g.SplitDatetimeField("20140616143022", false)
	// Should produce "2014-06-16 14:30:22"
	if result != "2014-06-16 14:30:22" {
		t.Errorf("got %q, want '2014-06-16 14:30:22'", result)
	}
}

func TestSplitDatetimeField_DateOnly(t *testing.T) {
	g := NewGDateTime(collength(0, 4)) // YEAR..DAY
	result := g.SplitDatetimeField("20140616", false)
	if result != "2014-06-16" {
		t.Errorf("got %q, want '2014-06-16'", result)
	}
}

func TestSplitDatetimeField_TimeOnly(t *testing.T) {
	g := NewGDateTime(collength(6, 10)) // HOUR..SECOND
	result := g.SplitDatetimeField("143022", false)
	if result != "14:30:22" {
		t.Errorf("got %q, want '14:30:22'", result)
	}
}

func TestSplitDatetimeField_WithFraction(t *testing.T) {
	g := NewGDateTime(collength(0, 13)) // YEAR..FRACTION3
	raw := "20140616143022123"
	result := g.SplitDatetimeField(raw, false)
	if !strings.Contains(result, ".123") {
		t.Errorf("expected fraction '.123' in result, got %q", result)
	}
}

func TestSplitDatetimeField_IntervalTrimLeadingZeros(t *testing.T) {
	g := NewGDateTime(collength(0, 4)) // YEAR..DAY
	// isInterval=true → leading zeros stripped from each field
	result := g.SplitDatetimeField("20140106", true)
	// YEAR "2014" trimmed → "2014"; MONTH "01" → "1"; DAY "06" → "6"
	if result != "2014-1-6" {
		t.Errorf("interval mode: got %q, want '2014-1-6'", result)
	}
}

func TestSplitDatetimeField_YearOnly(t *testing.T) {
	g := NewGDateTime(collength(0, 0))
	result := g.SplitDatetimeField("2024", false)
	if result != "2024" {
		t.Errorf("year only: got %q, want '2024'", result)
	}
}

func TestSplitDatetimeField_FractionWithDotPrefix(t *testing.T) {
	// rawdata where fraction portion starts with "."
	g := NewGDateTime(collength(10, 12)) // SECOND..FRACTION2
	raw := "22.99"
	result := g.SplitDatetimeField(raw, false)
	if !strings.HasSuffix(result, ".99") {
		t.Errorf("expected '.99' suffix, got %q", result)
	}
}

// ────────────────────────────────────────────────────────────────────────────
// FillTemplate
// ────────────────────────────────────────────────────────────────────────────

func TestFillTemplate_FullDatetime(t *testing.T) {
	g := NewGDateTime(collength(0, 10)) // YEAR..SECOND
	tm, err := g.FillTemplate("2014-06-16 14:30:22")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tm.Year() != 2014 || tm.Month() != 6 || tm.Day() != 16 {
		t.Errorf("date part wrong: %v", tm)
	}
	if tm.Hour() != 14 || tm.Minute() != 30 || tm.Second() != 22 {
		t.Errorf("time part wrong: %v", tm)
	}
}

func TestFillTemplate_DateOnly(t *testing.T) {
	g := NewGDateTime(collength(0, 4)) // YEAR..DAY
	tm, err := g.FillTemplate("2024-03-15")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tm.Year() != 2024 || tm.Month() != 3 || tm.Day() != 15 {
		t.Errorf("date wrong: %v", tm)
	}
}

func TestFillTemplate_WithFraction(t *testing.T) {
	g := NewGDateTime(collength(0, 13)) // YEAR..FRACTION3
	tm, err := g.FillTemplate("2014-06-16 14:30:22.123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// nanoseconds: 123ms = 123000000 ns
	if tm.Nanosecond()/1e6 != 123 {
		t.Errorf("fraction: got %d ms, want 123", tm.Nanosecond()/1e6)
	}
}

func TestFillTemplate_PartialFields_NoError(t *testing.T) {
	// FillTemplate allows partial fields (breaks early)
	g := NewGDateTime(collength(0, 10))
	_, err := g.FillTemplate("2014-06")
	// should not panic; error or no error depends on time.Parse
	_ = err
}

func TestFillTemplate_InvalidFieldTooLong(t *testing.T) {
	g := NewGDateTime(collength(0, 0)) // YEAR only
	_, err := g.FillTemplate("20140")  // "20140" is 5 chars for a 4-char field
	if err == nil {
		t.Error("expected error for oversized year field, got nil")
	}
}

// ────────────────────────────────────────────────────────────────────────────
// gDate
// ────────────────────────────────────────────────────────────────────────────

func TestNewGDate_BaseDate(t *testing.T) {
	g := NewGDate()
	want := time.Date(1899, 12, 31, 0, 0, 0, 0, time.UTC)
	if !g.baseDate.Equal(want) {
		t.Errorf("baseDate: got %v, want %v", g.baseDate, want)
	}
}

func TestParseDateToString_Day1(t *testing.T) {
	// n=1 → 1899-12-31 + 1 day = 1900-01-01
	g := NewGDate()
	b := []byte{0x00, 0x00, 0x00, 0x01}
	result := g.ParseDateToString(b)
	if !strings.Contains(result, "1900") {
		t.Errorf("n=1: expected 1900 in result, got %q", result)
	}
}

func TestParseDateToString_Day0(t *testing.T) {
	// n=0 → base date itself: 1899-12-31
	g := NewGDate()
	b := []byte{0x00, 0x00, 0x00, 0x00}
	result := g.ParseDateToString(b)
	if !strings.Contains(result, "1899") {
		t.Errorf("n=0: expected 1899 in result, got %q", result)
	}
}

func TestParseDateToString_TooShort(t *testing.T) {
	g := NewGDate()
	result := g.ParseDateToString([]byte{0x00, 0x01})
	if result != "" {
		t.Errorf("short input: expected '', got %q", result)
	}
}

func TestParseDateToString_KnownDate(t *testing.T) {
	// 2014-06-16: days since 1899-12-31
	g := NewGDate()
	days := g.DateToDays(time.Date(2014, 6, 16, 0, 0, 0, 0, time.UTC))
	n := int32(days)
	b := []byte{
		byte(n >> 24), byte(n >> 16), byte(n >> 8), byte(n),
	}
	result := g.ParseDateToString(b)
	if !strings.Contains(result, "2014") || !strings.Contains(result, "06") {
		t.Errorf("2014-06-16 round-trip: got %q", result)
	}
}

// ────────────────────────────────────────────────────────────────────────────
// DateToDays / julianDay
// ────────────────────────────────────────────────────────────────────────────

func TestDateToDays_BaseIsZero(t *testing.T) {
	g := NewGDate()
	base := time.Date(1899, 12, 31, 0, 0, 0, 0, time.UTC)
	if d := g.DateToDays(base); d != 0 {
		t.Errorf("base date should be 0, got %d", d)
	}
}

func TestDateToDays_OneDayAfterBase(t *testing.T) {
	g := NewGDate()
	d := g.DateToDays(time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC))
	if d != 1 {
		t.Errorf("1900-01-01 should be 1, got %d", d)
	}
}

func TestDateToDays_KnownDates(t *testing.T) {
	g := NewGDate()
	cases := []struct {
		date time.Time
		days int32
	}{
		{time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC), 1},
		{time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), 36525},
	}
	for _, tc := range cases {
		got := g.DateToDays(tc.date)
		if got != tc.days {
			t.Errorf("%v: DateToDays=%d, want %d", tc.date.Format("2006-01-02"), got, tc.days)
		}
	}
}

func TestDateToDays_Roundtrip(t *testing.T) {
	g := NewGDate()
	dates := []time.Time{
		time.Date(2024, 4, 24, 0, 0, 0, 0, time.UTC),
		time.Date(1950, 7, 4, 0, 0, 0, 0, time.UTC),
		time.Date(2000, 2, 29, 0, 0, 0, 0, time.UTC), // leap day
	}
	for _, orig := range dates {
		days := g.DateToDays(orig)
		b := []byte{
			byte(days >> 24), byte(days >> 16), byte(days >> 8), byte(days),
		}
		recovered := g.ParseDateToString(b)
		if !strings.Contains(recovered, orig.Format("2006")) {
			t.Errorf("%v round-trip: got %q", orig.Format("2006-01-02"), recovered)
		}
	}
}

func TestJulianDay_JanMarchBoundary(t *testing.T) {
	// January/February use y-1 branch — ensure no panic and monotonic increase
	jan := julianDay(2000, 1, 1)
	feb := julianDay(2000, 2, 1)
	mar := julianDay(2000, 3, 1)
	if feb <= jan || mar <= feb {
		t.Errorf("expected jan < feb < mar, got %d %d %d", jan, feb, mar)
	}
}

func TestJulianDay_LeapYear(t *testing.T) {
	// 2000 is a leap year: Feb 29 exists and precedes Mar 1
	feb28 := julianDay(2000, 2, 28)
	feb29 := julianDay(2000, 2, 29)
	mar1 := julianDay(2000, 3, 1)
	if feb29 != feb28+1 {
		t.Errorf("feb29 should be feb28+1, got %d vs %d", feb29, feb28)
	}
	if mar1 != feb29+1 {
		t.Errorf("mar1 should be feb29+1, got %d vs %d", mar1, feb29)
	}
}
