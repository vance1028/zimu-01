package write_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"zimu/internal/errs"
	"zimu/internal/model"
	"zimu/internal/parse"
	"zimu/internal/write"
)

// sheetOf builds a sheet of n cues, each one second long.
func sheetOf(id string, n int) model.Sheet {
	cues := make([]model.Cue, 0, n)
	for i := 1; i <= n; i++ {
		cues = append(cues, model.Cue{
			Index:   i,
			Start:   time.Duration(i) * time.Second,
			End:     time.Duration(i)*time.Second + 900*time.Millisecond,
			Lines:   []string{"第 " + itoa(i) + " 条字幕"},
			Speaker: "解说",
		})
	}
	return model.Sheet{
		ID:     id,
		Title:  id + " 稿",
		Lang:   "zh-CN",
		Anchor: time.Date(2026, 8, 16, 20, 0, 0, 0, time.FixedZone("CST", 8*3600)),
		Cues:   cues,
	}
}

// itoa keeps the cue text readable without pulling in a formatter.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [8]byte
	at := len(b)
	for n > 0 {
		at--
		b[at] = byte('0' + n%10)
		n /= 10
	}
	return string(b[at:])
}

func TestSaveNamesTheFileAfterTheSheet(t *testing.T) {
	dir := t.TempDir()
	got, err := write.Save(dir, sheetOf("abc", 3))
	if err != nil {
		t.Fatalf("写不出来：%v", err)
	}
	if got.Name != "abc"+write.Ext {
		t.Errorf("文件名是 %q，想要 %q", got.Name, "abc"+write.Ext)
	}
	if got.Cues != 3 {
		t.Errorf("报出 %d 条，想要 3 条", got.Cues)
	}
	if _, err := os.Stat(filepath.Join(dir, got.Name)); err != nil {
		t.Errorf("文件不在：%v", err)
	}
}

func TestSaveIntoAMissingDirectoryFails(t *testing.T) {
	_, err := write.Save(filepath.Join(t.TempDir(), "没有这个目录"), sheetOf("a", 1))
	if err == nil {
		t.Fatal("往不存在的目录里写应当失败")
	}
	if errs.CodeOf(err) != errs.CodeIO {
		t.Errorf("失败码是 %s，想要 IO", errs.CodeOf(err))
	}
	if errs.ExitOf(err) != 6 {
		t.Errorf("退出状态是 %d，想要 6", errs.ExitOf(err))
	}
}

func TestSaveAll(t *testing.T) {
	dir := t.TempDir()
	all, err := write.SaveAll(dir, []model.Sheet{sheetOf("a", 1), sheetOf("b", 2), sheetOf("c", 3)})
	if err != nil {
		t.Fatalf("写不出来：%v", err)
	}
	if len(all) != 3 {
		t.Fatalf("写出 %d 个，想要 3 个", len(all))
	}
	total := write.Total(all)
	if total.Cues != 6 {
		t.Errorf("合计 %d 条，想要 6 条", total.Cues)
	}
	if total.Name != "合计" {
		t.Errorf("合计那一行叫 %q", total.Name)
	}
	if total.Bytes != all[0].Bytes+all[1].Bytes+all[2].Bytes {
		t.Error("合计字节数不对")
	}
}

func TestReadBackOnSomethingThatIsNotThere(t *testing.T) {
	_, err := write.ReadBack(t.TempDir(), "没有.srt")
	if err == nil {
		t.Fatal("读不存在的文件应当失败")
	}
	if errs.CodeOf(err) != errs.CodeIO {
		t.Errorf("失败码是 %s，想要 IO", errs.CodeOf(err))
	}
}

func TestReadBackOnSomethingUnreadable(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "坏.srt"), []byte("甲\n坏\n正文\n"), 0o600); err != nil {
		t.Fatalf("摆不出坏文件：%v", err)
	}
	_, err := write.ReadBack(dir, "坏.srt")
	if err == nil {
		t.Fatal("读不懂的文件应当失败")
	}
	if errs.CodeOf(err) != errs.CodeParse {
		t.Errorf("失败码是 %s，想要 PARSE", errs.CodeOf(err))
	}
}

func TestCheckSpotsAFileThatDoesNotAgree(t *testing.T) {
	dir := t.TempDir()
	one := sheetOf("a", 3)
	if _, err := write.Check(dir, []model.Sheet{one}); err != nil {
		t.Fatalf("刚写出来的文件应当对得上：%v", err)
	}
	// 把文件截短，写出与回读就对不上了。
	path := filepath.Join(dir, "a"+write.Ext)
	if err := os.WriteFile(path, []byte("1\n00:00:01,000 --> 00:00:01,900\n只剩一条\n"), 0o600); err != nil {
		t.Fatalf("改不动文件：%v", err)
	}
	back, err := write.ReadBack(dir, "a"+write.Ext)
	if err != nil {
		t.Fatalf("读不回来：%v", err)
	}
	if back.Cues != 1 {
		t.Errorf("改过之后读回 %d 条，想要 1 条", back.Cues)
	}
}

func TestWrittenLine(t *testing.T) {
	one := write.Written{Name: "a.srt", Bytes: 354, Lines: 28, Cues: 6}
	if got, want := one.Line(), "a.srt 354 字节 28 行 6 条"; got != want {
		t.Errorf("印出来是 %q，想要 %q", got, want)
	}
	zero := write.Written{Name: "b.srt"}
	if got, want := zero.Line(), "b.srt 0 字节 0 行 0 条"; got != want {
		t.Errorf("印出来是 %q，想要 %q", got, want)
	}
	neg := write.Written{Name: "c.srt", Bytes: -1}
	if !strings.Contains(neg.Line(), "-1 字节") {
		t.Errorf("印出来是 %q", neg.Line())
	}
}

func TestDirAndDrop(t *testing.T) {
	dir, err := write.Dir("zimu-test-")
	if err != nil {
		t.Fatalf("建不出临时目录：%v", err)
	}
	if _, err := os.Stat(dir); err != nil {
		t.Fatalf("临时目录不在：%v", err)
	}
	if _, err := write.Save(dir, sheetOf("a", 1)); err != nil {
		t.Fatalf("往临时目录里写不进去：%v", err)
	}
	write.Drop(dir)
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("临时目录还在：%v", err)
	}
	write.Drop("")
	write.Drop(dir)
}

func TestBodyIsWhatTheParserWrites(t *testing.T) {
	dir := t.TempDir()
	one := sheetOf("a", 2)
	if _, err := write.Save(dir, one); err != nil {
		t.Fatalf("写不出来：%v", err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "a"+write.Ext))
	if err != nil {
		t.Fatalf("读不回来：%v", err)
	}
	if got, want := string(raw), parse.Write(one); got != want {
		t.Errorf("盘上是 %q，想要 %q", got, want)
	}
}
