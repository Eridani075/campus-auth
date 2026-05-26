# Campus-Auth (v3.0)

> [!IMPORTANT]
> **说明与免责声明**
> 1. **开发背景**：本项目完全由 AI 编码助手设计、开发、测试与重构。
> 2. **使用限制**：本项目仅供计算机网络技术研究、个人学术探讨和学习交流使用，不提供任何商业目的支持。
> 3. **免责条款**：用户在使用本软件时应遵守所在学校及网络服务提供商的相关管理条例。因使用本软件导致的任何账户限制、网络断开或其他直接/间接损失，作者及开发AI均不承担任何责任。

Campus-Auth 是一个专为 OpenWrt 路由器设计的校园网 Dr.COM 自动认证客户端。通过在后台静默运行的轻量级守护进程，代替人工在浏览器中打开 Portal 登录页面的步骤，实现自动检测、登录与掉线重连功能，并内置了一个可完全离线加载的 Web 配置与管理面板。

---

## 🛠️ 工作原理

本客户端旨在模拟标准的 Dr.COM 登录 HTTP GET 请求：

```text
GET http://<PORTAL_IP>:<PORT>/eportal/portal/login
  ?callback=dr1004
  &login_method=1
  &user_account=,0,<学号/账号>
  &user_password=<密码>
  &wlan_user_ip=<WAN口IP>
  &wlan_user_mac=000000000000
  &...
```

后台 `campus-auth` 进程的运行逻辑如下：
1. **连通性探测**：定时对指定的检测 URL（如小米或 Google 连通性测试服务）发起轻量级 HTTP 请求。
2. **状态流转**：当检测到 HTTP 重定向（代表被 captive portal 拦截）或无法连接时，状态机自动流转到待认证状态。
3. **接口绑定与解析**：获取 WAN 口物理网卡的当前 IP，利用绑定的自定义内网 DNS 进行域名解析。
4. **提交认证**：发起标准的 HTTP GET 登录请求，并在登录动作后等待 2 秒以使网关路由规则完成更新，随后再次进入探测周期。
5. **频率限制与保护**：若认证失败或检测到无物理网络连接，状态机将进入 10 秒以上的冷却等待周期，避免频繁尝试对路由器及校园网关造成不必要的开销。

---

## 📋 功能特性

- **高效运行时**：采用纯 Go 语言编写，不依赖任何第三方运行时或动态链接库，内存占用小。
- **配置持久化安全**：改进了 `uci-defaults` 初始化策略，系统固件升级、软件包更新或重新安装时，会自动保留现有的用户配置，避免信息丢失。
- **服务优雅退出**：接入 OpenWrt 的 `procd` 服务进程管理系统，接收到标准的 `SIGTERM` 信号时能优雅释放网络绑定端口与退出状态机。
- **系统日志集成**：状态机日志与系统的 `syslog` 统一对接，支持通过 `logread -e campus-auth` 实时跟踪服务运行轨迹。
- **TCP/HTTP 连接复用**：利用 Go 内部的连接池复用机制（HTTP Keep-Alive），显著减少长久运行时频繁网络握手带来的 CPU 消耗。
- **网络容错拨号器**：重构了网络拨号与解析逻辑，将内网 DNS 绑定到标准 `net.Dialer`，支持网关多 IP 轮询与双栈 Happy Eyeballs 连接容错机制。
- **极简离线 Web UI**：内置了采用暗黑科技风格设计的管理控制面板。该页面不包含任何外部网络加载资源（如 CDN 字体或图标），使用内联 SVG 矢量图标，确保在断网未认证期间能百分之百在本地正常渲染加载。

---

## 📦 编译与安装

根据您目标路由器的 CPU 架构选择对应的编译与打包脚本：

```bash
# 1. 执行脚本进行 cross-compile 与打包
./package-apk.sh amd64    # 适用于 OpenWrt 23.x+ 版本 (APK 格式包)
# 或
./package.sh mipsle       # 适用于 OpenWrt 22.x- 及更早版本 (OPKG IPK 格式包)

# 可选架构: mipsle, mips, arm, arm64, amd64

# 2. 将编译生成的安装包传输至路由器
scp dist/campus-auth_3.0-r1_*.apk root@192.168.1.1:/tmp/

# 3. 在路由器终端中执行安装命令
ssh root@192.168.1.1 'apk add --allow-untrusted /tmp/campus-auth_3.0-r1_*.apk'
# 若为旧版 IPK 包：
# ssh root@192.168.1.1 'opkg install /tmp/campus-auth_3.0-1_*.ipk'
```

---

## ⚙️ 配置说明

### 1. Web 界面配置
使用浏览器访问 `http://<您的路由器IP>:8888/` 即可打开管理后台。

在配置中心，填写以下基本信息：

| 配置项 | 描述 | 示例值 |
| :--- | :--- | :--- |
| **Portal URL** | 校园网 Dr.COM 认证服务器的登录重定向地址 | `http://10.0.0.1:801` |
| **DNS 服务器** | 校园网内网 DNS 服务器（若内网认证域名无法解析时必须填写） | `10.0.0.2` |
| **账号** | 您的校园网登录上网账号（学号） | `20260001` |
| **密码** | 您的校园网认证上网密码 | `your_password` |
| **认证网络接口** | 路由器拨号连接校园网的 WAN 物理网口名称 | `wan` |

> 提示：点击「保存更改」后服务会自动重载配置。您也可以在主仪表盘点击「手动认证」强制触发一次认证流程。

### 2. 命令行（CLI）配置
您也可以在路由器的 SSH 终端中直接通过 UCI 命令进行配置：

```bash
uci set campus-auth.general.dns='10.0.0.2'
uci set campus-auth.general.user_account='20260001'
uci set campus-auth.general.user_password='your_password'
uci commit campus-auth

# 重启服务使配置生效
service campus-auth restart
```

---

## 💻 服务管理

在路由器 SSH 终端中，可以使用系统标准指令对服务进行管理：

```bash
service campus-auth start      # 启动服务
service campus-auth stop       # 停止服务
service campus-auth restart    # 重启服务
service campus-auth enable     # 开启开机自启
service campus-auth disable    # 关闭开机自启

# 实时查看后台运行日志
logread -f -e campus-auth
```

---

## 📋 UCI 配置项表

| 选项 | 类型 | 默认值 | 说明 |
| :--- | :--- | :--- | :--- |
| `enabled` | bool | `1` | 是否启用该服务后台守护 |
| `port` | int | `8888` | Web 控制面板后台监听的 HTTP 端口 |
| `interface` | string | `wan` | 绑定的校园网出口网络物理网卡接口 |
| `portal_url` | string | — | Dr.COM 认证 Portal 服务器网关地址 |
| `dns` | string | — | 自定义内网 DNS 解析服务器地址（IPv4） |
| `user_account` | string | — | 上网学号/账号 |
| `user_password` | string | — | 上网登录密码 |
| `user_mac` | string | `000000000000` | 网关验证所上报的客户端 MAC 地址 |
| `check_url` | string | `http://connect.rom.miui.com/generate_204` | 互联网连通性探测的测试目标 URL |
| `keepalive_interval` | int | `300` | 正常在线时的心跳保活检测间隔时间（秒） |
| `user_agent` | string | *Campus-Auth/3.0* | HTTP 发起认证请求时的伪装 User-Agent 头 |

---

## 📁 项目结构

```text
campus-auth/
├── auth.go          # 认证协议封装（认证 URL 构造及网关 JSONP 响应提取）
├── session.go       # 后台状态机循环（负责探测状态、发起登录及心跳保活控制）
├── server.go        # HTTP 网页管理服务器与相关后端 REST API 定义
├── config.go        # UCI 配置文件的双向读写与持久化持久化操作
├── interface.go     # 自定义 Dialer 构造、双栈 Happy Eyeballs 与物理接口绑定
├── assets.go        # inline Web 管理页面资源（HTML、CSS 及内联 SVG 图标）
├── main.go          # 主程序入口（初始化配置、状态机及优雅停机信号处理）
├── files/etc/       # 包含 OpenWrt 启动脚本、UCI 配置预设及初始化 defaults 脚本
├── luci/            # 包含 LuCI 控制面板路由定义
├── package-apk.sh   # 自动化生成适配 OpenWrt 23.x+ (APK 格式) 的打包脚本
├── package.sh       # 自动化生成适配 OpenWrt 22.x- (OPKG IPK 格式) 的打包脚本
└── tools/mkapk/     # 使用 Go 原生实现的 APK 打包打包辅助工具
```

---

## 📄 许可证

本项目基于 [MIT License](LICENSE) 协议开源。
