# Campus-Auth (v3.0)

OpenWrt 校园网 Dr.COM 认证客户端。通过单次 HTTP GET 请求完成自动快速认证，无需通过浏览器手动打开 Portal 页面，并提供一个极其美观、可完全离线加载的 Web 管理面板。

---

## 📖 运行原理

本客户端旨在模拟校园网 Portal 登录的 HTTP GET 请求：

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

`campus-auth` 守护进程静默运行于后台，执行以下业务循环：
1. **网络健康监测**：周期性发起轻量级 HTTP 连通性探测。
2. **零延迟触发**：当检测到网络被重定向（Captive Portal 劫持）时，**0 秒延迟**立刻流转状态机。
3. **拨号与解析**：自动解析 WAN 口网关 IP，通过底层自定义 Dialer 与绑定的内网 DNS 触发 HTTP 登录。
4. **极速连通验证**：发送请求后仅等待 **2 秒** 即完成在线检测，使用户在断网后能秒级恢复访问。
5. **智能频率控制**：仅在认证失败或物理网线断开时启用 10 秒冷却等待，保护路由器 CPU 并防止对网关进行高频无效请求。

---

## ✨ v3.0 核心特性

- ⚡ **瞬时联网**：深度优化状态机延时，Captive Portal 触发无缝连接，成功登录后验证延迟缩短至 2 秒。
- 🛡️ **升级防刷配置**：优化 OpenWrt `uci-defaults` 逻辑，软件更新、系统固件升级或重新安装包时**自动保护用户已有配置不丢失**。
- ⚙️ **优雅资源释放**：通过 `procd` 原生控制进程生命周期，收到标准 `SIGTERM` 信号后安全执行 Go Web 服务和状态机优雅退档，释放绑定资源。
- 🪵 **系统级日志联动**：状态机日志与系统 `syslog` 完美对接，支持在 SSH 终端通过 `logread -e campus-auth` 查阅完整的历史运行轨迹。
- 🌐 **高容错网络拨号器**：重构 `BoundDialContext`，将自定义内网 DNS 直接融入底层 `net.Dialer`，原生支持 Happy Eyeballs 双栈快速连接与多网关 IP 轮询及自动连接重试。
- 🔌 **TCP/HTTP 性能复用**：启用网络探测连接池（HTTP Keep-Alive），极大节省了路由器长久运行下的 CPU 消耗。
- 🎨 **极致美学 Web 面板**：全新重构的 inline Web UI（不需要任何互联网 CDN 依赖），使用时尚的暗黑极简科技风布局，配有毛玻璃卡片样式以及呼吸外发光 LED 指示灯，支持百分百断网离线完美渲染。

---

## 📦 安装编译

根据路由器的架构选择打包脚本：

```bash
# 1. 编译与打包
./package-apk.sh amd64    # OpenWrt 23.x+ (APK 包格式)
# 或
./package.sh mipsle       # OpenWrt 22.x- (OPKG IPK 包格式)

# 可选架构: mipsle, mips, arm, arm64, amd64

# 2. 上传到路由器
scp dist/campus-auth_3.0-r1_*.apk root@192.168.1.1:/tmp/

# 3. 安装软件
ssh root@192.168.1.1 'apk add --allow-untrusted /tmp/campus-auth_3.0-r1_*.apk'
# 或安装 ipk 包：
# ssh root@192.168.1.1 'opkg install /tmp/campus-auth_3.0-1_*.ipk'
```

---

## ⚙️ 配置说明

### 1. Web 界面配置
用浏览器打开 `http://<路由器IP>:8888/`。

在配置中心，填写以下基本信息：

| 配置项 | 描述 | 示例值 |
| :--- | :--- | :--- |
| **Portal URL** | 校园网 Dr.COM 登录网关的完整地址 | `http://10.0.0.1:801` |
| **DNS 服务器** | 校园网内网解析 DNS（若无法解析内网域名必填） | `10.0.0.2` |
| **账号** | 校园网认证上网账号（学号） | `20260001` |
| **密码** | 校园网认证上网密码 | `your_password` |
| **认证网络接口** | 路由器拨号连接校园网的物理接口名称 | `wan` |

> 保存更改后，服务会自动进行重载，您也可以在仪表盘中点击「手动认证」触发即时连接。

### 2. 命令行（CLI）配置
可以通过 UCI 命令行直接编辑配置：

```bash
uci set campus-auth.general.dns='10.0.0.2'
uci set campus-auth.general.user_account='20260001'
uci set campus-auth.general.user_password='your_password'
uci commit campus-auth

# 重启服务使配置生效
service campus-auth restart
```

---

## 🛠️ 后台服务管理

```bash
service campus-auth start      # 启动服务
service campus-auth stop       # 停止服务
service campus-auth restart    # 重启服务
service campus-auth enable     # 设置开机自启动
service campus-auth disable    # 关闭开机自启动

# 实时查看状态机运行日志与拨号轨迹
logread -f -e campus-auth
```

---

## 📝 完整 UCI 配置项定义

| 选项 | 类型 | 默认值 | 说明 |
| :--- | :--- | :--- | :--- |
| `enabled` | bool | `1` | 是否启用该服务守护 |
| `port` | int | `8888` | Web 控制台后台监听端口 |
| `interface` | string | `wan` | 绑定的校园网网络物理接口 |
| `portal_url` | string | — | Dr.COM 认证 Portal 服务器地址 |
| `dns` | string | — | 自定义内网 DNS 解析服务器（IP地址） |
| `user_account` | string | — | 上网学号/账号 |
| `user_password` | string | — | 上网认证密码 |
| `user_mac` | string | `000000000000` | 网关校验的 MAC 地址 |
| `check_url` | string | `http://connect.rom.miui.com/generate_204` | 互联网连通性探测的目标 URL |
| `keepalive_interval` | int | `300` | 正常在线时的心跳保活检测间隔时间（秒） |
| `user_agent` | string | *Campus-Auth/3.0* | HTTP 认证时的伪装 User-Agent 头 |

---

## 🛠️ 项目文件结构

```text
campus-auth/
├── auth.go          # Dr.COM 认证协议封装（URL构造、JSONP响应解析）
├── session.go       # 零延迟高可靠运行状态机（检测 -> 登录 -> 心跳保活）
├── server.go        # HTTP 后台管理服务与 REST API 路由
├── config.go        # 路由器 UCI 配置文件解析及双向持久化读取
├── interface.go     # 多网关IP容错绑定、Happy Eyeballs 自定义拨号器
├── assets.go        # Premium 暗黑科技风 Web 控制台（HTML/CSS/SVG 全内联）
├── main.go          # 程序入口（优雅信号量捕获、资源初始化）
├── files/etc/       # OpenWrt 初始化脚本、系统配置模板、UCI持久化预设
├── luci/            # LuCI 服务管理界面路由定义
├── package-apk.sh   # APK 包自动化生成脚本（适配 OpenWrt 23.x+）
├── package.sh       # IPK 包自动化生成脚本（适配 OpenWrt 22.x-）
└── tools/mkapk/     # Go 原生实现的 APK 打包打包辅助工具
```

---

## 📄 开源许可证

本项目基于 [MIT License](LICENSE) 协议开源。
