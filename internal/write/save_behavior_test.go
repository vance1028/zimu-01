package write_test

import (
	"os"
	"path/filepath"
	"testing"

	"zimu/internal/model"
	"zimu/internal/parse"
	"zimu/internal/write"
)

// TestSaveLeavesTheBytesOnDiskBeforeItReturns is the point of this file.
//
// Everything is written through a buffer, so the bytes are only on disk once the
// buffer has been emptied, and emptying it only works while the file is still open.
// A cue sheet is small - well under one buffer - so a buffer that is emptied too late
// leaves a file with nothing in it at all, and the failure that would say so is
// reported by the emptying, which is exactly the answer that gets dropped.
func TestSaveLeavesTheBytesOnDiskBeforeItReturns(t *testing.T) {
	dir := t.TempDir()
	one := sheetOf("a", 3)

	said, err := write.Save(dir, one)
	if err != nil {
		t.Fatalf("写不出来：%v", err)
	}
	if said.Bytes == 0 {
		t.Fatal("写出记录报出 0 字节，那这份稿本来就是空的，试不出东西来")
	}

	raw, err := os.ReadFile(filepath.Join(dir, said.Name))
	if err != nil {
		t.Fatalf("Save 回来之后 %s 读不出来：%v", said.Name, err)
	}
	if len(raw) == 0 {
		t.Fatalf("Save 说写了 %d 字节，可 %s 在盘上是空的", said.Bytes, said.Name)
	}
	if len(raw) != said.Bytes {
		t.Errorf("Save 说写了 %d 字节，盘上有 %d 字节", said.Bytes, len(raw))
	}
	if got, want := string(raw), parse.Write(one); got != want {
		t.Errorf("盘上的内容与写出的内容不同：\n盘上 %q\n想要 %q", got, want)
	}
}

// TestSaveWorksForSheetsOfEverySize walks the length. A short sheet and a long one
// fail differently when the buffer is emptied too late: a sheet that fits in one
// buffer leaves nothing at all on disk, while a sheet that overflows the buffer
// leaves whatever the overflow pushed out and loses the tail.
func TestSaveWorksForSheetsOfEverySize(t *testing.T) {
	for _, cues := range []int{1, 2, 5, 13, 60, 200} {
		dir := t.TempDir()
		one := sheetOf("a", cues)
		said, err := write.Save(dir, one)
		if err != nil {
			t.Errorf("%d 条写不出来：%v", cues, err)
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, said.Name))
		if err != nil {
			t.Errorf("%d 条写完之后读不出来：%v", cues, err)
			continue
		}
		if len(raw) != said.Bytes {
			t.Errorf("%d 条：说写了 %d 字节，盘上有 %d 字节", cues, said.Bytes, len(raw))
		}
		back, err := parse.Cues(string(raw))
		if err != nil {
			t.Errorf("%d 条：盘上的内容读不懂：%v", cues, err)
			continue
		}
		if len(back) != cues {
			t.Errorf("%d 条：盘上只读回 %d 条", cues, len(back))
		}
	}
}

// TestSaveEveryCueComesBack checks the contents rather than the counts: what was
// written has to come back cue for cue, field for field.
func TestSaveEveryCueComesBack(t *testing.T) {
	dir := t.TempDir()
	one := sheetOf("a", 6)
	if _, err := write.Save(dir, one); err != nil {
		t.Fatalf("写不出来：%v", err)
	}
	back, err := write.ReadBack(dir, "a"+write.Ext)
	if err != nil {
		t.Fatalf("读不回来：%v", err)
	}
	if back.Cues != one.Len() {
		t.Fatalf("读回 %d 条，想要 %d 条", back.Cues, one.Len())
	}
	raw, err := os.ReadFile(filepath.Join(dir, "a"+write.Ext))
	if err != nil {
		t.Fatalf("读不出来：%v", err)
	}
	cues, err := parse.Cues(string(raw))
	if err != nil {
		t.Fatalf("盘上的内容读不懂：%v", err)
	}
	for i := range one.Cues {
		a, b := one.Cues[i], cues[i]
		if a.Index != b.Index || a.Start != b.Start || a.End != b.End || a.Speaker != b.Speaker {
			t.Errorf("第 %d 条来回一趟变了：%+v → %+v", i, a, b)
		}
		if a.Text() != b.Text() {
			t.Errorf("第 %d 条的正文来回一趟变了：%q → %q", i, a.Text(), b.Text())
		}
	}
}

// TestSaveAllPutsEveryFileOnDisk checks the run: writing several sheets one after
// another has to leave every one of them readable, not just the last.
func TestSaveAllPutsEveryFileOnDisk(t *testing.T) {
	dir := t.TempDir()
	sheets := []model.Sheet{
		sheetOf("p01", 4), sheetOf("p02", 4), sheetOf("p03", 4),
		sheetOf("p04", 4), sheetOf("p05", 1),
	}
	said, err := write.SaveAll(dir, sheets)
	if err != nil {
		t.Fatalf("写不出来：%v", err)
	}
	if len(said) != len(sheets) {
		t.Fatalf("写出 %d 个，想要 %d 个", len(said), len(sheets))
	}
	for i, one := range said {
		raw, err := os.ReadFile(filepath.Join(dir, one.Name))
		if err != nil {
			t.Errorf("%s 读不出来：%v", one.Name, err)
			continue
		}
		if len(raw) == 0 {
			t.Errorf("%s 在盘上是空的，可写出记录说有 %d 字节", one.Name, one.Bytes)
			continue
		}
		if len(raw) != one.Bytes {
			t.Errorf("%s 说写了 %d 字节，盘上有 %d 字节", one.Name, one.Bytes, len(raw))
		}
		if got, want := string(raw), parse.Write(sheets[i]); got != want {
			t.Errorf("%s 盘上的内容与写出的内容不同", one.Name)
		}
	}
}

// TestSaveCheckAgreesWithinOneRun is the tool's own audit, run in the same process
// that did the writing: writing and then reading back inside one run is exactly the
// case a too-late emptying breaks, because nothing has closed the process yet.
func TestSaveCheckAgreesWithinOneRun(t *testing.T) {
	for _, cues := range []int{1, 3, 13} {
		dir := t.TempDir()
		sheets := []model.Sheet{sheetOf("a", cues), sheetOf("b", cues), sheetOf("c", cues)}
		records, err := write.Check(dir, sheets)
		if err != nil {
			t.Errorf("%d 条：写出与回读对不上：%v", cues, err)
			continue
		}
		if len(records) != len(sheets) {
			t.Errorf("%d 条：核对了 %d 个，想要 %d 个", cues, len(records), len(sheets))
			continue
		}
		for _, one := range records {
			if one.Bytes == 0 || one.Lines == 0 || one.Cues == 0 {
				t.Errorf("%d 条：%s 回读出来是 %s", cues, one.Name, one.Line())
			}
		}
	}
}

// TestSaveKeepsTheCarryOnMarker checks the paged case end to end, which is the shape
// the tool actually writes out.
func TestSaveKeepsTheCarryOnMarker(t *testing.T) {
	dir := t.TempDir()
	one := sheetOf("p01", 3)
	one.Cues = append(one.Cues, model.Cue{
		Index: 0,
		Start: one.Cues[len(one.Cues)-1].End,
		End:   one.Cues[len(one.Cues)-1].End + 400,
		Lines: []string{"（转第 2 页）"},
	})
	said, err := write.Save(dir, one)
	if err != nil {
		t.Fatalf("写不出来：%v", err)
	}
	back, err := write.ReadBack(dir, said.Name)
	if err != nil {
		t.Fatalf("读不回来：%v", err)
	}
	if back.Cues != 4 {
		t.Errorf("读回 %d 条，想要 4 条", back.Cues)
	}
	if back.Bytes != said.Bytes {
		t.Errorf("说写了 %d 字节，读回 %d 字节", said.Bytes, back.Bytes)
	}
}
