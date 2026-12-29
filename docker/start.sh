#!/bin/sh
# LitePan + 存储桥接 sidecar 一体化启动脚本（单容器、零 Volume 部署）
#
# 正常模式：桥接服务跑在 127.0.0.1:$OPENLIST_PORT（默认 5244）的 /bridge
#   子路径下；LitePan 占公网根路径，并把 /bridge 常驻反向代理到 sidecar，
#   无需再来回切换变量。LitePan 驱动连本机地址时自动补 /bridge。
# SETUP 模式（LP_BRIDGE_SETUP_MODE=true）：仅作救援兼容，只启动桥接服务并
#   监听 0.0.0.0:$PORT 根路径；日常配置直接用公网 /bridge 即可。
set -eu

# 中性环境变量别名：LP_BRIDGE_* 优先，旧 OPENLIST_* 仍兼容
for _v in ENABLED PORT DATA_DIR DB_DSN SETUP_MODE ADMIN_PASSWORD; do
  eval "_new=\${LP_BRIDGE_$_v:-}"
  if [ -n "$_new" ]; then eval "OPENLIST_$_v=\$_new"; export "OPENLIST_$_v"; fi
done

OL_BIN=/app/lp-bridge
OL_DATA="${OPENLIST_DATA_DIR:-/app/lp-bridge-data}"
OL_PORT="${OPENLIST_PORT:-5244}"
# 旧版数据目录自动迁移（仅默认路径，避免升级丢数据）
if [ -z "${OPENLIST_DATA_DIR:-}" ] && [ -d /app/openlist-data ] && [ ! -d "$OL_DATA" ]; then
  mv /app/openlist-data "$OL_DATA"
fi
mkdir -p "$OL_DATA" /app/data/log

# ---- 桥接服务数据库：优先复用 LitePan 的 MySQL，实现零 Volume ----
# 注意：相关环境变量默认带 OPENLIST_ 前缀（保持不变，已有配置继续有效）
OL_DB_DSN="${OPENLIST_DB_DSN:-}"
# 基本合法性校验：DSN 至少形如 user:pass@tcp(host:port)/dbname；误填则忽略
case "$OL_DB_DSN" in
  *@*/*) ;;
  "") ;;
  *) echo "[start.sh] WARN: 桥接服务 DSN 的值不像合法 DSN（长度=${#OL_DB_DSN}），已忽略"; OL_DB_DSN="" ;;
esac
if [ -z "$OL_DB_DSN" ] && [ "${LITEPAN_DB_DRIVER:-sqlite}" = "mysql" ] && [ -n "${LITEPAN_DB_DSN:-}" ]; then
  OL_DB_DSN="$LITEPAN_DB_DSN"
fi

if [ -n "$OL_DB_DSN" ]; then
  export OPENLIST_DB_TYPE=mysql
  export OPENLIST_DB_DSN="$OL_DB_DSN"
  export OPENLIST_DB_TABLE_PREFIX=openlist_
  echo "[start.sh] 桥接服务数据库：mysql（与 LitePan 共用，共用数据库）"
else
  echo "[start.sh] WARN: 未配置 MySQL，桥接服务使用容器内 sqlite；注意重部署后数据会丢失"
fi

SETUP_MODE="${OPENLIST_SETUP_MODE:-false}"
if [ "$SETUP_MODE" = "true" ]; then
  LISTEN_ADDR="0.0.0.0"
  LISTEN_PORT="${PORT:-8080}"
  SITE_URL=""
else
  LISTEN_ADDR="127.0.0.1"
  LISTEN_PORT="$OL_PORT"
  SITE_URL="http://127.0.0.1:$OL_PORT/bridge"
fi

# 每次启动重写 config.json，保证配置始终生效；site_url 的路径决定子路径挂载
cat > "$OL_DATA/config.json" <<EOF
{
  "site_url": "$SITE_URL",
  "scheme": {
    "address": "$LISTEN_ADDR",
    "http_port": $LISTEN_PORT
  }
}
EOF

# 管理员密码：首次启动靠环境变量直接创建 admin（v4.2.7+，避免公开安装向导），
# 已有数据库则每次启动同步为环境变量值（务必修改默认值）
export OPENLIST_ADMIN_PASSWORD="${OPENLIST_ADMIN_PASSWORD:-openlist}"
if ! "$OL_BIN" --data "$OL_DATA" --log-std admin set "$OPENLIST_ADMIN_PASSWORD" >/dev/null 2>&1; then
  echo "[start.sh] WARN: 桥接服务管理员密码设置失败，详见 /app/data/log/lp-bridge.log"
fi

if [ "$SETUP_MODE" = "true" ]; then
  echo "[start.sh] SETUP 模式：仅启动桥接服务（$LISTEN_ADDR:$LISTEN_PORT）"
  echo "[start.sh] 用 Railway 公网地址打开管理界面（admin / 你的密码）添加网盘；完成后设回 false 重部署"
  echo "[start.sh] 注意：sqlite 下重部署会丢失配置，建议先配好 MySQL 再进 SETUP 模式"
  exec "$OL_BIN" --data "$OL_DATA" --log-std server
fi

if [ "${OPENLIST_ENABLED:-true}" != "true" ]; then
  echo "[start.sh] 桥接服务已禁用，跳过，直接启动 LitePan（/bridge 返回 503）"
  export LITEPAN_OPENLIST_PROXY_TARGET=""
  export LITEPAN_OPENLIST_BASE_PATH=""
  exec /app/litepan
fi

export LITEPAN_OPENLIST_PROXY_TARGET="http://127.0.0.1:$OL_PORT"
export LITEPAN_OPENLIST_BASE_PATH="/bridge"

"$OL_BIN" --data "$OL_DATA" --log-std server >> /app/data/log/lp-bridge.log 2>&1 &
echo "[start.sh] 等待桥接服务就绪（127.0.0.1:$OL_PORT）…"

# 等待端口就绪（最多 60 秒）；超时则把日志尾部打到 stdout，方便在 Railway 日志里直接看到真实错误
OK=0
for i in $(seq 1 60); do
  if curl -s -o /dev/null --max-time 2 "http://127.0.0.1:$OL_PORT/bridge/"; then
    OK=1
    break
  fi
  sleep 1
done

if [ "$OK" = "1" ]; then
  echo "[start.sh] 桥接服务 sidecar 就绪（127.0.0.1:$OL_PORT/bridge，公网经 LitePan 的 /bridge 访问）"
else
  echo "[start.sh] ERROR: 桥接服务 60 秒内未就绪，以下是它的日志尾部："
  tail -n 60 /app/data/log/lp-bridge.log || true
  echo "[start.sh] WARN: 继续启动 LitePan（桥接服务不可用）"
fi

exec /app/litepan
