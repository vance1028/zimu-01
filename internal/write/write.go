// Package write puts cue sheets on disk and reads them straight back.
//
// Everything is written through a buffered writer, which means the bytes sit in
// memory until the buffer is emptied. Emptying it has to happen while the file is
// still open, and the failure it reports is the only place a short write can still
// be seen, so it is done in the open and its answer is handed to the caller. A
// buffer emptied after the file has been closed is emptied into nothing: the write
// fails, and where that failure is dropped on the floor the file is left holding
// less than was written to it, or holding nothing at all.
package write

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"

	"zimu/internal/errs"
	"zimu/internal/model"
	"zimu/internal/parse"
)

// Ext is what a cue sheet file is called at the end.
const Ext = ".srt"

// Written is what one file on disk turned out to hold.
type Written struct {
	// Name is the file's name inside the directory.
	Name string
	// Bytes is how many bytes the file holds.
	Bytes int
	// Lines is how many lines the file holds.
	Lines int
	// Cues is how many cues can be read back out of it.
	Cues int
}

// Line writes the record the way the boards print it.
func (w Written) Line() string {
	return w.Name + " " + itoa(w.Bytes) + " 字节 " + itoa(w.Lines) + " 行 " + itoa(w.Cues) + " 条"
}

// itoa keeps the printing of a count in one place.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	at := len(b)
	for n > 0 {
		at--
		b[at] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		at--
		b[at] = '-'
	}
	return string(b[at:])
}

// Dir makes a directory to write into.
func Dir(prefix string) (string, error) {
	dir, err := os.MkdirTemp("", prefix)
	if err != nil {
		return "", errs.Wrap(errs.CodeIO, err, "无法建立临时目录")
	}
	return dir, nil
}

// Drop removes a directory and everything under it.
func Drop(dir string) {
	if dir == "" {
		return
	}
	_ = os.RemoveAll(dir)
}

// Save writes one sheet into a directory.
//
// The buffer is emptied while the file is still open and the answer is handed to
// the caller, so that a write which did not reach the disk is a failure here rather
// than a short file nobody hears about.
func Save(dir string, sheet model.Sheet) (Written, error) {
	name := sheet.ID + Ext
	body := parse.Write(sheet)
	path := filepath.Join(dir, name)

	f, err := os.Create(path)
	if err != nil {
		return Written{}, errs.Wrap(errs.CodeIO, err, "无法建立 %s", name)
	}
	defer f.Close()

	w := bufio.NewWriter(f)
	if _, err := w.WriteString(body); err != nil {
		return Written{}, errs.Wrap(errs.CodeIO, err, "写入 %s 失败", name)
	}
	if err := w.Flush(); err != nil {
		return Written{}, errs.Wrap(errs.CodeIO, err, "落盘 %s 失败", name)
	}

	return Written{
		Name:  name,
		Bytes: len(body),
		Lines: countLines(body),
		Cues:  len(sheet.Cues),
	}, nil
}

// SaveAll writes a run of sheets into one directory.
func SaveAll(dir string, sheets []model.Sheet) ([]Written, error) {
	out := make([]Written, 0, len(sheets))
	for _, sheet := range sheets {
		one, err := Save(dir, sheet)
		if err != nil {
			return nil, err
		}
		out = append(out, one)
	}
	return out, nil
}

// ReadBack reads one file and counts what is actually in it.
func ReadBack(dir, name string) (Written, error) {
	raw, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return Written{}, errs.Wrap(errs.CodeIO, err, "无法读回 %s", name)
	}
	body := string(raw)
	cues, err := parse.Cues(body)
	if err != nil {
		return Written{}, errs.Wrap(errs.CodeParse, err, "读回的 %s 无法解析", name)
	}
	return Written{Name: name, Bytes: len(raw), Lines: countLines(body), Cues: len(cues)}, nil
}

// Check writes a run of sheets and then reads every one of them back.
//
// What the writer says it wrote and what the disk turns out to hold have to agree
// on all three counts. Where they do not, the tool is reporting a write it cannot
// prove, and that is a mismatch.
func Check(dir string, sheets []model.Sheet) ([]Written, error) {
	said, err := SaveAll(dir, sheets)
	if err != nil {
		return nil, err
	}
	out := make([]Written, 0, len(said))
	for _, one := range said {
		back, err := ReadBack(dir, one.Name)
		if err != nil {
			return nil, err
		}
		if back.Bytes != one.Bytes || back.Lines != one.Lines || back.Cues != one.Cues {
			return nil, errs.New(errs.CodeMismatch,
				"%s 写出时说是 %d 字节 %d 行 %d 条，读回却是 %d 字节 %d 行 %d 条",
				one.Name, one.Bytes, one.Lines, one.Cues,
				back.Bytes, back.Lines, back.Cues)
		}
		out = append(out, back)
	}
	return out, nil
}

// Total adds up a run of records.
func Total(all []Written) Written {
	out := Written{Name: "合计"}
	for _, one := range all {
		out.Bytes += one.Bytes
		out.Lines += one.Lines
		out.Cues += one.Cues
	}
	return out
}

// countLines counts the lines a body holds. A body that ends in a newline does not
// count an empty line after it.
func countLines(body string) int {
	if body == "" {
		return 0
	}
	n := strings.Count(body, "\n")
	if !strings.HasSuffix(body, "\n") {
		n++
	}
	return n
}
