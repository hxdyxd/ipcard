# ipcard

自托管的访客 IP 信息卡。浏览器打开首页会看到一张 PNG 卡片，也可以直接取 JSON。访问日志和管理后台只在 `/admin`，首页没有入口。

地理信息来自本机的 GeoLite2 数据库。除了你自己配置的域名，程序不向外发送访客 IP。

仓库里没有真实域名、服务器地址、密码、证书或数据库。这些都在运行时产生，或者用启动参数传入。

## 功能

- `GET /` 首页，`GET /ip.png` 单栈卡片，`GET /json` 单栈 JSON，`GET /dual.png?v4=&v6=` 双栈卡片
- 语言按 `Accept-Language` 自动选择英文、简体中文或繁体中文，也可以用 `?lang=en|zh-Hans|zh-Hant`。默认英文
- 可选的 IPv4 / IPv6 分域名探测，用来在一张卡片上同时画出两个地址
- 请求来自 Cloudflare 时，用 `CF-Connecting-IP` 作为访客地址，并且不再额外加 CORS 头，避免和 Cloudflare 自己加的头叠成两份
- 管理后台分三页：大屏、日志、配置。日志按同一 IP 的短时间连续访问折叠，可按最新访问或首次访问排序，点开看每一次的来源、设备和语言，可筛选和导出 CSV
- 首次启动生成管理员密码，只写进本机日志。账号、保留天数、登录有效期和记录开关可以在后台修改

## 准备

- Go 1.26（见 `go.mod`）
- 能监听 80 的权限。只有在启用 `-tls-hosts` 时才需要 443
- 两份 GeoLite2：City 和 ASN

编译：

```sh
CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o ipcard .
```

下载数据库可以用 `deploy/update-db.sh`。它从公开镜像拉取 GeoLite2-City 和 GeoLite2-ASN，放到 `/opt/ipcard/data/`。这些 `.mmdb` 文件体积大，而且受 MaxMind 许可约束，不要放进 git。镜像可能失效；失效时请用自己的 MaxMind 许可密钥从官方渠道下载，并放到同一个目录。

## 运行

```sh
sudo useradd --system --home /opt/ipcard --shell /usr/sbin/nologin ipcard
sudo mkdir -p /opt/ipcard/data
sudo cp ipcard /opt/ipcard/ipcard
sudo cp deploy/update-db.sh /opt/ipcard/update-db.sh
sudo chown -R ipcard:ipcard /opt/ipcard
sudo IPCARD_NO_RESTART=1 /opt/ipcard/update-db.sh
```

常用参数：

| 参数 | 默认 | 作用 |
| --- | --- | --- |
| `-addr` | `:80` | HTTP 监听地址 |
| `-data` | `/opt/ipcard/data` | 配置、日志和证书目录 |
| `-city`、`-asn` | `/opt/ipcard/data/GeoLite2-*.mmdb` | 地理库路径 |
| `-probe-v4` | 空 | 只走 IPv4 的源站，例如 `https://v4.example.com` |
| `-probe-v6` | 空 | 只走 IPv6 的源站，例如 `https://v6.example.com` |
| `-tls` | `:443` | 证书监听地址；没有 `-tls-hosts` 时不会真正开 TLS |
| `-tls-hosts` | 空 | 用 Let's Encrypt 为这些域名签发证书，逗号分隔 |
| `-demo` | 空 | 写出一张示例 PNG 后退出 |
| `-lookup` | 空 | 打印某个 IP 的 JSON 后退出 |

`-probe-v4` 和 `-probe-v6` 只填源站，不要带路径，也不要带账号密码。页面会请求对应源站的 `/json`。两个都留空时，首页只显示当前这次连接的地址。

域名如果经过 Cloudflare，不要放进 `-tls-hosts`。证书只签给直接解析到这台机器、并且 80 端口能被 Let's Encrypt 访问到的名字。程序会在到期前大约 30 天自动续期，证书缓存在 `-data/certs`。服务要一直开着，80 端口不能被强制跳转到 HTTPS，否则续期失败。

把 `deploy/ipcard.service`、`deploy/ipcard-update.service` 和 `deploy/ipcard-update.timer` 复制到 `/etc/systemd/system/`，按自己的域名改 `ExecStart` 里被注释掉的那一行，然后：

```sh
sudo systemctl daemon-reload
sudo systemctl enable --now ipcard ipcard-update.timer
```

第一次启动后查看初始密码。密码只出现这一次：

```sh
sudo journalctl -u ipcard | grep 'admin account created'
```

然后打开 `https://你的域名/admin` 登录，并立刻改掉密码。首页没有指向后台的链接。

本地试跑可以不占用 80 端口：

```sh
./ipcard -addr 127.0.0.1:8080 -data ./data -city ./data/GeoLite2-City.mmdb -asn ./data/GeoLite2-ASN.mmdb
```

## 反代和双栈

源站可以只监听 HTTP。前面用 Cloudflare 或别的反代时：

- 把访客真实地址放在 `CF-Connecting-IP`。程序只在 TCP 对端地址属于 Cloudflare 网段时相信这个头，网段列表在 `cf/ips-v4` 和 `cf/ips-v6`
- 反代如果自己也加 `Access-Control-Allow-Origin`，不要让源站再加一次。来自 Cloudflare 的连接会自动跳过，避免浏览器看到两份 CORS 头
- 想同时看到 IPv4 和 IPv6 时，准备两个 HTTPS 名字：一个只有 A 记录，一个只有 AAAA 记录，分别传给 `-probe-v4` 和 `-probe-v6`
- 公网页面不要写死后端地址。探测域名只来自上面的启动参数

源站如果前面还有一层本机反代，程序看到的对端会是 `127.0.0.1`，这时不会采用 `CF-Connecting-IP`。让 Cloudflare 直接连到这个进程，或者让那层反代保留 Cloudflare 的来源地址。

## 管理后台

| 页面 | 地址 |
| --- | --- |
| 大屏 | `/admin` |
| 日志 | `/admin/logs` |
| 配置 | `/admin/settings` |

登录失败 10 分钟内累计 8 次会锁定 15 分钟。改密码、改配置和退出登录都要带当前会话的校验值。日志默认把同一 IP、间隔不超过 10 分钟的连续访问收成一组，可以改成 1 分钟或 30 分钟。列表默认按最新一次访问排序，也可以改成按首次访问排序。点开一组可以看到每一次的路径、来源、设备、浏览器、语言、状态和组织。

导出地址是 `GET /admin/export.csv`，沿用当前筛选条件，最多 2 万行。

配置写在 `-data/config.json`，权限 `0600`。日志写在 `-data/logs.db`。这两个文件都在 `.gitignore` 里。

## 目录

| 路径 | 作用 |
| --- | --- |
| `main.go` | 监听、路由、CORS、真实 IP、证书、访问记录 |
| `page.go` | 首页。双栈探测只请求 `-probe-v4` / `-probe-v6` 的 `/json` |
| `render.go` | PNG 卡片。字号、颜色、角标都在这里 |
| `geo.go` | GeoLite2 查询，区分使用地和注册地 |
| `i18n.go` | 英文、简体、繁体文案，以及 `Accept-Language` 匹配 |
| `ua.go` | 浏览器、系统、设备和机器人识别 |
| `store.go` | 配置文件、SQLite 日志、分组查询、统计 |
| `admin.go` / `admin_page.go` | 登录、大屏、日志、配置 |
| `cf.go` 和 `cf/` | Cloudflare 网段 |
| `fonts/` | 嵌入卡片的字体 |
| `deploy/` | systemd 单元和地理库更新脚本 |

## 以后怎么改

- 改卡片外观：编辑 `render.go` 里的字号、颜色和 `infoBlock` 的行，然后重新编译。手机上看不清时，优先加大 `makeFace` 的字号，而不是只改首页 CSS，因为图片会随屏幕缩小
- 改文案或加语言：编辑 `i18n.go` 的 `dict`。地名来自 GeoLite2 自己的多语言字段；库里没有繁体时，繁体页面仍显示库里的简体地名
- 加日志字段：同时改 `visitCols`、`visitRow`、`insertArgs`、`scanDest` 和 `schemaSQL`。已经在跑的库会由 `ensureColumns` 补列，不用手工改表
- 更新 Cloudflare 网段：用 <https://www.cloudflare.com/ips-v4> 和 <https://www.cloudflare.com/ips-v6> 覆盖 `cf/` 里的两个文件，再编译
- 换字体：替换 `fonts/` 里的文件，保持 `render.go` 的 `go:embed` 路径不变。需要 TrueType 或 OpenType

测试：

```sh
CGO_ENABLED=0 go test ./...
```

## 不要提交的东西

- 域名、探测地址、证书名。用 `-probe-v4`、`-probe-v6`、`-tls-hosts`
- 管理员密码和 `config.json`
- `logs.db`、证书、`*.pem`、`*.key`
- `*.mmdb`

公开仓库前确认工作区里没有 `config.json`、证书和 `.mmdb`。管理员密码只出现在服务器本机的启动日志里。

## 许可证

本项目采用 MIT + NO CLAUDE License（MITNC-1.0），见 [LICENSE](LICENSE)。
