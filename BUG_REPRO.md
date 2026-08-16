# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

分页把字幕吃掉了：zimu pages -sheet zh -size 5 打「原有 13 条 分页后覆盖 11 条」，第 2 页的第一行不是第 6 条，而是一条写着「（转第 2 页）」的续页标记，第 6 条整条不见了，帮我修掉。

分页的做法是：从稿子上取一段连续的字幕当一页，然后在除最后一页之外的每页末尾补一条续页标记，让读的人知道后面还有。现在的表现（播出版 zh 共 13 条）：

1. 每页 5 条时，第 2 页的首条是「0」（那是续页标记的编号，真字幕从 1 起编），第 6 条一页也没落上；第 3 页同样，第 11 条不见了；覆盖数 11 而不是 13；
2. 每页 4 条时覆盖 10 条，第 5、第 9 与第 13 条都不见了，最后一页更是「0 条 首条 0 末条 0」——整页只剩一条标记；
3. 每页 1 条时覆盖 1 条：除第一页外每一页都只剩标记，12 条字幕全丢；
4. 从每页 1 条一直试到每页 15 条，只要不是「一页装得下整份稿」，就一定有条目落不上；
5. 分完页之后回头看稿子本身，稿上第 6 条的正文已经变成了「（转第 2 页）」——分页这件事本该只是读一遍稿子，却把稿子改了；
6. 每页的续页标记也串了位：本该只在页尾出现一次，现在有的页在第 1 位就是标记；
7. 页数、页码、哪几页带标记这些都是对的——每页 5 条分 3 页、每页 4 条分 4 页，最后一页不带标记，标记上的文字也对；
8. 每页 0 条、负数与空稿的拒绝也都正常；
9. 命令行上 zimu pages 四种页长与 zimu export 三份稿共 7 条不同，其余 39 条子命令一字不差；export 的退出码仍是 0，只是每个文件都短了一截。

复现：把 13 条的播出版按每页 5 条分页，看第 2 页的首条是不是第 6 条。

期望行为：
- 每一条真字幕都要恰好落在一页上，一条不多一条不少；
- 每页 1 条到每页 15 条逐个页长都要成立；
- 第 k 页的首条是第 (k-1)*size+1 条，末条是第 min(k*size, 总数) 条，页上的真字幕条数与之相符；
- 覆盖数等于稿上的条数（13 条、按任何页长都是 13）；
- 分完页之后稿子本身一个字都不能变：每一位的编号与正文都要和分页前一样；
- 续页标记每页恰好一条、只在页尾，最后一页一条也没有；
- 标记上写着「（转第 N 页）」并停留 400 毫秒，这两条现有行为不许变；
- 交给写盘那一步的分页稿，带的真字幕总数也要等于稿上的条数；
- 页数、页码、坏页长与空稿的拒绝这些现有行为不许变。

仓库里已有覆盖这个行为的测试。修完请保证 go test ./... 全绿。

## 含 Bug 版本

- 仓库：vance1028/zimu-01
- 仓库地址：https://github.com/vance1028/zimu-01.git
- parent SHA：1cfbf17476d713d5e59797d274c4d080bc994afd

## 复现步骤

```bash
git clone -- https://github.com/vance1028/zimu-01.git bug-repro
cd bug-repro
git checkout --detach 1cfbf17476d713d5e59797d274c4d080bc994afd
go test ./internal/split/ -run TestPage -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/split/ -run TestPage -count=1 -v
=== RUN   TestPageKeepsEveryCueOnExactlyOnePage
    page_behavior_test.go:34: 每页 1 条时第 2 条一页也没落上
    page_behavior_test.go:34: 每页 1 条时第 3 条一页也没落上
    page_behavior_test.go:34: 每页 1 条时第 4 条一页也没落上
    page_behavior_test.go:34: 每页 1 条时第 5 条一页也没落上
    page_behavior_test.go:34: 每页 1 条时第 6 条一页也没落上
    page_behavior_test.go:34: 每页 1 条时第 7 条一页也没落上
    page_behavior_test.go:34: 每页 1 条时第 8 条一页也没落上
    page_behavior_test.go:34: 每页 1 条时第 9 条一页也没落上
    page_behavior_test.go:34: 每页 1 条时第 10 条一页也没落上
    page_behavior_test.go:34: 每页 1 条时第 11 条一页也没落上
    page_behavior_test.go:34: 每页 1 条时第 12 条一页也没落上
    page_behavior_test.go:34: 每页 1 条时第 13 条一页也没落上
    page_behavior_test.go:34: 每页 2 条时第 2 条一页也没落上
    page_behavior_test.go:34: 每页 2 条时第 3 条一页也没落上
    page_behavior_test.go:34: 每页 2 条时第 4 条一页也没落上
    page_behavior_test.go:34: 每页 2 条时第 5 条一页也没落上
    page_behavior_test.go:34: 每页 2 条时第 6 条一页也没落上
    page_behavior_test.go:34: 每页 2 条时第 7 条一页也没落上
    page_behavior_test.go:34: 每页 2 条时第 8 条一页也没落上
    page_behavior_test.go:34: 每页 2 条时第 9 条一页也没落上
    page_behavior_test.go:34: 每页 2 条时第 10 条一页也没落上
    page_behavior_test.go:34: 每页 2 条时第 11 条一页也没落上
    page_behavior_test.go:34: 每页 2 条时第 12 条一页也没落上
    page_behavior_test.go:34: 每页 2 条时第 13 条一页也没落上
    page_behavior_test.go:34: 每页 3 条时第 2 条一页也没落上
    page_behavior_test.go:34: 每页 3 条时第 3 条一页也没落上
    page_behavior_test.go:34: 每页 3 条时第 4 条一页也没落上
    page_behavior_test.go:34: 每页 3 条时第 5 条一页也没落上
    page_behavior_test.go:34: 每页 3 条时第 6 条一页也没落上
    page_behavior_test.go:34: 每页 3 条时第 7 条一页也没落上
    page_behavior_test.go:34: 每页 3 条时第 8 条一页也没落上
    page_behavior_test.go:34: 每页 3 条时第 9 条一页也没落上
    page_behavior_test.go:34: 每页 3 条时第 10 条一页也没落上
    page_behavior_test.go:34: 每页 3 条时第 11 条一页也没落上
    page_behavior_test.go:34: 每页 3 条时第 12 条一页也没落上
    page_behavior_test.go:34: 每页 3 条时第 13 条一页也没落上
    page_behavior_test.go:34: 每页 4 条时第 2 条一页也没落上
    page_behavior_test.go:34: 每页 4 条时第 3 条一页也没落上
    page_behavior_test.go:34: 每页 4 条时第 4 条一页也没落上
    page_behavior_test.go:34: 每页 4 条时第 5 条一页也没落上
    page_behavior_test.go:34: 每页 4 条时第 6 条一页也没落上
    page_behavior_test.go:34: 每页 4 条时第 7 条一页也没落上
    page_behavior_test.go:34: 每页 4 条时第 8 条一页也没落上
    page_behavior_test.go:34: 每页 4 条时第 9 条一页也没落上
    page_behavior_test.go:34: 每页 4 条时第 10 条一页也没落上
    page_behavior_test.go:34: 每页 4 条时第 11 条一页也没落上
    page_behavior_test.go:34: 每页 4 条时第 12 条一页也没落上
    page_behavior_test.go:34: 每页 4 条时第 13 条一页也没落上
    page_behavior_test.go:34: 每页 5 条时第 2 条一页也没落上
    page_behavior_test.go:34: 每页 5 条时第 3 条一页也没落上
    page_behavior_test.go:34: 每页 5 条时第 4 条一页也没落上
    page_behavior_test.go:34: 每页 5 条时第 5 条一页也没落上
    page_behavior_test.go:34: 每页 5 条时第 6 条一页也没落上
    page_behavior_test.go:34: 每页 5 条时第 7 条一页也没落上
    page_behavior_test.go:34: 每页 5 条时第 8 条一页也没落上
    page_behavior_test.go:34: 每页 5 条时第 9 条一页也没落上
    page_behavior_test.go:34: 每页 5 条时第 10 条一页也没落上
    page_behavior_test.go:34: 每页 5 条时第 11 条一页也没落上
    page_behavior_test.go:34: 每页 5 条时第 12 条一页也没落上
    page_behavior_test.go:34: 每页 5 条时第 13 条一页也没落上
    page_behavior_test.go:34: 每页 6 条时第 2 条一页也没落上
    page_behavior_test.go:34: 每页 6 条时第 3 条一页也没落上
    page_behavior_test.go:34: 每页 6 条时第 4 条一页也没落上
    page_behavior_test.go:34: 每页 6 条时第 5 条一页也没落上
    page_behavior_test.go:34: 每页 6 条时第 6 条一页也没落上
    page_behavior_test.go:34: 每页 6 条时第 7 条一页也没落上
    page_behavior_test.go:34: 每页 6 条时第 8 条一页也没落上
    page_behavior_test.go:34: 每页 6 条时第 9 条一页也没落上
    page_behavior_test.go:34: 每页 6 条时第 10 条一页也没落上
    page_behavior_test.go:34: 每页 6 条时第 11 条一页也没落上
    page_behavior_test.go:34: 每页 6 条时第 12 条一页也没落上
    page_behavior_test.go:34: 每页 6 条时第 13 条一页也没落上
    page_behavior_test.go:34: 每页 7 条时第 2 条一页也没落上
    page_behavior_test.go:34: 每页 7 条时第 3 条一页也没落上
    page_behavior_test.go:34: 每页 7 条时第 4 条一页也没落上
    page_behavior_test.go:34: 每页 7 条时第 5 条一页也没落上
    page_behavior_test.go:34: 每页 7 条时第 6 条一页也没落上
    page_behavior_test.go:34: 每页 7 条时第 7 条一页也没落上
    page_behavior_test.go:34: 每页 7 条时第 8 条一页也没落上
    page_behavior_test.go:34: 每页 7 条时第 9 条一页也没落上
    page_behavior_test.go:34: 每页 7 条时第 10 条一页也没落上
    page_behavior_test.go:34: 每页 7 条时第 11 条一页也没落上
    page_behavior_test.go:34: 每页 7 条时第 12 条一页也没落上
    page_behavior_test.go:34: 每页 7 条时第 13 条一页也没落上
    page_behavior_test.go:34: 每页 8 条时第 2 条一页也没落上
    page_behavior_test.go:34: 每页 8 条时第 3 条一页也没落上
    page_behavior_test.go:34: 每页 8 条时第 4 条一页也没落上
    page_behavior_test.go:34: 每页 8 条时第 5 条一页也没落上
    page_behavior_test.go:34: 每页 8 条时第 6 条一页也没落上
    page_behavior_test.go:34: 每页 8 条时第 7 条一页也没落上
    page_behavior_test.go:34: 每页 8 条时第 8 条一页也没落上
    page_behavior_test.go:34: 每页 8 条时第 9 条一页也没落上
    page_behavior_test.go:34: 每页 8 条时第 10 条一页也没落上
    page_behavior_test.go:34: 每页 8 条时第 11 条一页也没落上
    page_behavior_test.go:34: 每页 8 条时第 12 条一页也没落上
    page_behavior_test.go:34: 每页 8 条时第 13 条一页也没落上
    page_behavior_test.go:34: 每页 9 条时第 2 条一页也没落上
    page_behavior_test.go:34: 每页 9 条时第 3 条一页也没落上
    page_behavior_test.go:34: 每页 9 条时第 4 条一页也没落上
    page_behavior_test.go:34: 每页 9 条时第 5 条一页也没落上
    page_behavior_test.go:34: 每页 9 条时第 6 条一页也没落上
    page_behavior_test.go:34: 每页 9 条时第 7 条一页也没落上
    page_behavior_test.go:34: 每页 9 条时第 8 条一页也没落上
    page_behavior_test.go:34: 每页 9 条时第 9 条一页也没落上
    page_behavior_test.go:34: 每页 9 条时第 10 条一页也没落上
    page_behavior_test.go:34: 每页 9 条时第 11 条一页也没落上
    page_behavior_test.go:34: 每页 9 条时第 12 条一页也没落上
    page_behavior_test.go:34: 每页 9 条时第 13 条一页也没落上
    page_behavior_test.go:34: 每页 10 条时第 2 条一页也没落上
    page_behavior_test.go:34: 每页 10 条时第 3 条一页也没落上
    page_behavior_test.go:34: 每页 10 条时第 4 条一页也没落上
    page_behavior_test.go:34: 每页 10 条时第 5 条一页也没落上
    page_behavior_test.go:34: 每页 10 条时第 6 条一页也没落上
    page_behavior_test.go:34: 每页 10 条时第 7 条一页也没落上
    page_behavior_test.go:34: 每页 10 条时第 8 条一页也没落上
    page_behavior_test.go:34: 每页 10 条时第 9 条一页也没落上
    page_behavior_test.go:34: 每页 10 条时第 10 条一页也没落上
    page_behavior_test.go:34: 每页 10 条时第 11 条一页也没落上
    page_behavior_test.go:34: 每页 10 条时第 12 条一页也没落上
    page_behavior_test.go:34: 每页 10 条时第 13 条一页也没落上
    page_behavior_test.go:34: 每页 11 条时第 2 条一页也没落上
    page_behavior_test.go:34: 每页 11 条时第 3 条一页也没落上
    page_behavior_test.go:34: 每页 11 条时第 4 条一页也没落上
    page_behavior_test.go:34: 每页 11 条时第 5 条一页也没落上
    page_behavior_test.go:34: 每页 11 条时第 6 条一页也没落上
    page_behavior_test.go:34: 每页 11 条时第 7 条一页也没落上
    page_behavior_test.go:34: 每页 11 条时第 8 条一页也没落上
    page_behavior_test.go:34: 每页 11 条时第 9 条一页也没落上
    page_behavior_test.go:34: 每页 11 条时第 10 条一页也没落上
    page_behavior_test.go:34: 每页 11 条时第 11 条一页也没落上
    page_behavior_test.go:34: 每页 11 条时第 12 条一页也没落上
    page_behavior_test.go:34: 每页 11 条时第 13 条一页也没落上
    page_behavior_test.go:34: 每页 12 条时第 2 条一页也没落上
    page_behavior_test.go:34: 每页 12 条时第 3 条一页也没落上
    page_behavior_test.go:34: 每页 12 条时第 4 条一页也没落上
    page_behavior_test.go:34: 每页 12 条时第 5 条一页也没落上
    page_behavior_test.go:34: 每页 12 条时第 6 条一页也没落上
    page_behavior_test.go:34: 每页 12 条时第 7 条一页也没落上
    page_behavior_test.go:34: 每页 12 条时第 8 条一页也没落上
    page_behavior_test.go:34: 每页 12 条时第 9 条一页也没落上
    page_behavior_test.go:34: 每页 12 条时第 10 条一页也没落上
    page_behavior_test.go:34: 每页 12 条时第 11 条一页也没落上
    page_behavior_test.go:34: 每页 12 条时第 12 条一页也没落上
    page_behavior_test.go:34: 每页 12 条时第 13 条一页也没落上
    page_behavior_test.go:34: 每页 13 条时第 2 条一页也没落上
    page_behavior_test.go:34: 每页 13 条时第 3 条一页也没落上
    page_behavior_test.go:34: 每页 13 条时第 4 条一页也没落上
    page_behavior_test.go:34: 每页 13 条时第 5 条一页也没落上
    page_behavior_test.go:34: 每页 13 条时第 6 条一页也没落上
    page_behavior_test.go:34: 每页 13 条时第 7 条一页也没落上
    page_behavior_test.go:34: 每页 13 条时第 8 条一页也没落上
    page_behavior_test.go:34: 每页 13 条时第 9 条一页也没落上
    page_behavior_test.go:34: 每页 13 条时第 10 条一页也没落上
    page_behavior_test.go:34: 每页 13 条时第 11 条一页也没落上
    page_behavior_test.go:34: 每页 13 条时第 12 条一页也没落上
    page_behavior_test.go:34: 每页 13 条时第 13 条一页也没落上
    page_behavior_test.go:34: 每页 14 条时第 2 条一页也没落上
    page_behavior_test.go:34: 每页 14 条时第 3 条一页也没落上
    page_behavior_test.go:34: 每页 14 条时第 4 条一页也没落上
    page_behavior_test.go:34: 每页 14 条时第 5 条一页也没落上
    page_behavior_test.go:34: 每页 14 条时第 6 条一页也没落上
    page_behavior_test.go:34: 每页 14 条时第 7 条一页也没落上
    page_behavior_test.go:34: 每页 14 条时第 8 条一页也没落上
    page_behavior_test.go:34: 每页 14 条时第 9 条一页也没落上
    page_behavior_test.go:34: 每页 14 条时第 10 条一页也没落上
    page_behavior_test.go:34: 每页 14 条时第 11 条一页也没落上
    page_behavior_test.go:34: 每页 14 条时第 12 条一页也没落上
    page_behavior_test.go:34: 每页 14 条时第 13 条一页也没落上
    page_behavior_test.go:34: 每页 15 条时第 2 条一页也没落上
    page_behavior_test.go:34: 每页 15 条时第 3 条一页也没落上
    page_behavior_test.go:34: 每页 15 条时第 4 条一页也没落上
    page_behavior_test.go:34: 每页 15 条时第 5 条一页也没落上
    page_behavior_test.go:34: 每页 15 条时第 6 条一页也没落上
    page_behavior_test.go:34: 每页 15 条时第 7 条一页也没落上
    page_behavior_test.go:34: 每页 15 条时第 8 条一页也没落上
    page_behavior_test.go:34: 每页 15 条时第 9 条一页也没落上
    page_behavior_test.go:34: 每页 15 条时第 10 条一页也没落上
    page_behavior_test.go:34: 每页 15 条时第 11 条一页也没落上
    page_behavior_test.go:34: 每页 15 条时第 12 条一页也没落上
    page_behavior_test.go:34: 每页 15 条时第 13 条一页也没落上
--- FAIL: TestPageKeepsEveryCueOnExactlyOnePage (0.00s)
=== RUN   TestPageFirstCueOfEveryPageIsTheRightCue
    page_behavior_test.go:59: 每页 1 条时第 2 页的首条是 0，想要 2
    page_behavior_test.go:63: 每页 1 条时第 2 页的末条是 0，想要 2
    page_behavior_test.go:67: 每页 1 条时第 2 页有 0 条真字幕，想要 1 条
    page_behavior_test.go:59: 每页 1 条时第 3 页的首条是 0，想要 3
    page_behavior_test.go:63: 每页 1 条时第 3 页的末条是 0，想要 3
    page_behavior_test.go:67: 每页 1 条时第 3 页有 0 条真字幕，想要 1 条
    page_behavior_test.go:59: 每页 1 条时第 4 页的首条是 0，想要 4
    page_behavior_test.go:63: 每页 1 条时第 4 页的末条是 0，想要 4
    page_behavior_test.go:67: 每页 1 条时第 4 页有 0 条真字幕，想要 1 条
    page_behavior_test.go:59: 每页 1 条时第 5 页的首条是 0，想要 5
    page_behavior_test.go:63: 每页 1 条时第 5 页的末条是 0，想要 5
    page_behavior_test.go:67: 每页 1 条时第 5 页有 0 条真字幕，想要 1 条
    page_behavior_test.go:59: 每页 1 条时第 6 页的首条是 0，想要 6
    page_behavior_test.go:63: 每页 1 条时第 6 页的末条是 0，想要 6
    page_behavior_test.go:67: 每页 1 条时第 6 页有 0 条真字幕，想要 1 条
    page_behavior_test.go:59: 每页 1 条时第 7 页的首条是 0，想要 7
    page_behavior_test.go:63: 每页 1 条时第 7 页的末条是 0，想要 7
    page_behavior_test.go:67: 每页 1 条时第 7 页有 0 条真字幕，想要 1 条
    page_behavior_test.go:59: 每页 1 条时第 8 页的首条是 0，想要 8
    page_behavior_test.go:63: 每页 1 条时第 8 页的末条是 0，想要 8
    page_behavior_test.go:67: 每页 1 条时第 8 页有 0 条真字幕，想要 1 条
    page_behavior_test.go:59: 每页 1 条时第 9 页的首条是 0，想要 9
    page_behavior_test.go:63: 每页 1 条时第 9 页的末条是 0，想要 9
    page_behavior_test.go:67: 每页 1 条时第 9 页有 0 条真字幕，想要 1 条
    page_behavior_test.go:59: 每页 1 条时第 10 页的首条是 0，想要 10
    page_behavior_test.go:63: 每页 1 条时第 10 页的末条是 0，想要 10
    page_behavior_test.go:67: 每页 1 条时第 10 页有 0 条真字幕，想要 1 条
    page_behavior_test.go:59: 每页 1 条时第 11 页的首条是 0，想要 11
    page_behavior_test.go:63: 每页 1 条时第 11 页的末条是 0，想要 11
    page_behavior_test.go:67: 每页 1 条时第 11 页有 0 条真字幕，想要 1 条
    page_behavior_test.go:59: 每页 1 条时第 12 页的首条是 0，想要 12
    page_behavior_test.go:63: 每页 1 条时第 12 页的末条是 0，想要 12
    page_behavior_test.go:67: 每页 1 条时第 12 页有 0 条真字幕，想要 1 条
    page_behavior_test.go:59: 每页 1 条时第 13 页的首条是 0，想要 13
    page_behavior_test.go:63: 每页 1 条时第 13 页的末条是 0，想要 13
    page_behavior_test.go:67: 每页 1 条时第 13 页有 0 条真字幕，想要 1 条
    page_behavior_test.go:63: 每页 2 条时第 1 页的末条是 1，想要 2
    page_behavior_test.go:67: 每页 2 条时第 1 页有 1 条真字幕，想要 2 条
    page_behavior_test.go:59: 每页 2 条时第 2 页的首条是 0，想要 3
    page_behavior_test.go:63: 每页 2 条时第 2 页的末条是 0，想要 4
    page_behavior_test.go:67: 每页 2 条时第 2 页有 0 条真字幕，想要 2 条
    page_behavior_test.go:59: 每页 2 条时第 3 页的首条是 0，想要 5
    page_behavior_test.go:63: 每页 2 条时第 3 页的末条是 0，想要 6
    page_behavior_test.go:67: 每页 2 条时第 3 页有 0 条真字幕，想要 2 条
    page_behavior_test.go:59: 每页 2 条时第 4 页的首条是 0，想要 7
    page_behavior_test.go:63: 每页 2 条时第 4 页的末条是 0，想要 8
    page_behavior_test.go:67: 每页 2 条时第 4 页有 0 条真字幕，想要 2 条
    page_behavior_test.go:59: 每页 2 条时第 5 页的首条是 0，想要 9
    page_behavior_test.go:63: 每页 2 条时第 5 页的末条是 0，想要 10
    page_behavior_test.go:67: 每页 2 条时第 5 页有 0 条真字幕，想要 2 条
    page_behavior_test.go:59: 每页 2 条时第 6 页的首条是 0，想要 11
    page_behavior_test.go:63: 每页 2 条时第 6 页的末条是 0，想要 12
    page_behavior_test.go:67: 每页 2 条时第 6 页有 0 条真字幕，想要 2 条
    page_behavior_test.go:59: 每页 2 条时第 7 页的首条是 0，想要 13
    page_behavior_test.go:63: 每页 2 条时第 7 页的末条是 0，想要 13
    page_behavior_test.go:67: 每页 2 条时第 7 页有 0 条真字幕，想要 1 条
    page_behavior_test.go:63: 每页 3 条时第 1 页的末条是 1，想要 3
    page_behavior_test.go:67: 每页 3 条时第 1 页有 1 条真字幕，想要 3 条
    page_behavior_test.go:59: 每页 3 条时第 2 页的首条是 0，想要 4
    page_behavior_test.go:63: 每页 3 条时第 2 页的末条是 0，想要 6
    page_behavior_test.go:67: 每页 3 条时第 2 页有 0 条真字幕，想要 3 条
    page_behavior_test.go:59: 每页 3 条时第 3 页的首条是 0，想要 7
    page_behavior_test.go:63: 每页 3 条时第 3 页的末条是 0，想要 9
    page_behavior_test.go:67: 每页 3 条时第 3 页有 0 条真字幕，想要 3 条
    page_behavior_test.go:59: 每页 3 条时第 4 页的首条是 0，想要 10
    page_behavior_test.go:63: 每页 3 条时第 4 页的末条是 0，想要 12
    page_behavior_test.go:67: 每页 3 条时第 4 页有 0 条真字幕，想要 3 条
    page_behavior_test.go:59: 每页 3 条时第 5 页的首条是 0，想要 13
    page_behavior_test.go:63: 每页 3 条时第 5 页的末条是 0，想要 13
    page_behavior_test.go:67: 每页 3 条时第 5 页有 0 条真字幕，想要 1 条
    page_behavior_test.go:63: 每页 4 条时第 1 页的末条是 1，想要 4
    page_behavior_test.go:67: 每页 4 条时第 1 页有 1 条真字幕，想要 4 条
    page_behavior_test.go:59: 每页 4 条时第 2 页的首条是 0，想要 5
    page_behavior_test.go:63: 每页 4 条时第 2 页的末条是 0，想要 8
    page_behavior_test.go:67: 每页 4 条时第 2 页有 0 条真字幕，想要 4 条
    page_behavior_test.go:59: 每页 4 条时第 3 页的首条是 0，想要 9
    page_behavior_test.go:63: 每页 4 条时第 3 页的末条是 0，想要 12
    page_behavior_test.go:67: 每页 4 条时第 3 页有 0 条真字幕，想要 4 条
    page_behavior_test.go:59: 每页 4 条时第 4 页的首条是 0，想要 13
    page_behavior_test.go:63: 每页 4 条时第 4 页的末条是 0，想要 13
    page_behavior_test.go:67: 每页 4 条时第 4 页有 0 条真字幕，想要 1 条
    page_behavior_test.go:63: 每页 5 条时第 1 页的末条是 1，想要 5
    page_behavior_test.go:67: 每页 5 条时第 1 页有 1 条真字幕，想要 5 条
    page_behavior_test.go:59: 每页 5 条时第 2 页的首条是 0，想要 6
    page_behavior_test.go:63: 每页 5 条时第 2 页的末条是 0，想要 10
    page_behavior_test.go:67: 每页 5 条时第 2 页有 0 条真字幕，想要 5 条
    page_behavior_test.go:59: 每页 5 条时第 3 页的首条是 0，想要 11
    page_behavior_test.go:63: 每页 5 条时第 3 页的末条是 0，想要 13
    page_behavior_test.go:67: 每页 5 条时第 3 页有 0 条真字幕，想要 3 条
    page_behavior_test.go:63: 每页 6 条时第 1 页的末条是 1，想要 6
    page_behavior_test.go:67: 每页 6 条时第 1 页有 1 条真字幕，想要 6 条
    page_behavior_test.go:59: 每页 6 条时第 2 页的首条是 0，想要 7
    page_behavior_test.go:63: 每页 6 条时第 2 页的末条是 0，想要 12
    page_behavior_test.go:67: 每页 6 条时第 2 页有 0 条真字幕，想要 6 条
    page_behavior_test.go:59: 每页 6 条时第 3 页的首条是 0，想要 13
    page_behavior_test.go:63: 每页 6 条时第 3 页的末条是 0，想要 13
    page_behavior_test.go:67: 每页 6 条时第 3 页有 0 条真字幕，想要 1 条
    page_behavior_test.go:63: 每页 7 条时第 1 页的末条是 1，想要 7
    page_behavior_test.go:67: 每页 7 条时第 1 页有 1 条真字幕，想要 7 条
    page_behavior_test.go:59: 每页 7 条时第 2 页的首条是 0，想要 8
    page_behavior_test.go:63: 每页 7 条时第 2 页的末条是 0，想要 13
    page_behavior_test.go:67: 每页 7 条时第 2 页有 0 条真字幕，想要 6 条
    page_behavior_test.go:63: 每页 8 条时第 1 页的末条是 1，想要 8
    page_behavior_test.go:67: 每页 8 条时第 1 页有 1 条真字幕，想要 8 条
    page_behavior_test.go:59: 每页 8 条时第 2 页的首条是 0，想要 9
    page_behavior_test.go:63: 每页 8 条时第 2 页的末条是 0，想要 13
    page_behavior_test.go:67: 每页 8 条时第 2 页有 0 条真字幕，想要 5 条
    page_behavior_test.go:63: 每页 9 条时第 1 页的末条是 1，想要 9
    page_behavior_test.go:67: 每页 9 条时第 1 页有 1 条真字幕，想要 9 条
    page_behavior_test.go:59: 每页 9 条时第 2 页的首条是 0，想要 10
    page_behavior_test.go:63: 每页 9 条时第 2 页的末条是 0，想要 13
    page_behavior_test.go:67: 每页 9 条时第 2 页有 0 条真字幕，想要 4 条
    page_behavior_test.go:63: 每页 10 条时第 1 页的末条是 1，想要 10
    page_behavior_test.go:67: 每页 10 条时第 1 页有 1 条真字幕，想要 10 条
    page_behavior_test.go:59: 每页 10 条时第 2 页的首条是 0，想要 11
    page_behavior_test.go:63: 每页 10 条时第 2 页的末条是 0，想要 13
    page_behavior_test.go:67: 每页 10 条时第 2 页有 0 条真字幕，想要 3 条
    page_behavior_test.go:63: 每页 11 条时第 1 页的末条是 1，想要 11
    page_behavior_test.go:67: 每页 11 条时第 1 页有 1 条真字幕，想要 11 条
    page_behavior_test.go:59: 每页 11 条时第 2 页的首条是 0，想要 12
    page_behavior_test.go:63: 每页 11 条时第 2 页的末条是 0，想要 13
    page_behavior_test.go:67: 每页 11 条时第 2 页有 0 条真字幕，想要 2 条
    page_behavior_test.go:63: 每页 12 条时第 1 页的末条是 1，想要 12
    page_behavior_test.go:67: 每页 12 条时第 1 页有 1 条真字幕，想要 12 条
    page_behavior_test.go:59: 每页 12 条时第 2 页的首条是 0，想要 13
    page_behavior_test.go:63: 每页 12 条时第 2 页的末条是 0，想要 13
    page_behavior_test.go:67: 每页 12 条时第 2 页有 0 条真字幕，想要 1 条
    page_behavior_test.go:63: 每页 13 条时第 1 页的末条是 1，想要 13
    page_behavior_test.go:67: 每页 13 条时第 1 页有 1 条真字幕，想要 13 条
--- FAIL: TestPageFirstCueOfEveryPageIsTheRightCue (0.00s)
=== RUN   TestPageCoversTheWholeSheet
    page_behavior_test.go:86: 2 条按每页 1 条只覆盖了 1 条
    page_behavior_test.go:86: 2 条按每页 2 条只覆盖了 1 条
    page_behavior_test.go:86: 2 条按每页 3 条只覆盖了 1 条
    page_behavior_test.go:86: 5 条按每页 1 条只覆盖了 1 条
    page_behavior_test.go:86: 5 条按每页 2 条只覆盖了 1 条
    page_behavior_test.go:86: 5 条按每页 3 条只覆盖了 1 条
    page_behavior_test.go:86: 5 条按每页 4 条只覆盖了 1 条
    page_behavior_test.go:86: 5 条按每页 5 条只覆盖了 1 条
    page_behavior_test.go:86: 5 条按每页 6 条只覆盖了 1 条
    page_behavior_test.go:86: 12 条按每页 1 条只覆盖了 1 条
    page_behavior_test.go:86: 12 条按每页 2 条只覆盖了 1 条
    page_behavior_test.go:86: 12 条按每页 3 条只覆盖了 1 条
    page_behavior_test.go:86: 12 条按每页 4 条只覆盖了 1 条
    page_behavior_test.go:86: 12 条按每页 5 条只覆盖了 1 条
    page_behavior_test.go:86: 12 条按每页 6 条只覆盖了 1 条
    page_behavior_test.go:86: 12 条按每页 7 条只覆盖了 1 条
    page_behavior_test.go:86: 12 条按每页 8 条只覆盖了 1 条
    page_behavior_test.go:86: 12 条按每页 9 条只覆盖了 1 条
    page_behavior_test.go:86: 12 条按每页 10 条只覆盖了 1 条
    page_behavior_test.go:86: 12 条按每页 11 条只覆盖了 1 条
    page_behavior_test.go:86: 12 条按每页 12 条只覆盖了 1 条
    page_behavior_test.go:86: 12 条按每页 13 条只覆盖了 1 条
    page_behavior_test.go:86: 13 条按每页 1 条只覆盖了 1 条
    page_behavior_test.go:86: 13 条按每页 2 条只覆盖了 1 条
    page_behavior_test.go:86: 13 条按每页 3 条只覆盖了 1 条
    page_behavior_test.go:86: 13 条按每页 4 条只覆盖了 1 条
    page_behavior_test.go:86: 13 条按每页 5 条只覆盖了 1 条
    page_behavior_test.go:86: 13 条按每页 6 条只覆盖了 1 条
    page_behavior_test.go:86: 13 条按每页 7 条只覆盖了 1 条
    page_behavior_test.go:86: 13 条按每页 8 条只覆盖了 1 条
    page_behavior_test.go:86: 13 条按每页 9 条只覆盖了 1 条
    page_behavior_test.go:86: 13 条按每页 10 条只覆盖了 1 条
    page_behavior_test.go:86: 13 条按每页 11 条只覆盖了 1 条
    page_behavior_test.go:86: 13 条按每页 12 条只覆盖了 1 条
    page_behavior_test.go:86: 13 条按每页 13 条只覆盖了 1 条
    page_behavior_test.go:86: 13 条按每页 14 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 1 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 2 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 3 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 4 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 5 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 6 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 7 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 8 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 9 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 10 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 11 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 12 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 13 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 14 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 15 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 16 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 17 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 18 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 19 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 20 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 21 条只覆盖了 1 条
--- FAIL: TestPageCoversTheWholeSheet (0.00s)
=== RUN   TestPageLeavesTheSheetAlone
    page_behavior_test.go:113: 每页 1 条分完之后稿上第 1 位的序号变成了 0，本来是 2
    page_behavior_test.go:117: 每页 1 条分完之后稿上第 1 位的正文变成了 "（转第 2 页）"，本来是 "第 2 条"
    page_behavior_test.go:113: 每页 1 条分完之后稿上第 2 位的序号变成了 0，本来是 3
    page_behavior_test.go:117: 每页 1 条分完之后稿上第 2 位的正文变成了 "（转第 3 页）"，本来是 "第 3 条"
    page_behavior_test.go:113: 每页 1 条分完之后稿上第 3 位的序号变成了 0，本来是 4
    page_behavior_test.go:117: 每页 1 条分完之后稿上第 3 位的正文变成了 "（转第 4 页）"，本来是 "第 4 条"
    page_behavior_test.go:113: 每页 1 条分完之后稿上第 4 位的序号变成了 0，本来是 5
    page_behavior_test.go:117: 每页 1 条分完之后稿上第 4 位的正文变成了 "（转第 5 页）"，本来是 "第 5 条"
    page_behavior_test.go:113: 每页 1 条分完之后稿上第 5 位的序号变成了 0，本来是 6
    page_behavior_test.go:117: 每页 1 条分完之后稿上第 5 位的正文变成了 "（转第 6 页）"，本来是 "第 6 条"
    page_behavior_test.go:113: 每页 1 条分完之后稿上第 6 位的序号变成了 0，本来是 7
    page_behavior_test.go:117: 每页 1 条分完之后稿上第 6 位的正文变成了 "（转第 7 页）"，本来是 "第 7 条"
    page_behavior_test.go:113: 每页 1 条分完之后稿上第 7 位的序号变成了 0，本来是 8
    page_behavior_test.go:117: 每页 1 条分完之后稿上第 7 位的正文变成了 "（转第 8 页）"，本来是 "第 8 条"
    page_behavior_test.go:113: 每页 1 条分完之后稿上第 8 位的序号变成了 0，本来是 9
    page_behavior_test.go:117: 每页 1 条分完之后稿上第 8 位的正文变成了 "（转第 9 页）"，本来是 "第 9 条"
    page_behavior_test.go:113: 每页 1 条分完之后稿上第 9 位的序号变成了 0，本来是 10
    page_behavior_test.go:117: 每页 1 条分完之后稿上第 9 位的正文变成了 "（转第 10 页）"，本来是 "第 10 条"
    page_behavior_test.go:113: 每页 1 条分完之后稿上第 10 位的序号变成了 0，本来是 11
    page_behavior_test.go:117: 每页 1 条分完之后稿上第 10 位的正文变成了 "（转第 11 页）"，本来是 "第 11 条"
    page_behavior_test.go:113: 每页 1 条分完之后稿上第 11 位的序号变成了 0，本来是 12
    page_behavior_test.go:117: 每页 1 条分完之后稿上第 11 位的正文变成了 "（转第 12 页）"，本来是 "第 12 条"
    page_behavior_test.go:113: 每页 1 条分完之后稿上第 12 位的序号变成了 0，本来是 13
    page_behavior_test.go:117: 每页 1 条分完之后稿上第 12 位的正文变成了 "（转第 13 页）"，本来是 "第 13 条"
    page_behavior_test.go:113: 每页 2 条分完之后稿上第 1 位的序号变成了 0，本来是 2
    page_behavior_test.go:117: 每页 2 条分完之后稿上第 1 位的正文变成了 "（转第 2 页）"，本来是 "第 2 条"
    page_behavior_test.go:113: 每页 2 条分完之后稿上第 2 位的序号变成了 0，本来是 3
    page_behavior_test.go:117: 每页 2 条分完之后稿上第 2 位的正文变成了 "（转第 2 页）"，本来是 "第 3 条"
    page_behavior_test.go:113: 每页 2 条分完之后稿上第 3 位的序号变成了 0，本来是 4
    page_behavior_test.go:117: 每页 2 条分完之后稿上第 3 位的正文变成了 "（转第 4 页）"，本来是 "第 4 条"
    page_behavior_test.go:113: 每页 2 条分完之后稿上第 4 位的序号变成了 0，本来是 5
    page_behavior_test.go:117: 每页 2 条分完之后稿上第 4 位的正文变成了 "（转第 3 页）"，本来是 "第 5 条"
    page_behavior_test.go:113: 每页 2 条分完之后稿上第 5 位的序号变成了 0，本来是 6
    page_behavior_test.go:117: 每页 2 条分完之后稿上第 5 位的正文变成了 "（转第 6 页）"，本来是 "第 6 条"
    page_behavior_test.go:113: 每页 2 条分完之后稿上第 6 位的序号变成了 0，本来是 7
    page_behavior_test.go:117: 每页 2 条分完之后稿上第 6 位的正文变成了 "（转第 4 页）"，本来是 "第 7 条"
    page_behavior_test.go:113: 每页 2 条分完之后稿上第 7 位的序号变成了 0，本来是 8
    page_behavior_test.go:117: 每页 2 条分完之后稿上第 7 位的正文变成了 "（转第 8 页）"，本来是 "第 8 条"
    page_behavior_test.go:113: 每页 2 条分完之后稿上第 8 位的序号变成了 0，本来是 9
    page_behavior_test.go:117: 每页 2 条分完之后稿上第 8 位的正文变成了 "（转第 5 页）"，本来是 "第 9 条"
    page_behavior_test.go:113: 每页 2 条分完之后稿上第 9 位的序号变成了 0，本来是 10
    page_behavior_test.go:117: 每页 2 条分完之后稿上第 9 位的正文变成了 "（转第 10 页）"，本来是 "第 10 条"
    page_behavior_test.go:113: 每页 2 条分完之后稿上第 10 位的序号变成了 0，本来是 11
    page_behavior_test.go:117: 每页 2 条分完之后稿上第 10 位的正文变成了 "（转第 6 页）"，本来是 "第 11 条"
    page_behavior_test.go:113: 每页 2 条分完之后稿上第 11 位的序号变成了 0，本来是 12
    page_behavior_test.go:117: 每页 2 条分完之后稿上第 11 位的正文变成了 "（转第 12 页）"，本来是 "第 12 条"
    page_behavior_test.go:113: 每页 2 条分完之后稿上第 12 位的序号变成了 0，本来是 13
    page_behavior_test.go:117: 每页 2 条分完之后稿上第 12 位的正文变成了 "（转第 7 页）"，本来是 "第 13 条"
    page_behavior_test.go:113: 每页 3 条分完之后稿上第 1 位的序号变成了 0，本来是 2
    page_behavior_test.go:117: 每页 3 条分完之后稿上第 1 位的正文变成了 "（转第 2 页）"，本来是 "第 2 条"
    page_behavior_test.go:113: 每页 3 条分完之后稿上第 2 位的序号变成了 0，本来是 3
    page_behavior_test.go:117: 每页 3 条分完之后稿上第 2 位的正文变成了 "（转第 2 页）"，本来是 "第 3 条"
    page_behavior_test.go:113: 每页 3 条分完之后稿上第 3 位的序号变成了 0，本来是 4
    page_behavior_test.go:117: 每页 3 条分完之后稿上第 3 位的正文变成了 "（转第 2 页）"，本来是 "第 4 条"
    page_behavior_test.go:113: 每页 3 条分完之后稿上第 4 位的序号变成了 0，本来是 5
    page_behavior_test.go:117: 每页 3 条分完之后稿上第 4 位的正文变成了 "（转第 3 页）"，本来是 "第 5 条"
    page_behavior_test.go:113: 每页 3 条分完之后稿上第 5 位的序号变成了 0，本来是 6
    page_behavior_test.go:117: 每页 3 条分完之后稿上第 5 位的正文变成了 "（转第 6 页）"，本来是 "第 6 条"
    page_behavior_test.go:113: 每页 3 条分完之后稿上第 6 位的序号变成了 0，本来是 7
    page_behavior_test.go:117: 每页 3 条分完之后稿上第 6 位的正文变成了 "（转第 3 页）"，本来是 "第 7 条"
    page_behavior_test.go:113: 每页 3 条分完之后稿上第 7 位的序号变成了 0，本来是 8
    page_behavior_test.go:117: 每页 3 条分完之后稿上第 7 位的正文变成了 "（转第 8 页）"，本来是 "第 8 条"
    page_behavior_test.go:113: 每页 3 条分完之后稿上第 8 位的序号变成了 0，本来是 9
    page_behavior_test.go:117: 每页 3 条分完之后稿上第 8 位的正文变成了 "（转第 5 页）"，本来是 "第 9 条"
    page_behavior_test.go:113: 每页 3 条分完之后稿上第 9 位的序号变成了 0，本来是 10
    page_behavior_test.go:117: 每页 3 条分完之后稿上第 9 位的正文变成了 "（转第 4 页）"，本来是 "第 10 条"
    page_behavior_test.go:113: 每页 3 条分完之后稿上第 10 位的序号变成了 0，本来是 11
    page_behavior_test.go:117: 每页 3 条分完之后稿上第 10 位的正文变成了 "（转第 6 页）"，本来是 "第 11 条"
    page_behavior_test.go:113: 每页 3 条分完之后稿上第 11 位的序号变成了 0，本来是 12
    page_behavior_test.go:117: 每页 3 条分完之后稿上第 11 位的正文变成了 "（转第 12 页）"，本来是 "第 12 条"
    page_behavior_test.go:113: 每页 3 条分完之后稿上第 12 位的序号变成了 0，本来是 13
    page_behavior_test.go:117: 每页 3 条分完之后稿上第 12 位的正文变成了 "（转第 5 页）"，本来是 "第 13 条"
    page_behavior_test.go:113: 每页 4 条分完之后稿上第 1 位的序号变成了 0，本来是 2
    page_behavior_test.go:117: 每页 4 条分完之后稿上第 1 位的正文变成了 "（转第 2 页）"，本来是 "第 2 条"
    page_behavior_test.go:113: 每页 4 条分完之后稿上第 2 位的序号变成了 0，本来是 3
    page_behavior_test.go:117: 每页 4 条分完之后稿上第 2 位的正文变成了 "（转第 2 页）"，本来是 "第 3 条"
    page_behavior_test.go:113: 每页 4 条分完之后稿上第 3 位的序号变成了 0，本来是 4
    page_behavior_test.go:117: 每页 4 条分完之后稿上第 3 位的正文变成了 "（转第 2 页）"，本来是 "第 4 条"
    page_behavior_test.go:113: 每页 4 条分完之后稿上第 4 位的序号变成了 0，本来是 5
    page_behavior_test.go:117: 每页 4 条分完之后稿上第 4 位的正文变成了 "（转第 2 页）"，本来是 "第 5 条"
    page_behavior_test.go:113: 每页 4 条分完之后稿上第 5 位的序号变成了 0，本来是 6
    page_behavior_test.go:117: 每页 4 条分完之后稿上第 5 位的正文变成了 "（转第 6 页）"，本来是 "第 6 条"
    page_behavior_test.go:113: 每页 4 条分完之后稿上第 6 位的序号变成了 0，本来是 7
    page_behavior_test.go:117: 每页 4 条分完之后稿上第 6 位的正文变成了 "（转第 3 页）"，本来是 "第 7 条"
    page_behavior_test.go:113: 每页 4 条分完之后稿上第 7 位的序号变成了 0，本来是 8
    page_behavior_test.go:117: 每页 4 条分完之后稿上第 7 位的正文变成了 "（转第 8 页）"，本来是 "第 8 条"
    page_behavior_test.go:113: 每页 4 条分完之后稿上第 8 位的序号变成了 0，本来是 9
    page_behavior_test.go:117: 每页 4 条分完之后稿上第 8 位的正文变成了 "（转第 3 页）"，本来是 "第 9 条"
    page_behavior_test.go:113: 每页 4 条分完之后稿上第 9 位的序号变成了 0，本来是 10
    page_behavior_test.go:117: 每页 4 条分完之后稿上第 9 位的正文变成了 "（转第 4 页）"，本来是 "第 10 条"
    page_behavior_test.go:113: 每页 4 条分完之后稿上第 10 位的序号变成了 0，本来是 11
    page_behavior_test.go:117: 每页 4 条分完之后稿上第 10 位的正文变成了 "（转第 6 页）"，本来是 "第 11 条"
    page_behavior_test.go:113: 每页 4 条分完之后稿上第 11 位的序号变成了 0，本来是 12
    page_behavior_test.go:117: 每页 4 条分完之后稿上第 11 位的正文变成了 "（转第 12 页）"，本来是 "第 12 条"
    page_behavior_test.go:113: 每页 4 条分完之后稿上第 12 位的序号变成了 0，本来是 13
    page_behavior_test.go:117: 每页 4 条分完之后稿上第 12 位的正文变成了 "（转第 4 页）"，本来是 "第 13 条"
    page_behavior_test.go:113: 每页 5 条分完之后稿上第 1 位的序号变成了 0，本来是 2
    page_behavior_test.go:117: 每页 5 条分完之后稿上第 1 位的正文变成了 "（转第 2 页）"，本来是 "第 2 条"
    page_behavior_test.go:113: 每页 5 条分完之后稿上第 2 位的序号变成了 0，本来是 3
    page_behavior_test.go:117: 每页 5 条分完之后稿上第 2 位的正文变成了 "（转第 2 页）"，本来是 "第 3 条"
    page_behavior_test.go:113: 每页 5 条分完之后稿上第 3 位的序号变成了 0，本来是 4
    page_behavior_test.go:117: 每页 5 条分完之后稿上第 3 位的正文变成了 "（转第 2 页）"，本来是 "第 4 条"
    page_behavior_test.go:113: 每页 5 条分完之后稿上第 4 位的序号变成了 0，本来是 5
    page_behavior_test.go:117: 每页 5 条分完之后稿上第 4 位的正文变成了 "（转第 2 页）"，本来是 "第 5 条"
    page_behavior_test.go:113: 每页 5 条分完之后稿上第 5 位的序号变成了 0，本来是 6
    page_behavior_test.go:117: 每页 5 条分完之后稿上第 5 位的正文变成了 "（转第 2 页）"，本来是 "第 6 条"
    page_behavior_test.go:113: 每页 5 条分完之后稿上第 6 位的序号变成了 0，本来是 7
    page_behavior_test.go:117: 每页 5 条分完之后稿上第 6 位的正文变成了 "（转第 3 页）"，本来是 "第 7 条"
    page_behavior_test.go:113: 每页 5 条分完之后稿上第 7 位的序号变成了 0，本来是 8
    page_behavior_test.go:117: 每页 5 条分完之后稿上第 7 位的正文变成了 "（转第 8 页）"，本来是 "第 8 条"
    page_behavior_test.go:113: 每页 5 条分完之后稿上第 8 位的序号变成了 0，本来是 9
    page_behavior_test.go:117: 每页 5 条分完之后稿上第 8 位的正文变成了 "（转第 3 页）"，本来是 "第 9 条"
    page_behavior_test.go:113: 每页 5 条分完之后稿上第 9 位的序号变成了 0，本来是 10
    page_behavior_test.go:117: 每页 5 条分完之后稿上第 9 位的正文变成了 "（转第 4 页）"，本来是 "第 10 条"
    page_behavior_test.go:113: 每页 5 条分完之后稿上第 10 位的序号变成了 0，本来是 11
    page_behavior_test.go:117: 每页 5 条分完之后稿上第 10 位的正文变成了 "（转第 3 页）"，本来是 "第 11 条"
    page_behavior_test.go:113: 每页 5 条分完之后稿上第 11 位的序号变成了 0，本来是 12
    page_behavior_test.go:117: 每页 5 条分完之后稿上第 11 位的正文变成了 "（转第 12 页）"，本来是 "第 12 条"
    page_behavior_test.go:113: 每页 5 条分完之后稿上第 12 位的序号变成了 0，本来是 13
    page_behavior_test.go:117: 每页 5 条分完之后稿上第 12 位的正文变成了 "（转第 4 页）"，本来是 "第 13 条"
    page_behavior_test.go:113: 每页 6 条分完之后稿上第 1 位的序号变成了 0，本来是 2
    page_behavior_test.go:117: 每页 6 条分完之后稿上第 1 位的正文变成了 "（转第 2 页）"，本来是 "第 2 条"
    page_behavior_test.go:113: 每页 6 条分完之后稿上第 2 位的序号变成了 0，本来是 3
    page_behavior_test.go:117: 每页 6 条分完之后稿上第 2 位的正文变成了 "（转第 2 页）"，本来是 "第 3 条"
    page_behavior_test.go:113: 每页 6 条分完之后稿上第 3 位的序号变成了 0，本来是 4
    page_behavior_test.go:117: 每页 6 条分完之后稿上第 3 位的正文变成了 "（转第 2 页）"，本来是 "第 4 条"
    page_behavior_test.go:113: 每页 6 条分完之后稿上第 4 位的序号变成了 0，本来是 5
    page_behavior_test.go:117: 每页 6 条分完之后稿上第 4 位的正文变成了 "（转第 2 页）"，本来是 "第 5 条"
    page_behavior_test.go:113: 每页 6 条分完之后稿上第 5 位的序号变成了 0，本来是 6
    page_behavior_test.go:117: 每页 6 条分完之后稿上第 5 位的正文变成了 "（转第 2 页）"，本来是 "第 6 条"
    page_behavior_test.go:113: 每页 6 条分完之后稿上第 6 位的序号变成了 0，本来是 7
    page_behavior_test.go:117: 每页 6 条分完之后稿上第 6 位的正文变成了 "（转第 2 页）"，本来是 "第 7 条"
    page_behavior_test.go:113: 每页 6 条分完之后稿上第 7 位的序号变成了 0，本来是 8
    page_behavior_test.go:117: 每页 6 条分完之后稿上第 7 位的正文变成了 "（转第 8 页）"，本来是 "第 8 条"
    page_behavior_test.go:113: 每页 6 条分完之后稿上第 8 位的序号变成了 0，本来是 9
    page_behavior_test.go:117: 每页 6 条分完之后稿上第 8 位的正文变成了 "（转第 3 页）"，本来是 "第 9 条"
    page_behavior_test.go:113: 每页 6 条分完之后稿上第 9 位的序号变成了 0，本来是 10
    page_behavior_test.go:117: 每页 6 条分完之后稿上第 9 位的正文变成了 "（转第 4 页）"，本来是 "第 10 条"
    page_behavior_test.go:113: 每页 6 条分完之后稿上第 10 位的序号变成了 0，本来是 11
    page_behavior_test.go:117: 每页 6 条分完之后稿上第 10 位的正文变成了 "（转第 3 页）"，本来是 "第 11 条"
    page_behavior_test.go:113: 每页 6 条分完之后稿上第 11 位的序号变成了 0，本来是 12
    page_behavior_test.go:117: 每页 6 条分完之后稿上第 11 位的正文变成了 "（转第 12 页）"，本来是 "第 12 条"
    page_behavior_test.go:113: 每页 6 条分完之后稿上第 12 位的序号变成了 0，本来是 13
    page_behavior_test.go:117: 每页 6 条分完之后稿上第 12 位的正文变成了 "（转第 3 页）"，本来是 "第 13 条"
    page_behavior_test.go:113: 每页 7 条分完之后稿上第 1 位的序号变成了 0，本来是 2
    page_behavior_test.go:117: 每页 7 条分完之后稿上第 1 位的正文变成了 "（转第 2 页）"，本来是 "第 2 条"
    page_behavior_test.go:113: 每页 7 条分完之后稿上第 2 位的序号变成了 0，本来是 3
    page_behavior_test.go:117: 每页 7 条分完之后稿上第 2 位的正文变成了 "（转第 2 页）"，本来是 "第 3 条"
    page_behavior_test.go:113: 每页 7 条分完之后稿上第 3 位的序号变成了 0，本来是 4
    page_behavior_test.go:117: 每页 7 条分完之后稿上第 3 位的正文变成了 "（转第 2 页）"，本来是 "第 4 条"
    page_behavior_test.go:113: 每页 7 条分完之后稿上第 4 位的序号变成了 0，本来是 5
    page_behavior_test.go:117: 每页 7 条分完之后稿上第 4 位的正文变成了 "（转第 2 页）"，本来是 "第 5 条"
    page_behavior_test.go:113: 每页 7 条分完之后稿上第 5 位的序号变成了 0，本来是 6
    page_behavior_test.go:117: 每页 7 条分完之后稿上第 5 位的正文变成了 "（转第 2 页）"，本来是 "第 6 条"
    page_behavior_test.go:113: 每页 7 条分完之后稿上第 6 位的序号变成了 0，本来是 7
    page_behavior_test.go:117: 每页 7 条分完之后稿上第 6 位的正文变成了 "（转第 2 页）"，本来是 "第 7 条"
    page_behavior_test.go:113: 每页 7 条分完之后稿上第 7 位的序号变成了 0，本来是 8
    page_behavior_test.go:117: 每页 7 条分完之后稿上第 7 位的正文变成了 "（转第 2 页）"，本来是 "第 8 条"
    page_behavior_test.go:113: 每页 7 条分完之后稿上第 8 位的序号变成了 0，本来是 9
    page_behavior_test.go:117: 每页 7 条分完之后稿上第 8 位的正文变成了 "（转第 3 页）"，本来是 "第 9 条"
    page_behavior_test.go:113: 每页 7 条分完之后稿上第 9 位的序号变成了 0，本来是 10
    page_behavior_test.go:117: 每页 7 条分完之后稿上第 9 位的正文变成了 "（转第 4 页）"，本来是 "第 10 条"
    page_behavior_test.go:113: 每页 7 条分完之后稿上第 10 位的序号变成了 0，本来是 11
    page_behavior_test.go:117: 每页 7 条分完之后稿上第 10 位的正文变成了 "（转第 3 页）"，本来是 "第 11 条"
    page_behavior_test.go:113: 每页 7 条分完之后稿上第 11 位的序号变成了 0，本来是 12
    page_behavior_test.go:117: 每页 7 条分完之后稿上第 11 位的正文变成了 "（转第 12 页）"，本来是 "第 12 条"
    page_behavior_test.go:113: 每页 7 条分完之后稿上第 12 位的序号变成了 0，本来是 13
    page_behavior_test.go:117: 每页 7 条分完之后稿上第 12 位的正文变成了 "（转第 3 页）"，本来是 "第 13 条"
    page_behavior_test.go:113: 每页 8 条分完之后稿上第 1 位的序号变成了 0，本来是 2
    page_behavior_test.go:117: 每页 8 条分完之后稿上第 1 位的正文变成了 "（转第 2 页）"，本来是 "第 2 条"
    page_behavior_test.go:113: 每页 8 条分完之后稿上第 2 位的序号变成了 0，本来是 3
    page_behavior_test.go:117: 每页 8 条分完之后稿上第 2 位的正文变成了 "（转第 2 页）"，本来是 "第 3 条"
    page_behavior_test.go:113: 每页 8 条分完之后稿上第 3 位的序号变成了 0，本来是 4
    page_behavior_test.go:117: 每页 8 条分完之后稿上第 3 位的正文变成了 "（转第 2 页）"，本来是 "第 4 条"
    page_behavior_test.go:113: 每页 8 条分完之后稿上第 4 位的序号变成了 0，本来是 5
    page_behavior_test.go:117: 每页 8 条分完之后稿上第 4 位的正文变成了 "（转第 2 页）"，本来是 "第 5 条"
    page_behavior_test.go:113: 每页 8 条分完之后稿上第 5 位的序号变成了 0，本来是 6
    page_behavior_test.go:117: 每页 8 条分完之后稿上第 5 位的正文变成了 "（转第 2 页）"，本来是 "第 6 条"
    page_behavior_test.go:113: 每页 8 条分完之后稿上第 6 位的序号变成了 0，本来是 7
    page_behavior_test.go:117: 每页 8 条分完之后稿上第 6 位的正文变成了 "（转第 2 页）"，本来是 "第 7 条"
    page_behavior_test.go:113: 每页 8 条分完之后稿上第 7 位的序号变成了 0，本来是 8
    page_behavior_test.go:117: 每页 8 条分完之后稿上第 7 位的正文变成了 "（转第 2 页）"，本来是 "第 8 条"
    page_behavior_test.go:113: 每页 8 条分完之后稿上第 8 位的序号变成了 0，本来是 9
    page_behavior_test.go:117: 每页 8 条分完之后稿上第 8 位的正文变成了 "（转第 2 页）"，本来是 "第 9 条"
    page_behavior_test.go:113: 每页 8 条分完之后稿上第 9 位的序号变成了 0，本来是 10
    page_behavior_test.go:117: 每页 8 条分完之后稿上第 9 位的正文变成了 "（转第 4 页）"，本来是 "第 10 条"
    page_behavior_test.go:113: 每页 8 条分完之后稿上第 10 位的序号变成了 0，本来是 11
    page_behavior_test.go:117: 每页 8 条分完之后稿上第 10 位的正文变成了 "（转第 3 页）"，本来是 "第 11 条"
    page_behavior_test.go:113: 每页 8 条分完之后稿上第 11 位的序号变成了 0，本来是 12
    page_behavior_test.go:117: 每页 8 条分完之后稿上第 11 位的正文变成了 "（转第 12 页）"，本来是 "第 12 条"
    page_behavior_test.go:113: 每页 8 条分完之后稿上第 12 位的序号变成了 0，本来是 13
    page_behavior_test.go:117: 每页 8 条分完之后稿上第 12 位的正文变成了 "（转第 3 页）"，本来是 "第 13 条"
    page_behavior_test.go:113: 每页 9 条分完之后稿上第 1 位的序号变成了 0，本来是 2
    page_behavior_test.go:117: 每页 9 条分完之后稿上第 1 位的正文变成了 "（转第 2 页）"，本来是 "第 2 条"
    page_behavior_test.go:113: 每页 9 条分完之后稿上第 2 位的序号变成了 0，本来是 3
    page_behavior_test.go:117: 每页 9 条分完之后稿上第 2 位的正文变成了 "（转第 2 页）"，本来是 "第 3 条"
    page_behavior_test.go:113: 每页 9 条分完之后稿上第 3 位的序号变成了 0，本来是 4
    page_behavior_test.go:117: 每页 9 条分完之后稿上第 3 位的正文变成了 "（转第 2 页）"，本来是 "第 4 条"
    page_behavior_test.go:113: 每页 9 条分完之后稿上第 4 位的序号变成了 0，本来是 5
    page_behavior_test.go:117: 每页 9 条分完之后稿上第 4 位的正文变成了 "（转第 2 页）"，本来是 "第 5 条"
    page_behavior_test.go:113: 每页 9 条分完之后稿上第 5 位的序号变成了 0，本来是 6
    page_behavior_test.go:117: 每页 9 条分完之后稿上第 5 位的正文变成了 "（转第 2 页）"，本来是 "第 6 条"
    page_behavior_test.go:113: 每页 9 条分完之后稿上第 6 位的序号变成了 0，本来是 7
    page_behavior_test.go:117: 每页 9 条分完之后稿上第 6 位的正文变成了 "（转第 2 页）"，本来是 "第 7 条"
    page_behavior_test.go:113: 每页 9 条分完之后稿上第 7 位的序号变成了 0，本来是 8
    page_behavior_test.go:117: 每页 9 条分完之后稿上第 7 位的正文变成了 "（转第 2 页）"，本来是 "第 8 条"
    page_behavior_test.go:113: 每页 9 条分完之后稿上第 8 位的序号变成了 0，本来是 9
    page_behavior_test.go:117: 每页 9 条分完之后稿上第 8 位的正文变成了 "（转第 2 页）"，本来是 "第 9 条"
    page_behavior_test.go:113: 每页 9 条分完之后稿上第 9 位的序号变成了 0，本来是 10
    page_behavior_test.go:117: 每页 9 条分完之后稿上第 9 位的正文变成了 "（转第 2 页）"，本来是 "第 10 条"
    page_behavior_test.go:113: 每页 9 条分完之后稿上第 10 位的序号变成了 0，本来是 11
    page_behavior_test.go:117: 每页 9 条分完之后稿上第 10 位的正文变成了 "（转第 3 页）"，本来是 "第 11 条"
    page_behavior_test.go:113: 每页 9 条分完之后稿上第 11 位的序号变成了 0，本来是 12
    page_behavior_test.go:117: 每页 9 条分完之后稿上第 11 位的正文变成了 "（转第 12 页）"，本来是 "第 12 条"
    page_behavior_test.go:113: 每页 9 条分完之后稿上第 12 位的序号变成了 0，本来是 13
    page_behavior_test.go:117: 每页 9 条分完之后稿上第 12 位的正文变成了 "（转第 3 页）"，本来是 "第 13 条"
    page_behavior_test.go:113: 每页 10 条分完之后稿上第 1 位的序号变成了 0，本来是 2
    page_behavior_test.go:117: 每页 10 条分完之后稿上第 1 位的正文变成了 "（转第 2 页）"，本来是 "第 2 条"
    page_behavior_test.go:113: 每页 10 条分完之后稿上第 2 位的序号变成了 0，本来是 3
    page_behavior_test.go:117: 每页 10 条分完之后稿上第 2 位的正文变成了 "（转第 2 页）"，本来是 "第 3 条"
    page_behavior_test.go:113: 每页 10 条分完之后稿上第 3 位的序号变成了 0，本来是 4
    page_behavior_test.go:117: 每页 10 条分完之后稿上第 3 位的正文变成了 "（转第 2 页）"，本来是 "第 4 条"
    page_behavior_test.go:113: 每页 10 条分完之后稿上第 4 位的序号变成了 0，本来是 5
    page_behavior_test.go:117: 每页 10 条分完之后稿上第 4 位的正文变成了 "（转第 2 页）"，本来是 "第 5 条"
    page_behavior_test.go:113: 每页 10 条分完之后稿上第 5 位的序号变成了 0，本来是 6
    page_behavior_test.go:117: 每页 10 条分完之后稿上第 5 位的正文变成了 "（转第 2 页）"，本来是 "第 6 条"
    page_behavior_test.go:113: 每页 10 条分完之后稿上第 6 位的序号变成了 0，本来是 7
    page_behavior_test.go:117: 每页 10 条分完之后稿上第 6 位的正文变成了 "（转第 2 页）"，本来是 "第 7 条"
    page_behavior_test.go:113: 每页 10 条分完之后稿上第 7 位的序号变成了 0，本来是 8
    page_behavior_test.go:117: 每页 10 条分完之后稿上第 7 位的正文变成了 "（转第 2 页）"，本来是 "第 8 条"
    page_behavior_test.go:113: 每页 10 条分完之后稿上第 8 位的序号变成了 0，本来是 9
    page_behavior_test.go:117: 每页 10 条分完之后稿上第 8 位的正文变成了 "（转第 2 页）"，本来是 "第 9 条"
    page_behavior_test.go:113: 每页 10 条分完之后稿上第 9 位的序号变成了 0，本来是 10
    page_behavior_test.go:117: 每页 10 条分完之后稿上第 9 位的正文变成了 "（转第 2 页）"，本来是 "第 10 条"
    page_behavior_test.go:113: 每页 10 条分完之后稿上第 10 位的序号变成了 0，本来是 11
    page_behavior_test.go:117: 每页 10 条分完之后稿上第 10 位的正文变成了 "（转第 2 页）"，本来是 "第 11 条"
    page_behavior_test.go:113: 每页 10 条分完之后稿上第 11 位的序号变成了 0，本来是 12
    page_behavior_test.go:117: 每页 10 条分完之后稿上第 11 位的正文变成了 "（转第 12 页）"，本来是 "第 12 条"
    page_behavior_test.go:113: 每页 10 条分完之后稿上第 12 位的序号变成了 0，本来是 13
    page_behavior_test.go:117: 每页 10 条分完之后稿上第 12 位的正文变成了 "（转第 3 页）"，本来是 "第 13 条"
    page_behavior_test.go:113: 每页 11 条分完之后稿上第 1 位的序号变成了 0，本来是 2
    page_behavior_test.go:117: 每页 11 条分完之后稿上第 1 位的正文变成了 "（转第 2 页）"，本来是 "第 2 条"
    page_behavior_test.go:113: 每页 11 条分完之后稿上第 2 位的序号变成了 0，本来是 3
    page_behavior_test.go:117: 每页 11 条分完之后稿上第 2 位的正文变成了 "（转第 2 页）"，本来是 "第 3 条"
    page_behavior_test.go:113: 每页 11 条分完之后稿上第 3 位的序号变成了 0，本来是 4
    page_behavior_test.go:117: 每页 11 条分完之后稿上第 3 位的正文变成了 "（转第 2 页）"，本来是 "第 4 条"
    page_behavior_test.go:113: 每页 11 条分完之后稿上第 4 位的序号变成了 0，本来是 5
    page_behavior_test.go:117: 每页 11 条分完之后稿上第 4 位的正文变成了 "（转第 2 页）"，本来是 "第 5 条"
    page_behavior_test.go:113: 每页 11 条分完之后稿上第 5 位的序号变成了 0，本来是 6
    page_behavior_test.go:117: 每页 11 条分完之后稿上第 5 位的正文变成了 "（转第 2 页）"，本来是 "第 6 条"
    page_behavior_test.go:113: 每页 11 条分完之后稿上第 6 位的序号变成了 0，本来是 7
    page_behavior_test.go:117: 每页 11 条分完之后稿上第 6 位的正文变成了 "（转第 2 页）"，本来是 "第 7 条"
    page_behavior_test.go:113: 每页 11 条分完之后稿上第 7 位的序号变成了 0，本来是 8
    page_behavior_test.go:117: 每页 11 条分完之后稿上第 7 位的正文变成了 "（转第 2 页）"，本来是 "第 8 条"
    page_behavior_test.go:113: 每页 11 条分完之后稿上第 8 位的序号变成了 0，本来是 9
    page_behavior_test.go:117: 每页 11 条分完之后稿上第 8 位的正文变成了 "（转第 2 页）"，本来是 "第 9 条"
    page_behavior_test.go:113: 每页 11 条分完之后稿上第 9 位的序号变成了 0，本来是 10
    page_behavior_test.go:117: 每页 11 条分完之后稿上第 9 位的正文变成了 "（转第 2 页）"，本来是 "第 10 条"
    page_behavior_test.go:113: 每页 11 条分完之后稿上第 10 位的序号变成了 0，本来是 11
    page_behavior_test.go:117: 每页 11 条分完之后稿上第 10 位的正文变成了 "（转第 2 页）"，本来是 "第 11 条"
    page_behavior_test.go:113: 每页 11 条分完之后稿上第 11 位的序号变成了 0，本来是 12
    page_behavior_test.go:117: 每页 11 条分完之后稿上第 11 位的正文变成了 "（转第 2 页）"，本来是 "第 12 条"
    page_behavior_test.go:113: 每页 11 条分完之后稿上第 12 位的序号变成了 0，本来是 13
    page_behavior_test.go:117: 每页 11 条分完之后稿上第 12 位的正文变成了 "（转第 3 页）"，本来是 "第 13 条"
    page_behavior_test.go:113: 每页 12 条分完之后稿上第 1 位的序号变成了 0，本来是 2
    page_behavior_test.go:117: 每页 12 条分完之后稿上第 1 位的正文变成了 "（转第 2 页）"，本来是 "第 2 条"
    page_behavior_test.go:113: 每页 12 条分完之后稿上第 2 位的序号变成了 0，本来是 3
    page_behavior_test.go:117: 每页 12 条分完之后稿上第 2 位的正文变成了 "（转第 2 页）"，本来是 "第 3 条"
    page_behavior_test.go:113: 每页 12 条分完之后稿上第 3 位的序号变成了 0，本来是 4
    page_behavior_test.go:117: 每页 12 条分完之后稿上第 3 位的正文变成了 "（转第 2 页）"，本来是 "第 4 条"
    page_behavior_test.go:113: 每页 12 条分完之后稿上第 4 位的序号变成了 0，本来是 5
    page_behavior_test.go:117: 每页 12 条分完之后稿上第 4 位的正文变成了 "（转第 2 页）"，本来是 "第 5 条"
    page_behavior_test.go:113: 每页 12 条分完之后稿上第 5 位的序号变成了 0，本来是 6
    page_behavior_test.go:117: 每页 12 条分完之后稿上第 5 位的正文变成了 "（转第 2 页）"，本来是 "第 6 条"
    page_behavior_test.go:113: 每页 12 条分完之后稿上第 6 位的序号变成了 0，本来是 7
    page_behavior_test.go:117: 每页 12 条分完之后稿上第 6 位的正文变成了 "（转第 2 页）"，本来是 "第 7 条"
    page_behavior_test.go:113: 每页 12 条分完之后稿上第 7 位的序号变成了 0，本来是 8
    page_behavior_test.go:117: 每页 12 条分完之后稿上第 7 位的正文变成了 "（转第 2 页）"，本来是 "第 8 条"
    page_behavior_test.go:113: 每页 12 条分完之后稿上第 8 位的序号变成了 0，本来是 9
    page_behavior_test.go:117: 每页 12 条分完之后稿上第 8 位的正文变成了 "（转第 2 页）"，本来是 "第 9 条"
    page_behavior_test.go:113: 每页 12 条分完之后稿上第 9 位的序号变成了 0，本来是 10
    page_behavior_test.go:117: 每页 12 条分完之后稿上第 9 位的正文变成了 "（转第 2 页）"，本来是 "第 10 条"
    page_behavior_test.go:113: 每页 12 条分完之后稿上第 10 位的序号变成了 0，本来是 11
    page_behavior_test.go:117: 每页 12 条分完之后稿上第 10 位的正文变成了 "（转第 2 页）"，本来是 "第 11 条"
    page_behavior_test.go:113: 每页 12 条分完之后稿上第 11 位的序号变成了 0，本来是 12
    page_behavior_test.go:117: 每页 12 条分完之后稿上第 11 位的正文变成了 "（转第 2 页）"，本来是 "第 12 条"
    page_behavior_test.go:113: 每页 12 条分完之后稿上第 12 位的序号变成了 0，本来是 13
    page_behavior_test.go:117: 每页 12 条分完之后稿上第 12 位的正文变成了 "（转第 2 页）"，本来是 "第 13 条"
    page_behavior_test.go:113: 每页 13 条分完之后稿上第 1 位的序号变成了 0，本来是 2
    page_behavior_test.go:117: 每页 13 条分完之后稿上第 1 位的正文变成了 "（转第 2 页）"，本来是 "第 2 条"
    page_behavior_test.go:113: 每页 13 条分完之后稿上第 2 位的序号变成了 0，本来是 3
    page_behavior_test.go:117: 每页 13 条分完之后稿上第 2 位的正文变成了 "（转第 2 页）"，本来是 "第 3 条"
    page_behavior_test.go:113: 每页 13 条分完之后稿上第 3 位的序号变成了 0，本来是 4
    page_behavior_test.go:117: 每页 13 条分完之后稿上第 3 位的正文变成了 "（转第 2 页）"，本来是 "第 4 条"
    page_behavior_test.go:113: 每页 13 条分完之后稿上第 4 位的序号变成了 0，本来是 5
    page_behavior_test.go:117: 每页 13 条分完之后稿上第 4 位的正文变成了 "（转第 2 页）"，本来是 "第 5 条"
    page_behavior_test.go:113: 每页 13 条分完之后稿上第 5 位的序号变成了 0，本来是 6
    page_behavior_test.go:117: 每页 13 条分完之后稿上第 5 位的正文变成了 "（转第 2 页）"，本来是 "第 6 条"
    page_behavior_test.go:113: 每页 13 条分完之后稿上第 6 位的序号变成了 0，本来是 7
    page_behavior_test.go:117: 每页 13 条分完之后稿上第 6 位的正文变成了 "（转第 2 页）"，本来是 "第 7 条"
    page_behavior_test.go:113: 每页 13 条分完之后稿上第 7 位的序号变成了 0，本来是 8
    page_behavior_test.go:117: 每页 13 条分完之后稿上第 7 位的正文变成了 "（转第 2 页）"，本来是 "第 8 条"
    page_behavior_test.go:113: 每页 13 条分完之后稿上第 8 位的序号变成了 0，本来是 9
    page_behavior_test.go:117: 每页 13 条分完之后稿上第 8 位的正文变成了 "（转第 2 页）"，本来是 "第 9 条"
    page_behavior_test.go:113: 每页 13 条分完之后稿上第 9 位的序号变成了 0，本来是 10
    page_behavior_test.go:117: 每页 13 条分完之后稿上第 9 位的正文变成了 "（转第 2 页）"，本来是 "第 10 条"
    page_behavior_test.go:113: 每页 13 条分完之后稿上第 10 位的序号变成了 0，本来是 11
    page_behavior_test.go:117: 每页 13 条分完之后稿上第 10 位的正文变成了 "（转第 2 页）"，本来是 "第 11 条"
    page_behavior_test.go:113: 每页 13 条分完之后稿上第 11 位的序号变成了 0，本来是 12
    page_behavior_test.go:117: 每页 13 条分完之后稿上第 11 位的正文变成了 "（转第 2 页）"，本来是 "第 12 条"
    page_behavior_test.go:113: 每页 13 条分完之后稿上第 12 位的序号变成了 0，本来是 13
    page_behavior_test.go:117: 每页 13 条分完之后稿上第 12 位的正文变成了 "（转第 2 页）"，本来是 "第 13 条"
    page_behavior_test.go:113: 每页 14 条分完之后稿上第 1 位的序号变成了 0，本来是 2
    page_behavior_test.go:117: 每页 14 条分完之后稿上第 1 位的正文变成了 "（转第 2 页）"，本来是 "第 2 条"
    page_behavior_test.go:113: 每页 14 条分完之后稿上第 2 位的序号变成了 0，本来是 3
    page_behavior_test.go:117: 每页 14 条分完之后稿上第 2 位的正文变成了 "（转第 2 页）"，本来是 "第 3 条"
    page_behavior_test.go:113: 每页 14 条分完之后稿上第 3 位的序号变成了 0，本来是 4
    page_behavior_test.go:117: 每页 14 条分完之后稿上第 3 位的正文变成了 "（转第 2 页）"，本来是 "第 4 条"
    page_behavior_test.go:113: 每页 14 条分完之后稿上第 4 位的序号变成了 0，本来是 5
    page_behavior_test.go:117: 每页 14 条分完之后稿上第 4 位的正文变成了 "（转第 2 页）"，本来是 "第 5 条"
    page_behavior_test.go:113: 每页 14 条分完之后稿上第 5 位的序号变成了 0，本来是 6
    page_behavior_test.go:117: 每页 14 条分完之后稿上第 5 位的正文变成了 "（转第 2 页）"，本来是 "第 6 条"
    page_behavior_test.go:113: 每页 14 条分完之后稿上第 6 位的序号变成了 0，本来是 7
    page_behavior_test.go:117: 每页 14 条分完之后稿上第 6 位的正文变成了 "（转第 2 页）"，本来是 "第 7 条"
    page_behavior_test.go:113: 每页 14 条分完之后稿上第 7 位的序号变成了 0，本来是 8
    page_behavior_test.go:117: 每页 14 条分完之后稿上第 7 位的正文变成了 "（转第 2 页）"，本来是 "第 8 条"
    page_behavior_test.go:113: 每页 14 条分完之后稿上第 8 位的序号变成了 0，本来是 9
    page_behavior_test.go:117: 每页 14 条分完之后稿上第 8 位的正文变成了 "（转第 2 页）"，本来是 "第 9 条"
    page_behavior_test.go:113: 每页 14 条分完之后稿上第 9 位的序号变成了 0，本来是 10
    page_behavior_test.go:117: 每页 14 条分完之后稿上第 9 位的正文变成了 "（转第 2 页）"，本来是 "第 10 条"
    page_behavior_test.go:113: 每页 14 条分完之后稿上第 10 位的序号变成了 0，本来是 11
    page_behavior_test.go:117: 每页 14 条分完之后稿上第 10 位的正文变成了 "（转第 2 页）"，本来是 "第 11 条"
    page_behavior_test.go:113: 每页 14 条分完之后稿上第 11 位的序号变成了 0，本来是 12
    page_behavior_test.go:117: 每页 14 条分完之后稿上第 11 位的正文变成了 "（转第 2 页）"，本来是 "第 12 条"
    page_behavior_test.go:113: 每页 14 条分完之后稿上第 12 位的序号变成了 0，本来是 13
    page_behavior_test.go:117: 每页 14 条分完之后稿上第 12 位的正文变成了 "（转第 2 页）"，本来是 "第 13 条"
    page_behavior_test.go:113: 每页 15 条分完之后稿上第 1 位的序号变成了 0，本来是 2
    page_behavior_test.go:117: 每页 15 条分完之后稿上第 1 位的正文变成了 "（转第 2 页）"，本来是 "第 2 条"
    page_behavior_test.go:113: 每页 15 条分完之后稿上第 2 位的序号变成了 0，本来是 3
    page_behavior_test.go:117: 每页 15 条分完之后稿上第 2 位的正文变成了 "（转第 2 页）"，本来是 "第 3 条"
    page_behavior_test.go:113: 每页 15 条分完之后稿上第 3 位的序号变成了 0，本来是 4
    page_behavior_test.go:117: 每页 15 条分完之后稿上第 3 位的正文变成了 "（转第 2 页）"，本来是 "第 4 条"
    page_behavior_test.go:113: 每页 15 条分完之后稿上第 4 位的序号变成了 0，本来是 5
    page_behavior_test.go:117: 每页 15 条分完之后稿上第 4 位的正文变成了 "（转第 2 页）"，本来是 "第 5 条"
    page_behavior_test.go:113: 每页 15 条分完之后稿上第 5 位的序号变成了 0，本来是 6
    page_behavior_test.go:117: 每页 15 条分完之后稿上第 5 位的正文变成了 "（转第 2 页）"，本来是 "第 6 条"
    page_behavior_test.go:113: 每页 15 条分完之后稿上第 6 位的序号变成了 0，本来是 7
    page_behavior_test.go:117: 每页 15 条分完之后稿上第 6 位的正文变成了 "（转第 2 页）"，本来是 "第 7 条"
    page_behavior_test.go:113: 每页 15 条分完之后稿上第 7 位的序号变成了 0，本来是 8
    page_behavior_test.go:117: 每页 15 条分完之后稿上第 7 位的正文变成了 "（转第 2 页）"，本来是 "第 8 条"
    page_behavior_test.go:113: 每页 15 条分完之后稿上第 8 位的序号变成了 0，本来是 9
    page_behavior_test.go:117: 每页 15 条分完之后稿上第 8 位的正文变成了 "（转第 2 页）"，本来是 "第 9 条"
    page_behavior_test.go:113: 每页 15 条分完之后稿上第 9 位的序号变成了 0，本来是 10
    page_behavior_test.go:117: 每页 15 条分完之后稿上第 9 位的正文变成了 "（转第 2 页）"，本来是 "第 10 条"
    page_behavior_test.go:113: 每页 15 条分完之后稿上第 10 位的序号变成了 0，本来是 11
    page_behavior_test.go:117: 每页 15 条分完之后稿上第 10 位的正文变成了 "（转第 2 页）"，本来是 "第 11 条"
    page_behavior_test.go:113: 每页 15 条分完之后稿上第 11 位的序号变成了 0，本来是 12
    page_behavior_test.go:117: 每页 15 条分完之后稿上第 11 位的正文变成了 "（转第 2 页）"，本来是 "第 12 条"
    page_behavior_test.go:113: 每页 15 条分完之后稿上第 12 位的序号变成了 0，本来是 13
    page_behavior_test.go:117: 每页 15 条分完之后稿上第 12 位的正文变成了 "（转第 2 页）"，本来是 "第 13 条"
--- FAIL: TestPageLeavesTheSheetAlone (0.00s)
=== RUN   TestPageMarkerSitsOnlyAtTheEndOfAPage
    page_behavior_test.go:144: 每页 1 条时第 2 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:153: 每页 1 条时第 2 页有 2 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 1 条时第 3 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:153: 每页 1 条时第 3 页有 2 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 1 条时第 4 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:153: 每页 1 条时第 4 页有 2 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 1 条时第 5 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:153: 每页 1 条时第 5 页有 2 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 1 条时第 6 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:153: 每页 1 条时第 6 页有 2 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 1 条时第 7 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:153: 每页 1 条时第 7 页有 2 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 1 条时第 8 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:153: 每页 1 条时第 8 页有 2 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 1 条时第 9 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:153: 每页 1 条时第 9 页有 2 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 1 条时第 10 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:153: 每页 1 条时第 10 页有 2 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 1 条时第 11 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:153: 每页 1 条时第 11 页有 2 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 1 条时第 12 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:153: 每页 1 条时第 12 页有 2 个续页标记，想要 1 个
    page_behavior_test.go:153: 每页 1 条时第 13 页有 1 个续页标记，想要 0 个
    page_behavior_test.go:144: 每页 2 条时第 1 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:153: 每页 2 条时第 1 页有 2 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 2 条时第 2 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:144: 每页 2 条时第 2 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:153: 每页 2 条时第 2 页有 3 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 2 条时第 3 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:144: 每页 2 条时第 3 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:153: 每页 2 条时第 3 页有 3 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 2 条时第 4 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:144: 每页 2 条时第 4 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:153: 每页 2 条时第 4 页有 3 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 2 条时第 5 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:144: 每页 2 条时第 5 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:153: 每页 2 条时第 5 页有 3 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 2 条时第 6 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:144: 每页 2 条时第 6 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:153: 每页 2 条时第 6 页有 3 个续页标记，想要 1 个
    page_behavior_test.go:153: 每页 2 条时第 7 页有 1 个续页标记，想要 0 个
    page_behavior_test.go:144: 每页 3 条时第 1 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 3 条时第 1 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:153: 每页 3 条时第 1 页有 3 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 3 条时第 2 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:144: 每页 3 条时第 2 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 3 条时第 2 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:153: 每页 3 条时第 2 页有 4 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 3 条时第 3 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:144: 每页 3 条时第 3 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 3 条时第 3 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:153: 每页 3 条时第 3 页有 4 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 3 条时第 4 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:144: 每页 3 条时第 4 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 3 条时第 4 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:153: 每页 3 条时第 4 页有 4 个续页标记，想要 1 个
    page_behavior_test.go:153: 每页 3 条时第 5 页有 1 个续页标记，想要 0 个
    page_behavior_test.go:144: 每页 4 条时第 1 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 4 条时第 1 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:144: 每页 4 条时第 1 页的续页标记落在第 3 位，不在页尾
    page_behavior_test.go:153: 每页 4 条时第 1 页有 4 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 4 条时第 2 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:144: 每页 4 条时第 2 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 4 条时第 2 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:144: 每页 4 条时第 2 页的续页标记落在第 3 位，不在页尾
    page_behavior_test.go:153: 每页 4 条时第 2 页有 5 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 4 条时第 3 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:144: 每页 4 条时第 3 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 4 条时第 3 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:144: 每页 4 条时第 3 页的续页标记落在第 3 位，不在页尾
    page_behavior_test.go:153: 每页 4 条时第 3 页有 5 个续页标记，想要 1 个
    page_behavior_test.go:153: 每页 4 条时第 4 页有 1 个续页标记，想要 0 个
    page_behavior_test.go:144: 每页 5 条时第 1 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 5 条时第 1 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:144: 每页 5 条时第 1 页的续页标记落在第 3 位，不在页尾
    page_behavior_test.go:144: 每页 5 条时第 1 页的续页标记落在第 4 位，不在页尾
    page_behavior_test.go:153: 每页 5 条时第 1 页有 5 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 5 条时第 2 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:144: 每页 5 条时第 2 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 5 条时第 2 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:144: 每页 5 条时第 2 页的续页标记落在第 3 位，不在页尾
    page_behavior_test.go:144: 每页 5 条时第 2 页的续页标记落在第 4 位，不在页尾
    page_behavior_test.go:153: 每页 5 条时第 2 页有 6 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 5 条时第 3 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:144: 每页 5 条时第 3 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:153: 每页 5 条时第 3 页有 3 个续页标记，想要 0 个
    page_behavior_test.go:144: 每页 6 条时第 1 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 6 条时第 1 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:144: 每页 6 条时第 1 页的续页标记落在第 3 位，不在页尾
    page_behavior_test.go:144: 每页 6 条时第 1 页的续页标记落在第 4 位，不在页尾
    page_behavior_test.go:144: 每页 6 条时第 1 页的续页标记落在第 5 位，不在页尾
    page_behavior_test.go:153: 每页 6 条时第 1 页有 6 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 6 条时第 2 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:144: 每页 6 条时第 2 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 6 条时第 2 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:144: 每页 6 条时第 2 页的续页标记落在第 3 位，不在页尾
    page_behavior_test.go:144: 每页 6 条时第 2 页的续页标记落在第 4 位，不在页尾
    page_behavior_test.go:144: 每页 6 条时第 2 页的续页标记落在第 5 位，不在页尾
    page_behavior_test.go:153: 每页 6 条时第 2 页有 7 个续页标记，想要 1 个
    page_behavior_test.go:153: 每页 6 条时第 3 页有 1 个续页标记，想要 0 个
    page_behavior_test.go:144: 每页 7 条时第 1 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 7 条时第 1 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:144: 每页 7 条时第 1 页的续页标记落在第 3 位，不在页尾
    page_behavior_test.go:144: 每页 7 条时第 1 页的续页标记落在第 4 位，不在页尾
    page_behavior_test.go:144: 每页 7 条时第 1 页的续页标记落在第 5 位，不在页尾
    page_behavior_test.go:144: 每页 7 条时第 1 页的续页标记落在第 6 位，不在页尾
    page_behavior_test.go:153: 每页 7 条时第 1 页有 7 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 7 条时第 2 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:144: 每页 7 条时第 2 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 7 条时第 2 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:144: 每页 7 条时第 2 页的续页标记落在第 3 位，不在页尾
    page_behavior_test.go:144: 每页 7 条时第 2 页的续页标记落在第 4 位，不在页尾
    page_behavior_test.go:153: 每页 7 条时第 2 页有 6 个续页标记，想要 0 个
    page_behavior_test.go:144: 每页 8 条时第 1 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 8 条时第 1 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:144: 每页 8 条时第 1 页的续页标记落在第 3 位，不在页尾
    page_behavior_test.go:144: 每页 8 条时第 1 页的续页标记落在第 4 位，不在页尾
    page_behavior_test.go:144: 每页 8 条时第 1 页的续页标记落在第 5 位，不在页尾
    page_behavior_test.go:144: 每页 8 条时第 1 页的续页标记落在第 6 位，不在页尾
    page_behavior_test.go:144: 每页 8 条时第 1 页的续页标记落在第 7 位，不在页尾
    page_behavior_test.go:153: 每页 8 条时第 1 页有 8 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 8 条时第 2 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:144: 每页 8 条时第 2 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 8 条时第 2 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:144: 每页 8 条时第 2 页的续页标记落在第 3 位，不在页尾
    page_behavior_test.go:153: 每页 8 条时第 2 页有 5 个续页标记，想要 0 个
    page_behavior_test.go:144: 每页 9 条时第 1 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 9 条时第 1 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:144: 每页 9 条时第 1 页的续页标记落在第 3 位，不在页尾
    page_behavior_test.go:144: 每页 9 条时第 1 页的续页标记落在第 4 位，不在页尾
    page_behavior_test.go:144: 每页 9 条时第 1 页的续页标记落在第 5 位，不在页尾
    page_behavior_test.go:144: 每页 9 条时第 1 页的续页标记落在第 6 位，不在页尾
    page_behavior_test.go:144: 每页 9 条时第 1 页的续页标记落在第 7 位，不在页尾
    page_behavior_test.go:144: 每页 9 条时第 1 页的续页标记落在第 8 位，不在页尾
    page_behavior_test.go:153: 每页 9 条时第 1 页有 9 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 9 条时第 2 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:144: 每页 9 条时第 2 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 9 条时第 2 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:153: 每页 9 条时第 2 页有 4 个续页标记，想要 0 个
    page_behavior_test.go:144: 每页 10 条时第 1 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 10 条时第 1 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:144: 每页 10 条时第 1 页的续页标记落在第 3 位，不在页尾
    page_behavior_test.go:144: 每页 10 条时第 1 页的续页标记落在第 4 位，不在页尾
    page_behavior_test.go:144: 每页 10 条时第 1 页的续页标记落在第 5 位，不在页尾
    page_behavior_test.go:144: 每页 10 条时第 1 页的续页标记落在第 6 位，不在页尾
    page_behavior_test.go:144: 每页 10 条时第 1 页的续页标记落在第 7 位，不在页尾
    page_behavior_test.go:144: 每页 10 条时第 1 页的续页标记落在第 8 位，不在页尾
    page_behavior_test.go:144: 每页 10 条时第 1 页的续页标记落在第 9 位，不在页尾
    page_behavior_test.go:153: 每页 10 条时第 1 页有 10 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 10 条时第 2 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:144: 每页 10 条时第 2 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:153: 每页 10 条时第 2 页有 3 个续页标记，想要 0 个
    page_behavior_test.go:144: 每页 11 条时第 1 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 11 条时第 1 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:144: 每页 11 条时第 1 页的续页标记落在第 3 位，不在页尾
    page_behavior_test.go:144: 每页 11 条时第 1 页的续页标记落在第 4 位，不在页尾
    page_behavior_test.go:144: 每页 11 条时第 1 页的续页标记落在第 5 位，不在页尾
    page_behavior_test.go:144: 每页 11 条时第 1 页的续页标记落在第 6 位，不在页尾
    page_behavior_test.go:144: 每页 11 条时第 1 页的续页标记落在第 7 位，不在页尾
    page_behavior_test.go:144: 每页 11 条时第 1 页的续页标记落在第 8 位，不在页尾
    page_behavior_test.go:144: 每页 11 条时第 1 页的续页标记落在第 9 位，不在页尾
    page_behavior_test.go:144: 每页 11 条时第 1 页的续页标记落在第 10 位，不在页尾
    page_behavior_test.go:153: 每页 11 条时第 1 页有 11 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 11 条时第 2 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:153: 每页 11 条时第 2 页有 2 个续页标记，想要 0 个
    page_behavior_test.go:144: 每页 12 条时第 1 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 12 条时第 1 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:144: 每页 12 条时第 1 页的续页标记落在第 3 位，不在页尾
    page_behavior_test.go:144: 每页 12 条时第 1 页的续页标记落在第 4 位，不在页尾
    page_behavior_test.go:144: 每页 12 条时第 1 页的续页标记落在第 5 位，不在页尾
    page_behavior_test.go:144: 每页 12 条时第 1 页的续页标记落在第 6 位，不在页尾
    page_behavior_test.go:144: 每页 12 条时第 1 页的续页标记落在第 7 位，不在页尾
    page_behavior_test.go:144: 每页 12 条时第 1 页的续页标记落在第 8 位，不在页尾
    page_behavior_test.go:144: 每页 12 条时第 1 页的续页标记落在第 9 位，不在页尾
    page_behavior_test.go:144: 每页 12 条时第 1 页的续页标记落在第 10 位，不在页尾
    page_behavior_test.go:144: 每页 12 条时第 1 页的续页标记落在第 11 位，不在页尾
    page_behavior_test.go:153: 每页 12 条时第 1 页有 12 个续页标记，想要 1 个
    page_behavior_test.go:153: 每页 12 条时第 2 页有 1 个续页标记，想要 0 个
    page_behavior_test.go:144: 每页 13 条时第 1 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 13 条时第 1 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:144: 每页 13 条时第 1 页的续页标记落在第 3 位，不在页尾
    page_behavior_test.go:144: 每页 13 条时第 1 页的续页标记落在第 4 位，不在页尾
    page_behavior_test.go:144: 每页 13 条时第 1 页的续页标记落在第 5 位，不在页尾
    page_behavior_test.go:144: 每页 13 条时第 1 页的续页标记落在第 6 位，不在页尾
    page_behavior_test.go:144: 每页 13 条时第 1 页的续页标记落在第 7 位，不在页尾
    page_behavior_test.go:144: 每页 13 条时第 1 页的续页标记落在第 8 位，不在页尾
    page_behavior_test.go:144: 每页 13 条时第 1 页的续页标记落在第 9 位，不在页尾
    page_behavior_test.go:144: 每页 13 条时第 1 页的续页标记落在第 10 位，不在页尾
    page_behavior_test.go:144: 每页 13 条时第 1 页的续页标记落在第 11 位，不在页尾
    page_behavior_test.go:153: 每页 13 条时第 1 页有 12 个续页标记，想要 0 个
--- FAIL: TestPageMarkerSitsOnlyAtTheEndOfAPage (0.00s)
=== RUN   TestPageMarkerPointsAtTheNextPage
--- PASS: TestPageMarkerPointsAtTheNextPage (0.00s)
=== RUN   TestPageSheetsCarryTheSameCuesAsTheirPage
    page_behavior_test.go:213: 每页 1 条时分页稿一共带了 1 条真字幕，想要 13 条
    page_behavior_test.go:213: 每页 2 条时分页稿一共带了 1 条真字幕，想要 13 条
    page_behavior_test.go:213: 每页 3 条时分页稿一共带了 1 条真字幕，想要 13 条
    page_behavior_test.go:213: 每页 4 条时分页稿一共带了 1 条真字幕，想要 13 条
    page_behavior_test.go:213: 每页 5 条时分页稿一共带了 1 条真字幕，想要 13 条
    page_behavior_test.go:213: 每页 6 条时分页稿一共带了 1 条真字幕，想要 13 条
    page_behavior_test.go:213: 每页 7 条时分页稿一共带了 1 条真字幕，想要 13 条
    page_behavior_test.go:213: 每页 8 条时分页稿一共带了 1 条真字幕，想要 13 条
    page_behavior_test.go:213: 每页 9 条时分页稿一共带了 1 条真字幕，想要 13 条
    page_behavior_test.go:213: 每页 10 条时分页稿一共带了 1 条真字幕，想要 13 条
    page_behavior_test.go:213: 每页 11 条时分页稿一共带了 1 条真字幕，想要 13 条
    page_behavior_test.go:213: 每页 12 条时分页稿一共带了 1 条真字幕，想要 13 条
    page_behavior_test.go:213: 每页 13 条时分页稿一共带了 1 条真字幕，想要 13 条
--- FAIL: TestPageSheetsCarryTheSameCuesAsTheirPage (0.00s)
=== RUN   TestPagesCutsIntoTheRightNumberOfPages
--- PASS: TestPagesCutsIntoTheRightNumberOfPages (0.00s)
=== RUN   TestPagesNumbersPagesFromOne
--- PASS: TestPagesNumbersPagesFromOne (0.00s)
=== RUN   TestPagesMarksEveryPageButTheLast
--- PASS: TestPagesMarksEveryPageButTheLast (0.00s)
=== RUN   TestPagesRefusesABadSize
--- PASS: TestPagesRefusesABadSize (0.00s)
=== RUN   TestPagesRefusesAnEmptySheet
--- PASS: TestPagesRefusesAnEmptySheet (0.00s)
=== RUN   TestPageSpanAndLine
    split_test.go:142: 跨度是 "00:00:10,800 --> 00:00:13,800"，想要 "00:00:11,000 --> 00:00:13,800"
    split_test.go:145: 印出来是 "第 3 页 2 条 首条 12 末条 13 00:00:10,800 --> 00:00:13,800"，想要 "第 3 页 3 条 首条 11 末条 13 00:00:11,000 --> 00:00:13,800"
--- FAIL: TestPageSpanAndLine (0.00s)
FAIL
FAIL	zimu/internal/split	0.005s
FAIL

```

stderr：

```text
warning: internal/split/page_behavior_test.go has type 100755, expected 100644
warning: internal/split/page_behavior_test.go has type 100755, expected 100644

```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/split/ -run TestPage -count=1 -v
=== RUN   TestPageKeepsEveryCueOnExactlyOnePage
    page_behavior_test.go:34: 每页 1 条时第 2 条一页也没落上
    page_behavior_test.go:34: 每页 1 条时第 3 条一页也没落上
    page_behavior_test.go:34: 每页 1 条时第 4 条一页也没落上
    page_behavior_test.go:34: 每页 1 条时第 5 条一页也没落上
    page_behavior_test.go:34: 每页 1 条时第 6 条一页也没落上
    page_behavior_test.go:34: 每页 1 条时第 7 条一页也没落上
    page_behavior_test.go:34: 每页 1 条时第 8 条一页也没落上
    page_behavior_test.go:34: 每页 1 条时第 9 条一页也没落上
    page_behavior_test.go:34: 每页 1 条时第 10 条一页也没落上
    page_behavior_test.go:34: 每页 1 条时第 11 条一页也没落上
    page_behavior_test.go:34: 每页 1 条时第 12 条一页也没落上
    page_behavior_test.go:34: 每页 1 条时第 13 条一页也没落上
    page_behavior_test.go:34: 每页 2 条时第 2 条一页也没落上
    page_behavior_test.go:34: 每页 2 条时第 3 条一页也没落上
    page_behavior_test.go:34: 每页 2 条时第 4 条一页也没落上
    page_behavior_test.go:34: 每页 2 条时第 5 条一页也没落上
    page_behavior_test.go:34: 每页 2 条时第 6 条一页也没落上
    page_behavior_test.go:34: 每页 2 条时第 7 条一页也没落上
    page_behavior_test.go:34: 每页 2 条时第 8 条一页也没落上
    page_behavior_test.go:34: 每页 2 条时第 9 条一页也没落上
    page_behavior_test.go:34: 每页 2 条时第 10 条一页也没落上
    page_behavior_test.go:34: 每页 2 条时第 11 条一页也没落上
    page_behavior_test.go:34: 每页 2 条时第 12 条一页也没落上
    page_behavior_test.go:34: 每页 2 条时第 13 条一页也没落上
    page_behavior_test.go:34: 每页 3 条时第 2 条一页也没落上
    page_behavior_test.go:34: 每页 3 条时第 3 条一页也没落上
    page_behavior_test.go:34: 每页 3 条时第 4 条一页也没落上
    page_behavior_test.go:34: 每页 3 条时第 5 条一页也没落上
    page_behavior_test.go:34: 每页 3 条时第 6 条一页也没落上
    page_behavior_test.go:34: 每页 3 条时第 7 条一页也没落上
    page_behavior_test.go:34: 每页 3 条时第 8 条一页也没落上
    page_behavior_test.go:34: 每页 3 条时第 9 条一页也没落上
    page_behavior_test.go:34: 每页 3 条时第 10 条一页也没落上
    page_behavior_test.go:34: 每页 3 条时第 11 条一页也没落上
    page_behavior_test.go:34: 每页 3 条时第 12 条一页也没落上
    page_behavior_test.go:34: 每页 3 条时第 13 条一页也没落上
    page_behavior_test.go:34: 每页 4 条时第 2 条一页也没落上
    page_behavior_test.go:34: 每页 4 条时第 3 条一页也没落上
    page_behavior_test.go:34: 每页 4 条时第 4 条一页也没落上
    page_behavior_test.go:34: 每页 4 条时第 5 条一页也没落上
    page_behavior_test.go:34: 每页 4 条时第 6 条一页也没落上
    page_behavior_test.go:34: 每页 4 条时第 7 条一页也没落上
    page_behavior_test.go:34: 每页 4 条时第 8 条一页也没落上
    page_behavior_test.go:34: 每页 4 条时第 9 条一页也没落上
    page_behavior_test.go:34: 每页 4 条时第 10 条一页也没落上
    page_behavior_test.go:34: 每页 4 条时第 11 条一页也没落上
    page_behavior_test.go:34: 每页 4 条时第 12 条一页也没落上
    page_behavior_test.go:34: 每页 4 条时第 13 条一页也没落上
    page_behavior_test.go:34: 每页 5 条时第 2 条一页也没落上
    page_behavior_test.go:34: 每页 5 条时第 3 条一页也没落上
    page_behavior_test.go:34: 每页 5 条时第 4 条一页也没落上
    page_behavior_test.go:34: 每页 5 条时第 5 条一页也没落上
    page_behavior_test.go:34: 每页 5 条时第 6 条一页也没落上
    page_behavior_test.go:34: 每页 5 条时第 7 条一页也没落上
    page_behavior_test.go:34: 每页 5 条时第 8 条一页也没落上
    page_behavior_test.go:34: 每页 5 条时第 9 条一页也没落上
    page_behavior_test.go:34: 每页 5 条时第 10 条一页也没落上
    page_behavior_test.go:34: 每页 5 条时第 11 条一页也没落上
    page_behavior_test.go:34: 每页 5 条时第 12 条一页也没落上
    page_behavior_test.go:34: 每页 5 条时第 13 条一页也没落上
    page_behavior_test.go:34: 每页 6 条时第 2 条一页也没落上
    page_behavior_test.go:34: 每页 6 条时第 3 条一页也没落上
    page_behavior_test.go:34: 每页 6 条时第 4 条一页也没落上
    page_behavior_test.go:34: 每页 6 条时第 5 条一页也没落上
    page_behavior_test.go:34: 每页 6 条时第 6 条一页也没落上
    page_behavior_test.go:34: 每页 6 条时第 7 条一页也没落上
    page_behavior_test.go:34: 每页 6 条时第 8 条一页也没落上
    page_behavior_test.go:34: 每页 6 条时第 9 条一页也没落上
    page_behavior_test.go:34: 每页 6 条时第 10 条一页也没落上
    page_behavior_test.go:34: 每页 6 条时第 11 条一页也没落上
    page_behavior_test.go:34: 每页 6 条时第 12 条一页也没落上
    page_behavior_test.go:34: 每页 6 条时第 13 条一页也没落上
    page_behavior_test.go:34: 每页 7 条时第 2 条一页也没落上
    page_behavior_test.go:34: 每页 7 条时第 3 条一页也没落上
    page_behavior_test.go:34: 每页 7 条时第 4 条一页也没落上
    page_behavior_test.go:34: 每页 7 条时第 5 条一页也没落上
    page_behavior_test.go:34: 每页 7 条时第 6 条一页也没落上
    page_behavior_test.go:34: 每页 7 条时第 7 条一页也没落上
    page_behavior_test.go:34: 每页 7 条时第 8 条一页也没落上
    page_behavior_test.go:34: 每页 7 条时第 9 条一页也没落上
    page_behavior_test.go:34: 每页 7 条时第 10 条一页也没落上
    page_behavior_test.go:34: 每页 7 条时第 11 条一页也没落上
    page_behavior_test.go:34: 每页 7 条时第 12 条一页也没落上
    page_behavior_test.go:34: 每页 7 条时第 13 条一页也没落上
    page_behavior_test.go:34: 每页 8 条时第 2 条一页也没落上
    page_behavior_test.go:34: 每页 8 条时第 3 条一页也没落上
    page_behavior_test.go:34: 每页 8 条时第 4 条一页也没落上
    page_behavior_test.go:34: 每页 8 条时第 5 条一页也没落上
    page_behavior_test.go:34: 每页 8 条时第 6 条一页也没落上
    page_behavior_test.go:34: 每页 8 条时第 7 条一页也没落上
    page_behavior_test.go:34: 每页 8 条时第 8 条一页也没落上
    page_behavior_test.go:34: 每页 8 条时第 9 条一页也没落上
    page_behavior_test.go:34: 每页 8 条时第 10 条一页也没落上
    page_behavior_test.go:34: 每页 8 条时第 11 条一页也没落上
    page_behavior_test.go:34: 每页 8 条时第 12 条一页也没落上
    page_behavior_test.go:34: 每页 8 条时第 13 条一页也没落上
    page_behavior_test.go:34: 每页 9 条时第 2 条一页也没落上
    page_behavior_test.go:34: 每页 9 条时第 3 条一页也没落上
    page_behavior_test.go:34: 每页 9 条时第 4 条一页也没落上
    page_behavior_test.go:34: 每页 9 条时第 5 条一页也没落上
    page_behavior_test.go:34: 每页 9 条时第 6 条一页也没落上
    page_behavior_test.go:34: 每页 9 条时第 7 条一页也没落上
    page_behavior_test.go:34: 每页 9 条时第 8 条一页也没落上
    page_behavior_test.go:34: 每页 9 条时第 9 条一页也没落上
    page_behavior_test.go:34: 每页 9 条时第 10 条一页也没落上
    page_behavior_test.go:34: 每页 9 条时第 11 条一页也没落上
    page_behavior_test.go:34: 每页 9 条时第 12 条一页也没落上
    page_behavior_test.go:34: 每页 9 条时第 13 条一页也没落上
    page_behavior_test.go:34: 每页 10 条时第 2 条一页也没落上
    page_behavior_test.go:34: 每页 10 条时第 3 条一页也没落上
    page_behavior_test.go:34: 每页 10 条时第 4 条一页也没落上
    page_behavior_test.go:34: 每页 10 条时第 5 条一页也没落上
    page_behavior_test.go:34: 每页 10 条时第 6 条一页也没落上
    page_behavior_test.go:34: 每页 10 条时第 7 条一页也没落上
    page_behavior_test.go:34: 每页 10 条时第 8 条一页也没落上
    page_behavior_test.go:34: 每页 10 条时第 9 条一页也没落上
    page_behavior_test.go:34: 每页 10 条时第 10 条一页也没落上
    page_behavior_test.go:34: 每页 10 条时第 11 条一页也没落上
    page_behavior_test.go:34: 每页 10 条时第 12 条一页也没落上
    page_behavior_test.go:34: 每页 10 条时第 13 条一页也没落上
    page_behavior_test.go:34: 每页 11 条时第 2 条一页也没落上
    page_behavior_test.go:34: 每页 11 条时第 3 条一页也没落上
    page_behavior_test.go:34: 每页 11 条时第 4 条一页也没落上
    page_behavior_test.go:34: 每页 11 条时第 5 条一页也没落上
    page_behavior_test.go:34: 每页 11 条时第 6 条一页也没落上
    page_behavior_test.go:34: 每页 11 条时第 7 条一页也没落上
    page_behavior_test.go:34: 每页 11 条时第 8 条一页也没落上
    page_behavior_test.go:34: 每页 11 条时第 9 条一页也没落上
    page_behavior_test.go:34: 每页 11 条时第 10 条一页也没落上
    page_behavior_test.go:34: 每页 11 条时第 11 条一页也没落上
    page_behavior_test.go:34: 每页 11 条时第 12 条一页也没落上
    page_behavior_test.go:34: 每页 11 条时第 13 条一页也没落上
    page_behavior_test.go:34: 每页 12 条时第 2 条一页也没落上
    page_behavior_test.go:34: 每页 12 条时第 3 条一页也没落上
    page_behavior_test.go:34: 每页 12 条时第 4 条一页也没落上
    page_behavior_test.go:34: 每页 12 条时第 5 条一页也没落上
    page_behavior_test.go:34: 每页 12 条时第 6 条一页也没落上
    page_behavior_test.go:34: 每页 12 条时第 7 条一页也没落上
    page_behavior_test.go:34: 每页 12 条时第 8 条一页也没落上
    page_behavior_test.go:34: 每页 12 条时第 9 条一页也没落上
    page_behavior_test.go:34: 每页 12 条时第 10 条一页也没落上
    page_behavior_test.go:34: 每页 12 条时第 11 条一页也没落上
    page_behavior_test.go:34: 每页 12 条时第 12 条一页也没落上
    page_behavior_test.go:34: 每页 12 条时第 13 条一页也没落上
    page_behavior_test.go:34: 每页 13 条时第 2 条一页也没落上
    page_behavior_test.go:34: 每页 13 条时第 3 条一页也没落上
    page_behavior_test.go:34: 每页 13 条时第 4 条一页也没落上
    page_behavior_test.go:34: 每页 13 条时第 5 条一页也没落上
    page_behavior_test.go:34: 每页 13 条时第 6 条一页也没落上
    page_behavior_test.go:34: 每页 13 条时第 7 条一页也没落上
    page_behavior_test.go:34: 每页 13 条时第 8 条一页也没落上
    page_behavior_test.go:34: 每页 13 条时第 9 条一页也没落上
    page_behavior_test.go:34: 每页 13 条时第 10 条一页也没落上
    page_behavior_test.go:34: 每页 13 条时第 11 条一页也没落上
    page_behavior_test.go:34: 每页 13 条时第 12 条一页也没落上
    page_behavior_test.go:34: 每页 13 条时第 13 条一页也没落上
    page_behavior_test.go:34: 每页 14 条时第 2 条一页也没落上
    page_behavior_test.go:34: 每页 14 条时第 3 条一页也没落上
    page_behavior_test.go:34: 每页 14 条时第 4 条一页也没落上
    page_behavior_test.go:34: 每页 14 条时第 5 条一页也没落上
    page_behavior_test.go:34: 每页 14 条时第 6 条一页也没落上
    page_behavior_test.go:34: 每页 14 条时第 7 条一页也没落上
    page_behavior_test.go:34: 每页 14 条时第 8 条一页也没落上
    page_behavior_test.go:34: 每页 14 条时第 9 条一页也没落上
    page_behavior_test.go:34: 每页 14 条时第 10 条一页也没落上
    page_behavior_test.go:34: 每页 14 条时第 11 条一页也没落上
    page_behavior_test.go:34: 每页 14 条时第 12 条一页也没落上
    page_behavior_test.go:34: 每页 14 条时第 13 条一页也没落上
    page_behavior_test.go:34: 每页 15 条时第 2 条一页也没落上
    page_behavior_test.go:34: 每页 15 条时第 3 条一页也没落上
    page_behavior_test.go:34: 每页 15 条时第 4 条一页也没落上
    page_behavior_test.go:34: 每页 15 条时第 5 条一页也没落上
    page_behavior_test.go:34: 每页 15 条时第 6 条一页也没落上
    page_behavior_test.go:34: 每页 15 条时第 7 条一页也没落上
    page_behavior_test.go:34: 每页 15 条时第 8 条一页也没落上
    page_behavior_test.go:34: 每页 15 条时第 9 条一页也没落上
    page_behavior_test.go:34: 每页 15 条时第 10 条一页也没落上
    page_behavior_test.go:34: 每页 15 条时第 11 条一页也没落上
    page_behavior_test.go:34: 每页 15 条时第 12 条一页也没落上
    page_behavior_test.go:34: 每页 15 条时第 13 条一页也没落上
--- FAIL: TestPageKeepsEveryCueOnExactlyOnePage (0.01s)
=== RUN   TestPageFirstCueOfEveryPageIsTheRightCue
    page_behavior_test.go:59: 每页 1 条时第 2 页的首条是 0，想要 2
    page_behavior_test.go:63: 每页 1 条时第 2 页的末条是 0，想要 2
    page_behavior_test.go:67: 每页 1 条时第 2 页有 0 条真字幕，想要 1 条
    page_behavior_test.go:59: 每页 1 条时第 3 页的首条是 0，想要 3
    page_behavior_test.go:63: 每页 1 条时第 3 页的末条是 0，想要 3
    page_behavior_test.go:67: 每页 1 条时第 3 页有 0 条真字幕，想要 1 条
    page_behavior_test.go:59: 每页 1 条时第 4 页的首条是 0，想要 4
    page_behavior_test.go:63: 每页 1 条时第 4 页的末条是 0，想要 4
    page_behavior_test.go:67: 每页 1 条时第 4 页有 0 条真字幕，想要 1 条
    page_behavior_test.go:59: 每页 1 条时第 5 页的首条是 0，想要 5
    page_behavior_test.go:63: 每页 1 条时第 5 页的末条是 0，想要 5
    page_behavior_test.go:67: 每页 1 条时第 5 页有 0 条真字幕，想要 1 条
    page_behavior_test.go:59: 每页 1 条时第 6 页的首条是 0，想要 6
    page_behavior_test.go:63: 每页 1 条时第 6 页的末条是 0，想要 6
    page_behavior_test.go:67: 每页 1 条时第 6 页有 0 条真字幕，想要 1 条
    page_behavior_test.go:59: 每页 1 条时第 7 页的首条是 0，想要 7
    page_behavior_test.go:63: 每页 1 条时第 7 页的末条是 0，想要 7
    page_behavior_test.go:67: 每页 1 条时第 7 页有 0 条真字幕，想要 1 条
    page_behavior_test.go:59: 每页 1 条时第 8 页的首条是 0，想要 8
    page_behavior_test.go:63: 每页 1 条时第 8 页的末条是 0，想要 8
    page_behavior_test.go:67: 每页 1 条时第 8 页有 0 条真字幕，想要 1 条
    page_behavior_test.go:59: 每页 1 条时第 9 页的首条是 0，想要 9
    page_behavior_test.go:63: 每页 1 条时第 9 页的末条是 0，想要 9
    page_behavior_test.go:67: 每页 1 条时第 9 页有 0 条真字幕，想要 1 条
    page_behavior_test.go:59: 每页 1 条时第 10 页的首条是 0，想要 10
    page_behavior_test.go:63: 每页 1 条时第 10 页的末条是 0，想要 10
    page_behavior_test.go:67: 每页 1 条时第 10 页有 0 条真字幕，想要 1 条
    page_behavior_test.go:59: 每页 1 条时第 11 页的首条是 0，想要 11
    page_behavior_test.go:63: 每页 1 条时第 11 页的末条是 0，想要 11
    page_behavior_test.go:67: 每页 1 条时第 11 页有 0 条真字幕，想要 1 条
    page_behavior_test.go:59: 每页 1 条时第 12 页的首条是 0，想要 12
    page_behavior_test.go:63: 每页 1 条时第 12 页的末条是 0，想要 12
    page_behavior_test.go:67: 每页 1 条时第 12 页有 0 条真字幕，想要 1 条
    page_behavior_test.go:59: 每页 1 条时第 13 页的首条是 0，想要 13
    page_behavior_test.go:63: 每页 1 条时第 13 页的末条是 0，想要 13
    page_behavior_test.go:67: 每页 1 条时第 13 页有 0 条真字幕，想要 1 条
    page_behavior_test.go:63: 每页 2 条时第 1 页的末条是 1，想要 2
    page_behavior_test.go:67: 每页 2 条时第 1 页有 1 条真字幕，想要 2 条
    page_behavior_test.go:59: 每页 2 条时第 2 页的首条是 0，想要 3
    page_behavior_test.go:63: 每页 2 条时第 2 页的末条是 0，想要 4
    page_behavior_test.go:67: 每页 2 条时第 2 页有 0 条真字幕，想要 2 条
    page_behavior_test.go:59: 每页 2 条时第 3 页的首条是 0，想要 5
    page_behavior_test.go:63: 每页 2 条时第 3 页的末条是 0，想要 6
    page_behavior_test.go:67: 每页 2 条时第 3 页有 0 条真字幕，想要 2 条
    page_behavior_test.go:59: 每页 2 条时第 4 页的首条是 0，想要 7
    page_behavior_test.go:63: 每页 2 条时第 4 页的末条是 0，想要 8
    page_behavior_test.go:67: 每页 2 条时第 4 页有 0 条真字幕，想要 2 条
    page_behavior_test.go:59: 每页 2 条时第 5 页的首条是 0，想要 9
    page_behavior_test.go:63: 每页 2 条时第 5 页的末条是 0，想要 10
    page_behavior_test.go:67: 每页 2 条时第 5 页有 0 条真字幕，想要 2 条
    page_behavior_test.go:59: 每页 2 条时第 6 页的首条是 0，想要 11
    page_behavior_test.go:63: 每页 2 条时第 6 页的末条是 0，想要 12
    page_behavior_test.go:67: 每页 2 条时第 6 页有 0 条真字幕，想要 2 条
    page_behavior_test.go:59: 每页 2 条时第 7 页的首条是 0，想要 13
    page_behavior_test.go:63: 每页 2 条时第 7 页的末条是 0，想要 13
    page_behavior_test.go:67: 每页 2 条时第 7 页有 0 条真字幕，想要 1 条
    page_behavior_test.go:63: 每页 3 条时第 1 页的末条是 1，想要 3
    page_behavior_test.go:67: 每页 3 条时第 1 页有 1 条真字幕，想要 3 条
    page_behavior_test.go:59: 每页 3 条时第 2 页的首条是 0，想要 4
    page_behavior_test.go:63: 每页 3 条时第 2 页的末条是 0，想要 6
    page_behavior_test.go:67: 每页 3 条时第 2 页有 0 条真字幕，想要 3 条
    page_behavior_test.go:59: 每页 3 条时第 3 页的首条是 0，想要 7
    page_behavior_test.go:63: 每页 3 条时第 3 页的末条是 0，想要 9
    page_behavior_test.go:67: 每页 3 条时第 3 页有 0 条真字幕，想要 3 条
    page_behavior_test.go:59: 每页 3 条时第 4 页的首条是 0，想要 10
    page_behavior_test.go:63: 每页 3 条时第 4 页的末条是 0，想要 12
    page_behavior_test.go:67: 每页 3 条时第 4 页有 0 条真字幕，想要 3 条
    page_behavior_test.go:59: 每页 3 条时第 5 页的首条是 0，想要 13
    page_behavior_test.go:63: 每页 3 条时第 5 页的末条是 0，想要 13
    page_behavior_test.go:67: 每页 3 条时第 5 页有 0 条真字幕，想要 1 条
    page_behavior_test.go:63: 每页 4 条时第 1 页的末条是 1，想要 4
    page_behavior_test.go:67: 每页 4 条时第 1 页有 1 条真字幕，想要 4 条
    page_behavior_test.go:59: 每页 4 条时第 2 页的首条是 0，想要 5
    page_behavior_test.go:63: 每页 4 条时第 2 页的末条是 0，想要 8
    page_behavior_test.go:67: 每页 4 条时第 2 页有 0 条真字幕，想要 4 条
    page_behavior_test.go:59: 每页 4 条时第 3 页的首条是 0，想要 9
    page_behavior_test.go:63: 每页 4 条时第 3 页的末条是 0，想要 12
    page_behavior_test.go:67: 每页 4 条时第 3 页有 0 条真字幕，想要 4 条
    page_behavior_test.go:59: 每页 4 条时第 4 页的首条是 0，想要 13
    page_behavior_test.go:63: 每页 4 条时第 4 页的末条是 0，想要 13
    page_behavior_test.go:67: 每页 4 条时第 4 页有 0 条真字幕，想要 1 条
    page_behavior_test.go:63: 每页 5 条时第 1 页的末条是 1，想要 5
    page_behavior_test.go:67: 每页 5 条时第 1 页有 1 条真字幕，想要 5 条
    page_behavior_test.go:59: 每页 5 条时第 2 页的首条是 0，想要 6
    page_behavior_test.go:63: 每页 5 条时第 2 页的末条是 0，想要 10
    page_behavior_test.go:67: 每页 5 条时第 2 页有 0 条真字幕，想要 5 条
    page_behavior_test.go:59: 每页 5 条时第 3 页的首条是 0，想要 11
    page_behavior_test.go:63: 每页 5 条时第 3 页的末条是 0，想要 13
    page_behavior_test.go:67: 每页 5 条时第 3 页有 0 条真字幕，想要 3 条
    page_behavior_test.go:63: 每页 6 条时第 1 页的末条是 1，想要 6
    page_behavior_test.go:67: 每页 6 条时第 1 页有 1 条真字幕，想要 6 条
    page_behavior_test.go:59: 每页 6 条时第 2 页的首条是 0，想要 7
    page_behavior_test.go:63: 每页 6 条时第 2 页的末条是 0，想要 12
    page_behavior_test.go:67: 每页 6 条时第 2 页有 0 条真字幕，想要 6 条
    page_behavior_test.go:59: 每页 6 条时第 3 页的首条是 0，想要 13
    page_behavior_test.go:63: 每页 6 条时第 3 页的末条是 0，想要 13
    page_behavior_test.go:67: 每页 6 条时第 3 页有 0 条真字幕，想要 1 条
    page_behavior_test.go:63: 每页 7 条时第 1 页的末条是 1，想要 7
    page_behavior_test.go:67: 每页 7 条时第 1 页有 1 条真字幕，想要 7 条
    page_behavior_test.go:59: 每页 7 条时第 2 页的首条是 0，想要 8
    page_behavior_test.go:63: 每页 7 条时第 2 页的末条是 0，想要 13
    page_behavior_test.go:67: 每页 7 条时第 2 页有 0 条真字幕，想要 6 条
    page_behavior_test.go:63: 每页 8 条时第 1 页的末条是 1，想要 8
    page_behavior_test.go:67: 每页 8 条时第 1 页有 1 条真字幕，想要 8 条
    page_behavior_test.go:59: 每页 8 条时第 2 页的首条是 0，想要 9
    page_behavior_test.go:63: 每页 8 条时第 2 页的末条是 0，想要 13
    page_behavior_test.go:67: 每页 8 条时第 2 页有 0 条真字幕，想要 5 条
    page_behavior_test.go:63: 每页 9 条时第 1 页的末条是 1，想要 9
    page_behavior_test.go:67: 每页 9 条时第 1 页有 1 条真字幕，想要 9 条
    page_behavior_test.go:59: 每页 9 条时第 2 页的首条是 0，想要 10
    page_behavior_test.go:63: 每页 9 条时第 2 页的末条是 0，想要 13
    page_behavior_test.go:67: 每页 9 条时第 2 页有 0 条真字幕，想要 4 条
    page_behavior_test.go:63: 每页 10 条时第 1 页的末条是 1，想要 10
    page_behavior_test.go:67: 每页 10 条时第 1 页有 1 条真字幕，想要 10 条
    page_behavior_test.go:59: 每页 10 条时第 2 页的首条是 0，想要 11
    page_behavior_test.go:63: 每页 10 条时第 2 页的末条是 0，想要 13
    page_behavior_test.go:67: 每页 10 条时第 2 页有 0 条真字幕，想要 3 条
    page_behavior_test.go:63: 每页 11 条时第 1 页的末条是 1，想要 11
    page_behavior_test.go:67: 每页 11 条时第 1 页有 1 条真字幕，想要 11 条
    page_behavior_test.go:59: 每页 11 条时第 2 页的首条是 0，想要 12
    page_behavior_test.go:63: 每页 11 条时第 2 页的末条是 0，想要 13
    page_behavior_test.go:67: 每页 11 条时第 2 页有 0 条真字幕，想要 2 条
    page_behavior_test.go:63: 每页 12 条时第 1 页的末条是 1，想要 12
    page_behavior_test.go:67: 每页 12 条时第 1 页有 1 条真字幕，想要 12 条
    page_behavior_test.go:59: 每页 12 条时第 2 页的首条是 0，想要 13
    page_behavior_test.go:63: 每页 12 条时第 2 页的末条是 0，想要 13
    page_behavior_test.go:67: 每页 12 条时第 2 页有 0 条真字幕，想要 1 条
    page_behavior_test.go:63: 每页 13 条时第 1 页的末条是 1，想要 13
    page_behavior_test.go:67: 每页 13 条时第 1 页有 1 条真字幕，想要 13 条
--- FAIL: TestPageFirstCueOfEveryPageIsTheRightCue (0.02s)
=== RUN   TestPageCoversTheWholeSheet
    page_behavior_test.go:86: 2 条按每页 1 条只覆盖了 1 条
    page_behavior_test.go:86: 2 条按每页 2 条只覆盖了 1 条
    page_behavior_test.go:86: 2 条按每页 3 条只覆盖了 1 条
    page_behavior_test.go:86: 5 条按每页 1 条只覆盖了 1 条
    page_behavior_test.go:86: 5 条按每页 2 条只覆盖了 1 条
    page_behavior_test.go:86: 5 条按每页 3 条只覆盖了 1 条
    page_behavior_test.go:86: 5 条按每页 4 条只覆盖了 1 条
    page_behavior_test.go:86: 5 条按每页 5 条只覆盖了 1 条
    page_behavior_test.go:86: 5 条按每页 6 条只覆盖了 1 条
    page_behavior_test.go:86: 12 条按每页 1 条只覆盖了 1 条
    page_behavior_test.go:86: 12 条按每页 2 条只覆盖了 1 条
    page_behavior_test.go:86: 12 条按每页 3 条只覆盖了 1 条
    page_behavior_test.go:86: 12 条按每页 4 条只覆盖了 1 条
    page_behavior_test.go:86: 12 条按每页 5 条只覆盖了 1 条
    page_behavior_test.go:86: 12 条按每页 6 条只覆盖了 1 条
    page_behavior_test.go:86: 12 条按每页 7 条只覆盖了 1 条
    page_behavior_test.go:86: 12 条按每页 8 条只覆盖了 1 条
    page_behavior_test.go:86: 12 条按每页 9 条只覆盖了 1 条
    page_behavior_test.go:86: 12 条按每页 10 条只覆盖了 1 条
    page_behavior_test.go:86: 12 条按每页 11 条只覆盖了 1 条
    page_behavior_test.go:86: 12 条按每页 12 条只覆盖了 1 条
    page_behavior_test.go:86: 12 条按每页 13 条只覆盖了 1 条
    page_behavior_test.go:86: 13 条按每页 1 条只覆盖了 1 条
    page_behavior_test.go:86: 13 条按每页 2 条只覆盖了 1 条
    page_behavior_test.go:86: 13 条按每页 3 条只覆盖了 1 条
    page_behavior_test.go:86: 13 条按每页 4 条只覆盖了 1 条
    page_behavior_test.go:86: 13 条按每页 5 条只覆盖了 1 条
    page_behavior_test.go:86: 13 条按每页 6 条只覆盖了 1 条
    page_behavior_test.go:86: 13 条按每页 7 条只覆盖了 1 条
    page_behavior_test.go:86: 13 条按每页 8 条只覆盖了 1 条
    page_behavior_test.go:86: 13 条按每页 9 条只覆盖了 1 条
    page_behavior_test.go:86: 13 条按每页 10 条只覆盖了 1 条
    page_behavior_test.go:86: 13 条按每页 11 条只覆盖了 1 条
    page_behavior_test.go:86: 13 条按每页 12 条只覆盖了 1 条
    page_behavior_test.go:86: 13 条按每页 13 条只覆盖了 1 条
    page_behavior_test.go:86: 13 条按每页 14 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 1 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 2 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 3 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 4 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 5 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 6 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 7 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 8 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 9 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 10 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 11 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 12 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 13 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 14 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 15 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 16 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 17 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 18 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 19 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 20 条只覆盖了 1 条
    page_behavior_test.go:86: 20 条按每页 21 条只覆盖了 1 条
--- FAIL: TestPageCoversTheWholeSheet (0.00s)
=== RUN   TestPageLeavesTheSheetAlone
    page_behavior_test.go:113: 每页 1 条分完之后稿上第 1 位的序号变成了 0，本来是 2
    page_behavior_test.go:117: 每页 1 条分完之后稿上第 1 位的正文变成了 "（转第 2 页）"，本来是 "第 2 条"
    page_behavior_test.go:113: 每页 1 条分完之后稿上第 2 位的序号变成了 0，本来是 3
    page_behavior_test.go:117: 每页 1 条分完之后稿上第 2 位的正文变成了 "（转第 3 页）"，本来是 "第 3 条"
    page_behavior_test.go:113: 每页 1 条分完之后稿上第 3 位的序号变成了 0，本来是 4
    page_behavior_test.go:117: 每页 1 条分完之后稿上第 3 位的正文变成了 "（转第 4 页）"，本来是 "第 4 条"
    page_behavior_test.go:113: 每页 1 条分完之后稿上第 4 位的序号变成了 0，本来是 5
    page_behavior_test.go:117: 每页 1 条分完之后稿上第 4 位的正文变成了 "（转第 5 页）"，本来是 "第 5 条"
    page_behavior_test.go:113: 每页 1 条分完之后稿上第 5 位的序号变成了 0，本来是 6
    page_behavior_test.go:117: 每页 1 条分完之后稿上第 5 位的正文变成了 "（转第 6 页）"，本来是 "第 6 条"
    page_behavior_test.go:113: 每页 1 条分完之后稿上第 6 位的序号变成了 0，本来是 7
    page_behavior_test.go:117: 每页 1 条分完之后稿上第 6 位的正文变成了 "（转第 7 页）"，本来是 "第 7 条"
    page_behavior_test.go:113: 每页 1 条分完之后稿上第 7 位的序号变成了 0，本来是 8
    page_behavior_test.go:117: 每页 1 条分完之后稿上第 7 位的正文变成了 "（转第 8 页）"，本来是 "第 8 条"
    page_behavior_test.go:113: 每页 1 条分完之后稿上第 8 位的序号变成了 0，本来是 9
    page_behavior_test.go:117: 每页 1 条分完之后稿上第 8 位的正文变成了 "（转第 9 页）"，本来是 "第 9 条"
    page_behavior_test.go:113: 每页 1 条分完之后稿上第 9 位的序号变成了 0，本来是 10
    page_behavior_test.go:117: 每页 1 条分完之后稿上第 9 位的正文变成了 "（转第 10 页）"，本来是 "第 10 条"
    page_behavior_test.go:113: 每页 1 条分完之后稿上第 10 位的序号变成了 0，本来是 11
    page_behavior_test.go:117: 每页 1 条分完之后稿上第 10 位的正文变成了 "（转第 11 页）"，本来是 "第 11 条"
    page_behavior_test.go:113: 每页 1 条分完之后稿上第 11 位的序号变成了 0，本来是 12
    page_behavior_test.go:117: 每页 1 条分完之后稿上第 11 位的正文变成了 "（转第 12 页）"，本来是 "第 12 条"
    page_behavior_test.go:113: 每页 1 条分完之后稿上第 12 位的序号变成了 0，本来是 13
    page_behavior_test.go:117: 每页 1 条分完之后稿上第 12 位的正文变成了 "（转第 13 页）"，本来是 "第 13 条"
    page_behavior_test.go:113: 每页 2 条分完之后稿上第 1 位的序号变成了 0，本来是 2
    page_behavior_test.go:117: 每页 2 条分完之后稿上第 1 位的正文变成了 "（转第 2 页）"，本来是 "第 2 条"
    page_behavior_test.go:113: 每页 2 条分完之后稿上第 2 位的序号变成了 0，本来是 3
    page_behavior_test.go:117: 每页 2 条分完之后稿上第 2 位的正文变成了 "（转第 2 页）"，本来是 "第 3 条"
    page_behavior_test.go:113: 每页 2 条分完之后稿上第 3 位的序号变成了 0，本来是 4
    page_behavior_test.go:117: 每页 2 条分完之后稿上第 3 位的正文变成了 "（转第 4 页）"，本来是 "第 4 条"
    page_behavior_test.go:113: 每页 2 条分完之后稿上第 4 位的序号变成了 0，本来是 5
    page_behavior_test.go:117: 每页 2 条分完之后稿上第 4 位的正文变成了 "（转第 3 页）"，本来是 "第 5 条"
    page_behavior_test.go:113: 每页 2 条分完之后稿上第 5 位的序号变成了 0，本来是 6
    page_behavior_test.go:117: 每页 2 条分完之后稿上第 5 位的正文变成了 "（转第 6 页）"，本来是 "第 6 条"
    page_behavior_test.go:113: 每页 2 条分完之后稿上第 6 位的序号变成了 0，本来是 7
    page_behavior_test.go:117: 每页 2 条分完之后稿上第 6 位的正文变成了 "（转第 4 页）"，本来是 "第 7 条"
    page_behavior_test.go:113: 每页 2 条分完之后稿上第 7 位的序号变成了 0，本来是 8
    page_behavior_test.go:117: 每页 2 条分完之后稿上第 7 位的正文变成了 "（转第 8 页）"，本来是 "第 8 条"
    page_behavior_test.go:113: 每页 2 条分完之后稿上第 8 位的序号变成了 0，本来是 9
    page_behavior_test.go:117: 每页 2 条分完之后稿上第 8 位的正文变成了 "（转第 5 页）"，本来是 "第 9 条"
    page_behavior_test.go:113: 每页 2 条分完之后稿上第 9 位的序号变成了 0，本来是 10
    page_behavior_test.go:117: 每页 2 条分完之后稿上第 9 位的正文变成了 "（转第 10 页）"，本来是 "第 10 条"
    page_behavior_test.go:113: 每页 2 条分完之后稿上第 10 位的序号变成了 0，本来是 11
    page_behavior_test.go:117: 每页 2 条分完之后稿上第 10 位的正文变成了 "（转第 6 页）"，本来是 "第 11 条"
    page_behavior_test.go:113: 每页 2 条分完之后稿上第 11 位的序号变成了 0，本来是 12
    page_behavior_test.go:117: 每页 2 条分完之后稿上第 11 位的正文变成了 "（转第 12 页）"，本来是 "第 12 条"
    page_behavior_test.go:113: 每页 2 条分完之后稿上第 12 位的序号变成了 0，本来是 13
    page_behavior_test.go:117: 每页 2 条分完之后稿上第 12 位的正文变成了 "（转第 7 页）"，本来是 "第 13 条"
    page_behavior_test.go:113: 每页 3 条分完之后稿上第 1 位的序号变成了 0，本来是 2
    page_behavior_test.go:117: 每页 3 条分完之后稿上第 1 位的正文变成了 "（转第 2 页）"，本来是 "第 2 条"
    page_behavior_test.go:113: 每页 3 条分完之后稿上第 2 位的序号变成了 0，本来是 3
    page_behavior_test.go:117: 每页 3 条分完之后稿上第 2 位的正文变成了 "（转第 2 页）"，本来是 "第 3 条"
    page_behavior_test.go:113: 每页 3 条分完之后稿上第 3 位的序号变成了 0，本来是 4
    page_behavior_test.go:117: 每页 3 条分完之后稿上第 3 位的正文变成了 "（转第 2 页）"，本来是 "第 4 条"
    page_behavior_test.go:113: 每页 3 条分完之后稿上第 4 位的序号变成了 0，本来是 5
    page_behavior_test.go:117: 每页 3 条分完之后稿上第 4 位的正文变成了 "（转第 3 页）"，本来是 "第 5 条"
    page_behavior_test.go:113: 每页 3 条分完之后稿上第 5 位的序号变成了 0，本来是 6
    page_behavior_test.go:117: 每页 3 条分完之后稿上第 5 位的正文变成了 "（转第 6 页）"，本来是 "第 6 条"
    page_behavior_test.go:113: 每页 3 条分完之后稿上第 6 位的序号变成了 0，本来是 7
    page_behavior_test.go:117: 每页 3 条分完之后稿上第 6 位的正文变成了 "（转第 3 页）"，本来是 "第 7 条"
    page_behavior_test.go:113: 每页 3 条分完之后稿上第 7 位的序号变成了 0，本来是 8
    page_behavior_test.go:117: 每页 3 条分完之后稿上第 7 位的正文变成了 "（转第 8 页）"，本来是 "第 8 条"
    page_behavior_test.go:113: 每页 3 条分完之后稿上第 8 位的序号变成了 0，本来是 9
    page_behavior_test.go:117: 每页 3 条分完之后稿上第 8 位的正文变成了 "（转第 5 页）"，本来是 "第 9 条"
    page_behavior_test.go:113: 每页 3 条分完之后稿上第 9 位的序号变成了 0，本来是 10
    page_behavior_test.go:117: 每页 3 条分完之后稿上第 9 位的正文变成了 "（转第 4 页）"，本来是 "第 10 条"
    page_behavior_test.go:113: 每页 3 条分完之后稿上第 10 位的序号变成了 0，本来是 11
    page_behavior_test.go:117: 每页 3 条分完之后稿上第 10 位的正文变成了 "（转第 6 页）"，本来是 "第 11 条"
    page_behavior_test.go:113: 每页 3 条分完之后稿上第 11 位的序号变成了 0，本来是 12
    page_behavior_test.go:117: 每页 3 条分完之后稿上第 11 位的正文变成了 "（转第 12 页）"，本来是 "第 12 条"
    page_behavior_test.go:113: 每页 3 条分完之后稿上第 12 位的序号变成了 0，本来是 13
    page_behavior_test.go:117: 每页 3 条分完之后稿上第 12 位的正文变成了 "（转第 5 页）"，本来是 "第 13 条"
    page_behavior_test.go:113: 每页 4 条分完之后稿上第 1 位的序号变成了 0，本来是 2
    page_behavior_test.go:117: 每页 4 条分完之后稿上第 1 位的正文变成了 "（转第 2 页）"，本来是 "第 2 条"
    page_behavior_test.go:113: 每页 4 条分完之后稿上第 2 位的序号变成了 0，本来是 3
    page_behavior_test.go:117: 每页 4 条分完之后稿上第 2 位的正文变成了 "（转第 2 页）"，本来是 "第 3 条"
    page_behavior_test.go:113: 每页 4 条分完之后稿上第 3 位的序号变成了 0，本来是 4
    page_behavior_test.go:117: 每页 4 条分完之后稿上第 3 位的正文变成了 "（转第 2 页）"，本来是 "第 4 条"
    page_behavior_test.go:113: 每页 4 条分完之后稿上第 4 位的序号变成了 0，本来是 5
    page_behavior_test.go:117: 每页 4 条分完之后稿上第 4 位的正文变成了 "（转第 2 页）"，本来是 "第 5 条"
    page_behavior_test.go:113: 每页 4 条分完之后稿上第 5 位的序号变成了 0，本来是 6
    page_behavior_test.go:117: 每页 4 条分完之后稿上第 5 位的正文变成了 "（转第 6 页）"，本来是 "第 6 条"
    page_behavior_test.go:113: 每页 4 条分完之后稿上第 6 位的序号变成了 0，本来是 7
    page_behavior_test.go:117: 每页 4 条分完之后稿上第 6 位的正文变成了 "（转第 3 页）"，本来是 "第 7 条"
    page_behavior_test.go:113: 每页 4 条分完之后稿上第 7 位的序号变成了 0，本来是 8
    page_behavior_test.go:117: 每页 4 条分完之后稿上第 7 位的正文变成了 "（转第 8 页）"，本来是 "第 8 条"
    page_behavior_test.go:113: 每页 4 条分完之后稿上第 8 位的序号变成了 0，本来是 9
    page_behavior_test.go:117: 每页 4 条分完之后稿上第 8 位的正文变成了 "（转第 3 页）"，本来是 "第 9 条"
    page_behavior_test.go:113: 每页 4 条分完之后稿上第 9 位的序号变成了 0，本来是 10
    page_behavior_test.go:117: 每页 4 条分完之后稿上第 9 位的正文变成了 "（转第 4 页）"，本来是 "第 10 条"
    page_behavior_test.go:113: 每页 4 条分完之后稿上第 10 位的序号变成了 0，本来是 11
    page_behavior_test.go:117: 每页 4 条分完之后稿上第 10 位的正文变成了 "（转第 6 页）"，本来是 "第 11 条"
    page_behavior_test.go:113: 每页 4 条分完之后稿上第 11 位的序号变成了 0，本来是 12
    page_behavior_test.go:117: 每页 4 条分完之后稿上第 11 位的正文变成了 "（转第 12 页）"，本来是 "第 12 条"
    page_behavior_test.go:113: 每页 4 条分完之后稿上第 12 位的序号变成了 0，本来是 13
    page_behavior_test.go:117: 每页 4 条分完之后稿上第 12 位的正文变成了 "（转第 4 页）"，本来是 "第 13 条"
    page_behavior_test.go:113: 每页 5 条分完之后稿上第 1 位的序号变成了 0，本来是 2
    page_behavior_test.go:117: 每页 5 条分完之后稿上第 1 位的正文变成了 "（转第 2 页）"，本来是 "第 2 条"
    page_behavior_test.go:113: 每页 5 条分完之后稿上第 2 位的序号变成了 0，本来是 3
    page_behavior_test.go:117: 每页 5 条分完之后稿上第 2 位的正文变成了 "（转第 2 页）"，本来是 "第 3 条"
    page_behavior_test.go:113: 每页 5 条分完之后稿上第 3 位的序号变成了 0，本来是 4
    page_behavior_test.go:117: 每页 5 条分完之后稿上第 3 位的正文变成了 "（转第 2 页）"，本来是 "第 4 条"
    page_behavior_test.go:113: 每页 5 条分完之后稿上第 4 位的序号变成了 0，本来是 5
    page_behavior_test.go:117: 每页 5 条分完之后稿上第 4 位的正文变成了 "（转第 2 页）"，本来是 "第 5 条"
    page_behavior_test.go:113: 每页 5 条分完之后稿上第 5 位的序号变成了 0，本来是 6
    page_behavior_test.go:117: 每页 5 条分完之后稿上第 5 位的正文变成了 "（转第 2 页）"，本来是 "第 6 条"
    page_behavior_test.go:113: 每页 5 条分完之后稿上第 6 位的序号变成了 0，本来是 7
    page_behavior_test.go:117: 每页 5 条分完之后稿上第 6 位的正文变成了 "（转第 3 页）"，本来是 "第 7 条"
    page_behavior_test.go:113: 每页 5 条分完之后稿上第 7 位的序号变成了 0，本来是 8
    page_behavior_test.go:117: 每页 5 条分完之后稿上第 7 位的正文变成了 "（转第 8 页）"，本来是 "第 8 条"
    page_behavior_test.go:113: 每页 5 条分完之后稿上第 8 位的序号变成了 0，本来是 9
    page_behavior_test.go:117: 每页 5 条分完之后稿上第 8 位的正文变成了 "（转第 3 页）"，本来是 "第 9 条"
    page_behavior_test.go:113: 每页 5 条分完之后稿上第 9 位的序号变成了 0，本来是 10
    page_behavior_test.go:117: 每页 5 条分完之后稿上第 9 位的正文变成了 "（转第 4 页）"，本来是 "第 10 条"
    page_behavior_test.go:113: 每页 5 条分完之后稿上第 10 位的序号变成了 0，本来是 11
    page_behavior_test.go:117: 每页 5 条分完之后稿上第 10 位的正文变成了 "（转第 3 页）"，本来是 "第 11 条"
    page_behavior_test.go:113: 每页 5 条分完之后稿上第 11 位的序号变成了 0，本来是 12
    page_behavior_test.go:117: 每页 5 条分完之后稿上第 11 位的正文变成了 "（转第 12 页）"，本来是 "第 12 条"
    page_behavior_test.go:113: 每页 5 条分完之后稿上第 12 位的序号变成了 0，本来是 13
    page_behavior_test.go:117: 每页 5 条分完之后稿上第 12 位的正文变成了 "（转第 4 页）"，本来是 "第 13 条"
    page_behavior_test.go:113: 每页 6 条分完之后稿上第 1 位的序号变成了 0，本来是 2
    page_behavior_test.go:117: 每页 6 条分完之后稿上第 1 位的正文变成了 "（转第 2 页）"，本来是 "第 2 条"
    page_behavior_test.go:113: 每页 6 条分完之后稿上第 2 位的序号变成了 0，本来是 3
    page_behavior_test.go:117: 每页 6 条分完之后稿上第 2 位的正文变成了 "（转第 2 页）"，本来是 "第 3 条"
    page_behavior_test.go:113: 每页 6 条分完之后稿上第 3 位的序号变成了 0，本来是 4
    page_behavior_test.go:117: 每页 6 条分完之后稿上第 3 位的正文变成了 "（转第 2 页）"，本来是 "第 4 条"
    page_behavior_test.go:113: 每页 6 条分完之后稿上第 4 位的序号变成了 0，本来是 5
    page_behavior_test.go:117: 每页 6 条分完之后稿上第 4 位的正文变成了 "（转第 2 页）"，本来是 "第 5 条"
    page_behavior_test.go:113: 每页 6 条分完之后稿上第 5 位的序号变成了 0，本来是 6
    page_behavior_test.go:117: 每页 6 条分完之后稿上第 5 位的正文变成了 "（转第 2 页）"，本来是 "第 6 条"
    page_behavior_test.go:113: 每页 6 条分完之后稿上第 6 位的序号变成了 0，本来是 7
    page_behavior_test.go:117: 每页 6 条分完之后稿上第 6 位的正文变成了 "（转第 2 页）"，本来是 "第 7 条"
    page_behavior_test.go:113: 每页 6 条分完之后稿上第 7 位的序号变成了 0，本来是 8
    page_behavior_test.go:117: 每页 6 条分完之后稿上第 7 位的正文变成了 "（转第 8 页）"，本来是 "第 8 条"
    page_behavior_test.go:113: 每页 6 条分完之后稿上第 8 位的序号变成了 0，本来是 9
    page_behavior_test.go:117: 每页 6 条分完之后稿上第 8 位的正文变成了 "（转第 3 页）"，本来是 "第 9 条"
    page_behavior_test.go:113: 每页 6 条分完之后稿上第 9 位的序号变成了 0，本来是 10
    page_behavior_test.go:117: 每页 6 条分完之后稿上第 9 位的正文变成了 "（转第 4 页）"，本来是 "第 10 条"
    page_behavior_test.go:113: 每页 6 条分完之后稿上第 10 位的序号变成了 0，本来是 11
    page_behavior_test.go:117: 每页 6 条分完之后稿上第 10 位的正文变成了 "（转第 3 页）"，本来是 "第 11 条"
    page_behavior_test.go:113: 每页 6 条分完之后稿上第 11 位的序号变成了 0，本来是 12
    page_behavior_test.go:117: 每页 6 条分完之后稿上第 11 位的正文变成了 "（转第 12 页）"，本来是 "第 12 条"
    page_behavior_test.go:113: 每页 6 条分完之后稿上第 12 位的序号变成了 0，本来是 13
    page_behavior_test.go:117: 每页 6 条分完之后稿上第 12 位的正文变成了 "（转第 3 页）"，本来是 "第 13 条"
    page_behavior_test.go:113: 每页 7 条分完之后稿上第 1 位的序号变成了 0，本来是 2
    page_behavior_test.go:117: 每页 7 条分完之后稿上第 1 位的正文变成了 "（转第 2 页）"，本来是 "第 2 条"
    page_behavior_test.go:113: 每页 7 条分完之后稿上第 2 位的序号变成了 0，本来是 3
    page_behavior_test.go:117: 每页 7 条分完之后稿上第 2 位的正文变成了 "（转第 2 页）"，本来是 "第 3 条"
    page_behavior_test.go:113: 每页 7 条分完之后稿上第 3 位的序号变成了 0，本来是 4
    page_behavior_test.go:117: 每页 7 条分完之后稿上第 3 位的正文变成了 "（转第 2 页）"，本来是 "第 4 条"
    page_behavior_test.go:113: 每页 7 条分完之后稿上第 4 位的序号变成了 0，本来是 5
    page_behavior_test.go:117: 每页 7 条分完之后稿上第 4 位的正文变成了 "（转第 2 页）"，本来是 "第 5 条"
    page_behavior_test.go:113: 每页 7 条分完之后稿上第 5 位的序号变成了 0，本来是 6
    page_behavior_test.go:117: 每页 7 条分完之后稿上第 5 位的正文变成了 "（转第 2 页）"，本来是 "第 6 条"
    page_behavior_test.go:113: 每页 7 条分完之后稿上第 6 位的序号变成了 0，本来是 7
    page_behavior_test.go:117: 每页 7 条分完之后稿上第 6 位的正文变成了 "（转第 2 页）"，本来是 "第 7 条"
    page_behavior_test.go:113: 每页 7 条分完之后稿上第 7 位的序号变成了 0，本来是 8
    page_behavior_test.go:117: 每页 7 条分完之后稿上第 7 位的正文变成了 "（转第 2 页）"，本来是 "第 8 条"
    page_behavior_test.go:113: 每页 7 条分完之后稿上第 8 位的序号变成了 0，本来是 9
    page_behavior_test.go:117: 每页 7 条分完之后稿上第 8 位的正文变成了 "（转第 3 页）"，本来是 "第 9 条"
    page_behavior_test.go:113: 每页 7 条分完之后稿上第 9 位的序号变成了 0，本来是 10
    page_behavior_test.go:117: 每页 7 条分完之后稿上第 9 位的正文变成了 "（转第 4 页）"，本来是 "第 10 条"
    page_behavior_test.go:113: 每页 7 条分完之后稿上第 10 位的序号变成了 0，本来是 11
    page_behavior_test.go:117: 每页 7 条分完之后稿上第 10 位的正文变成了 "（转第 3 页）"，本来是 "第 11 条"
    page_behavior_test.go:113: 每页 7 条分完之后稿上第 11 位的序号变成了 0，本来是 12
    page_behavior_test.go:117: 每页 7 条分完之后稿上第 11 位的正文变成了 "（转第 12 页）"，本来是 "第 12 条"
    page_behavior_test.go:113: 每页 7 条分完之后稿上第 12 位的序号变成了 0，本来是 13
    page_behavior_test.go:117: 每页 7 条分完之后稿上第 12 位的正文变成了 "（转第 3 页）"，本来是 "第 13 条"
    page_behavior_test.go:113: 每页 8 条分完之后稿上第 1 位的序号变成了 0，本来是 2
    page_behavior_test.go:117: 每页 8 条分完之后稿上第 1 位的正文变成了 "（转第 2 页）"，本来是 "第 2 条"
    page_behavior_test.go:113: 每页 8 条分完之后稿上第 2 位的序号变成了 0，本来是 3
    page_behavior_test.go:117: 每页 8 条分完之后稿上第 2 位的正文变成了 "（转第 2 页）"，本来是 "第 3 条"
    page_behavior_test.go:113: 每页 8 条分完之后稿上第 3 位的序号变成了 0，本来是 4
    page_behavior_test.go:117: 每页 8 条分完之后稿上第 3 位的正文变成了 "（转第 2 页）"，本来是 "第 4 条"
    page_behavior_test.go:113: 每页 8 条分完之后稿上第 4 位的序号变成了 0，本来是 5
    page_behavior_test.go:117: 每页 8 条分完之后稿上第 4 位的正文变成了 "（转第 2 页）"，本来是 "第 5 条"
    page_behavior_test.go:113: 每页 8 条分完之后稿上第 5 位的序号变成了 0，本来是 6
    page_behavior_test.go:117: 每页 8 条分完之后稿上第 5 位的正文变成了 "（转第 2 页）"，本来是 "第 6 条"
    page_behavior_test.go:113: 每页 8 条分完之后稿上第 6 位的序号变成了 0，本来是 7
    page_behavior_test.go:117: 每页 8 条分完之后稿上第 6 位的正文变成了 "（转第 2 页）"，本来是 "第 7 条"
    page_behavior_test.go:113: 每页 8 条分完之后稿上第 7 位的序号变成了 0，本来是 8
    page_behavior_test.go:117: 每页 8 条分完之后稿上第 7 位的正文变成了 "（转第 2 页）"，本来是 "第 8 条"
    page_behavior_test.go:113: 每页 8 条分完之后稿上第 8 位的序号变成了 0，本来是 9
    page_behavior_test.go:117: 每页 8 条分完之后稿上第 8 位的正文变成了 "（转第 2 页）"，本来是 "第 9 条"
    page_behavior_test.go:113: 每页 8 条分完之后稿上第 9 位的序号变成了 0，本来是 10
    page_behavior_test.go:117: 每页 8 条分完之后稿上第 9 位的正文变成了 "（转第 4 页）"，本来是 "第 10 条"
    page_behavior_test.go:113: 每页 8 条分完之后稿上第 10 位的序号变成了 0，本来是 11
    page_behavior_test.go:117: 每页 8 条分完之后稿上第 10 位的正文变成了 "（转第 3 页）"，本来是 "第 11 条"
    page_behavior_test.go:113: 每页 8 条分完之后稿上第 11 位的序号变成了 0，本来是 12
    page_behavior_test.go:117: 每页 8 条分完之后稿上第 11 位的正文变成了 "（转第 12 页）"，本来是 "第 12 条"
    page_behavior_test.go:113: 每页 8 条分完之后稿上第 12 位的序号变成了 0，本来是 13
    page_behavior_test.go:117: 每页 8 条分完之后稿上第 12 位的正文变成了 "（转第 3 页）"，本来是 "第 13 条"
    page_behavior_test.go:113: 每页 9 条分完之后稿上第 1 位的序号变成了 0，本来是 2
    page_behavior_test.go:117: 每页 9 条分完之后稿上第 1 位的正文变成了 "（转第 2 页）"，本来是 "第 2 条"
    page_behavior_test.go:113: 每页 9 条分完之后稿上第 2 位的序号变成了 0，本来是 3
    page_behavior_test.go:117: 每页 9 条分完之后稿上第 2 位的正文变成了 "（转第 2 页）"，本来是 "第 3 条"
    page_behavior_test.go:113: 每页 9 条分完之后稿上第 3 位的序号变成了 0，本来是 4
    page_behavior_test.go:117: 每页 9 条分完之后稿上第 3 位的正文变成了 "（转第 2 页）"，本来是 "第 4 条"
    page_behavior_test.go:113: 每页 9 条分完之后稿上第 4 位的序号变成了 0，本来是 5
    page_behavior_test.go:117: 每页 9 条分完之后稿上第 4 位的正文变成了 "（转第 2 页）"，本来是 "第 5 条"
    page_behavior_test.go:113: 每页 9 条分完之后稿上第 5 位的序号变成了 0，本来是 6
    page_behavior_test.go:117: 每页 9 条分完之后稿上第 5 位的正文变成了 "（转第 2 页）"，本来是 "第 6 条"
    page_behavior_test.go:113: 每页 9 条分完之后稿上第 6 位的序号变成了 0，本来是 7
    page_behavior_test.go:117: 每页 9 条分完之后稿上第 6 位的正文变成了 "（转第 2 页）"，本来是 "第 7 条"
    page_behavior_test.go:113: 每页 9 条分完之后稿上第 7 位的序号变成了 0，本来是 8
    page_behavior_test.go:117: 每页 9 条分完之后稿上第 7 位的正文变成了 "（转第 2 页）"，本来是 "第 8 条"
    page_behavior_test.go:113: 每页 9 条分完之后稿上第 8 位的序号变成了 0，本来是 9
    page_behavior_test.go:117: 每页 9 条分完之后稿上第 8 位的正文变成了 "（转第 2 页）"，本来是 "第 9 条"
    page_behavior_test.go:113: 每页 9 条分完之后稿上第 9 位的序号变成了 0，本来是 10
    page_behavior_test.go:117: 每页 9 条分完之后稿上第 9 位的正文变成了 "（转第 2 页）"，本来是 "第 10 条"
    page_behavior_test.go:113: 每页 9 条分完之后稿上第 10 位的序号变成了 0，本来是 11
    page_behavior_test.go:117: 每页 9 条分完之后稿上第 10 位的正文变成了 "（转第 3 页）"，本来是 "第 11 条"
    page_behavior_test.go:113: 每页 9 条分完之后稿上第 11 位的序号变成了 0，本来是 12
    page_behavior_test.go:117: 每页 9 条分完之后稿上第 11 位的正文变成了 "（转第 12 页）"，本来是 "第 12 条"
    page_behavior_test.go:113: 每页 9 条分完之后稿上第 12 位的序号变成了 0，本来是 13
    page_behavior_test.go:117: 每页 9 条分完之后稿上第 12 位的正文变成了 "（转第 3 页）"，本来是 "第 13 条"
    page_behavior_test.go:113: 每页 10 条分完之后稿上第 1 位的序号变成了 0，本来是 2
    page_behavior_test.go:117: 每页 10 条分完之后稿上第 1 位的正文变成了 "（转第 2 页）"，本来是 "第 2 条"
    page_behavior_test.go:113: 每页 10 条分完之后稿上第 2 位的序号变成了 0，本来是 3
    page_behavior_test.go:117: 每页 10 条分完之后稿上第 2 位的正文变成了 "（转第 2 页）"，本来是 "第 3 条"
    page_behavior_test.go:113: 每页 10 条分完之后稿上第 3 位的序号变成了 0，本来是 4
    page_behavior_test.go:117: 每页 10 条分完之后稿上第 3 位的正文变成了 "（转第 2 页）"，本来是 "第 4 条"
    page_behavior_test.go:113: 每页 10 条分完之后稿上第 4 位的序号变成了 0，本来是 5
    page_behavior_test.go:117: 每页 10 条分完之后稿上第 4 位的正文变成了 "（转第 2 页）"，本来是 "第 5 条"
    page_behavior_test.go:113: 每页 10 条分完之后稿上第 5 位的序号变成了 0，本来是 6
    page_behavior_test.go:117: 每页 10 条分完之后稿上第 5 位的正文变成了 "（转第 2 页）"，本来是 "第 6 条"
    page_behavior_test.go:113: 每页 10 条分完之后稿上第 6 位的序号变成了 0，本来是 7
    page_behavior_test.go:117: 每页 10 条分完之后稿上第 6 位的正文变成了 "（转第 2 页）"，本来是 "第 7 条"
    page_behavior_test.go:113: 每页 10 条分完之后稿上第 7 位的序号变成了 0，本来是 8
    page_behavior_test.go:117: 每页 10 条分完之后稿上第 7 位的正文变成了 "（转第 2 页）"，本来是 "第 8 条"
    page_behavior_test.go:113: 每页 10 条分完之后稿上第 8 位的序号变成了 0，本来是 9
    page_behavior_test.go:117: 每页 10 条分完之后稿上第 8 位的正文变成了 "（转第 2 页）"，本来是 "第 9 条"
    page_behavior_test.go:113: 每页 10 条分完之后稿上第 9 位的序号变成了 0，本来是 10
    page_behavior_test.go:117: 每页 10 条分完之后稿上第 9 位的正文变成了 "（转第 2 页）"，本来是 "第 10 条"
    page_behavior_test.go:113: 每页 10 条分完之后稿上第 10 位的序号变成了 0，本来是 11
    page_behavior_test.go:117: 每页 10 条分完之后稿上第 10 位的正文变成了 "（转第 2 页）"，本来是 "第 11 条"
    page_behavior_test.go:113: 每页 10 条分完之后稿上第 11 位的序号变成了 0，本来是 12
    page_behavior_test.go:117: 每页 10 条分完之后稿上第 11 位的正文变成了 "（转第 12 页）"，本来是 "第 12 条"
    page_behavior_test.go:113: 每页 10 条分完之后稿上第 12 位的序号变成了 0，本来是 13
    page_behavior_test.go:117: 每页 10 条分完之后稿上第 12 位的正文变成了 "（转第 3 页）"，本来是 "第 13 条"
    page_behavior_test.go:113: 每页 11 条分完之后稿上第 1 位的序号变成了 0，本来是 2
    page_behavior_test.go:117: 每页 11 条分完之后稿上第 1 位的正文变成了 "（转第 2 页）"，本来是 "第 2 条"
    page_behavior_test.go:113: 每页 11 条分完之后稿上第 2 位的序号变成了 0，本来是 3
    page_behavior_test.go:117: 每页 11 条分完之后稿上第 2 位的正文变成了 "（转第 2 页）"，本来是 "第 3 条"
    page_behavior_test.go:113: 每页 11 条分完之后稿上第 3 位的序号变成了 0，本来是 4
    page_behavior_test.go:117: 每页 11 条分完之后稿上第 3 位的正文变成了 "（转第 2 页）"，本来是 "第 4 条"
    page_behavior_test.go:113: 每页 11 条分完之后稿上第 4 位的序号变成了 0，本来是 5
    page_behavior_test.go:117: 每页 11 条分完之后稿上第 4 位的正文变成了 "（转第 2 页）"，本来是 "第 5 条"
    page_behavior_test.go:113: 每页 11 条分完之后稿上第 5 位的序号变成了 0，本来是 6
    page_behavior_test.go:117: 每页 11 条分完之后稿上第 5 位的正文变成了 "（转第 2 页）"，本来是 "第 6 条"
    page_behavior_test.go:113: 每页 11 条分完之后稿上第 6 位的序号变成了 0，本来是 7
    page_behavior_test.go:117: 每页 11 条分完之后稿上第 6 位的正文变成了 "（转第 2 页）"，本来是 "第 7 条"
    page_behavior_test.go:113: 每页 11 条分完之后稿上第 7 位的序号变成了 0，本来是 8
    page_behavior_test.go:117: 每页 11 条分完之后稿上第 7 位的正文变成了 "（转第 2 页）"，本来是 "第 8 条"
    page_behavior_test.go:113: 每页 11 条分完之后稿上第 8 位的序号变成了 0，本来是 9
    page_behavior_test.go:117: 每页 11 条分完之后稿上第 8 位的正文变成了 "（转第 2 页）"，本来是 "第 9 条"
    page_behavior_test.go:113: 每页 11 条分完之后稿上第 9 位的序号变成了 0，本来是 10
    page_behavior_test.go:117: 每页 11 条分完之后稿上第 9 位的正文变成了 "（转第 2 页）"，本来是 "第 10 条"
    page_behavior_test.go:113: 每页 11 条分完之后稿上第 10 位的序号变成了 0，本来是 11
    page_behavior_test.go:117: 每页 11 条分完之后稿上第 10 位的正文变成了 "（转第 2 页）"，本来是 "第 11 条"
    page_behavior_test.go:113: 每页 11 条分完之后稿上第 11 位的序号变成了 0，本来是 12
    page_behavior_test.go:117: 每页 11 条分完之后稿上第 11 位的正文变成了 "（转第 2 页）"，本来是 "第 12 条"
    page_behavior_test.go:113: 每页 11 条分完之后稿上第 12 位的序号变成了 0，本来是 13
    page_behavior_test.go:117: 每页 11 条分完之后稿上第 12 位的正文变成了 "（转第 3 页）"，本来是 "第 13 条"
    page_behavior_test.go:113: 每页 12 条分完之后稿上第 1 位的序号变成了 0，本来是 2
    page_behavior_test.go:117: 每页 12 条分完之后稿上第 1 位的正文变成了 "（转第 2 页）"，本来是 "第 2 条"
    page_behavior_test.go:113: 每页 12 条分完之后稿上第 2 位的序号变成了 0，本来是 3
    page_behavior_test.go:117: 每页 12 条分完之后稿上第 2 位的正文变成了 "（转第 2 页）"，本来是 "第 3 条"
    page_behavior_test.go:113: 每页 12 条分完之后稿上第 3 位的序号变成了 0，本来是 4
    page_behavior_test.go:117: 每页 12 条分完之后稿上第 3 位的正文变成了 "（转第 2 页）"，本来是 "第 4 条"
    page_behavior_test.go:113: 每页 12 条分完之后稿上第 4 位的序号变成了 0，本来是 5
    page_behavior_test.go:117: 每页 12 条分完之后稿上第 4 位的正文变成了 "（转第 2 页）"，本来是 "第 5 条"
    page_behavior_test.go:113: 每页 12 条分完之后稿上第 5 位的序号变成了 0，本来是 6
    page_behavior_test.go:117: 每页 12 条分完之后稿上第 5 位的正文变成了 "（转第 2 页）"，本来是 "第 6 条"
    page_behavior_test.go:113: 每页 12 条分完之后稿上第 6 位的序号变成了 0，本来是 7
    page_behavior_test.go:117: 每页 12 条分完之后稿上第 6 位的正文变成了 "（转第 2 页）"，本来是 "第 7 条"
    page_behavior_test.go:113: 每页 12 条分完之后稿上第 7 位的序号变成了 0，本来是 8
    page_behavior_test.go:117: 每页 12 条分完之后稿上第 7 位的正文变成了 "（转第 2 页）"，本来是 "第 8 条"
    page_behavior_test.go:113: 每页 12 条分完之后稿上第 8 位的序号变成了 0，本来是 9
    page_behavior_test.go:117: 每页 12 条分完之后稿上第 8 位的正文变成了 "（转第 2 页）"，本来是 "第 9 条"
    page_behavior_test.go:113: 每页 12 条分完之后稿上第 9 位的序号变成了 0，本来是 10
    page_behavior_test.go:117: 每页 12 条分完之后稿上第 9 位的正文变成了 "（转第 2 页）"，本来是 "第 10 条"
    page_behavior_test.go:113: 每页 12 条分完之后稿上第 10 位的序号变成了 0，本来是 11
    page_behavior_test.go:117: 每页 12 条分完之后稿上第 10 位的正文变成了 "（转第 2 页）"，本来是 "第 11 条"
    page_behavior_test.go:113: 每页 12 条分完之后稿上第 11 位的序号变成了 0，本来是 12
    page_behavior_test.go:117: 每页 12 条分完之后稿上第 11 位的正文变成了 "（转第 2 页）"，本来是 "第 12 条"
    page_behavior_test.go:113: 每页 12 条分完之后稿上第 12 位的序号变成了 0，本来是 13
    page_behavior_test.go:117: 每页 12 条分完之后稿上第 12 位的正文变成了 "（转第 2 页）"，本来是 "第 13 条"
    page_behavior_test.go:113: 每页 13 条分完之后稿上第 1 位的序号变成了 0，本来是 2
    page_behavior_test.go:117: 每页 13 条分完之后稿上第 1 位的正文变成了 "（转第 2 页）"，本来是 "第 2 条"
    page_behavior_test.go:113: 每页 13 条分完之后稿上第 2 位的序号变成了 0，本来是 3
    page_behavior_test.go:117: 每页 13 条分完之后稿上第 2 位的正文变成了 "（转第 2 页）"，本来是 "第 3 条"
    page_behavior_test.go:113: 每页 13 条分完之后稿上第 3 位的序号变成了 0，本来是 4
    page_behavior_test.go:117: 每页 13 条分完之后稿上第 3 位的正文变成了 "（转第 2 页）"，本来是 "第 4 条"
    page_behavior_test.go:113: 每页 13 条分完之后稿上第 4 位的序号变成了 0，本来是 5
    page_behavior_test.go:117: 每页 13 条分完之后稿上第 4 位的正文变成了 "（转第 2 页）"，本来是 "第 5 条"
    page_behavior_test.go:113: 每页 13 条分完之后稿上第 5 位的序号变成了 0，本来是 6
    page_behavior_test.go:117: 每页 13 条分完之后稿上第 5 位的正文变成了 "（转第 2 页）"，本来是 "第 6 条"
    page_behavior_test.go:113: 每页 13 条分完之后稿上第 6 位的序号变成了 0，本来是 7
    page_behavior_test.go:117: 每页 13 条分完之后稿上第 6 位的正文变成了 "（转第 2 页）"，本来是 "第 7 条"
    page_behavior_test.go:113: 每页 13 条分完之后稿上第 7 位的序号变成了 0，本来是 8
    page_behavior_test.go:117: 每页 13 条分完之后稿上第 7 位的正文变成了 "（转第 2 页）"，本来是 "第 8 条"
    page_behavior_test.go:113: 每页 13 条分完之后稿上第 8 位的序号变成了 0，本来是 9
    page_behavior_test.go:117: 每页 13 条分完之后稿上第 8 位的正文变成了 "（转第 2 页）"，本来是 "第 9 条"
    page_behavior_test.go:113: 每页 13 条分完之后稿上第 9 位的序号变成了 0，本来是 10
    page_behavior_test.go:117: 每页 13 条分完之后稿上第 9 位的正文变成了 "（转第 2 页）"，本来是 "第 10 条"
    page_behavior_test.go:113: 每页 13 条分完之后稿上第 10 位的序号变成了 0，本来是 11
    page_behavior_test.go:117: 每页 13 条分完之后稿上第 10 位的正文变成了 "（转第 2 页）"，本来是 "第 11 条"
    page_behavior_test.go:113: 每页 13 条分完之后稿上第 11 位的序号变成了 0，本来是 12
    page_behavior_test.go:117: 每页 13 条分完之后稿上第 11 位的正文变成了 "（转第 2 页）"，本来是 "第 12 条"
    page_behavior_test.go:113: 每页 13 条分完之后稿上第 12 位的序号变成了 0，本来是 13
    page_behavior_test.go:117: 每页 13 条分完之后稿上第 12 位的正文变成了 "（转第 2 页）"，本来是 "第 13 条"
    page_behavior_test.go:113: 每页 14 条分完之后稿上第 1 位的序号变成了 0，本来是 2
    page_behavior_test.go:117: 每页 14 条分完之后稿上第 1 位的正文变成了 "（转第 2 页）"，本来是 "第 2 条"
    page_behavior_test.go:113: 每页 14 条分完之后稿上第 2 位的序号变成了 0，本来是 3
    page_behavior_test.go:117: 每页 14 条分完之后稿上第 2 位的正文变成了 "（转第 2 页）"，本来是 "第 3 条"
    page_behavior_test.go:113: 每页 14 条分完之后稿上第 3 位的序号变成了 0，本来是 4
    page_behavior_test.go:117: 每页 14 条分完之后稿上第 3 位的正文变成了 "（转第 2 页）"，本来是 "第 4 条"
    page_behavior_test.go:113: 每页 14 条分完之后稿上第 4 位的序号变成了 0，本来是 5
    page_behavior_test.go:117: 每页 14 条分完之后稿上第 4 位的正文变成了 "（转第 2 页）"，本来是 "第 5 条"
    page_behavior_test.go:113: 每页 14 条分完之后稿上第 5 位的序号变成了 0，本来是 6
    page_behavior_test.go:117: 每页 14 条分完之后稿上第 5 位的正文变成了 "（转第 2 页）"，本来是 "第 6 条"
    page_behavior_test.go:113: 每页 14 条分完之后稿上第 6 位的序号变成了 0，本来是 7
    page_behavior_test.go:117: 每页 14 条分完之后稿上第 6 位的正文变成了 "（转第 2 页）"，本来是 "第 7 条"
    page_behavior_test.go:113: 每页 14 条分完之后稿上第 7 位的序号变成了 0，本来是 8
    page_behavior_test.go:117: 每页 14 条分完之后稿上第 7 位的正文变成了 "（转第 2 页）"，本来是 "第 8 条"
    page_behavior_test.go:113: 每页 14 条分完之后稿上第 8 位的序号变成了 0，本来是 9
    page_behavior_test.go:117: 每页 14 条分完之后稿上第 8 位的正文变成了 "（转第 2 页）"，本来是 "第 9 条"
    page_behavior_test.go:113: 每页 14 条分完之后稿上第 9 位的序号变成了 0，本来是 10
    page_behavior_test.go:117: 每页 14 条分完之后稿上第 9 位的正文变成了 "（转第 2 页）"，本来是 "第 10 条"
    page_behavior_test.go:113: 每页 14 条分完之后稿上第 10 位的序号变成了 0，本来是 11
    page_behavior_test.go:117: 每页 14 条分完之后稿上第 10 位的正文变成了 "（转第 2 页）"，本来是 "第 11 条"
    page_behavior_test.go:113: 每页 14 条分完之后稿上第 11 位的序号变成了 0，本来是 12
    page_behavior_test.go:117: 每页 14 条分完之后稿上第 11 位的正文变成了 "（转第 2 页）"，本来是 "第 12 条"
    page_behavior_test.go:113: 每页 14 条分完之后稿上第 12 位的序号变成了 0，本来是 13
    page_behavior_test.go:117: 每页 14 条分完之后稿上第 12 位的正文变成了 "（转第 2 页）"，本来是 "第 13 条"
    page_behavior_test.go:113: 每页 15 条分完之后稿上第 1 位的序号变成了 0，本来是 2
    page_behavior_test.go:117: 每页 15 条分完之后稿上第 1 位的正文变成了 "（转第 2 页）"，本来是 "第 2 条"
    page_behavior_test.go:113: 每页 15 条分完之后稿上第 2 位的序号变成了 0，本来是 3
    page_behavior_test.go:117: 每页 15 条分完之后稿上第 2 位的正文变成了 "（转第 2 页）"，本来是 "第 3 条"
    page_behavior_test.go:113: 每页 15 条分完之后稿上第 3 位的序号变成了 0，本来是 4
    page_behavior_test.go:117: 每页 15 条分完之后稿上第 3 位的正文变成了 "（转第 2 页）"，本来是 "第 4 条"
    page_behavior_test.go:113: 每页 15 条分完之后稿上第 4 位的序号变成了 0，本来是 5
    page_behavior_test.go:117: 每页 15 条分完之后稿上第 4 位的正文变成了 "（转第 2 页）"，本来是 "第 5 条"
    page_behavior_test.go:113: 每页 15 条分完之后稿上第 5 位的序号变成了 0，本来是 6
    page_behavior_test.go:117: 每页 15 条分完之后稿上第 5 位的正文变成了 "（转第 2 页）"，本来是 "第 6 条"
    page_behavior_test.go:113: 每页 15 条分完之后稿上第 6 位的序号变成了 0，本来是 7
    page_behavior_test.go:117: 每页 15 条分完之后稿上第 6 位的正文变成了 "（转第 2 页）"，本来是 "第 7 条"
    page_behavior_test.go:113: 每页 15 条分完之后稿上第 7 位的序号变成了 0，本来是 8
    page_behavior_test.go:117: 每页 15 条分完之后稿上第 7 位的正文变成了 "（转第 2 页）"，本来是 "第 8 条"
    page_behavior_test.go:113: 每页 15 条分完之后稿上第 8 位的序号变成了 0，本来是 9
    page_behavior_test.go:117: 每页 15 条分完之后稿上第 8 位的正文变成了 "（转第 2 页）"，本来是 "第 9 条"
    page_behavior_test.go:113: 每页 15 条分完之后稿上第 9 位的序号变成了 0，本来是 10
    page_behavior_test.go:117: 每页 15 条分完之后稿上第 9 位的正文变成了 "（转第 2 页）"，本来是 "第 10 条"
    page_behavior_test.go:113: 每页 15 条分完之后稿上第 10 位的序号变成了 0，本来是 11
    page_behavior_test.go:117: 每页 15 条分完之后稿上第 10 位的正文变成了 "（转第 2 页）"，本来是 "第 11 条"
    page_behavior_test.go:113: 每页 15 条分完之后稿上第 11 位的序号变成了 0，本来是 12
    page_behavior_test.go:117: 每页 15 条分完之后稿上第 11 位的正文变成了 "（转第 2 页）"，本来是 "第 12 条"
    page_behavior_test.go:113: 每页 15 条分完之后稿上第 12 位的序号变成了 0，本来是 13
    page_behavior_test.go:117: 每页 15 条分完之后稿上第 12 位的正文变成了 "（转第 2 页）"，本来是 "第 13 条"
--- FAIL: TestPageLeavesTheSheetAlone (0.03s)
=== RUN   TestPageMarkerSitsOnlyAtTheEndOfAPage
    page_behavior_test.go:144: 每页 1 条时第 2 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:153: 每页 1 条时第 2 页有 2 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 1 条时第 3 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:153: 每页 1 条时第 3 页有 2 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 1 条时第 4 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:153: 每页 1 条时第 4 页有 2 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 1 条时第 5 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:153: 每页 1 条时第 5 页有 2 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 1 条时第 6 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:153: 每页 1 条时第 6 页有 2 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 1 条时第 7 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:153: 每页 1 条时第 7 页有 2 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 1 条时第 8 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:153: 每页 1 条时第 8 页有 2 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 1 条时第 9 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:153: 每页 1 条时第 9 页有 2 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 1 条时第 10 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:153: 每页 1 条时第 10 页有 2 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 1 条时第 11 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:153: 每页 1 条时第 11 页有 2 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 1 条时第 12 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:153: 每页 1 条时第 12 页有 2 个续页标记，想要 1 个
    page_behavior_test.go:153: 每页 1 条时第 13 页有 1 个续页标记，想要 0 个
    page_behavior_test.go:144: 每页 2 条时第 1 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:153: 每页 2 条时第 1 页有 2 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 2 条时第 2 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:144: 每页 2 条时第 2 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:153: 每页 2 条时第 2 页有 3 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 2 条时第 3 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:144: 每页 2 条时第 3 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:153: 每页 2 条时第 3 页有 3 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 2 条时第 4 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:144: 每页 2 条时第 4 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:153: 每页 2 条时第 4 页有 3 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 2 条时第 5 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:144: 每页 2 条时第 5 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:153: 每页 2 条时第 5 页有 3 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 2 条时第 6 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:144: 每页 2 条时第 6 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:153: 每页 2 条时第 6 页有 3 个续页标记，想要 1 个
    page_behavior_test.go:153: 每页 2 条时第 7 页有 1 个续页标记，想要 0 个
    page_behavior_test.go:144: 每页 3 条时第 1 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 3 条时第 1 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:153: 每页 3 条时第 1 页有 3 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 3 条时第 2 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:144: 每页 3 条时第 2 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 3 条时第 2 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:153: 每页 3 条时第 2 页有 4 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 3 条时第 3 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:144: 每页 3 条时第 3 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 3 条时第 3 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:153: 每页 3 条时第 3 页有 4 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 3 条时第 4 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:144: 每页 3 条时第 4 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 3 条时第 4 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:153: 每页 3 条时第 4 页有 4 个续页标记，想要 1 个
    page_behavior_test.go:153: 每页 3 条时第 5 页有 1 个续页标记，想要 0 个
    page_behavior_test.go:144: 每页 4 条时第 1 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 4 条时第 1 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:144: 每页 4 条时第 1 页的续页标记落在第 3 位，不在页尾
    page_behavior_test.go:153: 每页 4 条时第 1 页有 4 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 4 条时第 2 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:144: 每页 4 条时第 2 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 4 条时第 2 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:144: 每页 4 条时第 2 页的续页标记落在第 3 位，不在页尾
    page_behavior_test.go:153: 每页 4 条时第 2 页有 5 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 4 条时第 3 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:144: 每页 4 条时第 3 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 4 条时第 3 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:144: 每页 4 条时第 3 页的续页标记落在第 3 位，不在页尾
    page_behavior_test.go:153: 每页 4 条时第 3 页有 5 个续页标记，想要 1 个
    page_behavior_test.go:153: 每页 4 条时第 4 页有 1 个续页标记，想要 0 个
    page_behavior_test.go:144: 每页 5 条时第 1 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 5 条时第 1 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:144: 每页 5 条时第 1 页的续页标记落在第 3 位，不在页尾
    page_behavior_test.go:144: 每页 5 条时第 1 页的续页标记落在第 4 位，不在页尾
    page_behavior_test.go:153: 每页 5 条时第 1 页有 5 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 5 条时第 2 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:144: 每页 5 条时第 2 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 5 条时第 2 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:144: 每页 5 条时第 2 页的续页标记落在第 3 位，不在页尾
    page_behavior_test.go:144: 每页 5 条时第 2 页的续页标记落在第 4 位，不在页尾
    page_behavior_test.go:153: 每页 5 条时第 2 页有 6 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 5 条时第 3 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:144: 每页 5 条时第 3 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:153: 每页 5 条时第 3 页有 3 个续页标记，想要 0 个
    page_behavior_test.go:144: 每页 6 条时第 1 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 6 条时第 1 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:144: 每页 6 条时第 1 页的续页标记落在第 3 位，不在页尾
    page_behavior_test.go:144: 每页 6 条时第 1 页的续页标记落在第 4 位，不在页尾
    page_behavior_test.go:144: 每页 6 条时第 1 页的续页标记落在第 5 位，不在页尾
    page_behavior_test.go:153: 每页 6 条时第 1 页有 6 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 6 条时第 2 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:144: 每页 6 条时第 2 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 6 条时第 2 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:144: 每页 6 条时第 2 页的续页标记落在第 3 位，不在页尾
    page_behavior_test.go:144: 每页 6 条时第 2 页的续页标记落在第 4 位，不在页尾
    page_behavior_test.go:144: 每页 6 条时第 2 页的续页标记落在第 5 位，不在页尾
    page_behavior_test.go:153: 每页 6 条时第 2 页有 7 个续页标记，想要 1 个
    page_behavior_test.go:153: 每页 6 条时第 3 页有 1 个续页标记，想要 0 个
    page_behavior_test.go:144: 每页 7 条时第 1 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 7 条时第 1 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:144: 每页 7 条时第 1 页的续页标记落在第 3 位，不在页尾
    page_behavior_test.go:144: 每页 7 条时第 1 页的续页标记落在第 4 位，不在页尾
    page_behavior_test.go:144: 每页 7 条时第 1 页的续页标记落在第 5 位，不在页尾
    page_behavior_test.go:144: 每页 7 条时第 1 页的续页标记落在第 6 位，不在页尾
    page_behavior_test.go:153: 每页 7 条时第 1 页有 7 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 7 条时第 2 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:144: 每页 7 条时第 2 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 7 条时第 2 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:144: 每页 7 条时第 2 页的续页标记落在第 3 位，不在页尾
    page_behavior_test.go:144: 每页 7 条时第 2 页的续页标记落在第 4 位，不在页尾
    page_behavior_test.go:153: 每页 7 条时第 2 页有 6 个续页标记，想要 0 个
    page_behavior_test.go:144: 每页 8 条时第 1 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 8 条时第 1 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:144: 每页 8 条时第 1 页的续页标记落在第 3 位，不在页尾
    page_behavior_test.go:144: 每页 8 条时第 1 页的续页标记落在第 4 位，不在页尾
    page_behavior_test.go:144: 每页 8 条时第 1 页的续页标记落在第 5 位，不在页尾
    page_behavior_test.go:144: 每页 8 条时第 1 页的续页标记落在第 6 位，不在页尾
    page_behavior_test.go:144: 每页 8 条时第 1 页的续页标记落在第 7 位，不在页尾
    page_behavior_test.go:153: 每页 8 条时第 1 页有 8 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 8 条时第 2 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:144: 每页 8 条时第 2 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 8 条时第 2 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:144: 每页 8 条时第 2 页的续页标记落在第 3 位，不在页尾
    page_behavior_test.go:153: 每页 8 条时第 2 页有 5 个续页标记，想要 0 个
    page_behavior_test.go:144: 每页 9 条时第 1 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 9 条时第 1 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:144: 每页 9 条时第 1 页的续页标记落在第 3 位，不在页尾
    page_behavior_test.go:144: 每页 9 条时第 1 页的续页标记落在第 4 位，不在页尾
    page_behavior_test.go:144: 每页 9 条时第 1 页的续页标记落在第 5 位，不在页尾
    page_behavior_test.go:144: 每页 9 条时第 1 页的续页标记落在第 6 位，不在页尾
    page_behavior_test.go:144: 每页 9 条时第 1 页的续页标记落在第 7 位，不在页尾
    page_behavior_test.go:144: 每页 9 条时第 1 页的续页标记落在第 8 位，不在页尾
    page_behavior_test.go:153: 每页 9 条时第 1 页有 9 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 9 条时第 2 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:144: 每页 9 条时第 2 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 9 条时第 2 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:153: 每页 9 条时第 2 页有 4 个续页标记，想要 0 个
    page_behavior_test.go:144: 每页 10 条时第 1 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 10 条时第 1 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:144: 每页 10 条时第 1 页的续页标记落在第 3 位，不在页尾
    page_behavior_test.go:144: 每页 10 条时第 1 页的续页标记落在第 4 位，不在页尾
    page_behavior_test.go:144: 每页 10 条时第 1 页的续页标记落在第 5 位，不在页尾
    page_behavior_test.go:144: 每页 10 条时第 1 页的续页标记落在第 6 位，不在页尾
    page_behavior_test.go:144: 每页 10 条时第 1 页的续页标记落在第 7 位，不在页尾
    page_behavior_test.go:144: 每页 10 条时第 1 页的续页标记落在第 8 位，不在页尾
    page_behavior_test.go:144: 每页 10 条时第 1 页的续页标记落在第 9 位，不在页尾
    page_behavior_test.go:153: 每页 10 条时第 1 页有 10 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 10 条时第 2 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:144: 每页 10 条时第 2 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:153: 每页 10 条时第 2 页有 3 个续页标记，想要 0 个
    page_behavior_test.go:144: 每页 11 条时第 1 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 11 条时第 1 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:144: 每页 11 条时第 1 页的续页标记落在第 3 位，不在页尾
    page_behavior_test.go:144: 每页 11 条时第 1 页的续页标记落在第 4 位，不在页尾
    page_behavior_test.go:144: 每页 11 条时第 1 页的续页标记落在第 5 位，不在页尾
    page_behavior_test.go:144: 每页 11 条时第 1 页的续页标记落在第 6 位，不在页尾
    page_behavior_test.go:144: 每页 11 条时第 1 页的续页标记落在第 7 位，不在页尾
    page_behavior_test.go:144: 每页 11 条时第 1 页的续页标记落在第 8 位，不在页尾
    page_behavior_test.go:144: 每页 11 条时第 1 页的续页标记落在第 9 位，不在页尾
    page_behavior_test.go:144: 每页 11 条时第 1 页的续页标记落在第 10 位，不在页尾
    page_behavior_test.go:153: 每页 11 条时第 1 页有 11 个续页标记，想要 1 个
    page_behavior_test.go:144: 每页 11 条时第 2 页的续页标记落在第 0 位，不在页尾
    page_behavior_test.go:153: 每页 11 条时第 2 页有 2 个续页标记，想要 0 个
    page_behavior_test.go:144: 每页 12 条时第 1 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 12 条时第 1 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:144: 每页 12 条时第 1 页的续页标记落在第 3 位，不在页尾
    page_behavior_test.go:144: 每页 12 条时第 1 页的续页标记落在第 4 位，不在页尾
    page_behavior_test.go:144: 每页 12 条时第 1 页的续页标记落在第 5 位，不在页尾
    page_behavior_test.go:144: 每页 12 条时第 1 页的续页标记落在第 6 位，不在页尾
    page_behavior_test.go:144: 每页 12 条时第 1 页的续页标记落在第 7 位，不在页尾
    page_behavior_test.go:144: 每页 12 条时第 1 页的续页标记落在第 8 位，不在页尾
    page_behavior_test.go:144: 每页 12 条时第 1 页的续页标记落在第 9 位，不在页尾
    page_behavior_test.go:144: 每页 12 条时第 1 页的续页标记落在第 10 位，不在页尾
    page_behavior_test.go:144: 每页 12 条时第 1 页的续页标记落在第 11 位，不在页尾
    page_behavior_test.go:153: 每页 12 条时第 1 页有 12 个续页标记，想要 1 个
    page_behavior_test.go:153: 每页 12 条时第 2 页有 1 个续页标记，想要 0 个
    page_behavior_test.go:144: 每页 13 条时第 1 页的续页标记落在第 1 位，不在页尾
    page_behavior_test.go:144: 每页 13 条时第 1 页的续页标记落在第 2 位，不在页尾
    page_behavior_test.go:144: 每页 13 条时第 1 页的续页标记落在第 3 位，不在页尾
    page_behavior_test.go:144: 每页 13 条时第 1 页的续页标记落在第 4 位，不在页尾
    page_behavior_test.go:144: 每页 13 条时第 1 页的续页标记落在第 5 位，不在页尾
    page_behavior_test.go:144: 每页 13 条时第 1 页的续页标记落在第 6 位，不在页尾
    page_behavior_test.go:144: 每页 13 条时第 1 页的续页标记落在第 7 位，不在页尾
    page_behavior_test.go:144: 每页 13 条时第 1 页的续页标记落在第 8 位，不在页尾
    page_behavior_test.go:144: 每页 13 条时第 1 页的续页标记落在第 9 位，不在页尾
    page_behavior_test.go:144: 每页 13 条时第 1 页的续页标记落在第 10 位，不在页尾
    page_behavior_test.go:144: 每页 13 条时第 1 页的续页标记落在第 11 位，不在页尾
    page_behavior_test.go:153: 每页 13 条时第 1 页有 12 个续页标记，想要 0 个
--- FAIL: TestPageMarkerSitsOnlyAtTheEndOfAPage (0.01s)
=== RUN   TestPageMarkerPointsAtTheNextPage
--- PASS: TestPageMarkerPointsAtTheNextPage (0.00s)
=== RUN   TestPageSheetsCarryTheSameCuesAsTheirPage
    page_behavior_test.go:213: 每页 1 条时分页稿一共带了 1 条真字幕，想要 13 条
    page_behavior_test.go:213: 每页 2 条时分页稿一共带了 1 条真字幕，想要 13 条
    page_behavior_test.go:213: 每页 3 条时分页稿一共带了 1 条真字幕，想要 13 条
    page_behavior_test.go:213: 每页 4 条时分页稿一共带了 1 条真字幕，想要 13 条
    page_behavior_test.go:213: 每页 5 条时分页稿一共带了 1 条真字幕，想要 13 条
    page_behavior_test.go:213: 每页 6 条时分页稿一共带了 1 条真字幕，想要 13 条
    page_behavior_test.go:213: 每页 7 条时分页稿一共带了 1 条真字幕，想要 13 条
    page_behavior_test.go:213: 每页 8 条时分页稿一共带了 1 条真字幕，想要 13 条
    page_behavior_test.go:213: 每页 9 条时分页稿一共带了 1 条真字幕，想要 13 条
    page_behavior_test.go:213: 每页 10 条时分页稿一共带了 1 条真字幕，想要 13 条
    page_behavior_test.go:213: 每页 11 条时分页稿一共带了 1 条真字幕，想要 13 条
    page_behavior_test.go:213: 每页 12 条时分页稿一共带了 1 条真字幕，想要 13 条
    page_behavior_test.go:213: 每页 13 条时分页稿一共带了 1 条真字幕，想要 13 条
--- FAIL: TestPageSheetsCarryTheSameCuesAsTheirPage (0.00s)
=== RUN   TestPagesCutsIntoTheRightNumberOfPages
--- PASS: TestPagesCutsIntoTheRightNumberOfPages (0.00s)
=== RUN   TestPagesNumbersPagesFromOne
--- PASS: TestPagesNumbersPagesFromOne (0.00s)
=== RUN   TestPagesMarksEveryPageButTheLast
--- PASS: TestPagesMarksEveryPageButTheLast (0.00s)
=== RUN   TestPagesRefusesABadSize
--- PASS: TestPagesRefusesABadSize (0.00s)
=== RUN   TestPagesRefusesAnEmptySheet
--- PASS: TestPagesRefusesAnEmptySheet (0.00s)
=== RUN   TestPageSpanAndLine
    split_test.go:142: 跨度是 "00:00:10,800 --> 00:00:13,800"，想要 "00:00:11,000 --> 00:00:13,800"
    split_test.go:145: 印出来是 "第 3 页 2 条 首条 12 末条 13 00:00:10,800 --> 00:00:13,800"，想要 "第 3 页 3 条 首条 11 末条 13 00:00:11,000 --> 00:00:13,800"
--- FAIL: TestPageSpanAndLine (0.00s)
FAIL
FAIL	zimu/internal/split	0.241s
FAIL

```

stderr：

```text
warning: internal/split/page_behavior_test.go has type 100755, expected 100644
warning: internal/split/page_behavior_test.go has type 100755, expected 100644

```

## 通过条件

通过标准：
1. 定向复现命令在修复后全部通过：go test ./internal/split/ -run TestPage -count=1 -v
2. 全量回归通过：go test ./... -count=1（本仓库全量可跑，未做范围收敛）
3. gofmt -l . 无输出，go build ./...、go vet ./... 与 go test ./... 均通过
4. 仓库自带的 Dockerfile 仍可 docker build --target runtime 成功，并 docker run <image>、docker run <image> lint、docker run <image> export -sheet zh -size 5 均以 0 退出
5. 断言的是公开行为：每页 1..15 逐个页长下「每条恰好落在一页上」的逐条计数、每页首末条编号与页上真字幕条数、覆盖数、分页后稿子本身逐位不变、续页标记的条数与位置、标记文字与停留时长、分页稿带的真字幕总数
6. 不得通过修改或跳过测试、放宽断言使结果变绿
7. 不得靠「先把整份稿拷一份再分页」绕过：用例断言的是每一页各自的内容与页首编号，整份拷贝虽然也能修好，但同包用例还断言分页稿与页上条目逐条对应，掩盖式改法过不了这一条
8. 不得把续页标记改成不加、或改成加在页首来回避：同包用例断言最后一页没有标记、其余每页恰好一条且在页尾，文字是「（转第 N 页）」
