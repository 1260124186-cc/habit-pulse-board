# 修复前故障复现（Docker）

## 项目与标准命令

习惯脉冲看板是一个本地运行的习惯创建、每日打卡和进度查看服务，数据保存在进程内存中。在仓库根目录可执行：

```bash
go build ./...
go run ./cmd/habit-pulse
go test ./...
```

## 环境构建与编译

已实际执行以下 linux/arm64 命令：

```bash
docker buildx build --platform linux/arm64 --load -f benzhi.Dockerfile -t habit-pulse-board-bug-004-base:arm64 .
docker run --rm --platform linux/arm64 habit-pulse-board-bug-004-base:arm64 go build ./...
```

已实际执行以下 linux/amd64 命令：

```bash
docker buildx build --platform linux/amd64 --load -f benzhi.Dockerfile -t habit-pulse-board-bug-004-base:amd64 .
docker run --rm --platform linux/amd64 habit-pulse-board-bug-004-base:amd64 go build ./...
```

两个平台的镜像构建和容器内编译均成功；目标故障在下节的连续导入场景触发。

## 故障触发步骤

在仓库根目录执行：

```bash
go test ./...
```

该命令会稳定复现连续导入两天预设打卡数据时，后续日期无法初始化的问题。

## 实际错误输出

```text
?   	github.com/1260124186-cc/habit-pulse-board/cmd/habit-pulse	[no test files]
?   	github.com/1260124186-cc/habit-pulse-board/internal/domain	[no test files]
--- FAIL: TestRoutineImportClosesEachDailyDocument (0.00s)
    import_test.go:29: import routine days: close the current routine document before opening another
FAIL
FAIL	github.com/1260124186-cc/habit-pulse-board/internal/service	1.889s
--- FAIL: TestRoutineSourceReleasesTheNextOpenOnlyAfterClose (0.00s)
    defer_bug_test.go:25: open after close: close the current routine document before opening another
FAIL
FAIL	github.com/1260124186-cc/habit-pulse-board/internal/store	2.752s
ok  	github.com/1260124186-cc/habit-pulse-board/internal/transport	3.593s
FAIL
```

## 期望行为

连续导入两天有效的预设打卡数据时，第一天处理完成后应能立即继续读取第二天文档，批量初始化不应中断。两天的打卡记录都应被导入，服务应以成功结果结束。
