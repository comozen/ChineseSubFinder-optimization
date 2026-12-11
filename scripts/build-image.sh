#!/usr/bin/env bash
# 构建 SubHUB 镜像。默认 linux/amd64（Apple Silicon 上走 QEMU 模拟，较慢）。
#
# 用法：
#   scripts/build-image.sh                     只构建 subhub:latest
#   scripts/build-image.sh --push              构建后推 ghcr.io/comozen/subhub:latest
#   scripts/build-image.sh --tag v0.55.5       指定 tag
#   scripts/build-image.sh --platform linux/arm64
#   IMAGE_NAME=foo REGISTRY=ghcr.io/me scripts/build-image.sh --push
set -euo pipefail

cd "$(dirname "$0")/.."

IMAGE_NAME="${IMAGE_NAME:-subhub}"
REGISTRY="${REGISTRY:-ghcr.io/comozen}"
TAG="${TAG:-latest}"
PLATFORM="${PLATFORM:-linux/amd64}"
PUSH=0

usage() {
  sed -n '2,9p' "$0"
}

while [ $# -gt 0 ]; do
  case "$1" in
    --push)
      PUSH=1
      ;;
    --tag)
      TAG="${2:?--tag 需要一个值}"
      shift
      ;;
    --platform)
      PLATFORM="${2:?--platform 需要一个值}"
      shift
      ;;
    -h | --help)
      usage
      exit 0
      ;;
    *)
      echo "未知参数：$1" >&2
      usage >&2
      exit 1
      ;;
  esac
  shift
done

command -v docker >/dev/null || {
  echo "找不到 docker" >&2
  exit 1
}

LOCAL_IMAGE="${IMAGE_NAME}:${TAG}"

echo "==> 构建 ${LOCAL_IMAGE}（${PLATFORM}）"
docker build --platform "$PLATFORM" --provenance=false -t "$LOCAL_IMAGE" .

echo "==> 镜像信息"
docker images --tree "$LOCAL_IMAGE"

if [ "$PUSH" -eq 1 ]; then
  REMOTE_IMAGE="${REGISTRY}/${IMAGE_NAME}:${TAG}"

  echo "==> 推送 ${REMOTE_IMAGE}"
  docker tag "$LOCAL_IMAGE" "$REMOTE_IMAGE"
  docker push "$REMOTE_IMAGE"

  echo "==> 线上更新："
  echo "    CSF_IMAGE=${REMOTE_IMAGE} docker compose pull"
  echo "    CSF_IMAGE=${REMOTE_IMAGE} docker compose up -d"
fi
