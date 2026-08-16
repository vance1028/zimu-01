package parse_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"zimu/internal/errs"
	"zimu/internal/parse"
)

const twoCues = `1
00:00:01,000 --> 00:00:03,400
@解说
欢迎收看本期节目

2
00:00:03,600 --> 00:00:05,000
第一行
第二行
`

func TestCues(t *testing.T) {
	cues, err := parse.Cues(twoCues)
	if err != nil {
		t.Fatalf("读不出来：%v", err)
	}
	if len(cues) != 2 {
		t.Fatalf("读出 %d 条，想要 2 条", len(cues))
	}
	if cues[0].Index != 1 || cues[0].Speaker != "解说" {
		t.Errorf("第一条是 %+v", cues[0])
	}
	if cues[0].Start != time.Second || cues[0].End != 3400*time.Millisecond {
		t.Errorf("第一条的时间是 %v/%v", cues[0].Start, cues[0].End)
	}
	if len(cues[0].Lines) != 1 || cues[0].Lines[0] != "欢迎收看本期节目" {
		t.Errorf("第一条的正文是 %v", cues[0].Lines)
	}
	if cues[1].Speaker != "" {
		t.Errorf("第二条不该有说话人，得到 %q", cues[1].Speaker)
	}
	if len(cues[1].Lines) != 2 {
		t.Errorf("第二条有 %d 行，想要 2 行", len(cues[1].Lines))
	}
}

func TestCuesToleratesExtraBlankLines(t *testing.T) {
	body := "\n\n" + strings.ReplaceAll(twoCues, "\n\n", "\n\n\n") + "\n\n"
	cues, err := parse.Cues(body)
	if err != nil {
		t.Fatalf("多余空行也应当能读：%v", err)
	}
	if len(cues) != 2 {
		t.Errorf("读出 %d 条，想要 2 条", len(cues))
	}
}

func TestCuesHandlesCRLF(t *testing.T) {
	cues, err := parse.Cues(strings.ReplaceAll(twoCues, "\n", "\r\n"))
	if err != nil {
		t.Fatalf("CRLF 也应当能读：%v", err)
	}
	if len(cues) != 2 {
		t.Errorf("读出 %d 条，想要 2 条", len(cues))
	}
	if cues[0].Lines[0] != "欢迎收看本期节目" {
		t.Errorf("第一条的正文带上了回车：%q", cues[0].Lines[0])
	}
}

func TestCuesKeepsTheCarryOnMarker(t *testing.T) {
	body := "0\n00:00:15,200 --> 00:00:15,600\n（转第 2 页）\n"
	cues, err := parse.Cues(body)
	if err != nil {
		t.Fatalf("续页标记应当能读回：%v", err)
	}
	if len(cues) != 1 || cues[0].Index != 0 {
		t.Errorf("读出 %v", cues)
	}
}

func TestCuesBad(t *testing.T) {
	cases := map[string]string{
		"段落太短":    "1\n00:00:01,000 --> 00:00:02,000\n",
		"序号不是数字":  "甲\n00:00:01,000 --> 00:00:02,000\n正文\n",
		"序号是负数":   "-1\n00:00:01,000 --> 00:00:02,000\n正文\n",
		"时间行没有箭头": "1\n00:00:01,000\n正文\n正文\n",
		"时间码坏":    "1\n坏 --> 00:00:02,000\n正文\n",
		"说话人为空":   "1\n00:00:01,000 --> 00:00:02,000\n@\n正文\n",
		"只有说话人":   "1\n00:00:01,000 --> 00:00:02,000\n@解说\n",
	}
	for what, body := range cases {
		_, err := parse.Cues(body)
		if err == nil {
			t.Errorf("%s 应当解析失败", what)
			continue
		}
		if !errors.Is(err, errs.ErrParse) {
			t.Errorf("%s 的失败码是 %s，想要 PARSE", what, errs.CodeOf(err))
		}
	}
}

func TestAnchor(t *testing.T) {
	when, err := parse.Anchor("2026-08-16 20:00:00 +08:00")
	if err != nil {
		t.Fatalf("基准读不出来：%v", err)
	}
	if got := when.Format(parse.AnchorLayout); got != "2026-08-16 20:00:00 +08:00" {
		t.Errorf("基准写回是 %q", got)
	}
	if _, err := parse.Anchor("2026-08-16"); err == nil {
		t.Error("缺时区的基准应当读不出来")
	}
	if _, err := parse.Anchor(""); err == nil {
		t.Error("空基准应当读不出来")
	}
}

func TestSheet(t *testing.T) {
	sheet, err := parse.Sheet("s", "标题", "zh-CN", "2026-08-16 20:00:00 +08:00", twoCues)
	if err != nil {
		t.Fatalf("整稿读不出来：%v", err)
	}
	if sheet.ID != "s" || sheet.Title != "标题" || sheet.Lang != "zh-CN" {
		t.Errorf("表头是 %+v", sheet)
	}
	if sheet.Len() != 2 {
		t.Errorf("条数是 %d，想要 2", sheet.Len())
	}
	if got := sheet.AnchorText(); got != "2026-08-16 20:00:00 +08:00" {
		t.Errorf("基准是 %q", got)
	}
}

func TestSheetBad(t *testing.T) {
	if _, err := parse.Sheet("s", "标题", "zh-CN", "坏", twoCues); err == nil {
		t.Error("表头坏了应当读不出来")
	}
	if _, err := parse.Sheet("s", "标题", "zh-CN", "2026-08-16 20:00:00 +08:00", ""); err == nil {
		t.Error("一条字幕也没有应当读不出来")
	}
	if _, err := parse.Sheet("s", "标题", "zh-CN", "2026-08-16 20:00:00 +08:00", "1\n坏\n正文\n"); err == nil {
		t.Error("正文坏了应当读不出来")
	}
}

func TestWriteAndRound(t *testing.T) {
	sheet, err := parse.Sheet("s", "标题", "zh-CN", "2026-08-16 20:00:00 +08:00", twoCues)
	if err != nil {
		t.Fatalf("整稿读不出来：%v", err)
	}
	written := parse.Write(sheet)
	if !strings.Contains(written, "00:00:01,000 --> 00:00:03,400") {
		t.Errorf("写出来没有时间行：\n%s", written)
	}
	if !strings.Contains(written, "@解说") {
		t.Errorf("写出来丢了说话人：\n%s", written)
	}
	again, err := parse.Round(sheet)
	if err != nil {
		t.Fatalf("过一遍文本形式又读不回来：%v", err)
	}
	if again.Len() != sheet.Len() {
		t.Fatalf("读回 %d 条，想要 %d 条", again.Len(), sheet.Len())
	}
	for i := range sheet.Cues {
		a, b := sheet.Cues[i], again.Cues[i]
		if a.Index != b.Index || a.Start != b.Start || a.End != b.End || a.Speaker != b.Speaker {
			t.Errorf("第 %d 条来回一趟变了：%+v → %+v", i, a, b)
		}
		if strings.Join(a.Lines, "|") != strings.Join(b.Lines, "|") {
			t.Errorf("第 %d 条的正文来回一趟变了：%v → %v", i, a.Lines, b.Lines)
		}
	}
}
