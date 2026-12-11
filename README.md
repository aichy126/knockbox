<p align="center">
  <img src="https://aichy126.github.io/miramiao/knockbox/images/icon-256.png" width="104" alt="">
</p>

<h1 align="center">Knockbox</h1>

<p align="center">
  Self-hosted two-way push notifications for iOS.<br>
  Wire it into scripts, CI, monitoring, or AI agents: send to your phone with one <code>curl</code>, and reply directly from the app when something needs your call.
</p>

<p align="center">
  <b>English</b> · <a href="README.zh-CN.md">简体中文</a>
</p>

<p align="center">
  <a href="https://github.com/aichy126/knockbox/actions/workflows/ci.yml"><img src="https://github.com/aichy126/knockbox/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/aichy126/knockbox/releases"><img src="https://img.shields.io/github/v/release/aichy126/knockbox?color=4F63EE" alt="Latest release"></a>
  <a href="https://github.com/aichy126/knockbox/pkgs/container/knockbox"><img src="https://img.shields.io/badge/ghcr.io-aichy126%2Fknockbox-4F63EE?logo=github" alt="GitHub Container Registry"></a>
  <a href="https://hub.docker.com/r/aichy66/knockbox"><img src="https://img.shields.io/docker/pulls/aichy66/knockbox?logo=docker&color=4F63EE" alt="Docker Hub"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/licence-MIT-blue.svg" alt="Licence: MIT"></a>
</p>

<p align="center">
  <a href="https://apps.apple.com/app/id6811317906"><img src="https://aichy126.github.io/miramiao/knockbox/images/badge-appstore-en.svg" height="44" alt="Download on the App Store"></a>
</p>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://aichy126.github.io/miramiao/knockbox/images/arch-en-dark.svg">
    <img src="https://aichy126.github.io/miramiao/knockbox/images/arch-en-light.svg" width="880" alt="Your script sends one curl to your own server, which pushes through Apple APNs to your iPhone with no relay in between.">
  </picture>
</p>

Knockbox is a push notification tool for individuals and developers (this repo is the self-hostable server, paired with a free iPhone and iPad app with no ads or IAP). It fits right into CI/CD pipelines, server alerts, cron jobs, home automation, and AI agents:

- **Get notified when jobs finish or break:** Send long Markdown text, code blocks, tables, and images to your phone with a single `curl`, without APNs body-size limits, with full history synced across your devices.
- **Reply when a workflow needs your approval:** Attach buttons, checkboxes, sliders, or text inputs to a message. Once you respond in the app, the server POSTs a signed callback to your webhook so your script can continue. It also exposes a built-in MCP endpoint for AI agents.
- **Lightweight and direct:** The server is a single Go binary and one SQLite file (no external database or Redis). Run it on a VPS, NAS, or Raspberry Pi; messages go straight from your server to Apple APNs with no third-party relay and no account registration. There is also a no-signup public instance if you want to try it first.

<p align="center">
  <img src="https://aichy126.github.io/miramiao/knockbox/images/shot-en-channels.png" width="252" alt="Channel list grouped by source">
  <img src="https://aichy126.github.io/miramiao/knockbox/images/shot-en-markdown.png" width="252" alt="Message rendered with a table, code block, and image">
  <img src="https://aichy126.github.io/miramiao/knockbox/images/shot-en-selfhost.png" width="252" alt="Self-hosted server and custom APNs key support">
</p>

## Try it online

You can test the public instance at <https://knockbox.miramiao.com/>. Install the iOS app and open that page on your phone to get started right away with no sign-up or password. It runs the same image as below, with basic quotas and 30-day retention.

To keep your messages on your own machine, deploy your own server below.

## Quick start

```bash
docker run -d --name knockbox -p 8080:8080 -v knockbox-data:/app/data \
  -e IGO_SERVER_EXTERNAL_URL=http://localhost:8080 \
  ghcr.io/aichy126/knockbox
docker logs knockbox
```

On first start, Knockbox creates the database and an initial admin account, printing its credentials in the log once. Sign in at <http://localhost:8080/login>, open the pairing page, and scan the QR code with the iOS app.

Make sure **`IGO_SERVER_EXTERNAL_URL` is set to an address your phone can actually reach** (for example `https://push.example.com`). Pairing links and attachment URLs are built from it, so `localhost` only works for local testing on the same machine.

Then send a test message:

```bash
curl -d "build failed" https://push.example.com/api/v1/send/<channel-token>
```

For long-term setups, use the included [`compose.yaml`](compose.yaml). Each release also includes prebuilt binaries for Linux, macOS, Windows, and FreeBSD. See [Running your own server](docs/deploy.md) for full deployment details.

## Key features

| | |
|---|---|
| **Flexible input formats** | Accepts plain text body, query string, multipart, or JSON. Scalar fields also work in the query string, so a one-line `curl` is enough. [Details](docs/api.md#sending) |
| **No body length limit** | Message bodies are fetched from your server rather than crammed into the APNs payload, supporting Markdown, tables, code blocks, and image attachments. [Details](docs/api.md#message-fields) |
| **Interactive replies** | Attach single-choice buttons, multi-select checkboxes, sliders, or text fields. Your response is signed and POSTed to your callback URL. [Details](docs/api.md#asking-for-an-answer) |
| **Batch sending** | `send/batch` accepts a list of channel tokens and reports per-token results, without requiring a global broadcast key. [Details](docs/api.md#sending-to-many-channels-at-once) |
| **Built-in MCP support** | The same channel token works as a streamable HTTP MCP endpoint for AI agents, exposing a single send tool. [Details](docs/api.md#handing-it-to-an-ai-agent) |
| **Per-channel alert rules** | Sound, interruption level, and mute settings live on the server, so scripts do not need to manage urgency logic. [Details](docs/api.md#before-you-start) |
| **Multi-device history sync** | Pair a new device by scanning a QR code and it pulls the full message history automatically. |

## Built-in web pages

The server hosts an interactive sending guide at `/docs` with your instance URL pre-filled and a "send this one" button on each example (see the public instance at <https://knockbox.miramiao.com/docs>).

<p align="center">
  <img src="https://aichy126.github.io/miramiao/knockbox/images/web-docs-en.png" width="760" alt="Built-in sending guide with pre-filled URL and ready-to-run curl examples">
</p>

Sign in at `/login` for the admin panel: overview metrics, message search, members and devices, QR pairing, and runtime settings that apply without a restart.

<p align="center">
  <img src="https://aichy126.github.io/miramiao/knockbox/images/web-admin-en.png" width="760" alt="Admin overview showing message counts, push delivery rate, reachable devices, channels, and recent messages">
</p>

All web pages (including the admin panel) support English and Chinese from the top-right switcher, and the admin panel remembers your preference. To add another language, drop a JSON file into `internal/api/web/locales/`; both the server and admin UI share the same locale files.

## Documentation

| | |
|---|---|
| [**Running your own server**](docs/deploy.md) | Compose, Docker, binaries, source · reverse proxy · upgrades · backups · configuration |
| [**Sending and integrating**](docs/api.md) | Fields · attachments · replies and callbacks · batch · MCP · rate limits · CLI |
| [**Security**](SECURITY.md) | Scope of the embedded APNs key and how to report vulnerabilities |
| [**Contributing**](CONTRIBUTING.md) | Building, running tests, and opening pull requests |

## Design trade-offs and security boundaries

A few intentional design decisions worth knowing before you deploy:

- **No end-to-end encryption.** There is no third-party relay, so messages only pass through your own server. The server also needs plaintext to store history and build push previews. In a self-hosted setup, E2E mainly protects against the server administrator.
- **Plaintext history is kept indefinitely by default.** This lets newly paired devices pull the full archive. If you want automatic cleanup, set `retention.days`. Your security boundary is the host running Knockbox. [Backups](docs/deploy.md#backups)
- **A public APNs key is bundled in this repo.** This lets you self-host without paying for an Apple Developer Program membership. The key is topic-specific (it can only push to this app), but because it is public, anyone who also obtains a device's APNs token could send pushes to that device. Swap in your own key to eliminate that exposure. [Using your own APNs key](docs/deploy.md#using-your-own-apns-key) · [SECURITY.md](SECURITY.md)
- **Channel tokens are stored in plaintext.** This allows the app to display a ready-to-copy `curl` command at any time, which one-way hashing would prevent. Each token is write-only, scoped to a single channel, rate-limited, and can be rotated at any time.
- **Only `/api/v1` is a stable public API.** Endpoints under `/admin/api/*` exist solely for the bundled admin UI and may change alongside it. [API compatibility](docs/api.md#what-is-a-public-contract)

Regarding deletion: clearing a channel physically deletes rows with SQLite `secure_delete` enabled, followed by a WAL checkpoint and incremental vacuum. Attachments are reference-counted and removed once the last referencing message is deleted. Note that application-level deletion cannot guarantee physical flash blocks are immediately wiped under SSD wear leveling.

## Licence

MIT. See [LICENSE](LICENSE).
