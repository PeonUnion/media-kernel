#!/bin/bash
# ============================================================
# Media Kernel 开发模式启动脚本
# 同时启动 Go 后端 + Vite 前端，日志输出到前台
# 自动清理上一次运行的进程
# ============================================================

set -e

PID_FILE=".dev.pid"
BACKEND_PORT=8080
FRONTEND_PORT=5173

# 清理函数：杀掉所有子进程并清理 PID 文件
cleanup() {
    echo ""
    echo "🛑 正在关闭开发服务..."
    if [ -f "$PID_FILE" ]; then
        while read -r pid; do
            kill "$pid" 2>/dev/null && echo "  ╰ 已终止 PID $pid" || true
        done < "$PID_FILE"
        rm -f "$PID_FILE"
    fi
    # 额外确保端口释放
    lsof -ti:"$BACKEND_PORT" 2>/dev/null | xargs kill -9 2>/dev/null || true
    lsof -ti:"$FRONTEND_PORT" 2>/dev/null | xargs kill -9 2>/dev/null || true
    echo "✅ 已清理完毕"
    exit 0
}

# 注册信号处理
trap cleanup SIGINT SIGTERM EXIT

# ---------- 杀掉上一次的进程 ----------
echo "🔍 检查上一次运行的开发进程..."
if [ -f "$PID_FILE" ]; then
    echo "  ╰ 发现旧的 PID 文件，正在清理..."
    while read -r pid; do
        kill "$pid" 2>/dev/null && echo "    ╰ 已终止旧进程 PID $pid" || true
    done < "$PID_FILE"
    rm -f "$PID_FILE"
fi

# 额外清理端口占用
lsof -ti:"$BACKEND_PORT" 2>/dev/null | xargs kill -9 2>/dev/null || true
lsof -ti:"$FRONTEND_PORT" 2>/dev/null | xargs kill -9 2>/dev/null || true
sleep 0.5

# ---------- 确保必要目录存在 ----------
mkdir -p logs data storage

# ---------- 启动后端 ----------
echo ""
echo "🚀 启动 Go 后端 (端口 $BACKEND_PORT)..."
CGO_ENABLED=0 go run ./cmd/server/ --data-dir ./dev-data &
BACKEND_PID=$!
echo "$BACKEND_PID" > "$PID_FILE"
echo "  ╰ PID: $BACKEND_PID"
sleep 2  # 等待后端就绪

# 检查后端是否仍在运行
if ! kill -0 "$BACKEND_PID" 2>/dev/null; then
    echo "  ❌ 后端启动失败，请检查日志"
    cleanup
    exit 1
fi

# ---------- 启动前端 ----------
echo ""
echo "🚀 启动 Vite 前端开发服务器 (端口 $FRONTEND_PORT)..."
cd web
# 确保必要构建脚本已被批准
pnpm approve-builds esbuild 2>/dev/null || true
pnpm dev &
FRONTEND_PID=$!
echo "$FRONTEND_PID" >> "$PID_FILE"
echo "  ╰ PID: $FRONTEND_PID"

# ---------- 等待任意子进程退出 ----------
echo ""
echo "============================================"
echo "  Media Kernel 开发模式已启动"
echo "  前端: http://localhost:$FRONTEND_PORT"
echo "  后端: http://localhost:$BACKEND_PORT"
echo "  API:  http://localhost:$BACKEND_PORT/api/v1"
echo "  按 Ctrl+C 停止所有服务"
echo "============================================"
echo ""

# 等待子进程（前台阻塞，Ctrl+C 触发 trap）
wait
