#!/bin/bash

# 测试 Modbus 模拟器脚本

echo "========================================="
echo "Modbus TCP/RTU 模拟器测试脚本"
echo "========================================="
echo ""

# 检查 modbus-simulator-cli 是否存在
if [ ! -f "./modbus-simulator-cli" ]; then
    echo "❌ 未找到 modbus-simulator-cli 可执行文件"
    echo "请先运行: go build -o modbus-simulator-cli cmd/modbus-simulator-cli/main.go"
    exit 1
fi

echo "✓ 找到可执行文件"

# 检查配置文件是否存在
if [ ! -f "./example-config.yaml" ]; then
    echo "❌ 未找到 example-config.yaml 配置文件"
    exit 1
fi

echo "✓ 找到配置文件"
echo ""

# 启动模拟器（在后台运行）
echo "🚀 启动 Modbus 模拟器..."
./modbus-simulator-cli -config example-config.yaml > simulator.log 2>&1 &
SIMULATOR_PID=$!

echo "   进程 PID: $SIMULATOR_PID"

# 等待模拟器启动
echo "   等待模拟器启动..."
sleep 2

# 检查进程是否还在运行
if ! ps -p $SIMULATOR_PID > /dev/null; then
    echo "❌ 模拟器启动失败，查看 simulator.log 了解详情"
    cat simulator.log
    exit 1
fi

echo "✓ 模拟器已启动"
echo ""

# 测试连接
echo "🔍 测试 Modbus TCP 连接 (端口 5020)..."

# 检查端口是否在监听
if command -v netstat >/dev/null 2>&1; then
    if netstat -tuln | grep -q ":5020 "; then
        echo "✓ 端口 5020 正在监听"
    else
        echo "⚠️  端口 5020 未监听（可能是 netstat 权限问题）"
    fi
elif command -v ss >/dev/null 2>&1; then
    if ss -tuln | grep -q ":5020 "; then
        echo "✓ 端口 5020 正在监听"
    else
        echo "⚠️  端口 5020 未监听（可能是 ss 权限问题）"
    fi
else
    echo "ℹ️  未找到 netstat 或 ss 命令，跳过端口检查"
fi

# 等待几秒以观察数据生成
echo ""
echo "⏳ 让模拟器运行 5 秒以生成数据..."
sleep 5

echo ""
echo "📊 模拟器日志摘要:"
echo "-------------------"
tail -n 20 simulator.log
echo ""

# 如果安装了 mbpoll，测试读取寄存器
if command -v mbpoll >/dev/null 2>&1; then
    echo "🔧 使用 mbpoll 测试读取寄存器..."
    echo ""
    
    echo "读取 Input Registers (地址 0-5):"
    mbpoll -a 1 -r 0 -c 6 -t 3 -1 localhost -p 5020 2>/dev/null || echo "  (读取失败，可能需要等待)"
    echo ""
    
    echo "读取 Holding Registers (地址 0-2):"
    mbpoll -a 1 -r 0 -c 3 -t 4 -1 localhost -p 5020 2>/dev/null || echo "  (读取失败，可能需要等待)"
    echo ""
    
    echo "读取 Holding Registers (地址 100-104 - 静态值):"
    mbpoll -a 1 -r 100 -c 5 -t 4 -1 localhost -p 5020 2>/dev/null || echo "  (读取失败，可能需要等待)"
    echo ""
    
    echo "读取 Coils (地址 0-1):"
    mbpoll -a 1 -r 0 -c 2 -t 0 -1 localhost -p 5020 2>/dev/null || echo "  (读取失败，可能需要等待)"
    echo ""
    
    echo "读取 Discrete Inputs (地址 0-1):"
    mbpoll -a 1 -r 0 -c 2 -t 1 -1 localhost -p 5020 2>/dev/null || echo "  (读取失败，可能需要等待)"
    echo ""
else
    echo "ℹ️  未找到 mbpoll 工具，跳过寄存器读取测试"
    echo "   安装 mbpoll: sudo apt-get install mbpoll"
    echo ""
fi

# 清理
echo "🛑 停止模拟器..."
kill $SIMULATOR_PID 2>/dev/null
wait $SIMULATOR_PID 2>/dev/null

echo "✓ 测试完成"
echo ""
echo "========================================="
echo "查看完整日志: cat simulator.log"
echo "========================================="
