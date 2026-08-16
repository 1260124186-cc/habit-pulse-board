# 修复前故障复现（Docker）

## 项目与标准命令

习惯脉冲看板用于创建习惯、记录每日打卡并查看当天进度。仓库根目录的标准命令如下：

```sh
go build ./...
go run ./cmd/habit-pulse
go test ./...
```

## 环境构建与编译

在修复前的源码状态下，以下两个平台的镜像构建和容器内编译均成功：

```sh
mkdir -p .delivery-go-tmp .delivery-go-cache .delivery-docker-tmp
docker buildx build --platform linux/arm64 --load -f benzhi.Dockerfile -t habit-pulse-board:repro-arm64 .
docker run --rm --platform linux/arm64 -v "$PWD/.delivery-go-tmp":/go-tmp -v "$PWD/.delivery-go-cache":/go-cache -v "$PWD/.delivery-docker-tmp":/tmp -w /workspace -e GOTMPDIR=/go-tmp -e GOCACHE=/go-cache habit-pulse-board:repro-arm64 go build ./...
docker buildx build --platform linux/amd64 --load -f benzhi.Dockerfile -t habit-pulse-board:repro-amd64 .
docker run --rm --platform linux/amd64 -v "$PWD/.delivery-go-tmp":/go-tmp -v "$PWD/.delivery-go-cache":/go-cache -v "$PWD/.delivery-docker-tmp":/tmp -w /workspace -e GOTMPDIR=/go-tmp -e GOCACHE=/go-cache habit-pulse-board:repro-amd64 go build ./...
```

## 故障触发步骤

在修复前的源码状态、仓库根目录执行以下命令：

```sh
mkdir -p .delivery-go-tmp .delivery-go-cache .delivery-docker-tmp
docker run --rm --platform linux/arm64 -v "$PWD":/workspace -v "$PWD/.delivery-go-tmp":/go-tmp -v "$PWD/.delivery-go-cache":/go-cache -v "$PWD/.delivery-docker-tmp":/tmp -w /workspace -e GOTMPDIR=/go-tmp -e GOCACHE=/go-cache golang:1.26.2 go test ./...
```

## 实际错误输出

```text
?   	github.com/1260124186-cc/habit-pulse-board/cmd/habit-pulse	[no test files]
?   	github.com/1260124186-cc/habit-pulse-board/internal/domain	[no test files]
--- FAIL: TestDuplicateCheckInIsRejectedByServiceAndStore (0.00s)
    error_bug_test.go:23: service duplicate error = <nil>, want duplicate check-in error
FAIL
FAIL	github.com/1260124186-cc/habit-pulse-board/internal/service	0.006s
?   	github.com/1260124186-cc/habit-pulse-board/internal/store	[no test files]
ok  	github.com/1260124186-cc/habit-pulse-board/internal/transport	0.004s
FAIL
```

## 期望行为

同一习惯在同一天首次打卡应成功写入并在看板中显示。再次提交同一天的打卡时，接口应明确返回重复操作错误，客户端能够提示用户已完成且不将第二次操作当作成功。
