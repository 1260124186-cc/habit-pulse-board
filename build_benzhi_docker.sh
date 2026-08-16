#!/usr/bin/env sh
set -eu

platform="${1:-linux/arm64}"
image="habit-pulse-board:benzhi"
container="habit-pulse-board-benzhi"
host_port="${HOST_PORT:-18080}"

docker buildx build --platform "$platform" --load -f benzhi.Dockerfile -t "$image" .
docker rm -f "$container" >/dev/null 2>&1 || true
docker run -d --name "$container" -p "$host_port:8080" "$image"
trap 'docker rm -f "$container" >/dev/null 2>&1 || true' EXIT

until docker exec "$container" go build ./...; do
  sleep 1
done

attempt=0
until curl --silent --show-error --fail "http://localhost:$host_port/health"; do
  attempt=$((attempt + 1))
  if [ "$attempt" -ge 20 ]; then
    exit 1
  fi
  sleep 1
done
curl --silent --show-error --fail "http://localhost:$host_port/"
curl --silent --show-error --fail "http://localhost:$host_port/api/dashboard?day=2026-08-16"
