# Docker 交付说明

习惯脉冲看板用于在本地创建习惯、记录每日打卡，并查看当天与本周的完成概览。服务不使用外部网络、数据库或在线依赖，数据仅存在运行中的内存仓储里。

从仓库根目录可执行：

```bash
go build ./...
go run ./cmd/habit-pulse
go test ./...
```

服务默认监听容器内 `8080` 端口。验收脚本默认映射到宿主机 `18080`，可用 `HOST_PORT` 覆盖；容器启动后，健康检查为 `curl --fail http://localhost:18080/health`，页面验收可请求 `curl --fail http://localhost:18080/`；真实业务 API 例如 `GET /api/dashboard?day=2026-08-16`。

`go.mod` 固定为 Go 1.26，并声明 `toolchain go1.26.2`。`benzhi.Dockerfile` 使用 `golang:1.26.2`，设置 `GOTOOLCHAIN=local`，在容器内执行 `go mod download` 和 `go build ./...`，因此镜像始终从源码构建而不是复制宿主机二进制。

分别验证两个目标平台：

```bash
./build_benzhi_docker.sh linux/arm64
./build_benzhi_docker.sh linux/amd64
```

脚本会依次构建指定平台镜像、启动容器、在容器内运行 `go build ./...`，然后请求健康检查、首页和 `GET /api/dashboard?day=2026-08-16` 业务接口。退出码为 0 且三个请求均返回 2xx，表示该平台通过。

也可以手工执行：

```bash
docker buildx build --platform linux/arm64 --load -f benzhi.Dockerfile -t habit-pulse-board:benzhi .
docker run -d --name habit-pulse-board-benzhi -p 18080:8080 habit-pulse-board:benzhi
docker exec habit-pulse-board-benzhi go build ./...
curl --fail http://localhost:18080/health
curl --fail http://localhost:18080/
curl --fail 'http://localhost:18080/api/dashboard?day=2026-08-16'
docker rm -f habit-pulse-board-benzhi
```

把上述 `linux/arm64` 替换为 `linux/amd64` 可进行另一平台的相同验证。容器内构建成功、服务能启动、健康检查和页面请求成功，即为通过。
