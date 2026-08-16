# 修复前故障复现（Docker）

## 项目与标准命令
习惯脉冲看板是一个本地运行的习惯管理服务，支持创建习惯、记录每日打卡并查看当日和本周进度。要查看修复前状态，请先切换到 `base_bug_001`，再在仓库根目录执行：

```bash
git checkout base_bug_001
go build ./...
go run ./cmd/habit-pulse
go test ./...
```

## 环境构建与编译
修复前状态的两个平台镜像均可正常构建，容器内 `go build ./...` 也均成功：

```bash
git checkout base_bug_001
docker build --platform linux/arm64 -f benzhi.Dockerfile -t habit-pulse-board-bug-001-base:linux-arm64 .
docker run --rm --platform linux/arm64 habit-pulse-board-bug-001-base:linux-arm64 go build ./...
docker build --platform linux/amd64 -f benzhi.Dockerfile -t habit-pulse-board-bug-001-base:linux-amd64 .
docker run --rm --platform linux/amd64 habit-pulse-board-bug-001-base:linux-amd64 go build ./...
```

## 故障触发步骤
在仓库根目录切换到修复前分支后，构建并运行下列 Docker 测试命令：

```bash
git checkout base_bug_001
docker build --platform linux/arm64 -f benzhi.Dockerfile -t habit-pulse-board-bug-001-base:linux-arm64 .
docker run --rm --platform linux/arm64 habit-pulse-board-bug-001-base:linux-arm64 go test ./...
```

## 实际错误输出

```text
?   	github.com/1260124186-cc/habit-pulse-board/cmd/habit-pulse	[no test files]
?   	github.com/1260124186-cc/habit-pulse-board/internal/domain	[no test files]
--- FAIL: TestCanceledCheckInsDoNotReachEitherPersistenceBoundary (0.00s)
    context_bug_test.go:24: service check-in error = <nil>, want context canceled
FAIL
FAIL	github.com/1260124186-cc/habit-pulse-board/internal/service	0.001s
?   	github.com/1260124186-cc/habit-pulse-board/internal/store	[no test files]
ok  	github.com/1260124186-cc/habit-pulse-board/internal/transport	0.002s
FAIL
```

## 期望行为
当用户取消或超时当天打卡请求时，该操作不应被保存；刷新看板后不应出现该条打卡记录，也不应改变本周完成进度。
