# 修复前故障复现（Docker）

## 项目与标准命令
习惯脉冲看板是一个离线运行的全栈服务，用于创建习惯、保存标签、记录每日打卡并查看完成进度。在仓库根目录可执行：

```bash
go build ./...
go run ./cmd/habit-pulse
go test ./...
```

## 环境构建与编译
linux/arm64 的实际验收命令为：

```bash
./build_benzhi_docker.sh linux/arm64
```

该命令实际构建并启动容器：

```bash
docker buildx build --platform linux/arm64 --load -f benzhi.Dockerfile -t habit-pulse-board:benzhi .
docker run -d --name habit-pulse-board-benzhi -p 18080:8080 habit-pulse-board:benzhi
docker exec habit-pulse-board-benzhi go build ./...
```

linux/amd64 的实际验收命令为：

```bash
HOST_PORT=18081 ./build_benzhi_docker.sh linux/amd64
```

该命令实际构建并启动容器：

```bash
docker buildx build --platform linux/amd64 --load -f benzhi.Dockerfile -t habit-pulse-board:benzhi .
docker run -d --name habit-pulse-board-benzhi -p 18081:8080 habit-pulse-board:benzhi
docker exec habit-pulse-board-benzhi go build ./...
```

两个平台的镜像构建、容器内编译、健康检查、首页请求和看板请求均成功。

## 故障触发步骤
在仓库根目录执行：

```bash
GOCACHE=/private/tmp/habit-pulse-board-go-cache go test ./...
```

## 实际错误输出
```text
?   	github.com/1260124186-cc/habit-pulse-board/cmd/habit-pulse	[no test files]
?   	github.com/1260124186-cc/habit-pulse-board/internal/domain	[no test files]
ok  	github.com/1260124186-cc/habit-pulse-board/internal/service	2.917s
--- FAIL: TestHabitTagsStayStableAcrossConstructionAndStorage (0.00s)
    slice_bug_test.go:20: habit tag changed with caller input: "changed-by-caller"
FAIL
FAIL	github.com/1260124186-cc/habit-pulse-board/internal/store	2.212s
ok  	github.com/1260124186-cc/habit-pulse-board/internal/transport	4.979s
FAIL
```

## 期望行为
创建习惯后，调用方后续处理最初提交的标签数据不应改变已保存习惯的标签或看板所依据的数据；相同命令应以退出码 0 完成。
