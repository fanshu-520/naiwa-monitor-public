# 第三方组件与数据

根目录的 [MIT 许可证](LICENSE) 适用于本项目原创代码。以下材料保留各自的署名与许可。品牌名称仅用于识别上游项目或网络提供商。

## 网页资源和地理数据

| 来源 | 用途与许可 |
| --- | --- |
| [flag-icons 7.9.0](https://github.com/lipis/flag-icons/tree/v7.9.0) | `web/flags/4x3` 的 278 个 SVG。© 2013 Panayiotis Lipiridis，MIT，见[随附许可](web/flags/LICENSE)。 |
| [Natural Earth](https://www.naturalearthdata.com/about/terms-of-use/) | 陆地轮廓，公共领域。 |
| [mledoze/countries](https://github.com/mledoze/countries) | [geo.js](web/geo.js) 中提取的国家和地区坐标按 [ODbL 1.0](https://opendatacommons.org/licenses/odbl/1-0/) 提供。 |
| [IP Geolocation by DB-IP](https://db-ip.com/) | 部署者另行下载 City Lite 与 ASN Lite，适用 [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)。部分地名和网络提供商名称经过翻译或缩写。 |

部署网页时请一并提供 [credits.txt](web/credits.txt)，保留页面中的署名和链接。

## 构建和运行组件

| 组件 | 上游许可 |
| --- | --- |
| [Nezha Agent v2.12.0](https://github.com/nezhahq/agent/blob/v2.12.0/LICENSE) 和 [Dashboard v2.12.2](https://github.com/nezhahq/nezha/blob/v2.12.2/LICENSE) | WTFPL 2.0。构建脚本从指定 Agent 源码复制模块清单及协议定义。 |
| [Gorilla WebSocket v1.5.3](https://github.com/gorilla/websocket/blob/v1.5.3/LICENSE) | BSD-2-Clause |
| [MaxMind DB Reader v1.13.1](https://github.com/oschwald/maxminddb-golang/blob/v1.13.1/LICENSE) | ISC |
| [gopsutil v4.26.11](https://github.com/shirou/gopsutil/blob/v4.26.11/LICENSE) | BSD-3-Clause |
| [gRPC-Go v1.86.0](https://github.com/grpc/grpc-go/blob/v1.86.0/LICENSE) | Apache-2.0 |
| [Go Protocol Buffers v1.36.12](https://github.com/protocolbuffers/protobuf-go/blob/v1.36.12/LICENSE) | BSD-3-Clause |
| [Caddy](https://github.com/caddyserver/caddy/blob/master/LICENSE)、[cloudflared](https://github.com/cloudflare/cloudflared/blob/master/LICENSE) | Apache-2.0，另行安装。 |
| [BusyBox](https://busybox.net/license.html) | 可选 WAN 镜像使用外部提供的二进制，适用 GPL-2.0。 |

本表列出主要组件。再分发二进制或镜像时，按实际构建版本核对直接与间接依赖、证书包及所带工具，随包提供所需的许可正文、版权声明、NOTICE 和对应源码或获取方式。
