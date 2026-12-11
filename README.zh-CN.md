<p align="center">
  <img src="https://aichy126.github.io/miramiao/knockbox/images/icon-256.png" width="104" alt="">
</p>

<h1 align="center">Knockbox</h1>

<p align="center">
  可自建的 iOS 双向推送通知服务端。<br>
  接在脚本、CI、监控或 AI Agent 上，一行 <code>curl</code> 推到手机，需要拍板时直接在手机里点选回复。
</p>

<p align="center">
  <a href="README.md">English</a> · <b>简体中文</b>
</p>

<p align="center">
  <a href="https://github.com/aichy126/knockbox/actions/workflows/ci.yml"><img src="https://github.com/aichy126/knockbox/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/aichy126/knockbox/releases"><img src="https://img.shields.io/github/v/release/aichy126/knockbox?color=4F63EE" alt="最新版本"></a>
  <a href="https://github.com/aichy126/knockbox/pkgs/container/knockbox"><img src="https://img.shields.io/badge/ghcr.io-aichy126%2Fknockbox-4F63EE?logo=github" alt="GitHub Container Registry"></a>
  <a href="https://hub.docker.com/r/aichy66/knockbox"><img src="https://img.shields.io/docker/pulls/aichy66/knockbox?logo=docker&color=4F63EE" alt="Docker Hub"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/licence-MIT-blue.svg" alt="许可：MIT"></a>
</p>

<p align="center">
  <a href="https://apps.apple.com/app/id6811317906"><img src="https://aichy126.github.io/miramiao/knockbox/images/badge-appstore-zh.svg" height="44" alt="从 App Store 下载"></a>
</p>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://aichy126.github.io/miramiao/knockbox/images/arch-zh-dark.svg">
    <img src="https://aichy126.github.io/miramiao/knockbox/images/arch-zh-light.svg" width="880" alt="脚本发 curl 到你自己的服务器，直接推给 Apple APNs 再到 iPhone，中间没有中继。">
  </picture>
</p>

Knockbox 是一套给个人和开发者用的 iOS 推送通知工具（本仓库为可自部署的服务端，配套免费的 iPhone / iPad 客户端，无广告无内购），适合接在 CI/CD 部署、服务器告警、定时脚本、家庭自动化和 AI Agent 里：

- **跑完或出错时发消息**：一行 `curl` 就能把 Markdown 长文、代码、表格和图片推到手机，不受系统通知字数限制，并自动保存多设备同步的历史记录。
- **需要拍板时支持直接回复**：发送消息时可以附带单选、多选、滑块或输入框，你在 App 里操作完，服务端会把结果签名 POST 回你的回调地址，让自动化流程继续往下走；同时原生提供 MCP 接口，可直接接给 AI Agent。
- **轻部署、无第三方中继**：服务端只有一个 Go 二进制文件和一个 SQLite 数据库，不需要额外装数据库或 Redis，放在 VPS、NAS 或树莓派上就能跑，消息直连 Apple APNs，不用注册账号（也提供免注册的公共实例方便先体验）。

<p align="center">
  <img src="https://aichy126.github.io/miramiao/knockbox/images/shot-zh-channels.png" width="252" alt="按频道分类的消息列表">
  <img src="https://aichy126.github.io/miramiao/knockbox/images/shot-zh-markdown.png" width="252" alt="支持表格、代码和图片的消息正文">
  <img src="https://aichy126.github.io/miramiao/knockbox/images/shot-zh-selfhost.png" width="252" alt="自建服务端和自定义推送密钥">
</p>

## 在线体验

可以先用公共实例试试：<https://knockbox.miramiao.com/>。装好 App 后用手机打开页面就能直接开始用，不用注册和设密码。公共实例跑的就是下面同一个镜像，带基础配额，消息保留 30 天。

想把数据留在自己机器上，按下面步骤自己搭一份即可。

## 快速部署

```bash
docker run -d --name knockbox -p 8080:8080 -v knockbox-data:/app/data \
  -e IGO_SERVER_EXTERNAL_URL=http://localhost:8080 \
  ghcr.io/aichy126/knockbox
docker logs knockbox
```

首次启动会自动初始化数据库和管理员账号，账号密码只在这次日志里打印一次。打开 <http://localhost:8080/login> 登录后，在设备配对页用 iOS 客户端扫码即可绑定。

注意 **`IGO_SERVER_EXTERNAL_URL` 需要填手机实际能访问到的地址**（比如 `https://push.example.com`）。配对链接和附件下载地址都靠它拼出来，填 `localhost` 只能在本机调试。

绑定好就能发第一条测试消息：

```bash
curl -d "构建失败" https://push.example.com/api/v1/send/<频道 token>
```

长期运行可以直接用仓库里的 [`compose.yaml`](compose.yaml)。每个 Release 也会提供 Linux、macOS、Windows、FreeBSD 的预编译二进制。更多配置看 [部署与运维](docs/deploy.zh-CN.md)。

## 主要功能

| | |
|---|---|
| **怎么发都顺手** | 支持纯文本 body、query string、multipart 和 JSON 四种入参，常见字段也可以直接放进 query 里，一行 `curl` 就能发。[详情](docs/api.zh-CN.md#发送) |
| **长正文不截断** | 消息正文不塞在推送 payload 里，不受 APNs 长度限制，支持 Markdown、表格、代码块和图片附件。[详情](docs/api.zh-CN.md#消息字段) |
| **支持交互回复** | 可以在消息里带单选、多选、滑块或文本输入框，你在手机上提交后，服务端会把结果签名 POST 到你的回调地址。[详情](docs/api.zh-CN.md#要一个答复) |
| **批量发送** | `send/batch` 支持传入一组频道 token 一次发送并逐条返回结果，不需要单独签发全局广播 key。[详情](docs/api.zh-CN.md#一次发给多个频道) |
| **原生支持 MCP** | 拿同一个 token 就能当 MCP 端点（streamable HTTP）接给 AI Agent，只暴露一个发消息工具。[详情](docs/api.zh-CN.md#接给-ai-agent) |
| **按频道管提醒** | 铃声、提醒级别和静音规则都存在服务端，发消息的脚本不用关心什么情况算紧急。[详情](docs/api.zh-CN.md#开始之前) |
| **多设备同步历史** | 新设备扫码绑定后会自动拉取完整的历史消息。 |

## 自带 Web 页面

服务端在 `/docs` 自带一份接口说明页，已经填好当前实例的地址，每个示例都能点「发这条」直接测试（可参考公共实例的 <https://knockbox.miramiao.com/docs>）。

<p align="center">
  <img src="https://aichy126.github.io/miramiao/knockbox/images/web-docs-zh.png" width="760" alt="自带的发送说明页，含发送地址和可直接运行的 curl 示例">
</p>

访问 `/login` 进入管理后台，包含概览统计、消息搜索、成员与设备管理、扫码配对，以及支持热更新的运行配置。

<p align="center">
  <img src="https://aichy126.github.io/miramiao/knockbox/images/web-admin-zh.png" width="760" alt="后台概览页，展示消息数、推送成功率、可推送设备、频道统计和最近消息列表">
</p>

所有页面（包括管理后台）都支持中英双语，右上角切换后会自动记住偏好。新增语言只需往 `internal/api/web/locales/` 加一份 JSON，服务端和后台共用同一套文案文件。

## 文档

| | |
|---|---|
| [**部署与运维**](docs/deploy.zh-CN.md) | Compose、Docker、二进制、源码编译 · 反向代理 · 升级 · 备份 · 全部配置项 |
| [**发送与集成**](docs/api.zh-CN.md) | 消息字段 · 附件 · 交互回复与回调 · 批量发送 · MCP · 限流 · 命令行 |
| [**安全说明**](SECURITY.zh-CN.md) | 内置 APNs 密钥的权限边界与漏洞反馈方式 |
| [**参与开发**](CONTRIBUTING.zh-CN.md) | 编译、运行测试与提 PR 的说明 |

## 设计取舍与安全边界

下面几条都是刻意这样设计的，部署前建议先了解清楚：

- **不做端到端加密。** 消息只走你自己的服务器，没有第三方中继；同时服务端需要存历史记录和生成推送摘要，必须能读取明文。自托管场景下，端到端加密主要防的是服务器管理员本身。
- **服务端默认长期保留全部明文历史。** 这是为了方便新设备绑定后拉回完整记录。如果需要自动清理，配置 `retention.days` 即可。数据安全边界就是你部署服务的这台机器，详见[备份与运维](docs/deploy.zh-CN.md#备份)。
- **仓库内置了一把公开的 APNs 密钥。** 这样你不买 $99/年的苹果开发者账号也能直接自建推送。这把密钥绑定了当前 App 的 topic，推不动别的 App，但代价是任何同时拿到你设备 APNs token 的人都可以给这台设备发推送。如果你介意这一点，可以换成自己的密钥，见[使用自己的 APNs 密钥](docs/deploy.zh-CN.md#用你自己的-apns-密钥)和 [SECURITY.zh-CN.md](SECURITY.zh-CN.md)。
- **频道 token 明文存库。** 为了能在 App 里随时复制现成的 `curl` 命令，没有做单向哈希。它是单频道只写 token，自带限流，泄露后随时可以重置。
- **只有 `/api/v1` 保证对外稳定兼容。** `/admin/api/*` 仅给自带的 Web 后台使用，会随后台界面调整随时变动，见[接口兼容性说明](docs/api.zh-CN.md#什么是公开契约)。

关于删除行为：清空频道走的是物理删除，SQLite 开启了 `secure_delete`，删完会执行 WAL checkpoint 和增量 vacuum；附件按引用计数清理，最后一条引用它的消息删除后才会移除文件。不过应用层无法保证 SSD 底层因损耗均衡残留的物理块数据。

## 许可

MIT，见 [LICENSE](LICENSE)。
