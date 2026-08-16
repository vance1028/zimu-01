// Package tc reads and writes the time codes a cue sheet is written in.
//
// A time code is an offset from the beginning of the programme, written as
// HH:MM:SS,mmm with a comma in front of the milliseconds - hours are always two
// digits and never dropped, and the milliseconds are always three digits. A span
// is two time codes with " --> " between them.
package tc

import (
	"strconv"
	"strings"
	"time"

	"zimu/internal/errs"
)

// Arrow is what sits between the two ends of a span.
const Arrow = " --> "

// Parse reads one time code.
func Parse(text string) (time.Duration, error) {
	raw := strings.TrimSpace(text)
	if raw == "" {
		return 0, errs.New(errs.CodeParse, "时间码为空")
	}
	comma := strings.IndexByte(raw, ',')
	if comma < 0 {
		return 0, errs.New(errs.CodeParse, "时间码 %q 缺少毫秒逗号", raw)
	}
	head, tail := raw[:comma], raw[comma+1:]
	if len(tail) != 3 {
		return 0, errs.New(errs.CodeParse, "时间码 %q 的毫秒不是三位", raw)
	}
	ms, err := digits(tail)
	if err != nil {
		return 0, errs.Wrap(errs.CodeParse, err, "时间码 %q 的毫秒无法解析", raw)
	}
	parts := strings.Split(head, ":")
	if len(parts) != 3 {
		return 0, errs.New(errs.CodeParse, "时间码 %q 不是 时:分:秒 三段", raw)
	}
	if len(parts[0]) < 2 || len(parts[1]) != 2 || len(parts[2]) != 2 {
		return 0, errs.New(errs.CodeParse, "时间码 %q 的段宽不对", raw)
	}
	hh, err := digits(parts[0])
	if err != nil {
		return 0, errs.Wrap(errs.CodeParse, err, "时间码 %q 的小时无法解析", raw)
	}
	mm, err := digits(parts[1])
	if err != nil {
		return 0, errs.Wrap(errs.CodeParse, err, "时间码 %q 的分钟无法解析", raw)
	}
	ss, err := digits(parts[2])
	if err != nil {
		return 0, errs.Wrap(errs.CodeParse, err, "时间码 %q 的秒无法解析", raw)
	}
	if mm > 59 {
		return 0, errs.New(errs.CodeParse, "时间码 %q 的分钟超过 59", raw)
	}
	if ss > 59 {
		return 0, errs.New(errs.CodeParse, "时间码 %q 的秒超过 59", raw)
	}
	total := time.Duration(hh)*time.Hour +
		time.Duration(mm)*time.Minute +
		time.Duration(ss)*time.Second +
		time.Duration(ms)*time.Millisecond
	return total, nil
}

// digits reads a run of decimal digits and nothing else.
func digits(text string) (int, error) {
	if text == "" {
		return 0, errs.New(errs.CodeParse, "缺少数字")
	}
	for _, r := range text {
		if r < '0' || r > '9' {
			return 0, errs.New(errs.CodeParse, "%q 含有非数字字符", text)
		}
	}
	n, err := strconv.Atoi(text)
	if err != nil {
		return 0, errs.Wrap(errs.CodeParse, err, "%q 不是整数", text)
	}
	return n, nil
}

// Format writes one time code.
//
// A negative offset is written as 00:00:00,000: the sheet has no room for a cue
// that begins before the programme does.
func Format(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	ms := d.Milliseconds()
	hh := ms / 3600000
	ms -= hh * 3600000
	mm := ms / 60000
	ms -= mm * 60000
	ss := ms / 1000
	ms -= ss * 1000
	var b strings.Builder
	b.WriteString(pad2(hh))
	b.WriteByte(':')
	b.WriteString(pad2(mm))
	b.WriteByte(':')
	b.WriteString(pad2(ss))
	b.WriteByte(',')
	b.WriteString(pad3(ms))
	return b.String()
}

// pad2 writes a number in at least two digits.
func pad2(n int64) string {
	if n < 10 {
		return "0" + strconv.FormatInt(n, 10)
	}
	return strconv.FormatInt(n, 10)
}

// pad3 writes a number in exactly three digits.
func pad3(n int64) string {
	switch {
	case n < 10:
		return "00" + strconv.FormatInt(n, 10)
	case n < 100:
		return "0" + strconv.FormatInt(n, 10)
	default:
		return strconv.FormatInt(n, 10)
	}
}

// Span writes the two ends of a cue the way a sheet writes them.
func Span(start, end time.Duration) string {
	return Format(start) + Arrow + Format(end)
}

// ParseSpan reads a span line and hands back both ends.
func ParseSpan(line string) (time.Duration, time.Duration, error) {
	raw := strings.TrimSpace(line)
	at := strings.Index(raw, Arrow)
	if at < 0 {
		// A sheet written by hand often loses the spaces around the arrow, so the
		// bare arrow is accepted too.
		at = strings.Index(raw, "-->")
		if at < 0 {
			return 0, 0, errs.New(errs.CodeParse, "时间行 %q 没有箭头", raw)
		}
		start, err := Parse(raw[:at])
		if err != nil {
			return 0, 0, err
		}
		end, err := Parse(raw[at+3:])
		if err != nil {
			return 0, 0, err
		}
		return start, end, nil
	}
	start, err := Parse(raw[:at])
	if err != nil {
		return 0, 0, err
	}
	end, err := Parse(raw[at+len(Arrow):])
	if err != nil {
		return 0, 0, err
	}
	return start, end, nil
}

// Millis is the offset in whole milliseconds.
func Millis(d time.Duration) int64 {
	return d.Milliseconds()
}

// Seconds writes an offset in seconds with three decimals, for the boards that
// count rates rather than positions.
func Seconds(d time.Duration) string {
	ms := d.Milliseconds()
	sign := ""
	if ms < 0 {
		sign = "-"
		ms = -ms
	}
	return sign + strconv.FormatInt(ms/1000, 10) + "." + pad3(ms%1000)
}

// Clamp holds an offset inside the programme.
func Clamp(d, length time.Duration) time.Duration {
	if d < 0 {
		return 0
	}
	if length > 0 && d > length {
		return length
	}
	return d
}
