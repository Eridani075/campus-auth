# Campus-Auth

OpenWrt 校园网 Dr.COM 认证客户端。通过单次 HTTP GET 请求完成认证，无需浏览器打开 Portal 页面。

## 原理

Dr.COM 认证本质就是一个 GET 请求：

```
GET http://rz.cqc.edu.cn:801/eportal/portal/login
  ?callback=dr1004
  &login_method=1
  &user_account=,0,学号
  &user_password=密码
  &wlan_user_ip=10.6.162.58    ← 路由器 WAN 口 IP
  &wlan_user_mac=000000000000
  &...
```

campus-auth 做的事：检测到需要认证 → 获取 WAN 口 IP → 构造 URL → 发 GET 请求 → 定时保活。

## 特性

- 零外部依赖，纯 Go 标准库
- 开机自启，后台静默运行
- 自动检测 Portal 并认证
- 定时保活，掉线自动重连
- Web 管理面板（配置、状态、日志、手动认证）
- LuCI 集成（OpenWrt 管理界面入口）

## 安装

```bash
# 编译（根据路由器架构选择）
./package-apk.sh amd64    # OpenWrt 23.x+ (apk)
./package.sh mipsle       # OpenWrt 22.x- (opkg)

# 可选架构: mipsle, mips, arm, arm64, amd64

# 传到路由器
scp dist/campus-auth_3.0-r1_*.apk root@192.168.1.1:/tmp/

# 安装
ssh root@192.168.1.1 'apk add --allow-untrusted /tmp/campus-auth_3.0-r1_*.apk'
# 或 opkg
ssh root@192.168.1.1 'opkg install /tmp/campus-auth_3.0-1_*.ipk'
```

## 配置

### Web 面板

浏览器打开 `http://<路由器IP>:8888/settings`，填写：

| 字段 | 说明 | 示例 |
|------|------|------|
| Portal URL | Dr.COM 认证服务器地址 | `http://rz.cqc.edu.cn:801` |
| DNS 服务器 | 校园网 DNS（内网域名无法解析时必填） | `172.16.8.35` |
| 账号 | 学号（后端自动加 `,0,` 前缀） | `2025041700208` |
| 密码 | 校园网密码 | `531341` |
| 认证接口 | 连接校园网的接口 | `wan.2103` |

保存后回到仪表盘点「手动认证」。

### 命令行

```bash
uci set campus-auth.general.dns='172.16.8.35'
uci set campus-auth.general.user_account='2025041700208'
uci set campus-auth.general.user_password='531341'
uci commit campus-auth
/etc/init.d/campus-auth restart
```

## 管理

```bash
/etc/init.d/campus-auth start     # 启动
/etc/init.d/campus-auth stop      # 停止
/etc/init.d/campus-auth restart   # 重启
/etc/init.d/campus-auth enable    # 开机自启
/etc/init.d/campus-auth disable   # 取消自启

logread -e campus-auth            # 查看日志
```

## 配置项

| 选项 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `enabled` | bool | 1 | 是否启用 |
| `port` | int | 8888 | Web 面板端口 |
| `interface` | string | wan | 认证网络接口 |
| `portal_url` | string | — | Dr.COM 认证服务器地址 |
| `dns` | string | — | DNS 服务器（内网域名解析） |
| `user_account` | string | — | 学号 |
| `user_password` | string | — | 校园网密码 |
| `user_mac` | string | 000000000000 | 上报的 MAC 地址 |
| `check_url` | string | — | 连通性检测 URL |
| `keepalive_interval` | int | 300 | 保活检测间隔（秒） |

## 编译依赖

- Go 1.22+
- upx（可选，压缩二进制）

## 项目结构

```
campus-auth/
├── auth.go          认证引擎（URL 构造、JSONP 解析、IP 检测）
├── session.go       状态机（检测 → 认证 → 保活 循环）
├── server.go        HTTP 服务器 + REST API
├── config.go        UCI 配置文件读写
├── interface.go     接口绑定 (SO_BINDTODEVICE) + 自定义 DNS
├── assets.go        Web UI（HTML/CSS/JS 内联）
├── main.go          入口
├── files/etc/       OpenWrt 配置文件、init 脚本、uci-defaults
├── luci/            LuCI 控制器
├── package-apk.sh   打包脚本（APK，OpenWrt 23.x+）
├── package.sh       打包脚本（IPK，OpenWrt 22.x-）
└── tools/mkapk/     APK 打包工具
```

## License

MIT
