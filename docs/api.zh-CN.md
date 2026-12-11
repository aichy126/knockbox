# 发送与集成

[English](api.md) · **简体中文**

本文介绍如何从脚本、CI 流水线、服务器监控或 AI Agent 向手机发送推送消息。服务端部署与运维见 [deploy.zh-CN.md](deploy.zh-CN.md)。

- [开始之前](#开始之前)
- [发送](#发送)
- [消息字段](#消息字段)
- [附件](#附件)
- [要一个答复](#要一个答复)
- [一次发给多个频道](#一次发给多个频道)
- [接给 AI agent](#接给-ai-agent)
- [限流与配额](#限流与配额)
- [命令行](#命令行)
- [什么是公开契约](#什么是公开契约)
- [接口清单](#接口清单)

## 开始之前

**频道**类似群机器人的消息通道。每个频道对应一个独立的**发送地址**，地址里的 token 就是发消息的凭证：拿到它的人可以且仅可以往这个频道发消息。频道在 iOS 客户端里创建，进入频道详情页就能直接复制现成的 `curl` 命令。

```
https://push.example.com/api/v1/send/<频道 token>
```

下文示例中的 `push.example.com` 对应配置里的 `server.external_url`，使用时替换成你自己的服务器地址。

频道的**铃声、提醒级别和静音状态都保存在服务端**，不需要在发消息时传入。发消息的脚本通常不知道当前对你来说有多紧急；如果需要区分紧急程度，建多个频道并往对应地址发送即可。

## 发送

发送接口支持四种 Content-Type，常见普通字段也可以直接写在 query string 里，怎么方便怎么调。

**直接把整个 body 当作正文**（默认按纯文本发送，无需额外参数）：

```bash
curl -d "磁盘 92%" https://push.example.com/api/v1/send/<token>
```

**纯 GET 请求**（适合不方便发 POST body 的场景）：

```bash
curl "https://push.example.com/api/v1/send/<token>?title=CI&text=构建失败"
```

**multipart 表单**（发消息的同时直接传图）：

```bash
curl -F "title=磁盘告警" -F "text=/data 92%" -F "image=@chart.png" \
  https://push.example.com/api/v1/send/<token>
```

**JSON 请求**（支持全部字段）：

```bash
curl -H 'Content-Type: application/json' -d '{
  "type": "markdown",
  "title": "Build #1832 failed",
  "body": "**main** · 42s\n\n```go\nfunc Execute() {}\n```",
  "idem_key": "drone-build-1832"
}' https://push.example.com/api/v1/send/<token>
```

发送成功时返回：

```json
{"code":0,"msg":"success","data":{"uid":"01J…","rev":184,"devices":2,"queued":true}}
```

其中 `devices` 表示本次排入推送队列的设备数，`queued` 表示是否进入推送队列。如果频道处于静音状态，消息仍会正常入库，并在响应里返回 `"muted":true`（静音只会屏蔽推送响铃，不会丢弃消息）。

**消息正文不放进 APNs payload。** 推送 payload 只携带摘要和消息 ID，完整正文保存在服务端，由客户端拉取显示。因此正文不受系统通知长度限制（上限由 `limit.body_max_kb` 控制，默认 1 MB）；当 payload 接近长度上限时会自动逐级精简，保证通知能够正常送达。

### 读响应

**判断发送是否成功请检查 JSON 里的 `code`，不要只看 HTTP 状态码。** 服务端所有接口使用统一的返回结构；像附件超限、参数校验失败或 `reply` 格式错误这类业务拒绝，HTTP 状态码依然是 200，只是 `code` 非零，并在 `msg` 中给出具体原因。

| 情况 | HTTP | 响应体 |
|---|---|---|
| 发送成功 | 200 | `{"code":0,"msg":"success","data":{…}}` |
| 业务拒绝 | 200 | `{"code":1,"msg":"<具体原因>","data":null}` |
| token 无效或缺失 | 401 | `{"code":1,"msg":"invalid channel token"}` |
| 触发限流 | 429 | `{"code":1,"msg":"…","data":{"error_code":"…"}}` |

因此在脚本里只加 `curl -f` 是不够的，建议按下面这样判断：

```bash
curl -sS -d "磁盘 92%" https://push.example.com/api/v1/send/<token> \
  | grep -q '"code":0' || echo "发送失败" >&2
```

对于不存在和已停用的 token，服务端统一返回相同的报错信息，避免外部借报错差异探测有效 token。

### token 放在哪

把 token 放在 URL 路径里最直观；接口同时也支持通过 `Authorization: Bearer <token>`、`token` 请求头、`?token=` 参数或表单 `token` 字段传入。如果不把 token 写在路径里，直接请求 `POST /api/v1/send` 即可。

## 消息字段

除了至少需要提供标题、正文或附件中的任意一项外，其余字段均为可选。

| 字段 | 类型 | 说明 |
|---|---|---|
| `title` | string | 通知标题。 |
| `body` | string | 消息正文，也接受 `text` 作为别名。 |
| `type` | string | 客户端渲染方式：`text`（默认）、`markdown`、`image`、`file`、`link`、`card`。 |
| `summary` | string | 自定义推送摘要；不填时根据正文自动生成。 |
| `link` | string | 点击消息时要打开的链接。 |
| `copy` | string | 提供给用户一键复制的文本（如验证码、地址或命令）。 |
| `file` | string | 预先上传文件得到的 `uid`，见[附件](#附件)。 |
| `items` | array | 卡片键值对列表：`[{"k":"branch","v":"main","style":"ok"}]`。`style` 支持 `ok`、`warn`、`error`、`muted`，按顺序显示在正文下方。 |
| `collapse_id` | string | 相同 `collapse_id` 的通知会在锁屏上互相覆盖，不会重复堆叠。 |
| `idem_key` | string | 幂等键。重复发送同一个键时，服务端直接返回原消息并附带 `"dedup":true`，不会重复创建，方便调用方安全重试。 |
| `reply` | object | 请求用户交互回复，见[要一个答复](#要一个答复)。 |

接口不提供 `sound`、`level`、`priority` 字段，提醒策略统一在频道维度配置，原因见[开始之前](#开始之前)。

自动生成的推送摘要会过滤掉 Markdown 噪音：跳过整块代码块，把表格竖线转成间隔号，去掉分割线，确保锁屏通知是一句正常可读的文本。在 iOS 通知扩展被系统跳过时，用户看到的就是这段摘要。

## 附件

上面示例里的 multipart 表单可以一步完成上传和发送。如果同一张图需要发往多个频道，建议先调用上传接口拿到 `uid` 再复用：

```bash
curl -F "file=@chart.png" -H "Authorization: Bearer <token>" \
  https://push.example.com/api/v1/upload
# {"code":0,"msg":"success","data":{"uid":"…","name":"chart.png","mime":"image/png",
#   "size":48213,"width":1600,"height":900,"url":"https://…","thumb":"https://…"}}
curl -H 'Content-Type: application/json' \
  -d '{"type":"image","title":"磁盘告警","file":"<uid>"}' \
  https://push.example.com/api/v1/send/<token>
```

一步发送的 multipart 表单里，文件字段名叫 `image` 或 `file` 均可；单独调用 `/api/v1/upload` 时字段名固定为 `file`。

附件按内容哈希去重存储：相同文件多次上传只保存一份，当最后一条引用它的消息被删除后，底层文件才会被清理。

大小和尺寸限制读取 `[storage]` 配置：`max_upload_mb`（默认 20）、`image_max_px`（默认 1600）和 `thumb_max_px`（默认 600）。图片会在服务端缩放到限制范围内重新编码，因为 iOS 通知服务扩展只有 24 MB 内存上限，直接拉原图很容易被系统杀掉。

附件下载链接带有短期签名，过期时间由 `storage.url_ttl`（默认 7 天）控制，且不校验登录态。这样设计是因为通知扩展需要在设备首次解锁前就能下载附件，而此时扩展可能无法读取 Keychain。

## 要一个答复

发消息时可以附带交互控件（单选按钮、多选框、滑块或文本输入框）。用户点开通知并在 App 内提交后，服务端会把回复内容 POST 到你指定的回调地址。

```bash
curl -H 'Content-Type: application/json' -d '{
  "title": "窗帘 30 秒后自动打开",
  "reply": {
    "type": "choice",
    "options": ["打开", "不要打开"],
    "timeout": 30,
    "webhook": "https://home.example.com/api/webhook/curtain"
  }
}' https://push.example.com/api/v1/send/<token>
```

| `reply` 字段 | 适用类型 | 说明 |
|---|---|---|
| `type` | 全部 | `choice`、`multi`、`number`、`text`。不填时，传了 `options` 默认为 `choice`，否则为 `text`。 |
| `options` | `choice`、`multi` | 最多 10 项，每项最长 40 个字符，按传入顺序显示。 |
| `webhook` | 全部 | **必填。** 接收回复回调的目标 URL。 |
| `timeout` | 全部 | 回复超时时间（秒）。0 或不填表示不过期，最长支持 30 天。 |
| `min`、`max`、`step` | `number` | 滑块范围与步长，`min` 可以为 0。 |
| `unit` | `number` | 仅用于界面展示（如 `°C`、`%`、`分钟`），服务端不做解析。 |
| `placeholder` | `text` | 输入框占位提示，最长 60 个字符。 |
| `required` | 全部 | 默认 `true`。设为 `false` 允许留空提交（例如允许备注不填）。 |
| `fields` | 组合回复 | 一次收集多个字段，见[一次问几件事](#一次问几件事)。 |

只有在「超时不回复就会自动执行默认动作」的场景下才需要设置 `timeout`。如果是 AI Agent 发问并等待人工确认，不设 `timeout` 更好，避免用户晚一点看手机时答案已经失效。

**`webhook` 为必填项**：如果没填回调地址，用户在手机上点完也没有去处，所以发送时会直接报错拒绝。

用户提交后，你的回调地址会收到如下 JSON：

```json
{"uid":"01J…","channel":"…","title":"窗帘 30 秒后自动打开","reply":"不要打开","answers":{"reply":"不要打开"},"replied_at":1726000000}
```

`reply` 的值类型随控件形态变化：`multi` 为字符串数组，`number` 为数值，其余为字符串。`answers` 中会用 `"reply"` 作为键放一份相同的值；如果你的回调端同时需要处理[组合回复](#一次问几件事)，统一只读 `answers` 即可。

### 一次问几件事

使用 `fields` 可以在一条消息里组合多个控件一起提交，最常见的用法是「单选决定动作 + 可选备注」：

```bash
curl -H 'Content-Type: application/json' -d '{
  "title": "部署到生产环境？",
  "reply": {
    "fields": [
      {"id": "action", "label": "要部署吗？", "type": "choice", "options": ["部署", "暂缓", "回滚"]},
      {"id": "note", "label": "备注", "type": "text", "placeholder": "要补充什么吗？", "required": false}
    ],
    "webhook": "https://ci.example.com/knockbox/reply"
  }
}' https://push.example.com/api/v1/send/<token>
```

每个控件支持与单个 `reply` 相同的属性（`type`、`options`、`min`/`max`/`step`/`unit`、`placeholder`、`required`），另外还有两个字段：
- `label`：显示在控件上方的问题说明（可选，最长 60 字；有多个控件时建议都填）；
- `id`：控件标识，长度 1-32 个字符，仅允许 `a-z`、`0-9` 和 `_`，同一条消息内不能重复。

每条消息最多放 10 个控件（实际使用建议控制在 3 个以内，手机上操作更顺手）。使用 `fields` 时，`type`、`options` 等字段都写在各个控件对象里，`reply` 顶层只保留 `timeout` 和 `webhook`。

回调请求体会按 `id` 组装到 `answers` 中，不再包含顶层的 `reply` 字段：

```json
{"uid":"01J…","channel":"…","title":"部署到生产环境？","answers":{"action":"暂缓","note":"等测试确认"},"replied_at":1726000000}
```

选填控件如果留空，对应的键不会出现在 `answers` 里（不会传 `""`）。如果整条消息只有一个 `choice` 控件，用户点一下选项即刻提交；其他情况会显示「提交」按钮。组合回复需要 iOS 客户端 1.2 及以上版本，旧版本会正常展示消息并提示更新后回复。

每条消息只能回复一次，先提交的生效，其余已绑定设备会通过同步看到最终结果。回复内容不会通过最初的发送连接返回（发送接口在消息入库后就会立即结束）。

### 校验回调

每次回调都会带上请求头 `X-Knockbox-Signature: sha256=<HMAC-SHA256(请求体, 频道 token)>`。业务代码处理前应先做签名校验，并使用常数时间比较：

```python
import hmac, hashlib

def verify(raw_body: bytes, header: str, token: str) -> bool:
    expected = "sha256=" + hmac.new(token.encode(), raw_body, hashlib.sha256).hexdigest()
    return hmac.compare_digest(expected, header or "")
```

注意签名计算基于**原始请求体字节**，不要先解析 JSON 再重新序列化去算。

回调失败时最多重试 `reply.webhook_max_attempts` 次（默认 3 次），退避间隔为 5s / 30s / 2m。你的回调接口需要做好幂等处理，可以用不变的 `uid` 作为去重键。

### 平铺写法

简单的单选回复也可以用一行 `curl` 的 query 参数直接发起：

```bash
curl "https://push.example.com/api/v1/send/<token>?title=窗帘&choices=打开,不要打开&reply_timeout=30&reply_webhook=https://…"
```

### 回调打到内网地址

公共实例默认禁止回调访问内网地址，防止 SSRF 风险；自建实例默认允许，方便把回复直接推回局域网内的自动化服务。具体开关由 `reply.public_allow_private` 控制。

## 一次发给多个频道

```bash
curl -H 'Content-Type: application/json' -d '{
  "tokens": ["<token-a>", "<token-b>"],
  "title": "部署完成"
}' https://push.example.com/api/v1/send/batch
```

接口会**逐条**返回每个 token 的发送结果（响应包含 `results`、`ok`、`failed`），单个无效 token 不会导致整批失败。这样上游一次调用就能通知多人，不需要单独维护一个全局广播 key。

单次请求最多支持 200 个频道。

## 接给 AI agent

同一个频道 token 可以直接作为 [MCP](https://modelcontextprotocol.io)（Streamable HTTP）端点使用，只暴露一个发通知工具。

```bash
claude mcp add --transport http knockbox https://push.example.com/mcp/<token>
```

使用 JSON 配置文件的客户端可以这样填：

```json
{
  "mcpServers": {
    "knockbox": {
      "type": "http",
      "url": "https://push.example.com/mcp/<token>"
    }
  }
}
```

如果使用的 AI 助手支持自然语言添加工具，直接告诉它「添加一个 Streamable HTTP 类型的 MCP 服务器」并附上地址即可。以上三种接入方式在服务端的 `/docs` 和 App 的频道页里都已填好当前地址，可以直接复制。

MCP 端点底层走的就是 `/api/v1/send` 同一条链路，权限、限流和配额完全一致。相比让 Agent 自己拼 `curl` 命令，用 MCP 的好处有三点：没有命令行能力的客户端也能接入；正文带换行和引号时不用担心 shell 转义出错；工具直接挂在 Agent 的工具列表里，不用每次开新对话都重新贴一遍提示词。

## 限流与配额

限流和配额是两套独立机制，同时生效。

**限流**用于防止刷接口，无论自建还是公共模式都默认开启：每个频道 token 每秒允许 `limit.send_qps` 次请求，突发上限为 `limit.send_burst`（默认分别为 20 和 60），超出返回 HTTP `429`。这样即使某个 token 泄露，也不会把数据库打爆。

**配额**仅在公共实例模式下生效：`public.max_channels` 限制单个成员的频道数量，`public.max_messages_per_day` 限制滚动 24 小时内的发送条数。自建实例没有配额限制。

单条消息正文超过 `limit.body_max_kb`（默认 1 MB）时会直接返回错误拒绝，不会静默截断，避免发送方误以为完整内容已送达。

## 命令行

所有运维操作都封装成了子命令（均支持 `-h` 查看帮助），不需要手动修改 SQLite 数据库：

```
knockbox serve                 启动服务
knockbox user add <name>       创建管理员账号（交互式输入密码）
knockbox user passwd <name>    重置密码
knockbox user list             列出账号
knockbox pair                  签发配对码并在终端打印二维码
```

密码默认通过交互式终端隐藏输入，也支持标准输入管道（如 `echo 's3cret' | knockbox user passwd admin`）。虽然也支持用命令行参数传入，但这样会在 `ps` 进程列表中短暂暴露密码，不建议在共享机器上使用。

## 什么是公开契约

只有 `/api/v1` 下的接口（包括消息发送和 iOS 客户端同步接口）属于对外稳定的公开接口，本文档记录了它们的格式，不会无故做破坏性变更。

`/admin/api/` 下的所有接口仅服务于本仓库自带的 Web 管理后台，共用后台会话 cookie，会随着后台界面迭代随时调整。请不要基于 `/admin/api/` 做二次开发；如果需要用脚本自动化管理服务器，请使用 `/api/v1` 或命令行子命令。

## 接口清单

无需鉴权：

| 方法 | 路径 | 说明 |
|---|---|---|
| `GET` | `/api/v1/server` | 返回服务器名称、版本和能力列表。配对前调用它可以区分「地址填错」和「配对码无效」。 |
| `POST` | `/api/v1/pair` | 用配对码换取设备 token，按 IP 限流。 |
| `GET` | `/api/v1/file/:uid` | 下载附件，只校验 URL 签名，不校验登录态。 |
| `GET` | `/health` | 健康检查，包含数据库连通性检查。 |

频道 token（单频道只写）：

| 方法 | 路径 | 说明 |
|---|---|---|
| `POST` | `/api/v1/send` | 发送消息，token 放在请求头、query 或表单中。 |
| `POST` `GET` | `/api/v1/send/:token` | 发送消息，token 放在路径里。 |
| `POST` | `/api/v1/send/batch` | 批量发送到多个频道，逐条返回结果。 |
| `POST` | `/api/v1/upload` | 上传附件。 |
| `-` | `/mcp/:token` | MCP 端点（Streamable HTTP）。 |

设备 token（iOS 客户端内部使用的接口，列在这里方便了解服务端能力范围）：

| 方法 | 路径 |
|---|---|
| `POST` | `/api/v1/device/push-token` |
| `POST` | `/api/v1/pair/issue` |
| `GET` `DELETE` | `/api/v1/devices`、`/api/v1/devices/:uuid` |
| `GET` `POST` `PATCH` `DELETE` | `/api/v1/channels`、`/api/v1/channels/:id` |
| `POST` | `/api/v1/channels/:id/rotate`、`/api/v1/channels/:id/purge` |
| `GET` | `/api/v1/sync`、`/api/v1/messages` |
| `POST` | `/api/v1/messages/read`、`/api/v1/messages/delete`、`/api/v1/messages/:uid/reply` |
