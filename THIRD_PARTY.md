# 第三方组件

| 组件 | 用途 | 许可 |
| --- | --- | --- |
| [Noto Sans SC](https://fonts.google.com/noto/specimen/Noto+Sans+SC) | 卡片上的中文和界面文字 | SIL Open Font License 1.1 |
| [JetBrains Mono](https://www.jetbrains.com/lp/mono/) | 卡片上的 IP 地址 | SIL Open Font License 1.1 |
| [GeoLite2](https://dev.maxmind.com/geoip/geolite2-free-geolocation-data) | 离线地理位置和 ASN | MaxMind GeoLite2 EULA，数据库不包含在本仓库 |
| [Cloudflare IP Ranges](https://www.cloudflare.com/ips/) | 判断对端是不是 Cloudflare，从而决定是否相信 `CF-Connecting-IP` | 由 Cloudflare 公布，更新后需要重新编译 |

字体文件在 `fonts/`。更换字体后重新编译即可，卡片绘制在 `render.go` 的 `loadFonts`。
