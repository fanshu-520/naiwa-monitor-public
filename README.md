# 奶娃探针 · Naiwa Monitor

在自己的哪吒主控上搭建节点状态页，按节点决定访客能看到什么。看板提供地图、实时负载、网络速率和可选的流量统计。管理员可签发一次性接入命令，采集端只上报指标。

**首次启动和从旧版迁移时，公开节点列表默认为空。** 需要同时更新接入网关和公开数据服务。建议先阅读[公开范围与升级](#公开范围与升级)及[安全指南](SECURITY.md)，再部署到独立环境。仓库中的域名、地址、编号和目录均为示例。

| 目录 | 用途 |
| --- | --- |
| web | 地图、节点卡片、登录与管理页面、一次性接入界面 |
| public-feed | 订阅本机实时数据，按字段白名单生成公开的 live.json |
| enrollment | 注册网关、轻量采集端、Linux、Windows 和 Docker 安装模板 |
| deploy | Caddy 路由和 systemd 服务示例 |
| wan | 可选的 UPnP IGD 流量采集扩展及 ARM64 镜像打包脚本 |

## 公开范围与升级

`naiwa-join` 定期读取主控清单，生成本机可公开资料。`naiwa-public` 将实时数据与这份清单取交集，再写入 `/live.json`。缺失、无法解析或超过 20 秒的清单不会选中任何节点。上游标记为对访客隐藏的节点即使列入名单也会被排除。

| 接入网关配置 | 默认值 | 影响 |
| --- | --- | --- |
| `NAIWA_PUBLIC_IDS` | 空 | 用英文逗号分隔正整数节点 ID，空值不公开任何节点。无效项将阻止网关启动。 |
| `NAIWA_PUBLIC_USAGE` | `0` | 设为 `1` 后，允许公开节点的流量计数、账期、套餐额度和已填的到期日。 |
| `NAIWA_SYNC_NAMES` | `0` | 设为 `1` 后，可使用主控名称作为公开名称，并可能回写符合条件的已接入节点名称。回写范围不局限于公开名单。 |

即使后两个开关关闭，已选节点仍可能显示编号、公开名称、在线状态、地区、ASN、网络提供商、标称带宽、处理器型号与架构、资源使用率、运行时间和实时网速。仅加入允许对外展示这些数据的节点。关闭公开展示不影响管理员查看与网关本地统计。

在主机上运行 `systemctl edit naiwa-join.service`，使用独立的 systemd 覆盖配置。下面的例子仅允许展示编号 12 和 34 的非隐藏节点。

```ini
[Service]
Environment="NAIWA_PUBLIC_IDS=12,34"
Environment="NAIWA_PUBLIC_USAGE=0"
Environment="NAIWA_SYNC_NAMES=0"
```

旧版升级时先暂停对外展示，备份私有状态，停止旧版公开数据服务，再同步替换两个服务的程序、单元文件和网页资源。执行 `systemctl daemon-reload`，依次重启 `naiwa-join` 和 `naiwa-public`。先用空名单确认节点列表为空，再配置允许的编号。用未登录窗口检查页面与 `/live.json`，确认隐藏节点和未授权字段均未出现，再恢复访问。收回展示权限时清空名单并重启两项服务，检查代理缓存。若升级失败，保持对外展示关闭，成套回滚。

## 构建

使用 Linux、仍获安全更新的 Go 1.26 或更高版本（安装当前补丁）、Python 3 和 sha256sum。准备 [Nezha Agent v2.12.0](https://github.com/nezhahq/agent/tree/v2.12.0) 源码，保持上游文件的 LF 换行。先在独立部署副本中替换下方示例参数，不要把替换后的配置提交回仓库。

```sh
(cd public-feed && go test ./... && go build -o naiwa-public .)
sh enrollment/prepare.sh /absolute/path/to/agent-2.12.0
(cd enrollment && go test ./client ./gateway && sh build.sh)
python3 -I -B deploy/test_expire.py
```

prepare.sh 校验并复制上游模块清单和 gRPC 定义。build.sh 构建网关与四个客户端，把二进制文件摘要写入 out 目录里的安装脚本。不要直接运行未生成的安装模板。

## 本地配置与部署

- 在部署副本的 Caddy 配置、网关源码和安装模板中统一将 `monitor.example.com` 替换为自己的主机名，再构建并启用 HTTPS。Caddy 示例假设受信任的 Cloudflare Tunnel 将流量送到本机 18080。请勿把信任转发头的入口直接开放到公网。
- 主控使用 [Nezha Dashboard](https://github.com/nezhahq/nezha) v2.12.2。仅绑定回环地址的 8008，配置强制登录及真实 IP 头 X-Real-IP。启用外部访问前完成管理员初始化。升级后要同步检查 web/admin.html 引用的上游资源文件名与管理页面选择器。
- 主控安装目录示例为 /opt/nezha。仅将 web 内容放到静态目录，Caddyfile、凭据和可执行文件放在静态目录外。将 gateway-bin 安装为 naiwa-join，安装 naiwa-public 和 out 目录内容到相应服务及 dist 路径。单元配置见 deploy、public-feed 和 enrollment。guard.conf 是可选的 systemd 加固配置。
- overview.readonly 使用仅有 nezha:inventory:read 权限的令牌。join.secret 是上游 Agent 授权密钥。tunnel.token 由隧道管理端生成。所有真实凭据只保存在主机上，限制为服务所需权限。网关默认仅允许主控 ID 1 且角色为管理员的会话发码。请按部署环境检查该策略。
- 安装命令十分钟内有效且只能兑换一次。旧命令、脚本或下载地址更新后，请重新签发。永久下线时先撤销对应设备，再停止服务并清理节点。
- 内网穿透和 DDNS 的管理页面及接口在 Caddy 层关闭。对外开放前请验证访客只能访问公开数据，管理接口的身份验证仍然有效。

## 可选 WAN 扩展

把 wan/wan.go 复制到上游 Agent 的 pkg/monitor 目录。将文档示例地址 192.0.2.1 和 /ifc 换成路由器实际提供的 WANCommonInterfaceConfig 接口。在上游目录执行 `CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o wanagent ./cmd/agent`。将生成的文件与已验证的 ARM64 cloudflared、静态 busybox 和公共 CA 证书包 ca-certificates.crt 放入 wan 目录，按需替换 report.example.com，再执行 `python3 buildwan.py`。

专用上报通道使用 deploy/HomeCaddyfile 与 naiwa-home.service。服务端 home.env 配置 HOME_KEY、HOME_UUID、UPSTREAM_KEY，容器仅配置对应的 NAIWA_KEY 与 NAIWA_UUID。请勿将密钥写入镜像。配置完成后将 `web/orbit.js` 的 `isHome` 判断和 `public-feed/main.go` 中控制 CPU 等指标的 `if s.ID != 0` 对比值同步替换为实际 WAN 节点编号，保留排除无效 ID 的检查，并按需配置公开名单，再构建并重启数据服务。该采集方式依赖设备支持只读收发字节计数。

地图、国旗素材授权及来源见 [web/credits.txt](web/credits.txt)。

## Alpine Linux 与 OpenRC

Linux 安装命令会自动识别 Alpine OpenRC 或 systemd 247+，支持 x86_64 和 aarch64。Alpine 上以 root 执行 `apk add --no-cache curl ca-certificates` 后，从后台的「服务器 → 安全接入 → Linux」生成并运行新命令。旧命令包含旧的脚本摘要，更新后不能复用。

OpenRC 会以独立的 naiwamon 用户运行探针，使用 supervise-daemon 监护进程，并加入 default 运行级别。执行 `rc-service naiwa-monitor status` 检查状态，执行 `rc-service naiwa-monitor restart` 重启服务。安装器发现同名服务、目录或已有 naiwamon 账户时会停止以避免覆盖。

## 新节点公开名称

在「安全接入」中可选填公开名称和标称带宽（Mbps）。优先使用已激活设备的有效公开名称。默认不使用内部主机名，未设置公开名称时按出口地区和序号命名，无法定位时回退至节点编号。网关约每五秒更新一次清单。名称格式过滤无法识别所有私人信息，请手工检查。

序号按注册时所在国家或地区递增，保存在接入服务的 allocation.json。请随 nodes.json 私下备份，不要放入仓库。用户切换出口国家或地区后会重新分配序号。

### 离线地理和网络资料

部署前在 /opt/nezha/geo 下准备以下文件，授予服务只读权限。

- city.mmdb 和 asn.mmdb 分别为 [DB-IP City Lite](https://db-ip.com/db/download/ip-to-city-lite) 和 [DB-IP ASN Lite](https://db-ip.com/db/download/ip-to-asn-lite) 解压后的数据库。保留页面上的 DB-IP 署名和链接。更新库时用新文件原子替换旧文件，再重启 naiwa-join。
- places.json 为国家代码到中文名称数组的映射，例如 {"JP":["日本"]}，也可使用已有的离线地区名称表。缺少名称的国家显示代码。
- bandwidth.json 可选，按服务器编号保存已有节点的 Mbps 数值，例如 {"12":500}。

接入服务将允许公开的资料写至 /run/naiwa-join/profile.json。公开数据服务仅提取定义好的字段。ASN 表示出口网络归属，州省为估算结果，均无法证明具体住址或合同签约厂商。

为接入服务独立准备 `/opt/nezha/naming.token`，默认只授予 `nezha:inventory:read`。只有选择启用 `NAIWA_SYNC_NAMES=1` 并需要写回时才添加 `nezha:server:write`。即使不公开节点，也需要只读令牌和上述必需的地理资料。凭据由 root 所有，权限 `0600`，通过 systemd 的 `LoadCredential` 提供。更换后重启 `naiwa-join`。

## 流量统计与套餐

在后台「安全接入」中为新节点选填套餐，也可以选择已有节点补填或修改。仅在启用 `NAIWA_PUBLIC_USAGE=1` 后，公开节点才展示用量、额度和已填写的合约信息。标称带宽独立展示。留空到期日即可省略合约信息。

- 流量额度支持 GB、GiB、TB 和 TiB。按供应商的计费方式选择双向合计、仅出站（上传）或仅入站（下载）。账期按 UTC+8 每月指定日零点重置，可选 1 至 31 日。短月没有该日时取当月最后一天。
- 本期用量达到额度的 80% 和 100% 时，看板分别提示接近上限和已达上限。带宽上限以 Mbps 显示。看板不会自动限速或断网。
- 网关按网卡计数器的增量统计流量。中途接入、上报中断和计数器重置可能导致记录不完整。云厂商还可能按目的地、网络层级或账户共享额度计费，请以供应商账单为准。

### 部署与升级

1. 私下备份接入服务状态目录。网关每分钟将计数检查点写入 `traffic.json`，并用 `plans.json` 保存已有节点的套餐覆盖值。两者均需限制访问，不得放入公开静态目录或提交到仓库。
2. 同步升级接入网关、公开数据服务和 Web 静态文件。将 `/dashboard/naiwa/plans` 的 POST 请求转发到接入网关，沿用其他接入管理接口的管理员验证。网络提供商使用文字标识，无需额外的品牌图标。
3. 重启接入网关和公开数据服务，刷新管理页面，确认可以读取套餐。使用未登录窗口核对选定的节点和公开字段，并确认匿名请求无法读取或修改管理接口中的套餐。

### 国旗资源

本地保存 [flag-icons 7.9.0](https://github.com/lipis/flag-icons/tree/v7.9.0) 的全部 278 个 4×3 SVG 与 MIT 许可。静态路径为 `/flags/4x3/cn.svg` 等。前端通过 `flags.CN` 获取路径，使用 `flagImage(code)` 生成图标，未收录的代码回退到 xx.svg。升级时同步更新 web/flags、geo.js 中的索引和页面资源版本。

## 导航、处理器与离线清理

- 把 web/index.html 中页头和页脚的 https://example.com/ 换成导航站 HTTPS 地址。web/portal.svg 是独立的导航图标，入口不依赖浏览器历史。
- 轻量客户端启动时读取处理器名称。公网只展示经过格式过滤的型号和已知架构，不展示原始硬件对象。旧设备缺少型号时显示「型号未上报」。
- 升级 Linux 客户端前，在部署副本运行构建脚本，脚本自动将 out/upgrade.sh 的 SHA-256 填入同级 web/enroll.js 的 upgradeHash。更新 web/admin.html 的资源版本，再同步上传。升级命令仅用于原版 systemd、OpenRC 服务。Docker 需保留原挂载，重建镜像并替换旧容器。
- 清理定时器可选，默认建议保持关闭。确认可恢复备份且接受删除历史记录后，再配置独立账号和凭据。将 deploy/naiwa-expire.py 安装到 /opt/nezha，deploy/naiwa-expire.service 和 deploy/naiwa-expire.timer 放到 /etc/systemd/system。使用现有 overview.readonly 和单独的 expiry.token，后者只授予 nezha:inventory:delete。将密钥文件设为 root 所有、权限 0600。运行 python3 -I -B deploy/test_expire.py 进行模拟测试，部署后执行 systemctl daemon-reload 和 systemctl enable --now naiwa-expire.timer。
- 清理任务按香港时间每六小时检查一次。连续两次判定离线严格超过七天且仍有其他节点在线时，复查编号、UUID 与最后上报时间，每次最多删除一个。主控重启、响应异常或时钟跳变时推迟清理。会删除哪吒记录和相应历史，但保留注册凭据，设备重新上线时可能获得新编号。永久下线另行撤销设备凭据。

## 许可与署名

原创代码使用 [MIT 许可证](LICENSE)。国旗、地图、地理数据和上游组件各自适用原许可。构建或分发前请阅读[第三方说明](THIRD_PARTY_NOTICES.md)。
