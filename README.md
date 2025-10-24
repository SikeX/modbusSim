# Modbus TCP/RTU 从站数据模拟器

一个功能完整的 Go 语言 Modbus 从站模拟器，支持图形界面和多种数据模拟能力。

## 功能特性

### 协议支持
- ✅ **Modbus TCP**：支持配置监听地址和端口（默认 502）
- ⚠️ **Modbus RTU**：串口支持（待完善）
- ✅ 支持同时运行多个从站实例

### 寄存器类型
- ✅ **Coils (0x)**：可读写的线圈（布尔值）
- ✅ **Discrete Inputs (1x)**：只读的离散输入（布尔值）
- ✅ **Input Registers (3x)**：只读的输入寄存器（16位）
- ✅ **Holding Registers (4x)**：可读写的保持寄存器（16位）

### 数据生成模型

#### 数值型寄存器
- ✅ **静态值**：固定不变的值
- ✅ **均匀随机**：[min, max] 范围内均匀随机
- ✅ **高斯随机**：指定均值和标准差的高斯分布
- ✅ **正弦波 + 噪声**：可配置幅度、频率、相位、偏移，并叠加噪声
- ✅ **偶发尖峰**：正常值随机变化，按概率产生尖峰
- ✅ **渐变斜坡**：线性增长/减少，支持循环和反向模式
- ✅ **随机游走**：随机步长移动，支持边界处理（反弹/截断/环绕）

#### 布尔型寄存器
- ✅ **静态值**：固定 ON/OFF
- ✅ **随机翻转**：按概率随机翻转状态
- ✅ **周期翻转**：按固定周期切换
- ✅ **脉冲模式**：按占空比生成脉冲波形

### 图形界面
- ✅ 完全中文化的 GUI（基于 Fyne 框架）
- ✅ 连接配置界面
- ✅ 寄存器配置界面
- ✅ 实时监控界面
- ✅ 日志显示
- ✅ 配置文件保存/加载（支持 JSON 和 YAML）

## 安装

### 前置要求
- Go 1.20 或更高版本
- Linux/Windows/macOS

### 编译

```bash
# 克隆仓库
git clone <repository-url>
cd modbus-simulator

# 下载依赖
go mod download

# 编译 CLI 版本（推荐）
go build -o modbus-simulator-cli cmd/modbus-simulator-cli/main.go

# 运行
./modbus-simulator-cli -config example-config.yaml

# 编译 GUI 版本（需要 GUI 开发库）
# 在 Linux 上需要先安装：sudo apt-get install libgl1-mesa-dev xorg-dev
go build -o modbus-simulator cmd/modbus-simulator/main.go
```

### 跨平台编译

```bash
# Linux CLI
GOOS=linux GOARCH=amd64 go build -o modbus-simulator-cli-linux cmd/modbus-simulator-cli/main.go

# Windows CLI
GOOS=windows GOARCH=amd64 go build -o modbus-simulator-cli.exe cmd/modbus-simulator-cli/main.go

# macOS CLI
GOOS=darwin GOARCH=amd64 go build -o modbus-simulator-cli-macos cmd/modbus-simulator-cli/main.go
```

## 使用方法

### 通过 GUI

1. 启动程序
2. 在"连接配置"标签页配置 Modbus 协议参数
3. 在"寄存器配置"标签页添加和配置寄存器块
4. 点击"启动服务器"开始模拟
5. 使用标准 Modbus 客户端工具测试

### 配置文件示例

```yaml
version: "1.0"
servers:
  - name: "温度传感器模拟"
    protocol: tcp
    slave_id: 1
    tcp:
      address: "0.0.0.0"
      port: 502
    registers:
      - block:
          type: 2  # Input Registers
          start: 0
          count: 1
        generator:
          kind: sine
          update_interval: 100ms
          sine:
            amplitude: 500
            frequency: 0.1
            phase: 0
            offset: 2000
            noise_type: gaussian
            noise_amount: 50

      - block:
          type: 1  # Discrete Inputs
          start: 0
          count: 1
        generator:
          kind: boolean_periodic
          update_interval: 100ms
          boolean_periodic:
            period: 2s
```

## 测试

使用 `mbpoll` 工具测试：

```bash
# 读取 Input Registers
mbpoll -a 1 -r 0 -c 10 -t 3 localhost

# 读取 Holding Registers
mbpoll -a 1 -r 0 -c 10 -t 4 localhost

# 读取 Coils
mbpoll -a 1 -r 0 -c 10 -t 0 localhost

# 写入 Holding Register
mbpoll -a 1 -r 0 -t 4 localhost 1234
```

## 项目结构

```
modbus-simulator/
├── cmd/
│   └── modbus-simulator/
│       └── main.go                 # 主程序入口
├── internal/
│   ├── server/
│   │   └── server.go               # Modbus 服务器封装
│   ├── register/
│   │   ├── types.go                # 寄存器类型定义
│   │   ├── store.go                # 寄存器存储
│   │   └── block.go                # 寄存器块
│   ├── generator/
│   │   ├── generator.go            # 生成器接口和配置
│   │   ├── static.go               # 静态值生成器
│   │   ├── random.go               # 随机生成器
│   │   ├── sine.go                 # 正弦波生成器
│   │   ├── spike.go                # 尖峰生成器
│   │   ├── ramp.go                 # 斜坡生成器
│   │   ├── walk.go                 # 随机游走生成器
│   │   └── boolean.go              # 布尔生成器
│   ├── config/
│   │   └── config.go               # 配置管理
│   └── gui/
│       └── app.go                  # GUI 应用
├── go.mod
├── go.sum
└── README.md
```

## 依赖库

- [fyne.io/fyne/v2](https://fyne.io/) - 跨平台 GUI 框架
- [github.com/tbrandon/mbserver](https://github.com/tbrandon/mbserver) - Modbus 服务器库
- [gopkg.in/yaml.v3](https://gopkg.in/yaml.v3) - YAML 配置解析

## 许可证

MIT License

## 贡献

欢迎提交 Issue 和 Pull Request！

## 作者

CTO.new
