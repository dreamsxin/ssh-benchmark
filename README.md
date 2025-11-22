# SSH Benchmark Tool

一个基于 Go 和 SSH 的批量服务器网络性能检查和压力测试工具，可以同时对多台服务器进行网卡带宽检查和 HTTP 压力测试。

## 功能特性

- 🔌 **批量 SSH 连接** - 支持密码和密钥认证
- 📊 **网络信息收集** - 检查网卡速度、IP 地址、MAC 地址等
- ⚡ **WRK 压力测试** - 执行 HTTP 负载测试并收集详细指标
- 📈 **延迟分析** - 提供详细的延迟百分位统计
- 🔍 **实时进度** - 显示详细的执行进度和调试信息
- 📋 **多种输出格式** - 表格显示和 JSON 报告
- 🚀 **并发执行** - 同时测试多台服务器

## 安装要求

### 系统要求

- Go 1.19 或更高版本
- 目标服务器需要支持 SSH 访问
- 目标服务器需要安装或能够自动安装 wrk 工具

### 安装 wrk（目标服务器）

工具会自动检测并安装 wrk，也可以手动安装：

```bash
# Ubuntu/Debian
sudo apt-get update
sudo apt-get install -y build-essential libssl-dev git
git clone https://github.com/wg/wrk.git
cd wrk && make
sudo cp wrk /usr/local/bin/

# CentOS/RHEL
sudo yum groupinstall 'Development Tools'
sudo yum install -y openssl-devel git
git clone https://github.com/wg/wrk.git
cd wrk && make
sudo cp wrk /usr/local/bin/
```

## 快速开始

### 1. 克隆和编译

```bash
git clone <repository-url>
cd ssh-benchmar
go mod tidy
go build -o ssh-benchmar
```

### 2. 创建配置文件

创建 `config.json` 文件：

```json
{
  "servers": [
    {
      "host": "192.168.1.100",
      "port": 22,
      "username": "root",
      "password": "your-password",
      "network_interface": "eth0"
    },
    {
      "host": "192.168.1.101",
      "port": 22,
      "username": "ubuntu",
      "key_file": "/path/to/private_key",
      "network_interface": "ens33"
    }
  ],
  "wrk": {
    "url": "http://your-api-server.com/api/test",
    "threads": 4,
    "connections": 100,
    "duration": "30s",
    "latency": true
  },
  "timeout": 30
}
```

### 3. 运行测试

```bash
# 基本运行
./ssh-benchmark config.json

# 详细调试模式
./ssh-benchmark config.json --verbose
```

## 配置说明

### 服务器配置

| 字段                | 类型   | 必需 | 说明                                   |
| ------------------- | ------ | ---- | -------------------------------------- |
| `host`              | string | 是   | 服务器 IP 地址或主机名                 |
| `port`              | int    | 否   | SSH 端口，默认 22                      |
| `username`          | string | 是   | SSH 用户名                             |
| `password`          | string | 否\* | SSH 密码（与 key_file 二选一）         |
| `key_file`          | string | 否\* | SSH 私钥文件路径（与 password 二选一） |
| `network_interface` | string | 是   | 要检查的网络接口名称                   |

### WRK 测试配置

| 字段          | 类型    | 必需 | 说明                            |
| ------------- | ------- | ---- | ------------------------------- |
| `url`         | string  | 是   | 要测试的目标 URL                |
| `threads`     | int     | 否   | 线程数，默认 4                  |
| `connections` | int     | 否   | 并发连接数，默认 100            |
| `duration`    | string  | 否   | 测试时长，默认 "30s"            |
| `script`      | string  | 否   | Lua 脚本路径（可选）            |
| `latency`     | boolean | 否   | 是否生成详细延迟报告，默认 true |

### 全局配置

| 字段      | 类型 | 必需 | 说明                            |
| --------- | ---- | ---- | ------------------------------- |
| `timeout` | int  | 否   | SSH 连接超时时间（秒），默认 30 |

## 输出说明

### 表格输出示例

```text
HOST            NETWORK SPEED  IP ADDRESS       REQUESTS/S  LATENCY AVG  ERRORS  STATUS
192.168.1.100   1000 Mb/s      192.168.1.100/24 2450        12.34ms      0       ✓
192.168.1.101   1000 Mb/s      192.168.1.101/24 2310        13.45ms      2       ✓

SUMMARY:
Total Servers: 2
Successful: 2
Failed: 0
Average RPS: 2380
Max RPS: 2450
Min RPS: 2310
Average Latency: 12.34ms
```

### 详细延迟报告

```text
DETAILED LATENCY REPORT:
========================

Host: 192.168.1.100
Average Latency: 12.34ms
Max Latency: 45.67ms
Standard Deviation: 3.21ms
Latency Percentiles:
  50%: 10.12ms
  75%: 15.23ms
  90%: 25.45ms
  99%: 40.12ms
Socket Errors:
  Connect: 0, Read: 0, Write: 0, Timeout: 0
---
```

### JSON 报告

工具会生成 `benchmark-report.json` 文件，包含完整的测试结果：

```json
{
  "results": [
    {
      "host": "192.168.1.100",
      "network_info": {
        "interface": "eth0",
        "speed": "1000 Mb/s",
        "duplex": "Full",
        "ip_address": "192.168.1.100/24",
        "mac_address": "00:11:22:33:44:55",
        "mtu": 1500,
        "rx_bytes": 1024000,
        "tx_bytes": 512000,
        "errors": 0
      },
      "wrk_result": {
        "requests_per_second": 2450.5,
        "transfer_per_second": "2.45MB",
        "latency_avg": "12.34ms",
        "latency_stdev": "3.21ms",
        "latency_max": "45.67ms",
        "latency_percentiles": {
          "50%": "10.12ms",
          "75%": "15.23ms",
          "90%": "25.45ms",
          "99%": "40.12ms"
        },
        "requests_total": 73515,
        "errors_total": 0,
        "duration": "30s",
        "socket_errors": {
          "connect": 0,
          "read": 0,
          "write": 0,
          "timeout": 0
        }
      },
      "timestamp": "2023-10-01T10:30:00Z"
    }
  ],
  "summary": {
    "total_servers": 2,
    "success_count": 2,
    "failed_count": 0,
    "avg_rps": 2380.25,
    "max_rps": 2450.5,
    "min_rps": 2310.0,
    "avg_latency": "12.34ms"
  }
}
```

## 调试信息

工具提供详细的调试信息，帮助诊断问题：

### 启用详细模式

```bash
./ssh-benchmark config.json --verbose
```

### 调试信息示例

```text
[14:30:25] Starting SSH Benchmark Tool
[14:30:25] Loading configuration from: config.json
[14:30:25] Configuration loaded successfully
[14:30:25] Target servers: 2
[14:30:25] [1/2] Starting checks for server: 192.168.1.100
[14:30:25] [192.168.1.100] Establishing SSH connection...
[14:30:26] [SSH] SSH connection established successfully
[14:30:26] [192.168.1.100] Checking network interface: eth0
[14:30:26] [192.168.1.100] Network information collected: 1000 Mb/s 192.168.1.100/24
[14:30:26] [192.168.1.100] Starting WRK benchmark test...
[14:30:56] [192.168.1.100] WRK test completed: 2450 req/sec, 12.34ms avg latency
[14:30:56] Progress: 1/2 servers completed (50%)
```

## 项目结构

```text
ssh-benchmark/
├── main.go                 # 主程序入口
├── config/
│   └── config.go          # 配置加载和解析
├── ssh/
│   ├── client.go          # SSH 客户端实现
│   └── command.go         # SSH 命令执行
├── network/
│   └── network.go         # 网络信息收集
├── benchmark/
│   └── wrk.go             # WRK 测试和结果解析
├── output/
│   └── report.go          # 报告生成和输出
├── go.mod
├── go.sum
└── README.md
```

## 故障排除

### 常见问题

1. **SSH 连接失败**

   - 检查用户名、密码或密钥文件
   - 验证网络连通性和防火墙设置
   - 确认 SSH 服务正在运行

2. **WRK 安装失败**

   - 确保目标服务器有互联网连接
   - 检查编译工具（gcc, make）是否安装
   - 手动安装 wrk 并重新运行

3. **权限不足**

   - 确保 SSH 用户有权限执行网络检查命令
   - 需要 root 或 sudo 权限安装 wrk

4. **测试目标不可达**
   - 验证测试 URL 是否可以从目标服务器访问
   - 检查目标服务的防火墙设置

### 调试技巧

1. 使用 `--verbose` 参数获取详细日志
2. 检查生成的 JSON 报告了解详细错误信息
3. 手动 SSH 到目标服务器验证连接和命令执行
4. 单独运行 wrk 命令验证测试配置

## 贡献指南

欢迎提交 Issue 和 Pull Request！

1. Fork 本项目
2. 创建功能分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 开启 Pull Request

## 联系方式

如有问题或建议，请通过以下方式联系：

- 提交 [Issue](https://github.com/dreamsxin/ssh-benchmark/issues)

## 更新日志

### v1.0.0

- 初始版本发布
- 支持批量服务器测试
- 网络信息收集和 WRK 压力测试
- 详细延迟报告和进度显示
