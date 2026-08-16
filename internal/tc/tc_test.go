package tc_test

import (
	"errors"
	"testing"
	"time"

	"zimu/internal/errs"
	"zimu/internal/tc"
)

func TestParseGood(t *testing.T) {
	cases := []struct {
		in   string
		want time.Duration
	}{
		{"00:00:00,000", 0},
		{"00:00:01,000", time.Second},
		{"00:00:05,600", 5600 * time.Millisecond},
		{"00:01:01,001", 61*time.Second + time.Millisecond},
		{"01:00:00,000", time.Hour},
		{"02:03:04,005", 2*time.Hour + 3*time.Minute + 4*time.Second + 5*time.Millisecond},
		{"  00:00:02,500  ", 2500 * time.Millisecond},
	}
	for _, c := range cases {
		got, err := tc.Parse(c.in)
		if err != nil {
			t.Errorf("%q 解析失败：%v", c.in, err)
			continue
		}
		if got != c.want {
			t.Errorf("%q 得到 %v，想要 %v", c.in, got, c.want)
		}
	}
}

func TestParseBad(t *testing.T) {
	bad := []string{
		"", "   ", "00:00:01", "00:00:01,00", "00:00:01,0000",
		"0:0:1,000", "00:60:00,000", "00:00:60,000", "aa:00:01,000",
		"00:00:01,abc", "00-00-01,000", "00:00,000",
	}
	for _, in := range bad {
		_, err := tc.Parse(in)
		if err == nil {
			t.Errorf("%q 应当解析失败", in)
			continue
		}
		if !errors.Is(err, errs.ErrParse) {
			t.Errorf("%q 的失败码是 %s，想要 PARSE", in, errs.CodeOf(err))
		}
	}
}

func TestFormatRoundTrip(t *testing.T) {
	for _, ms := range []int64{0, 1, 999, 1000, 5600, 61001, 3600000, 7384005} {
		d := time.Duration(ms) * time.Millisecond
		written := tc.Format(d)
		back, err := tc.Parse(written)
		if err != nil {
			t.Errorf("%v 写成 %q 又读不回来：%v", d, written, err)
			continue
		}
		if back != d {
			t.Errorf("%v 写成 %q 读回是 %v", d, written, back)
		}
	}
}

func TestFormatShape(t *testing.T) {
	cases := map[time.Duration]string{
		0:                                   "00:00:00,000",
		time.Millisecond:                    "00:00:00,001",
		90 * time.Millisecond:               "00:00:00,090",
		time.Second:                         "00:00:01,000",
		61 * time.Second:                    "00:01:01,000",
		time.Hour + 2*time.Minute:           "01:02:00,000",
		-5 * time.Second:                    "00:00:00,000",
		10*time.Hour + 400*time.Millisecond: "10:00:00,400",
		100*time.Hour + 30*time.Millisecond: "100:00:00,030",
	}
	for in, want := range cases {
		if got := tc.Format(in); got != want {
			t.Errorf("%v 写成 %q，想要 %q", in, got, want)
		}
	}
}

func TestSpanAndParseSpan(t *testing.T) {
	start := 1500 * time.Millisecond
	end := 4200 * time.Millisecond
	line := tc.Span(start, end)
	if line != "00:00:01,500 --> 00:00:04,200" {
		t.Fatalf("跨度写成 %q", line)
	}
	a, b, err := tc.ParseSpan(line)
	if err != nil {
		t.Fatalf("跨度读不回来：%v", err)
	}
	if a != start || b != end {
		t.Errorf("读回 %v/%v，想要 %v/%v", a, b, start, end)
	}
}

func TestParseSpanWithoutSpaces(t *testing.T) {
	a, b, err := tc.ParseSpan("00:00:01,500-->00:00:04,200")
	if err != nil {
		t.Fatalf("没有空格的箭头也应当能读：%v", err)
	}
	if a != 1500*time.Millisecond || b != 4200*time.Millisecond {
		t.Errorf("读回 %v/%v", a, b)
	}
}

func TestParseSpanBad(t *testing.T) {
	for _, in := range []string{"", "00:00:01,500", "00:00:01,500 --> 坏", "坏 --> 00:00:01,500"} {
		if _, _, err := tc.ParseSpan(in); err == nil {
			t.Errorf("%q 应当解析失败", in)
		}
	}
}

func TestSeconds(t *testing.T) {
	cases := map[time.Duration]string{
		0:                        "0.000",
		400 * time.Millisecond:   "0.400",
		2400 * time.Millisecond:  "2.400",
		9000 * time.Millisecond:  "9.000",
		-800 * time.Millisecond:  "-0.800",
		61000 * time.Millisecond: "61.000",
	}
	for in, want := range cases {
		if got := tc.Seconds(in); got != want {
			t.Errorf("%v 写成 %q，想要 %q", in, got, want)
		}
	}
}

func TestMillisAndClamp(t *testing.T) {
	if tc.Millis(2400*time.Millisecond) != 2400 {
		t.Error("毫秒数不对")
	}
	length := 10 * time.Second
	if got := tc.Clamp(-time.Second, length); got != 0 {
		t.Errorf("负偏移应当收到 0，得到 %v", got)
	}
	if got := tc.Clamp(20*time.Second, length); got != length {
		t.Errorf("超片长应当收到片长，得到 %v", got)
	}
	if got := tc.Clamp(3*time.Second, length); got != 3*time.Second {
		t.Errorf("范围内不应当改动，得到 %v", got)
	}
	if got := tc.Clamp(20*time.Second, 0); got != 20*time.Second {
		t.Errorf("没有片长时不应当收上限，得到 %v", got)
	}
}
