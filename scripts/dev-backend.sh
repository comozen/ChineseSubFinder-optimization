#!/usr/bin/env bash
# 本地跑后端（开发用）。配置、DB、日志都落在仓库内 devdata/，不碰 ~/.config/chinesesubfinder。
#
# 用法：
#   scripts/dev-backend.sh              启动后端（默认 19035）
#   scripts/dev-backend.sh --build      只编译校验，不启动
#   PORT=19040 scripts/dev-backend.sh   换端口（写入 devdata/CustomPort）
#   GO_BIN=/path/to/go GOPROXY=... scripts/dev-backend.sh
set -euo pipefail

cd "$(dirname "$0")/.."

if [ -z "${GO_BIN:-}" ]; then
  if command -v go >/dev/null 2>&1; then
    GO_BIN="go"
  elif [ -x "$(brew --prefix go@1.24 2>/dev/null)/bin/go" ]; then
    GO_BIN="$(brew --prefix go@1.24)/bin/go"
  else
    echo "找不到 go：先 brew install go，或用 GO_BIN 指定" >&2
    exit 1
  fi
fi

export GOPROXY="${GOPROXY:-https://goproxy.cn,direct}"

if [ ! -f frontend/dist/spa/index.html ]; then
  echo "缺 frontend/dist/spa（后端 go:embed 需要）：先 cd frontend && npm ci && npm run build" >&2
  exit 1
fi

CONFIG_DIR="$PWD/devdata"
mkdir -p "$CONFIG_DIR"

if [ "${1:-}" = "--build" ]; then
  exec "$GO_BIN" build ./...
fi

if [ -n "${PORT:-}" ]; then
  printf '%s' "$PORT" > "$CONFIG_DIR/CustomPort"
fi

echo "==> go: $("$GO_BIN" version)"
echo "==> 配置目录: $CONFIG_DIR"
echo "==> 端口: $(cat "$CONFIG_DIR/CustomPort" 2>/dev/null || echo 19035)"
exec "$GO_BIN" run ./cmd/chinesesubfinder -setconfigselfpath="$CONFIG_DIR"
