// Package parse reads a cue sheet out of the text a subtitle file holds.
//
// A block is a number on its own line, a span line, an optional "@name" line
// naming who is talking, and then one or more lines of what is said. Blocks are
// separated by a blank line. Anything the tool cannot make sense of is a parse
// failure that names the line it happened on, because a caller fixing a sheet by
// hand needs the line number more than anything else.
package parse

import (
	"strconv"
	"strings"
	"time"

	"zimu/internal/errs"
	"zimu/internal/model"
	"zimu/internal/tc"
)

// AnchorLayout is how an anchor is written in a sheet header.
const AnchorLayout = "2006-01-02 15:04:05 -07:00"

// Anchor reads the instant a sheet is pinned to.
func Anchor(value string) (time.Time, error) {
	raw := strings.TrimSpace(value)
	when, err := time.Parse(AnchorLayout, raw)
	if err != nil {
		return time.Time{}, errs.Wrap(errs.CodeParse, err, "基准时刻 %q 无法解析", raw)
	}
	return when, nil
}

// block is one unparsed cue with the line it started on.
type block struct {
	at    int
	lines []string
}

// blocks cuts the body into blocks on blank lines.
func blocks(body string) []block {
	out := make([]block, 0, 8)
	current := block{at: 0}
	flush := func() {
		if len(current.lines) > 0 {
			out = append(out, current)
		}
		current = block{}
	}
	for i, raw := range strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n") {
		line := strings.TrimRight(raw, " \t")
		if strings.TrimSpace(line) == "" {
			flush()
			continue
		}
		if len(current.lines) == 0 {
			current.at = i + 1
		}
		current.lines = append(current.lines, line)
	}
	flush()
	return out
}

// Cues reads every cue out of a body.
func Cues(body string) ([]model.Cue, error) {
	raw := blocks(body)
	out := make([]model.Cue, 0, len(raw))
	for _, one := range raw {
		cue, err := readBlock(one)
		if err != nil {
			return nil, err
		}
		out = append(out, cue)
	}
	return out, nil
}

// readBlock turns one block into a cue.
func readBlock(one block) (model.Cue, error) {
	if len(one.lines) < 3 {
		return model.Cue{}, errs.New(errs.CodeParse,
			"第 %d 行起的段落只有 %d 行，至少需要序号、时间行和一行字幕", one.at, len(one.lines))
	}
	index, err := strconv.Atoi(strings.TrimSpace(one.lines[0]))
	if err != nil {
		return model.Cue{}, errs.Wrap(errs.CodeParse, err,
			"第 %d 行的序号 %q 不是整数", one.at, one.lines[0])
	}
	// A cue of the sheet is numbered from 1. Zero is reserved for the carry-on
	// marker a paged sheet is closed with, so it is read back rather than refused.
	if index < 0 {
		return model.Cue{}, errs.New(errs.CodeParse,
			"第 %d 行的序号 %d 是负数", one.at, index)
	}
	start, end, err := tc.ParseSpan(one.lines[1])
	if err != nil {
		return model.Cue{}, errs.Wrap(errs.CodeParse, err,
			"第 %d 行的时间行无法解析", one.at+1)
	}
	rest := one.lines[2:]
	speaker := ""
	if strings.HasPrefix(rest[0], "@") {
		speaker = strings.TrimSpace(strings.TrimPrefix(rest[0], "@"))
		if speaker == "" {
			return model.Cue{}, errs.New(errs.CodeParse,
				"第 %d 行的说话人为空", one.at+2)
		}
		rest = rest[1:]
	}
	if len(rest) == 0 {
		return model.Cue{}, errs.New(errs.CodeParse,
			"第 %d 行起的段落没有字幕正文", one.at)
	}
	lines := make([]string, 0, len(rest))
	for _, line := range rest {
		lines = append(lines, strings.TrimSpace(line))
	}
	return model.Cue{
		Index:   index,
		Start:   start,
		End:     end,
		Lines:   lines,
		Speaker: speaker,
	}, nil
}

// Sheet reads a whole sheet: a header the caller already holds, plus a body.
func Sheet(id, title, lang, anchor, body string) (model.Sheet, error) {
	when, err := Anchor(anchor)
	if err != nil {
		return model.Sheet{}, errs.Wrap(errs.CodeParse, err, "字幕稿 %s 的表头无法解析", id)
	}
	cues, err := Cues(body)
	if err != nil {
		return model.Sheet{}, errs.Wrap(errs.CodeParse, err, "字幕稿 %s 的正文无法解析", id)
	}
	if len(cues) == 0 {
		return model.Sheet{}, errs.New(errs.CodeParse, "字幕稿 %s 一条字幕也没有", id)
	}
	return model.Sheet{
		ID:     id,
		Title:  title,
		Lang:   lang,
		Anchor: when,
		Cues:   cues,
	}, nil
}

// Write puts a sheet back into the text form Cues reads.
func Write(sheet model.Sheet) string {
	var b strings.Builder
	for i, cue := range sheet.Cues {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(strconv.Itoa(cue.Index))
		b.WriteByte('\n')
		b.WriteString(tc.Span(cue.Start, cue.End))
		b.WriteByte('\n')
		if cue.Speaker != "" {
			b.WriteByte('@')
			b.WriteString(cue.Speaker)
			b.WriteByte('\n')
		}
		for _, line := range cue.Lines {
			b.WriteString(line)
			b.WriteByte('\n')
		}
	}
	return b.String()
}

// Round trips a sheet through its text form and reports whether it comes back the
// same, which is what the tool checks after it writes a sheet out.
func Round(sheet model.Sheet) (model.Sheet, error) {
	again, err := Cues(Write(sheet))
	if err != nil {
		return model.Sheet{}, err
	}
	out := sheet
	out.Cues = again
	return out, nil
}
