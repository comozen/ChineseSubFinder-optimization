#!/usr/bin/env bash
# 本地跑前端（开发用）。dev server 默认 127.0.0.1:10001，/api 代理到后端 19035。
#
# 用法：
#   scripts/dev-frontend.sh              启动前端（默认 127.0.0.1:10001）
#   scripts/dev-frontend.sh --install    只装依赖（npm ci）
#   scripts/dev-frontend.sh --lint       只跑 eslint
#   scripts/dev-frontend.sh --build      只构建校验，不启动
#   CSF_FRONTEND_DEV_PORT=10002 scripts/dev-frontend.sh   换端口
#   CSF_BACKEND_PORT=19040 scripts/dev-frontend.sh        后端换端口时同步代理目标
#   CSF_BACKEND_BASE_URL=http://host:port scripts/dev-frontend.sh
#   NPM_BIN=/path/to/npm scripts/dev-frontend.sh
set -euo pipefail

cd "$(dirname "$0")/.."

if [ -z "${NPM_BIN:-}" ]; then
  if command -v npm >/dev/null 2>&1; then
    NPM_BIN="npm"
  else
    echo "找不到 npm：先装 Node.js，或用 NPM_BIN 指定" >&2
    exit 1
  fi
fi

cd frontend

export CSF_FRONTEND_HOST="${CSF_FRONTEND_HOST:-127.0.0.1}"
export CSF_FRONTEND_DEV_PORT="${CSF_FRONTEND_DEV_PORT:-10001}"

# 代理目标：显式指定优先，否则跟随 dev-backend.sh 写进 devdata/CustomPort 的端口
if [ -z "${CSF_BACKEND_BASE_URL:-}" ] && [ -z "${CSF_BACKEND_PORT:-}" ]; then
  CUSTOM_PORT="$(cat ../devdata/CustomPort 2>/dev/null || true)"
  if [ -n "$CUSTOM_PORT" ]; then
    export CSF_BACKEND_PORT="$CUSTOM_PORT"
  fi
fi
BACKEND_PORT="${CSF_BACKEND_PORT:-19035}"

case "${1:-}" in
  --install)
    exec "$NPM_BIN" ci
    ;;
  --lint)
    exec "$NPM_BIN" run lint
    ;;
  --build)
    exec "$NPM_BIN" run build
    ;;
  "")
    ;;
  *)
    echo "未知参数：$1（可用：--install / --lint / --build）" >&2
    exit 1
    ;;
esac

if [ ! -d node_modules ]; then
  echo "缺 frontend/node_modules：先 scripts/dev-frontend.sh --install" >&2
  exit 1
fi

echo "==> node: $(node -v 2>/dev/null || echo 未知)"
echo "==> 前端: http://${CSF_FRONTEND_HOST}:${CSF_FRONTEND_DEV_PORT}"
if [ -n "${CSF_BACKEND_BASE_URL:-}" ]; then
  echo "==> /api 代理: ${CSF_BACKEND_BASE_URL}"
elif lsof -nP -iTCP:"$BACKEND_PORT" -sTCP:LISTEN >/dev/null 2>&1; then
  echo "==> /api 代理: http://127.0.0.1:${BACKEND_PORT}"
else
  echo "==> /api 代理: http://127.0.0.1:${BACKEND_PORT}（后端未启动，页面能开但接口会失败）" >&2
fi

exec "$NPM_BIN" run dev
