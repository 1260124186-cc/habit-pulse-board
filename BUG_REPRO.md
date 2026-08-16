# 修复前故障复现（Docker）

## 项目与标准命令
习惯脉冲看板是一个离线运行的小型全栈服务，用于创建习惯、记录每日打卡，并查看当天和本周的完成进度。所有数据仅保存在进程内存中。

在仓库根目录执行以下标准命令：

```text
go build ./...
go run ./cmd/habit-pulse
go test ./...
```

## 环境构建与编译
在仓库根目录依次执行：

```text
docker buildx build --platform linux/amd64 --load -f benzhi.Dockerfile -t habit-pulse-board:delivery-005-base-amd64 .
docker run --rm --platform linux/amd64 habit-pulse-board:delivery-005-base-amd64 go build ./...
docker buildx build --platform linux/arm64 --load -f benzhi.Dockerfile -t habit-pulse-board:delivery-005-base-arm64 .
docker run --rm --platform linux/arm64 habit-pulse-board:delivery-005-base-arm64 go build ./...
```

上述两个平台的镜像构建和容器内编译均成功。运行容器后，以下请求也实际成功：

```text
curl --fail http://localhost:18080/health
curl --fail http://localhost:18080/
curl --fail 'http://localhost:18080/api/dashboard?day=2026-08-16'
curl --fail http://localhost:18081/health
curl --fail http://localhost:18081/
curl --fail 'http://localhost:18081/api/dashboard?day=2026-08-16'
```

## 故障触发步骤
在仓库根目录执行：

```text
GOCACHE=/private/tmp/habit-pulse-board-go-cache go test ./...
```

## 实际错误输出
以下为该命令在修复前状态的一次完整原始输出：

```text
?   	github.com/1260124186-cc/habit-pulse-board/cmd/habit-pulse	[no test files]
?   	github.com/1260124186-cc/habit-pulse-board/internal/domain	[no test files]
--- FAIL: TestTargetUpdateReturnsAndPersistsTheSameNewValue (0.00s)
    target_bug_test.go:25: returned weekly target = 3, want 6
--- FAIL: TestSetWeeklyTargetChangesDashboard (0.00s)
    habits_test.go:55: weekly target = 3, want 6
FAIL
FAIL	github.com/1260124186-cc/habit-pulse-board/internal/service	0.510s
?   	github.com/1260124186-cc/habit-pulse-board/internal/store	[no test files]
ok  	github.com/1260124186-cc/habit-pulse-board/internal/transport	(cached)
FAIL
```

命令退出结果：1。

## 期望行为
调整习惯的每周目标后，接口应返回新的目标值，刷新后的看板也应显示相同的新目标值；创建习惯、查询习惯和记录打卡流程应继续正常工作。
