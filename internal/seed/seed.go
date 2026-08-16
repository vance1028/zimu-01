// Package seed is the cue sheet library the tool ships with.
//
// Three sheets: the broadcast cut of a documentary, its English subtitle track, and
// a revision sheet that adds the closing segment. The broadcast cut and the revision
// sheet are pinned to one instant written in two zones - Beijing for the cut it was
// broadcast in, UTC for the copy the archive keeps - because that is exactly the
// pair the tool has to recognise as one programme. The English track belongs to the
// following day's broadcast and is a different programme.
//
// Every sheet carries deliberate faults, one for each rule, so that a caller running
// the tool with no arguments at all sees something on every board: a cue that flashes
// past, a cue that sits far too long, a cue whose time code runs backwards, a line
// wider than the screen, a cue with three rows, a cue that reads too fast, and one
// cue that is over the width line and the speed line at the same time.
package seed

import (
	"zimu/internal/errs"
	"zimu/internal/model"
	"zimu/internal/parse"
)

// The ids the sheets are known by.
const (
	// IDBroadcast is the broadcast cut of the documentary.
	IDBroadcast = "zh"
	// IDEnglish is the English subtitle track.
	IDEnglish = "en"
	// IDRevise is the revision sheet that adds the closing segment.
	IDRevise = "revise"
)

// The instants the sheets are pinned to. The broadcast cut and the revision sheet
// name the same moment in two zones.
const (
	anchorBroadcast = "2026-08-16 20:00:00 +08:00"
	anchorRevise    = "2026-08-16 12:00:00 +00:00"
	anchorEnglish   = "2026-08-17 20:00:00 +08:00"
)

// bodyBroadcast is the broadcast cut.
const bodyBroadcast = `1
00:00:01,000 --> 00:00:03,400
@解说
欢迎收看本期节目

2
00:00:03,600 --> 00:00:05,000
@解说
今天去看雪

3
00:00:05,200 --> 00:00:05,600
@解说
请看

4
00:00:06,000 --> 00:00:15,000
@解说
雪线以上是另一个世界

5
00:00:15,200 --> 00:00:15,200
@解说
时间码写错了

6
00:00:16,000 --> 00:00:21,000
@解说
这一行写得实在是太长了一些

7
00:00:21,400 --> 00:00:22,200
@解说
语速实在是太快了些

8
00:00:22,600 --> 00:00:25,600
第一行注解
第二行注解
第三行注解

9
00:00:30,000 --> 00:00:32,000
@牧民
山脚下的草原开始返青了
羊群顺着水沟慢慢散开来

10
00:00:33,000 --> 00:00:36,000
@牧民
牧民把羊群赶上了山

11
00:00:40,000 --> 00:00:43,000
@解说
风一直在吹

12
00:00:38,000 --> 00:00:40,800
@解说
镜头切到远处

13
00:00:43,200 --> 00:00:46,000
@解说
谢谢收看
`

// bodyEnglish is the English subtitle track.
const bodyEnglish = `1
00:00:01,000 --> 00:00:04,000
@narrator
Welcome back.

2
00:00:04,400 --> 00:00:07,000
@narrator
We head for the snowline.

3
00:00:07,400 --> 00:00:07,900
@narrator
Look.

4
00:00:08,400 --> 00:00:11,000
@narrator
Another world.

5
00:00:11,400 --> 00:00:14,000
@narrator
Herders climb.

6
00:00:14,400 --> 00:00:17,000
@narrator
Thanks for watching.
`

// bodyRevise is the revision sheet that adds the closing segment.
const bodyRevise = `1
00:00:47,000 --> 00:00:49,500
@解说
补录的第一条

2
00:00:50,000 --> 00:00:52,000
@解说
补录的第二条

3
00:00:52,400 --> 00:00:55,000
@解说
雪水汇进黑河

4
00:00:55,400 --> 00:00:58,000
@解说
草场分了三片

5
00:00:58,400 --> 00:01:01,000
@解说
巡护员每周上山两次并做记录
`

// header is what a sheet is called and what language it is in.
type header struct {
	id     string
	title  string
	lang   string
	anchor string
	body   string
}

// headers is the library, in the order the tool lists it.
var headers = []header{
	{IDBroadcast, "祁连山纪事 播出版", "zh-CN", anchorBroadcast, bodyBroadcast},
	{IDEnglish, "祁连山纪事 英文轨", "en-US", anchorEnglish, bodyEnglish},
	{IDRevise, "祁连山纪事 补录版", "zh-CN", anchorRevise, bodyRevise},
}

// Library builds every sheet the tool ships with.
func Library() ([]model.Sheet, error) {
	out := make([]model.Sheet, 0, len(headers))
	for _, one := range headers {
		sheet, err := parse.Sheet(one.id, one.title, one.lang, one.anchor, one.body)
		if err != nil {
			return nil, errs.Wrap(errs.CodeInternal, err, "内置字幕稿 %s 有问题", one.id)
		}
		out = append(out, sheet)
	}
	return out, nil
}

// IDs lists the ids of the sheets the tool ships with.
func IDs() []string {
	out := make([]string, 0, len(headers))
	for _, one := range headers {
		out = append(out, one.id)
	}
	return out
}

// Find looks one sheet up by id.
func Find(id string) (model.Sheet, error) {
	all, err := Library()
	if err != nil {
		return model.Sheet{}, err
	}
	for _, sheet := range all {
		if sheet.ID == id {
			return sheet, nil
		}
	}
	return model.Sheet{}, errs.New(errs.CodeNotFound,
		"没有名为 %q 的字幕稿，可用的是 %v", id, IDs())
}

// Count is how many sheets the library holds.
func Count() int {
	return len(headers)
}
