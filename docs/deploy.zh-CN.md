# 部署与运维

[English](deploy.md) · **简体中文**

Knockbox 服务端只有一个 Go 二进制文件和一个 SQLite 数据库文件，不需要额外安装数据库服务、Redis 或消息队列（限流在内存中计数，推送重试队列直接存在 SQLite 里）。任何能跑容器或二进制的机器都可以部署。

部署完成后怎么发送消息，见 [api.zh-CN.md](api.zh-CN.md)。

- [选一种装法](#选一种装法)
- [Docker Compose](#docker-compose)
- [Docker，一条命令](#docker一条命令)
- [预编译二进制](#预编译二进制)
- [从源码编译](#从源码编译)
- [镜像](#镜像)
- [第一次启动](#第一次启动)
- [放到公网上](#放到公网上)
- [升级与回滚](#升级与回滚)
- [备份](#备份)
- [出问题的时候](#出问题的时候)
- [配置](#配置)
- [给别人用的那种形态](#给别人用的那种形态)
- [用你自己的 APNs 密钥](#用你自己的-apns-密钥)

## 选一种装法

| 方式 | 适用场景 | 升级方式 |
|---|---|---|
| [Docker Compose](#docker-compose) | 大多数场景，配置与数据集中管理 | `docker compose pull && docker compose up -d` |
| [Docker，一条命令](#docker一条命令) | 快速在本地或测试机试跑 | 停掉并删除旧容器后重新 `docker run` |
| [预编译二进制](#预编译二进制) | 没有容器环境，或习惯直接用 systemd 管理 | 替换二进制文件后重启服务 |
| [从源码编译](#从源码编译) | 需要自行修改代码（需 Go 1.26+） | `git pull && make build` |

下文示例中的 `push.example.com` 均代表手机实际可访问的公网或内网域名，使用时请替换为你的真实地址。

## Docker Compose

复制仓库里的 [compose.yaml](../compose.yaml)，把 `IGO_SERVER_EXTERNAL_URL` 改成你的实际地址，然后启动：

```bash
docker compose up -d
docker compose logs
```

完整的 `compose.yaml` 如下：

```yaml
services:
  knockbox:
    image: ghcr.io/aichy126/knockbox:latest
    container_name: knockbox
    restart: unless-stopped
    ports:
      - "127.0.0.1:8080:8080"
    environment:
      IGO_SERVER_EXTERNAL_URL: "https://push.example.com"
      IGO_SERVER_NAME: "My Push"
    volumes:
      - knockbox-data:/app/data
    healthcheck:
      test: ["CMD", "wget", "-qO-", "http://127.0.0.1:8080/health"]
      interval: 30s
      timeout: 5s
      start_period: 10s
      retries: 3

volumes:
  knockbox-data:
```

配置里有两个地方需要注意：

- **`127.0.0.1:8080:8080`** 只绑定了本机回环地址，因为容器内部只监听明文 HTTP，生产环境建议由前置反向代理处理 HTTPS/TLS。如果只是本机测试，改成 `"8080:8080"` 即可。
- **`knockbox-data:/app/data`** 使用了 Docker 命名卷。如果你想直接看到宿主机上的数据目录，改成挂载本地路径即可，例如 `- ./data:/app/data`。

日常运维命令：

```bash
docker compose logs -f                        # 查看实时日志
docker compose restart                        # 重启
docker compose pull && docker compose up -d   # 升级
docker compose down                           # 停止并移除容器（数据卷保留）
```

## Docker，一条命令

```bash
docker run -d --name knockbox -p 8080:8080 -v knockbox-data:/app/data \
  -e IGO_SERVER_EXTERNAL_URL=http://localhost:8080 \
  ghcr.io/aichy126/knockbox
docker logs knockbox
```

适合快速体验。正式长期运行建议切到 Docker Compose，配置留在文件里更容易维护和回溯。

## 预编译二进制

每个 Release 都会提供 Linux、macOS、Windows 和 FreeBSD 的预编译包，覆盖 `amd64`、`arm64`、`386` 和 `arm` 架构。前往 [Releases 页面](https://github.com/aichy126/knockbox/releases)下载对应版本：

```bash
tar xzf knockbox_*_linux_amd64.tar.gz
cp config.toml.example config.toml   # 修改 server.external_url
./knockbox serve -c config.toml
```

压缩包内包含可执行文件、`config.toml.example`、中英文 README 和 SECURITY 文档。二进制为纯静态编译，不需要额外运行时，也不依赖系统动态库。

如果用 systemd 托管，可以参考这份 unit 文件：

```ini
[Unit]
Description=Knockbox
After=network-online.target

[Service]
ExecStart=/opt/knockbox/knockbox serve -c /opt/knockbox/config.toml
WorkingDirectory=/opt/knockbox
User=knockbox
Restart=always
RestartSec=3

[Install]
WantedBy=multi-user.target
```

## 从源码编译

```bash
git clone https://github.com/aichy126/knockbox.git
cd knockbox
make build          # 产出 ./knockbox
```

编译需要 Go 1.26 或更高版本，构建 Web 管理后台需要 Node 20+（`make build` 会自动先构建前端）。Go 编译默认并必须保持 `CGO_ENABLED=0`，因为使用的 SQLite 驱动是纯 Go 实现，静态二进制和极简镜像都依赖这一点。

构建产物依然是一个单二进制文件：管理后台打包到 `admin/dist` 后通过 `go:embed` 嵌进二进制，Release 包和 Docker 镜像都已经自带，普通部署不需要装 Node/npm。如果自己编时跳过前端构建，服务端仍能正常编译运行，只是访问后台会提示前端未构建，其他推送接口不受影响。

## 镜像

| 镜像仓库 | 地址 |
|---|---|
| GitHub Container Registry | [`ghcr.io/aichy126/knockbox`](https://github.com/aichy126/knockbox/pkgs/container/knockbox) |
| Docker Hub | [`aichy66/knockbox`](https://hub.docker.com/r/aichy66/knockbox) |

两个仓库均提供 `linux/amd64` 和 `linux/arm64` 多架构镜像，且内容完全一致（发布流水线只构建一次，再把 manifest 同步到另一边，digest 相同），按网络速度选快的拉即可。

镜像 tag 只有 `latest` 和确切版本号（如 `v1.0.3`），不提供 `v1`、`1.0` 这类漂移 tag，避免无意中自动升级。

```bash
docker pull ghcr.io/aichy126/knockbox:v1.0.3   # 锁定具体版本
docker pull aichy66/knockbox                   # 或从 Docker Hub 拉取 latest
```

## 第一次启动

首次启动会自动初始化数据库和管理员账号，并在日志里打印初始用户名和密码（**只打印这一次**）：

```bash
docker compose logs | grep -A2 -i password
```

接着按顺序完成配对：

1. 打开 `https://push.example.com/login` 登录后台。
2. 进入「配对设备」页面，页面会显示一个配对二维码。
3. 在手机上安装 [iOS 客户端](https://apps.apple.com/app/id6811317906)并扫码绑定。
4. 在后台设置页把初始密码改掉。

如果忘了记录初始密码，直接用命令行重置即可，不需要改数据库：

```bash
docker compose exec -it knockbox /app/knockbox user passwd admin
```

### 最要紧的是 `IGO_SERVER_EXTERNAL_URL`

配对链接和附件下载地址都基于这个地址拼出来，所以必须填写**手机实际能访问到的地址**，而不是容器内部地址。配错时常见两种症状：

- 设备配对成功了，但消息里的图片全都加载成空白。
- 扫完二维码后，App 根本连不上服务器。

配对前可以先访问 `GET /api/v1/server` 验证连通性，接口会返回服务器名和版本号（客户端也是靠它区分「地址不对」和「配对码无效」）。

## 放到公网上

服务端只监听明文 HTTP，不内置 TLS。建议把容器端口绑在 `127.0.0.1`，前面挂一层反向代理处理 HTTPS。

**Caddy**（自动申请和续期证书）：

```caddyfile
push.example.com {
	reverse_proxy 127.0.0.1:8080
	request_body {
		max_size 25MB
	}
}
```

**nginx**：

```nginx
server {
    listen 443 ssl http2;
    server_name push.example.com;

    ssl_certificate     /etc/letsencrypt/live/push.example.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/push.example.com/privkey.pem;

    # 至少不小于 storage.max_upload_mb，否则普通消息正常、
    # 上传附件时会直接返回 413。
    client_max_body_size 25m;

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host              $host;
        proxy_set_header X-Real-IP         $remote_addr;
        proxy_set_header X-Forwarded-For   $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

建议加上 `X-Forwarded-For`：配对和公共注册的限流按客户端 IP 统计，不透传的话服务端看到的来源 IP 全是反代机器自己。

代理配好后，把 `IGO_SERVER_EXTERNAL_URL` 改为 `https://push.example.com` 并重启容器。

## 升级与回滚

```bash
docker compose pull && docker compose up -d
```

数据库表结构迁移会在启动时按顺序自动执行并记录，所以常规升级只需拉取新镜像重启即可。升级前仍建议扫一眼对应版本的 Release Notes，确认有没有配置变更。

需要回滚时，在 `compose.yaml` 里把镜像改回旧版本 tag：

```yaml
image: ghcr.io/aichy126/knockbox:v1.0.2
```

数据库迁移不会自动回退。相隔一个小版本通常可直接回滚；如果跨了多个版本，建议恢复升级前的数据库备份。

## 备份

所有持久化数据都在 `/app/data` 目录下：

```
data/
  knockbox.db        SQLite 主库（消息、频道、设备、账号）
  knockbox.db-wal    WAL 预写日志
  files/             按内容寻址的附件文件
  logs/              按大小和天数轮转的日志
  backup/            定时生成的数据库快照
```

服务端每隔 `retention.backup_every_hours` 小时（默认 24）会自动给数据库做一次快照，默认保留 `retention.backup_keep` 份（默认 7 份）。快照通过 SQLite 的 `VACUUM INTO` 生成，即便服务正在写入，产出的也是数据一致的单文件，比直接拷贝安全得多。

**注意快照里不包含附件文件。** 做完整备份时，可以停掉容器直接打包整个 `/app/data`，或者把 `data/files/` 和最新一份快照一起拷走。

从快照恢复的步骤：

```bash
docker compose down
# 将快照文件覆盖回 data/knockbox.db，并删除同目录下残留的 -wal 和 -shm 文件
docker compose up -d
```

切忌在服务运行中直接 `cp data/knockbox.db`：如果漏了旁边的 `-wal` 文件，拷出来的库会丢失最近的写入。

## 出问题的时候

**检查服务是否存活：**

```bash
curl -fsS https://push.example.com/health          # 含数据库连通性检查
curl -fsS https://push.example.com/api/v1/server   # 返回名称、版本与能力
```

**App 看不到内容或无法配对：** 先核对 `IGO_SERVER_EXTERNAL_URL`。另外配对码是一次性的，超过 `server.pair_ttl`（默认 10 分钟）就会过期，需要重新生成新的配对码。

**发送返回 `"code":1`：** 具体原因写在 `msg` 里。注意业务拒绝的响应 HTTP 状态码依然是 200，见[读响应](api.zh-CN.md#读响应)。

**发送返回 401：** 频道 token 填错了，或者该频道已被删除。服务端对不存在和已停用的 token 统一返回同一条报错。

**接口返回成功但手机没响：** 按下面顺序排查：

1. 检查频道是否开启了静音（静音状态存在服务端，消息仍会保存但不会推响铃）。
2. 检查 iOS 系统设置里是否开启了本 App 的通知权限，以及这台设备是否仍在设备列表里。
3. 查看 `data/logs/knockbox.log`，里面记录了每次推送尝试和 APNs 的返回值。如果看到 `410`，说明该设备 token 已被 Apple 注销，重新打开一次 App 上报新 token 即可恢复。

**普通文字正常，发图片附件失败：** 通常是前置反代的 `client_max_body_size` 小于 `storage.max_upload_mb`。

需要更详细的排障日志时，把环境变量 `IGO_LOCAL_LOGGER_LEVEL` 设为 `DEBUG` 后重启。

## 配置

可以复制 `config.toml.example` 修改，也可以全部通过环境变量覆盖。环境变量的命名规则是 `IGO_` 加上大写的配置路径，点号替换为下划线：

```
server.external_url         ->  IGO_SERVER_EXTERNAL_URL
apns.production.key_base64  ->  IGO_APNS_PRODUCTION_KEY_BASE64
limit.send_qps              ->  IGO_LIMIT_SEND_QPS
```

密钥类敏感配置建议优先用环境变量传入，避免明文落在 `config.toml` 里。

`[public]` 段的配置优先级略微特殊：**在 Web 管理后台保存过一次之后，以后台存入数据库的值为准**，配置文件和环境变量仅作为首次启动时的默认值。

<details>
<summary><b>全部配置项</b></summary>

### `[server]`

| 键 | 默认值 | 说明 |
|---|---|---|
| `name` | `"My Push"` | 在客户端里显示的服务器名称。 |
| `external_url` | `"http://localhost:8080"` | 手机实际能访问到的外部地址，用于拼装配对链接和附件下载链接。 |
| `pair_ttl` | `600` | 配对码有效期（秒），用完即失效。 |

### `[local]`（HTTP 服务）

| 键 | 默认值 | 说明 |
|---|---|---|
| `address` | `":8080"` | 监听地址，省略主机名则监听所有网卡。 |
| `debug` | `false` | 开启 Gin 的 debug 模式，启动时打印全部路由并输出更详细的请求日志，仅建议本地排障时开启。 |

### `[local.logger]`

| 键 | 默认值 | 说明 |
|---|---|---|
| `dir` | `"./data/logs"` | 日志目录，启动时自动创建。 |
| `name` | `"knockbox.log"` | 日志文件名。 |
| `access` | `true` | 是否记录每条 HTTP 访问日志。 |
| `level` | `"INFO"` | 日志级别：`DEBUG`、`INFO`、`WARN`、`ERROR`。 |
| `max_size` | `50` | 单文件超过多少 MB 后触发轮转。 |
| `max_backups` | `5` | 最多保留几个轮转归档文件。 |
| `max_age` | `14` | 归档日志保留天数。 |

### `[sqlite.knockbox]`

| 键 | 默认值 | 说明 |
|---|---|---|
| `data_source` | `./data/knockbox.db?…` | 数据库路径和 pragma 参数。**不要删改默认的 pragma 链**，其中的 WAL、`busy_timeout`、`secure_delete` 和 `auto_vacuum` 都是必要项，启动时会校验关键参数。 |
| `max_open` / `max_idle` | `4` / `4` | 连接池大小。 |
| `is_debug` | `false` | 是否打印执行的 SQL 语句。 |

### `[bootstrap]`（初始账号）

| 键 | 默认值 | 说明 |
|---|---|---|
| `username` | `"admin"` | 数据库中没有任何账号时自动创建的管理员用户名。 |
| `password` | `""` | 留空时随机生成密码，并在首次启动日志里打印一次。 |

### `[apns]`

| 键 | 默认值 | 说明 |
|---|---|---|
| `enabled` | `true` | 设为 `false` 时关闭推送（消息仍正常入库）。 |
| `topic` | `"com.miramiao.knockbox"` | 目标 App 的 Bundle ID，仅在使用自己的推送密钥并自行编译客户端时才需要改。 |
| `team_id` | `"258X46W652"` | APNs 密钥所属的 Apple Team ID。 |
| `concurrency` | `8` | 推送并发数。 |
| `timeout_ms` | `8000` | 单次 APNs 请求超时（毫秒）。 |
| `max_attempts` | `5` | 失败重试次数，退避间隔为 5s / 30s / 2m / 10m / 30m。 |
| `default_expiration` | `86400` | APNs 离线重试有效期（秒）。**不要设为 0**，0 表示如果手机此刻不在线就直接丢弃。 |

`[apns.production]` 和 `[apns.sandbox]` 各自支持 `key_id`、`key_file` 和 `key_base64`。`production` 全留空时会使用仓库内置的 topic 专用密钥，详见[用你自己的 APNs 密钥](#用你自己的-apns-密钥)。`sandbox` 仅在你用 Xcode Debug 自行编译客户端时才需要配。

### `[storage]`（附件）

| 键 | 默认值 | 说明 |
|---|---|---|
| `dir` | `"./data/files"` | 附件存储目录，按内容哈希寻址。 |
| `max_upload_mb` | `20` | 单文件上传大小上限（MB），前置代理放行上限应不小于此值。 |
| `url_ttl` | `604800` | 签名下载链接的有效期（秒）。通知可能延迟送达，设得太短会导致点开看到空白图。 |
| `image_max_px` | `1600` | 正文图片重编码后的最大边长（像素）。 |
| `thumb_max_px` | `600` | 缩略图最大边长（像素），用于控制通知扩展在 24 MB 内存预算内加载。 |
| `jpeg_quality` | `82` | 重编码 JPEG 质量。 |

### `[retention]`（保留与备份）

| 键 | 默认值 | 说明 |
|---|---|---|
| `days` | `0` | 自动清理多少天之前的历史消息（实例全局生效）；0 表示永久保留。 |
| `backup_every_hours` | `24` | 自动做数据库快照的间隔小时数；0 表示关闭。 |
| `backup_keep` | `7` | 保留的快照份数。 |
| `backup_dir` | `"./data/backup"` | 快照存放目录。 |

### `[reply]`（回复回调）

| 键 | 默认值 | 说明 |
|---|---|---|
| `webhook_timeout_ms` | `5000` | 单次回调请求超时（毫秒）。 |
| `webhook_max_attempts` | `3` | 失败重试次数，退避间隔为 5s / 30s / 2m。 |
| `public_allow_private` | `false` | 公共模式下是否允许回调访问内网地址；自建实例默认允许。 |

### `[limit]`（全局限流）

| 键 | 默认值 | 说明 |
|---|---|---|
| `send_qps` | `20` | 单个频道 token 每秒允许的请求数；0 表示不限。 |
| `send_burst` | `60` | 允许的瞬时突发条数。 |
| `pair_per_min` | `5` | 单个 IP 每分钟允许的配对提交次数。配对码只有 8 位字符（约 40 bit 熵），需要配合一次性使用、10 分钟过期和 IP 限流来防止暴力猜测。 |
| `body_max_kb` | `1024` | 单条消息正文大小上限（KB），超出时直接报错拒绝。 |

### `[public]`（公共实例模式，见[给别人用的那种形态](#给别人用的那种形态)）

| 键 | 默认值 | 说明 |
|---|---|---|
| `enabled` | `false` | 设为 `true` 时首页变为公开自助接入页。 |
| `register_per_hour` | `3` | 单个 IP 每小时最多可创建的新身份数。 |
| `max_channels` | `20` | 每个成员可创建的频道数量上限。 |
| `max_messages_per_day` | `500` | 每个成员滚动 24 小时内的消息发送上限。 |
| `retention_days` | `30` | 公共模式成员的消息保留天数；与 `retention.days` 同时配置时取更严格的一方。 |
| `site_name` | `"Knockbox"` | 公开页面展示的站点名称。 |
| `docs_url` | `"/docs"` | 接入页上「使用说明」按钮的跳转路径。 |

</details>

## 给别人用的那种形态

同一个二进制也支持公开多用户模式。当 `public.enabled = true` 时，首页会展示自助接入页：任何访客打开页面扫码即可自动分配一个独立身份和默认频道，全程无需注册和设密码。<https://knockbox.miramiao.com/> 跑的就是这种模式。

`[public]` 段下的几项配置专门用来约束公共实例的资源占用，包括单 IP 每小时开号数、单用户频道数、日发送上限以及消息保留天数。

默认关闭该模式时，访问首页会直接跳到 `/login`，所有公开注册接口返回 404，外部无法在你的服务器上自行开号。

## 用你自己的 APNs 密钥

仓库默认内置了一把公开的 APNs 密钥，这样没有 Apple 开发者账号（$99/年）也能直接自建推送。这把密钥绑定了当前 App 的 topic（`com.miramiao.knockbox`），只能推给 App Store 上的 Knockbox 客户端，无法推送到其他 App。

由于密钥是公开的，对应的安全边界写在 [SECURITY.zh-CN.md](../SECURITY.zh-CN.md) 中：如果有人同时拿到了你某台设备的 APNs token，就可以用这把公开密钥给该设备发推送。如果你希望消除这个风险，可以按下面步骤换成自己的密钥：

1. 在自己的 Apple 开发者账号里创建一把 APNs Auth Key。
2. 通过 `apns.production.key_file`（或环境变量 `IGO_APNS_PRODUCTION_KEY_BASE64`）配置密钥，并填好对应的 `apns.production.key_id` 和 `apns.team_id`。
3. 把 `apns.topic` 改成你自己的 Bundle ID。
4. 用该 Bundle ID 自行编译并签名 iOS 客户端。

第 4 步不能省略：APNs 设备 token 与 Bundle ID 强绑定，你自己的密钥无法给别人签名的 App 发推送。
