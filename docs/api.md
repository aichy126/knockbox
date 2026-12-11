# Sending and integrating

**English** · [简体中文](api.zh-CN.md)

This guide covers everything a script, CI job, monitoring tool, or AI agent needs to send push notifications to your phone. For installing and operating the server, see [deploy.md](deploy.md).

- [Before you start](#before-you-start)
- [Sending](#sending)
- [Message fields](#message-fields)
- [Attachments](#attachments)
- [Asking for an answer](#asking-for-an-answer)
- [Sending to many channels at once](#sending-to-many-channels-at-once)
- [Handing it to an AI agent](#handing-it-to-an-ai-agent)
- [Rate limits and quotas](#rate-limits-and-quotas)
- [The CLI](#the-cli)
- [What is a public contract](#what-is-a-public-contract)
- [Endpoint reference](#endpoint-reference)

## Before you start

A **channel** works like an incoming webhook inbox. Each channel has its own **send URL**, and the token inside that URL is the write-only credential for that channel: anyone with the URL can send to that channel and nothing else. Create channels in the iOS app; each channel page includes a ready-to-copy `curl` command.

```
https://push.example.com/api/v1/send/<channel-token>
```

In all examples below, `push.example.com` stands for your `server.external_url`. Replace it with your own server address.

A channel's **sound, interruption level, and mute state live on the server**, not in the message payload. A sending script usually does not know how urgent something is to you right now. If some alerts should wake you up and others should stay quiet, create separate channels and send to the matching URL.

## Sending

The send endpoint accepts four content types, and scalar fields can also be passed in the query string, so you can call it however is easiest in your script.

**Raw request body as plain text** (no extra parameters required):

```bash
curl -d "disk at 92%" https://push.example.com/api/v1/send/<token>
```

**Plain GET request** (useful when a caller cannot send a POST body):

```bash
curl "https://push.example.com/api/v1/send/<token>?title=CI&text=build+failed"
```

**Multipart form** (send a message with an image in one request):

```bash
curl -F "title=Disk alert" -F "text=/data at 92%" -F "image=@chart.png" \
  https://push.example.com/api/v1/send/<token>
```

**JSON** (supports all fields):

```bash
curl -H 'Content-Type: application/json' -d '{
  "type": "markdown",
  "title": "Build #1832 failed",
  "body": "**main** · 42s\n\n```go\nfunc Execute() {}\n```",
  "idem_key": "drone-build-1832"
}' https://push.example.com/api/v1/send/<token>
```

A successful request returns:

```json
{"code":0,"msg":"success","data":{"uid":"01J…","rev":184,"devices":2,"queued":true}}
```

`devices` is the number of devices queued for push delivery, and `queued` indicates whether a push job was enqueued. Sending to a muted channel still stores the message and returns `"muted":true` (muting silences notifications without dropping messages).

**The message body is not stuffed into the APNs payload.** The push payload only carries a short summary and the message ID, while the full body stays on your server and is fetched by the app. That removes APNs notification length limits (the server limit is `limit.body_max_kb`, 1 MB by default), and if the push payload gets close to the APNs limit it degrades step by step so the alert still goes through.

### Reading the response

**Check `code` in the JSON body rather than relying only on the HTTP status code.** Every endpoint uses the same response wrapper. Valid HTTP requests that are rejected for business reasons (such as an oversized attachment or an invalid `reply` object) still return HTTP 200 with a non-zero `code` and the reason in `msg`.

| Outcome | HTTP | Body |
|---|---|---|
| Sent | 200 | `{"code":0,"msg":"success","data":{…}}` |
| Refused | 200 | `{"code":1,"msg":"<reason>","data":null}` |
| Invalid or missing token | 401 | `{"code":1,"msg":"invalid channel token"}` |
| Rate limited | 429 | `{"code":1,"msg":"…","data":{"error_code":"…"}}` |

Because of that, `curl -f` alone is not enough in shell scripts:

```bash
curl -sS -d "disk at 92%" https://push.example.com/api/v1/send/<token> \
  | grep -q '"code":0' || echo "send failed" >&2
```

Non-existent and disabled tokens return the exact same error message so callers cannot probe for valid tokens.

### Where the token goes

Putting the token in the URL path is usually the most readable option. The server also accepts it via `Authorization: Bearer <token>`, a `token` header, `?token=`, or a `token` form field. Use `POST /api/v1/send` (without a token in the path) when passing the token in one of those ways.

## Message fields

Every field is optional as long as the message includes at least one of `title`, `body`, or a file attachment.

| Field | Type | Description |
|---|---|---|
| `title` | string | Notification title. |
| `body` | string | Message body (`text` is accepted as an alias). |
| `type` | string | Rendering mode in the app: `text` (default), `markdown`, `image`, `file`, `link`, or `card`. |
| `summary` | string | Custom push summary. Generated from `body` when omitted. |
| `link` | string | URL opened from the message. |
| `copy` | string | Text offered for one-tap copy in the app (such as a verification code, URL, or command). |
| `file` | string | The `uid` returned by an earlier upload. See [Attachments](#attachments). |
| `items` | array | Card key-value rows: `[{"k":"branch","v":"main","style":"ok"}]`. `style` can be `ok`, `warn`, `error`, or `muted`, rendered below the body in the order provided. |
| `collapse_id` | string | Messages with the same ID replace each other on the lock screen instead of stacking. |
| `idem_key` | string | Idempotency key. Sending the same key again returns the original message with `"dedup":true` instead of creating a duplicate, making retries safe. |
| `reply` | object | Request an interactive reply. See [Asking for an answer](#asking-for-an-answer). |

There are no `sound`, `level`, or `priority` fields on the message; alert rules belong on the channel (see [Before you start](#before-you-start)).

When `summary` is omitted, the server builds a readable summary from `body`: code blocks are stripped, table pipes become separators, and horizontal rules are removed. This matters because iOS can occasionally skip the notification service extension, leaving the summary as the only text shown on the lock screen.

## Attachments

The multipart example above uploads and sends in one step. If you need to send the same image to multiple channels, upload it once first and reuse the returned `uid`:

```bash
curl -F "file=@chart.png" -H "Authorization: Bearer <token>" \
  https://push.example.com/api/v1/upload
# {"code":0,"msg":"success","data":{"uid":"…","name":"chart.png","mime":"image/png",
#   "size":48213,"width":1600,"height":900,"url":"https://…","thumb":"https://…"}}
curl -H 'Content-Type: application/json' \
  -d '{"type":"image","title":"Disk alert","file":"<uid>"}' \
  https://push.example.com/api/v1/send/<token>
```

In the one-step multipart endpoint, the file field can be named `image` or `file`. On `/api/v1/upload`, the field name is `file`.

Uploads are content-addressed: uploading identical bytes twice stores a single copy, and the blob is deleted once the last message referencing it is removed.

Size and dimension limits come from `[storage]`: `max_upload_mb` (20 by default), `image_max_px` (1600), and `thumb_max_px` (600). Images are resized and re-encoded within those bounds because the iOS notification service extension only has a 24 MB memory budget and cannot load full-resolution originals.

Download URLs are signed and expire after `storage.url_ttl` (7 days by default), with no login session required. This allows the notification extension to download attachments before the phone's first unlock, when Keychain access may not be available.

## Asking for an answer

Messages can include interactive reply controls: single-choice buttons, multi-select checkboxes, a numeric slider, or a text field. When you respond in the app, the server POSTs the result to your callback URL.

```bash
curl -H 'Content-Type: application/json' -d '{
  "title": "Curtains open in 30 seconds",
  "reply": {
    "type": "choice",
    "options": ["Open", "Keep closed"],
    "timeout": 30,
    "webhook": "https://home.example.com/api/webhook/curtain"
  }
}' https://push.example.com/api/v1/send/<token>
```

| `reply` field | Applies to | Description |
|---|---|---|
| `type` | all | `choice`, `multi`, `number`, or `text`. Defaults to `choice` if `options` is provided, otherwise `text`. |
| `options` | `choice`, `multi` | Up to 10 options, each up to 40 characters, shown in the order given. |
| `webhook` | all | **Required.** Destination URL for the reply callback. |
| `timeout` | all | Seconds before the reply expires. `0` or omitted means no expiration (maximum 30 days). |
| `min`, `max`, `step` | `number` | Slider range and step (`min` can be 0). |
| `unit` | `number` | Display label only (such as `°C`, `%`, or `min`); the server does not interpret it. |
| `placeholder` | `text` | Input placeholder text, up to 60 characters. |
| `required` | all | Defaults to `true`. Set to `false` to allow submitting an empty value (for example, an optional note). |
| `fields` | multi-field | Ask multiple questions in one reply. See [Several questions in one reply](#several-questions-in-one-reply). |

Only set `timeout` when a default action will happen automatically if nobody responds. For an AI agent waiting on human input with no fallback action, leaving `timeout` unset avoids expiring a late reply.

**`webhook` is required.** Without a callback URL, a submitted answer would have nowhere to go, so the send request fails immediately instead of showing a dead control in the app.

When answered, your webhook receives:

```json
{"uid":"01J…","channel":"…","title":"Curtains open in 30 seconds","reply":"Keep closed","answers":{"reply":"Keep closed"},"replied_at":1726000000}
```

The type of `reply` matches the control: a string array for `multi`, a number for `number`, and a string otherwise. `answers` includes the same value under the `"reply"` key, so a webhook that also handles [multi-field replies](#several-questions-in-one-reply) can just read `answers`.

### Several questions in one reply

Use `fields` to group multiple controls into a single submission, such as a decision button plus an optional note:

```bash
curl -H 'Content-Type: application/json' -d '{
  "title": "Deploy to prod?",
  "reply": {
    "fields": [
      {"id": "action", "label": "Go ahead?", "type": "choice", "options": ["Deploy", "Hold", "Rollback"]},
      {"id": "note", "label": "Note", "type": "text", "placeholder": "Anything to note?", "required": false}
    ],
    "webhook": "https://ci.example.com/knockbox/reply"
  }
}' https://push.example.com/api/v1/send/<token>
```

Each entry in `fields` accepts the same keys as a single `reply` (`type`, `options`, `min`/`max`/`step`/`unit`, `placeholder`, `required`), plus:
- `label`: optional prompt shown above the control (up to 60 characters; recommended whenever there is more than one field).
- `id`: 1 to 32 characters of `a-z`, `0-9`, and `_`, unique within the message.

Up to 10 fields are allowed (keeping it to 3 or fewer works best on a phone). When using `fields`, put `type`, `options`, and other control settings on each field, and keep only `timeout` and `webhook` at the top level of `reply`.

The callback payload populates `answers` keyed by `id`, without a top-level `reply` field:

```json
{"uid":"01J…","channel":"…","title":"Deploy to prod?","answers":{"action":"Hold","note":"waiting on QA sign-off"},"replied_at":1726000000}
```

If an optional field is left blank, its key is omitted from `answers` rather than sent as `""`. A single `choice` control submits immediately on tap; all other reply layouts show a Submit button. Multi-field replies require iOS app version 1.2 or later (older versions display the message and prompt to update before replying).

Each message can only be answered once (first submission wins), and the answered state syncs to all paired devices. Replies are never returned over the original send HTTP connection, which closes as soon as the message is stored.

### Verifying the callback

Every callback includes `X-Knockbox-Signature: sha256=<HMAC-SHA256(body, channel token)>`. Verify the signature using a constant-time comparison before taking action:

```python
import hmac, hashlib

def verify(raw_body: bytes, header: str, token: str) -> bool:
    expected = "sha256=" + hmac.new(token.encode(), raw_body, hashlib.sha256).hexdigest()
    return hmac.compare_digest(expected, header or "")
```

Compute the HMAC over the **raw request bytes** before parsing JSON, since re-serializing can change key order or whitespace.

Failed deliveries retry up to `reply.webhook_max_attempts` times (default 3) with 5s / 30s / 2m backoff. Make your endpoint idempotent using `uid`, which stays the same across retries.

### The flat form

Simple single-choice replies can also be sent with query parameters in one `curl` call:

```bash
curl "https://push.example.com/api/v1/send/<token>?title=Deploy%3F&choices=Deploy,Hold&reply_timeout=30&reply_webhook=https://…"
```

### Callbacks to private addresses

Public instances block callbacks to private IP ranges by default to prevent SSRF. Self-hosted instances allow them by default so callbacks can reach internal services on your network. This behavior is controlled by `reply.public_allow_private`.

## Sending to many channels at once

```bash
curl -H 'Content-Type: application/json' -d '{
  "tokens": ["<token-a>", "<token-b>"],
  "title": "Deploy finished"
}' https://push.example.com/api/v1/send/batch
```

Results are reported per token in `results`, `ok`, and `failed`, so one invalid token will not fail the entire batch. This lets an upstream service notify multiple recipients in a single call without maintaining a global broadcast key.

Up to 200 channels per request.

## Handing it to an AI agent

Any channel token also works as a Streamable HTTP [MCP](https://modelcontextprotocol.io) endpoint, exposing a single notification-sending tool.

```bash
claude mcp add --transport http knockbox https://push.example.com/mcp/<token>
```

For clients configured via JSON:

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

For assistants that can add MCP servers from natural language, tell it to add a Streamable HTTP MCP server using that URL. All three formats are shown on `/docs` and on each channel page in the app with your server URL already filled in.

The MCP endpoint goes through the same pipeline as `/api/v1/send` with identical permissions, rate limits, and quotas. Compared to calling `curl` from a shell, MCP helps in three practical ways: clients without shell access can still send notifications, multiline bodies with quotes do not need shell escaping, and the tool stays registered in the agent's tool list without repeating prompt instructions.

## Rate limits and quotas

Rate limits and quotas are separate mechanisms and apply at the same time.

**Rate limits** protect against abuse in both self-hosted and public modes: each channel token allows `limit.send_qps` requests per second with a burst of `limit.send_burst` (20 and 60 by default), returning HTTP `429` when exceeded. A leaked token cannot flood the database.

**Quotas** only apply in public mode: `public.max_channels` limits channels per member, and `public.max_messages_per_day` limits messages over a rolling 24-hour window. Self-hosted instances have no quotas.

Bodies larger than `limit.body_max_kb` (1 MB by default) are rejected with an error rather than silently truncated.

## The CLI

All admin tasks are available as subcommands (each supports `-h`), so you never need to edit the SQLite database directly:

```
knockbox serve                 start the server
knockbox user add <name>       create an admin account (prompts for password)
knockbox user passwd <name>    reset a password
knockbox user list             list accounts
knockbox pair                  issue a pairing code and print a QR code in the terminal
```

Passwords are read interactively without echo by default, and can also be piped via stdin (`echo 's3cret' | knockbox user passwd admin`). Passing a password via a command-line flag is supported, but exposes it briefly in `ps`.

## What is a public contract

Only endpoints under `/api/v1` (sending and iOS client sync endpoints) are considered stable public APIs. Their formats are documented here and will not change without reason.

Endpoints under `/admin/api/` are internal to the bundled web admin UI, share its session cookie, and may change whenever the UI changes. Do not build integrations against `/admin/api/`; use `/api/v1` and the CLI for automation.

## Endpoint reference

Unauthenticated:

| Method | Path | Description |
|---|---|---|
| `GET` | `/api/v1/server` | Server name, version, and feature flags. Useful before pairing to distinguish a wrong URL from a bad pairing code. |
| `POST` | `/api/v1/pair` | Exchange a pairing code for a device token (rate limited per IP). |
| `GET` | `/api/v1/file/:uid` | Download an attachment (signature verified, no session required). |
| `GET` | `/health` | Health check, including database connectivity. |

Channel token (write-only, scoped to a single channel):

| Method | Path | Description |
|---|---|---|
| `POST` | `/api/v1/send` | Send a message with the token in a header, query param, or form field. |
| `POST` `GET` | `/api/v1/send/:token` | Send a message with the token in the path. |
| `POST` | `/api/v1/send/batch` | Send to multiple channels with per-token results. |
| `POST` | `/api/v1/upload` | Upload an attachment. |
| `-` | `/mcp/:token` | Streamable HTTP MCP endpoint. |

Device token (used internally by the iOS app, listed here for reference):

| Method | Path |
|---|---|
| `POST` | `/api/v1/device/push-token` |
| `POST` | `/api/v1/pair/issue` |
| `GET` `DELETE` | `/api/v1/devices`, `/api/v1/devices/:uuid` |
| `GET` `POST` `PATCH` `DELETE` | `/api/v1/channels`, `/api/v1/channels/:id` |
| `POST` | `/api/v1/channels/:id/rotate`, `/api/v1/channels/:id/purge` |
| `GET` | `/api/v1/sync`, `/api/v1/messages` |
| `POST` | `/api/v1/messages/read`, `/api/v1/messages/delete`, `/api/v1/messages/:uid/reply` |
