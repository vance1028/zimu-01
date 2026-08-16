package text_test

import (
	"testing"

	"zimu/internal/text"
)

func TestBare(t *testing.T) {
	cases := map[string]string{
		"":                  "",
		"平平无奇":              "平平无奇",
		"<i>斜体</i>":         "斜体",
		"<b>粗</b>与<i>斜</i>": "粗与斜",
		"no markup here":    "no markup here",
	}
	for in, want := range cases {
		if got := text.Bare(in); got != want {
			t.Errorf("%q 去标记得到 %q，想要 %q", in, got, want)
		}
	}
}

func TestCellsCountsWideRunesTwice(t *testing.T) {
	cases := map[string]int{
		"":           0,
		"abc":        3,
		"a b":        3,
		"汉":          2,
		"汉字":         4,
		"雪线以上是另一个世界": 20,
		"这一行写得实在是太长了一些": 26,
		"混合abc汉字":       11,
		"<i>汉字</i>":     4,
		"，。":            4,
		"Ａ":             2,
	}
	for in, want := range cases {
		if got := text.Cells(in); got != want {
			t.Errorf("%q 宽 %d 格，想要 %d 格", in, got, want)
		}
	}
}

func TestRunesAndBytesDifferFromCells(t *testing.T) {
	line := "雪线以上是另一个世界"
	if got := text.Runes(line); got != 10 {
		t.Errorf("字符数是 %d，想要 10", got)
	}
	if got := text.Cells(line); got != 20 {
		t.Errorf("宽度是 %d，想要 20", got)
	}
	if got := text.Bytes(line); got != 30 {
		t.Errorf("字节数是 %d，想要 30", got)
	}
	latin := "Thanks for watching."
	if text.Runes(latin) != 20 || text.Cells(latin) != 20 || text.Bytes(latin) != 20 {
		t.Errorf("纯 ASCII 三个计数应当相同：%d/%d/%d",
			text.Runes(latin), text.Cells(latin), text.Bytes(latin))
	}
}

func TestWide(t *testing.T) {
	for _, r := range []rune{'汉', '，', 'Ａ', 'あ', '한', '⺀'} {
		if !text.Wide(r) {
			t.Errorf("%q 应当算宽", r)
		}
	}
	for _, r := range []rune{'a', 'Z', '0', ',', ' ', '·'} {
		if text.Wide(r) {
			t.Errorf("%q 不应当算宽", r)
		}
	}
}

func TestWidestAndCellsOf(t *testing.T) {
	lines := []string{"短", "长一点的一行", "abc"}
	if got := text.WidestOf(lines); got != 12 {
		t.Errorf("最宽是 %d，想要 12", got)
	}
	if got := text.CellsOf(lines); got != 2+12+3 {
		t.Errorf("合计是 %d，想要 17", got)
	}
	if text.WidestOf(nil) != 0 || text.CellsOf(nil) != 0 {
		t.Error("空行组应当是零")
	}
}

func TestBlank(t *testing.T) {
	for _, in := range []string{"", "   ", "\t", "<i></i>", "<b>  </b>"} {
		if !text.Blank(in) {
			t.Errorf("%q 应当算空行", in)
		}
	}
	for _, in := range []string{"a", "。", "<i>x</i>"} {
		if text.Blank(in) {
			t.Errorf("%q 不应当算空行", in)
		}
	}
}

func TestWrapKeepsEveryPieceInsideTheLimit(t *testing.T) {
	cases := []struct {
		in    string
		limit int
		want  []string
	}{
		{"短", 20, []string{"短"}},
		{"这一行写得实在是太长了一些", 20, []string{"这一行写得实在是太长", "了一些"}},
		{"We head for the snowline.", 20, []string{"We head for the", "snowline."}},
		{"汉字", 1, []string{"汉字"}},
	}
	for _, c := range cases {
		got := text.Wrap(c.in, c.limit)
		if len(got) != len(c.want) {
			t.Errorf("%q 拆成 %d 段 %v，想要 %d 段 %v", c.in, len(got), got, len(c.want), c.want)
			continue
		}
		for i := range c.want {
			if got[i] != c.want[i] {
				t.Errorf("%q 第 %d 段是 %q，想要 %q", c.in, i, got[i], c.want[i])
			}
		}
	}
}

func TestWrapNeverLosesCharacters(t *testing.T) {
	line := "山脚下的草原开始返青了羊群顺着水沟慢慢散开来"
	pieces := text.Wrap(line, 20)
	joined := ""
	for _, one := range pieces {
		joined += one
	}
	if joined != line {
		t.Errorf("拆开再拼起来是 %q，想要 %q", joined, line)
	}
	for _, one := range pieces {
		if text.Cells(one) > 20 {
			t.Errorf("%q 宽 %d 格，超过 20", one, text.Cells(one))
		}
	}
}

func TestPad(t *testing.T) {
	if got := text.Pad("汉", 6); got != "汉    " {
		t.Errorf("右补得到 %q", got)
	}
	if got := text.PadLeft("汉", 6); got != "    汉" {
		t.Errorf("左补得到 %q", got)
	}
	if got := text.Pad("太长的一串汉字", 4); got != "太长的一串汉字" {
		t.Errorf("超宽不应当截断，得到 %q", got)
	}
	if got := text.PadLeft("12", 5); got != "   12" {
		t.Errorf("左补数字得到 %q", got)
	}
}

func TestHead(t *testing.T) {
	if got := text.Head("短", 10); got != "短" {
		t.Errorf("没超宽不应当加省略号，得到 %q", got)
	}
	got := text.Head("这一行写得实在是太长了一些", 10)
	if got != "这一行写…" {
		t.Errorf("截断得到 %q，想要 %q", got, "这一行写…")
	}
	if text.Cells(got) > 11 {
		t.Errorf("截断后宽 %d 格，太宽了", text.Cells(got))
	}
	if got := text.Head("汉字", 1); got != "汉字" {
		t.Errorf("宽度不足两格时应当原样返回，得到 %q", got)
	}
}
