# SmsForwarder 主动控制·客户端 (Windows 版)

> 在 Windows 上通过浏览器远程管理 Android 端的 [SmsForwarder](https://github.com/pppscn/SmsForwarder)。
> 支持所有 9 项主动控制功能，可注册为 **Windows 服务** 开机自启动。

---

## 📋 目录

- [功能一览](#功能一览)
- [安全措施](#安全措施)
- [环境要求](#环境要求)
- [安装教程](#安装教程)
  - [1. 安装 Go 环境](#1-安装-go-环境)
  - [2. 安装 Node.js 环境](#2-安装-nodejs-环境)
  - [3. 下载源码](#3-下载源码)
  - [4. 一键构建](#4-一键构建)
  - [5. 安装为 Windows 服务（可选）](#5-安装为-windows-服务可选)
- [使用教程](#使用教程)
  - [前台运行（调试）](#前台运行调试)
  - [作为 Windows 服务运行](#作为-windows-服务运行)
  - [浏览器访问](#浏览器访问)
- [卸载教程](#卸载教程)
  - [1. 停止并卸载 Windows 服务](#1-停止并卸载-windows-服务)
  - [2. 删除程序文件](#2-删除程序文件)
  - [3. 清理配置文件](#3-清理配置文件)
- [常见问题](#常见问题)
- [项目结构](#项目结构)
- [通信架构](#通信架构)
- [许可证](#许可证)

---

## 功能一览

本程序为 Android 端 SmsForwarder 的**主动控制·客户端**的 Windows 实现，提供与 Android 端完全相同的 9 项远程控制功能：

| 功能 | 路由 | 说明 |
|------|------|------|
| ✉️ **发短信** | `/sms/send` | 远程发送短信，支持双卡、多号码群发 |
| 📨 **查短信** | `/sms/query` | 查看短信记录，支持收件/发件/全部筛选、关键词搜索 |
| 📞 **查通话** | `/call/query` | 查看通话记录，含来电/去电/未接 |
| 👥 **查话簿** | `/contact/query` | 搜索手机联系人 |
| ➕ **加话簿** | `/contact/add` | 添加新联系人到手机通讯录 |
| 🔋 **查电量** | `/battery/query` | 查看电池电量百分比、温度、电压、充电状态 |
| 📍 **查定位** | `/location/query` | 获取手机最后定位（经纬度+地址），含地图链接 |
| 💻 **WOL 唤醒** | `/wol/send` | 远程网络唤醒局域网内的电脑 |
| 📋 **一键克隆** | `/clone/push` `/clone/pull` | 在手机之间推送/拉取完整配置（发送通道、转发规则等） |

---

## 安全措施

与 Android 客户端完全一致，支持 4 种安全模式：

| 模式 | 值 | 说明 |
|------|----|------|
| 无加密 | `0` | 明文 JSON 传输，无任何保护 |
| 签名密钥 (HmacSHA256) | `1` | 请求/响应携带时间戳+HmacSHA256 签名，**防篡改 + 防重放**，适合内网 |
| RSA 非对称加密 | `2` | 客户端用公钥加密请求，服务端用私钥解密，**全程密文传输** |
| SM4 对称加密 | `3` | 国密 SM4-CBC 模式，**密文传输**，微信小程序同款加密方案 |

> **安全建议**：内网使用建议至少开启**签名模式**；公网或跨网络传输务必使用 **RSA 或 SM4 加密**。

---

## 环境要求

| 依赖 | 版本要求 | 用途 |
|------|---------|------|
| [Go](https://go.dev/dl/) | 1.22+ | 编译后端 HTTP 服务器 + Windows 服务 |
| [Node.js](https://nodejs.org/) | 18+ (LTS) | 构建前端 React 页面 |

> 构建完成后，运行环境**不需要** Go 和 Node.js，仅需一个 `.exe` 文件。

---

## 安装教程

### 1. 安装 Go 环境

**方式一：使用 winget 安装（推荐）**

```cmd
winget install GoLang.Go
```

**方式二：手动安装**

1. 访问 [Go 下载页面](https://go.dev/dl/)
2. 下载 Windows 版 MSI 安装包（如 `go1.22.5.windows-amd64.msi`）
3. 双击安装，一路默认下一步
4. 安装完成后，打开**新的**命令提示符验证：

```cmd
go version
```

预期输出：`go version go1.22.5 windows/amd64`

### 2. 安装 Node.js 环境

**方式一：使用 winget 安装（推荐）**

```cmd
winget install OpenJS.NodeJS.LTS
```

**方式二：手动安装**

1. 访问 [Node.js 下载页面](https://nodejs.org/)
2. 下载 Windows LTS 版 MSI 安装包
3. 双击安装，一路默认下一步
4. 安装完成后，打开**新的**命令提示符验证：

```cmd
node --version
npm --version
```

### 3. 下载源码

```cmd
git clone https://github.com/你的用户名/smsforwarder-client.git
cd smsforwarder-client
```

> 如果你没有 GitHub 仓库，也可以直接下载 ZIP 压缩包解压。

### 4. 一键构建

在项目根目录双击运行 `build.bat`，或打开命令提示符执行：

```cmd
build.bat
```

构建过程会自动完成以下步骤：

```
[1/3] 构建前端 React 应用...    → npm install → npm run build
[2/3] 下载 Go 依赖...           → go mod download
[3/3] 编译 Go 后端...           → go build → SmsForwarderClient.exe
```

构建成功后，在项目根目录会生成 `SmsForwarderClient.exe`（约 15-20MB，单文件，含前端页面）。

> **手动构建**（不依赖 build.bat）：
> ```cmd
> cd frontend
> npm install
> npm run build
> cd ../backend
> go mod download
> go build -ldflags="-s -w" -o ../SmsForwarderClient.exe
> ```

### 5. 安装为 Windows 服务（可选）

> 安装为 Windows 服务后，程序会在**系统启动时自动运行**，无需手动启动。

**以管理员身份打开命令提示符**，然后执行：

```cmd
# 进入程序所在目录
cd C:\path\to\SmsForwarderClient.exe

# 安装为 Windows 服务（自动启动类型）
SmsForwarderClient.exe install
```

预期输出：

```
✅ 服务 'SmsForwarderClient' 已安装成功
   启动服务: sc start SmsForwarderClient
   停止服务: sc stop SmsForwarderClient
   卸载服务: sc delete SmsForwarderClient
```

> ⚠️ **注意**：`install` 命令只是注册服务，不会自动启动。下一步手动启动。

验证服务是否安装成功：

```cmd
sc query SmsForwarderClient
```

看到 `STATE` 为 `STOPPED` 表示安装成功。

---

## 使用教程

### 前台运行（调试）

```cmd
# 以管理员身份运行
SmsForwarderClient.exe run
```

输出示例：

```
2026/08/02 10:00:00 🚀 SmsForwarder 客户端服务已启动，访问 http://localhost:5432
```

按 `Ctrl+C` 停止。

### 作为 Windows 服务运行

**以管理员身份打开命令提示符：**

```cmd
# 启动服务
SmsForwarderClient.exe start
```

或者使用 Windows 内置的 `sc` 命令：

```cmd
sc start SmsForwarderClient
```

验证服务正在运行：

```cmd
sc query SmsForwarderClient
```

看到 `STATE` 为 `RUNNING` 表示启动成功。

**其他管理命令：**

```cmd
# 停止服务
SmsForwarderClient.exe stop

# 或使用 sc 命令
sc stop SmsForwarderClient

# 查看服务状态
sc query SmsForwarderClient

# 查看帮助
SmsForwarderClient.exe help
```

**使用 Windows 服务管理器（图形界面）：**

1. 按 `Win + R`，输入 `services.msc` 回车
2. 在列表中找到 **SmsForwarder 客户端**
3. 右键可手动启动/停止/重启
4. 双击可修改启动类型（自动/手动/禁用）

### 浏览器访问

1. 打开浏览器，访问 `http://localhost:5432`
2. 输入 Android SmsForwarder 的服务端地址（如 `http://192.168.1.100:9090`）
3. 选择与 Android 服务端相同的安全模式
4. 输入对应的密钥（签名密钥/RSA公钥/SM4密钥）
5. 点击 **🔗 测试连接**，验证成功后会显示设备信息
6. 点击 **🚀 进入控制台** 进入功能仪表盘
7. 点击功能图标使用对应功能

---

## 卸载教程

### 1. 停止并卸载 Windows 服务

**以管理员身份打开命令提示符：**

```cmd
# 进入程序所在目录
cd C:\path\to\SmsForwarderClient.exe

# 停止服务
SmsForwarderClient.exe stop

# 卸载服务
SmsForwarderClient.exe remove
```

预期输出：

```
✅ 服务 'SmsForwarderClient' 已卸载
```

或者使用 `sc` 命令：

```cmd
# 停止服务
sc stop SmsForwarderClient

# 删除服务
sc delete SmsForwarderClient
```

验证服务已删除：

```cmd
sc query SmsForwarderClient
```

预期输出：`The specified service does not exist as an installed service`

### 2. 删除程序文件

```cmd
# 删除程序目录（注意替换为你的实际路径）
rmdir /s /q C:\path\to\smsforwarder-client
```

### 3. 清理配置文件

程序的配置文件存储在 `%APPDATA%\SmsForwarderClient\config.json`，包含你保存的服务端地址和密钥信息。

**删除配置（可选）：**

```cmd
# 删除整个配置目录
rmdir /s /q %APPDATA%\SmsForwarderClient
```

或者只删除配置文件：

```cmd
del %APPDATA%\SmsForwarderClient\config.json
```

> 如不删除，日后重新安装时配置会自动恢复。

---

## 常见问题

### Q: 服务无法启动，提示"拒绝访问"？

A: 安装和启动服务需要**管理员权限**。请右键"命令提示符"选择"以管理员身份运行"。

### Q: 端口 5432 被占用怎么办？

A: 修改配置文件 `%APPDATA%\SmsForwarderClient\config.json` 中的 `serverPort` 字段，修改后重启服务。

### Q: 连接 Android 服务端提示"连接超时"？

A: 请检查：
1. Android 手机和 Windows 电脑是否在同一个局域网
2. Android 端 SmsForwarder 的"主动控制·服务端"是否已开启
3. 服务端地址和端口是否正确（注意 Android 端的端口号，默认 9090）
4. 安全模式和服务端是否一致（无加密/签名/RSA/SM4）

### Q: 如何修改监听端口？

A: 编辑配置文件 `%APPDATA%\SmsForwarderClient\config.json`，修改 `serverPort` 字段：

```json
{
  "current": {
    "serverPort": 5432,
    ...
  }
}
```

修改后重启服务生效。

### Q: 如何查看服务日志？

A: 前台运行（`SmsForwarderClient.exe run`）时，日志会直接输出到控制台。作为服务运行时，日志会写入 Windows 事件查看器：

1. 按 `Win + R`，输入 `eventvwr.msc` 回车
2. 展开"Windows 日志" → "应用程序"
3. 筛选来源为 "SmsForwarderClient"

---

## 项目结构

```
smsforwarder-client/
├── backend/                        # Go 后端源代码
│   ├── main.go                     # 入口 + 服务注册 + 静态文件嵌入
│   ├── go.mod / go.sum             # Go 模块定义 + 依赖锁定
│   ├── server/
│   │   └── server.go               # HTTP 服务器（路由 + 中间件 + 11 个 API handlers）
│   ├── crypto/
│   │   ├── sign.go                 # HmacSHA256 签名（含时间戳容差校验）
│   │   ├── rsa.go                  # RSA-OAEP 加解密（含密钥生成）
│   │   └── sm4.go                  # SM4-CBC 加解密（PKCS7 填充）
│   ├── models/
│   │   ├── base.go                 # BaseRequest / BaseResponse 统一数据模型
│   │   ├── config.go               # ConfigData / SimInfo
│   │   ├── sms.go                  # SmsSendData / SmsQueryData / SmsInfo
│   │   ├── call.go                 # CallQueryData / CallInfo
│   │   ├── contact.go              # ContactQueryData / ContactAddData / ContactInfo
│   │   └── other.go                # BatteryData / LocationData / WolData / CloneInfo
│   ├── client/
│   │   └── sms_client.go           # HTTP 客户端（11 个 API，完整加密/解密/签名流程）
│   ├── config/
│   │   └── config.go               # 配置管理（%APPDATA% 持久化，历史记录去重）
│   └── service/
│       └── winsvc.go               # Windows 服务封装（install/remove/start/stop）
├── frontend/                       # React 前端源代码
│   ├── package.json                # 前端依赖定义
│   ├── tsconfig.json               # TypeScript 配置
│   ├── vite.config.ts              # Vite 构建配置（开发代理 + 构建输出到 backend/dist）
│   ├── index.html                  # HTML 入口
│   └── src/
│       ├── main.tsx                # React 入口
│       ├── App.tsx                 # 路由配置（11 个页面）
│       ├── types/index.ts          # TypeScript 类型定义
│       ├── api/client.ts           # 后端 API 调用封装
│       └── pages/
│           ├── Login.tsx           # 登录页（服务地址/安全模式/密钥/历史记录）
│           ├── Dashboard.tsx       # 功能仪表盘（3 列网格，仅显示服务端已启用的功能）
│           ├── SmsSend.tsx         # 发短信
│           ├── SmsQuery.tsx        # 查短信
│           ├── CallLog.tsx         # 查通话
│           ├── Contacts.tsx        # 查联系人
│           ├── ContactAdd.tsx      # 加联系人
│           ├── Battery.tsx         # 查电量
│           ├── Location.tsx        # 查定位
│           ├── Wol.tsx             # WOL 唤醒
│           └── Clone.tsx           # 一键克隆
├── build.bat                       # 一键构建脚本（前端 → Go 编译 → 单 exe）
├── .gitignore                      # Git 忽略规则
└── README.md                       # 本文件
```

---

## 通信架构

```
┌──────────────────────────────────────────────────────────────────┐
│                         Windows 电脑                              │
│  ┌─────────────────┐    明文 JSON     ┌──────────────────────┐   │
│  │  浏览器 (React)  │ ──────────────→ │  Go 后端 (localhost)  │   │
│  │  localhost:5432  │ ←────────────── │  :5432                │   │
│  └─────────────────┘    明文 JSON     │  ┌────────────────┐   │   │
│                                       │  │ 加密/解密/签名   │   │   │
│                                       │  │ (RSA/SM4/HMAC)  │   │   │
│                                       │  └────────────────┘   │   │
│                                       │  ┌────────────────┐   │   │
│                                       │  │ 配置持久化      │   │   │
│                                       │  │ (config.json)   │   │   │
│                                       │  └────────────────┘   │   │
│                                       │  ┌────────────────┐   │   │
│                                       │  │ Windows 服务    │   │   │
│                                       │  │ (开机自启)      │   │   │
│                                       │  └────────────────┘   │   │
│                                       └──────────────────────┘   │
└──────────────────────────────────────────────────────────────────┘
               │
               │ HTTP POST + 加密/签名
               │
┌──────────────┴───────────────────────────────────────────────────┐
│                     Android 手机                                  │
│  ┌──────────────────────────────────────────────────────────────┐│
│  │  SmsForwarder 主动控制·服务端 (AndServer HTTP Server)         ││
│  │  :9090                                                       ││
│  │  ├─ /config/query   → 能力列表 + 设备信息                    ││
│  │  ├─ /sms/send       → 发送短信                              ││
│  │  ├─ /sms/query      → 查询短信                              ││
│  │  ├─ /call/query     → 查询通话                              ││
│  │  ├─ /contact/query  → 查询联系人                            ││
│  │  ├─ /contact/add    → 添加联系人                            ││
│  │  ├─ /battery/query  → 查询电池                              ││
│  │  ├─ /location/query → 获取定位                              ││
│  │  ├─ /wol/send       → WOL 唤醒                              ││
│  │  ├─ /clone/push     → 推送配置                              ││
│  │  └─ /clone/pull     → 拉取配置                              ││
│  └──────────────────────────────────────────────────────────────┘│
└──────────────────────────────────────────────────────────────────┘
```

**关键设计：**

- **前端不接触密钥**：RSA 私钥、SM4 密钥、签名密钥全部在 Go 后端处理，前端只传明文 JSON
- **单文件分发**：前端静态文件通过 `//go:embed` 嵌入 Go 二进制，最终只有一个 `.exe`
- **Windows 服务原生支持**：使用 `golang.org/x/sys/windows/svc` 实现，失败自动重启
- **加密算法完全对齐**：HmacSHA256 签名、RSA-OAEP、SM4-CBC 与 Android 端精确一致

---

## 许可证

MIT License

Copyright (c) 2024

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.