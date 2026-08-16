#!/usr/bin/env sh
set -eu

platform="${1:-linux/arm64}"
image="habit-pulse-board:benzhi"
container="habit-pulse-board-benzhi"

docker buildx build --platform "$platform" --load -f benzhi.Dockerfile -t "$image" .
docker rm -f "$container" >/dev/null 2>&1 || true
docker run -d --name "$container" -p 8080:8080 "$image"
trap 'docker rm -f "$container" >/dev/null 2>&1 || true' EXIT

until docker exec "$container" go build ./...; do
  sleep 1
done
curl --fail --retry 10 --retry-connrefused http://localhost:8080/health
curl --fail --retry 10 --retry-connrefused http://localhost:8080/
