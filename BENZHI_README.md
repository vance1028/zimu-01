# BENZHI_README

## 项目说明

- 项目：vance1028/zimu-01
- 项目用途：一个纯命令行工具：把字幕稿按规则校一遍，把时轴和分行整理一遍，再按页导出。 不连网、不读外部文件，工具自带三份字幕稿，装好就能跑。
- Go 工具链：`golang:1.22`
- 前端工具链：无

## 标准构建、运行和测试命令

进入容器后执行：

```bash
# 编译
cd '/app' && GOTOOLCHAIN=local go build ./...

# 启动
cd '/app' && GOTOOLCHAIN=local go run ./cmd/zimu

# 测试
cd '/app' && GOTOOLCHAIN=local go test ./...
```

## Docker 构建和进入容器

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh benzhi-task-96-amd64 linux/amd64
./build_benzhi_docker.sh benzhi-task-96-arm64 linux/arm64
docker run -it benzhi-task-96-amd64:latest
docker run -it --platform linux/arm64 benzhi-task-96-arm64:latest
```

## 题目验证命令

1. 预期退出码 0：`go test ./internal/split/ -run TestPage -count=1 -v`
2. 预期退出码 0：`go test -buildvcs=false -count=1 ./...`
3. 预期退出码 0：`GOTOOLCHAIN=local go build -buildvcs=false ./... && GOTOOLCHAIN=local go vet ./...`

## Bug 复现

Bug 现象、触发步骤和完整错误信息见 `BUG_REPRO.md`。
