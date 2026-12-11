# Running your own server

**English** · [简体中文](deploy.zh-CN.md)

Knockbox is a single Go binary and a single SQLite file. It does not require an external database server, Redis, or a message queue (rate limits are tracked in memory, and the push retry queue is a table in the same SQLite database). Any host that can run a container or static binary can run it.

Once your server is running, see [api.md](api.md) for sending messages.

- [Pick a way to install it](#pick-a-way-to-install-it)
- [Docker Compose](#docker-compose)
- [Docker, one command](#docker-one-command)
- [A prebuilt binary](#a-prebuilt-binary)
- [From source](#from-source)
- [The images](#the-images)
- [First start](#first-start)
- [Putting it on the internet](#putting-it-on-the-internet)
- [Upgrading and rolling back](#upgrading-and-rolling-back)
- [Backups](#backups)
- [When something is wrong](#when-something-is-wrong)
- [Configuration](#configuration)
- [Running it for other people](#running-it-for-other-people)
- [Using your own APNs key](#using-your-own-apns-key)

## Pick a way to install it

| Option | Best for | How to upgrade |
|---|---|---|
| [Docker Compose](#docker-compose) | Most deployments, keeping config next to data. | `docker compose pull && docker compose up -d` |
| [Docker, one command](#docker-one-command) | Quick local or test runs. | Stop, remove, and run `docker run` again |
| [A prebuilt binary](#a-prebuilt-binary) | Hosts without Docker, or machines managed with systemd. | Replace the binary and restart |
| [From source](#from-source) | Modifying the code (requires Go 1.26+). | `git pull && make build` |

All examples below use `push.example.com` as the address your phone can reach. Replace it with your own domain or IP.

## Docker Compose

Copy [compose.yaml](../compose.yaml) from this repository, update `IGO_SERVER_EXTERNAL_URL` to your address, and start it:

```bash
docker compose up -d
docker compose logs
```

Here is the full `compose.yaml`:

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

Two lines worth noting:

- **`127.0.0.1:8080:8080`** binds to loopback only because the container serves plain HTTP and TLS should be handled by a reverse proxy in front of it. For local testing, `"8080:8080"` is fine.
- **`knockbox-data:/app/data`** uses a named Docker volume. If you prefer a visible host directory, switch it to a bind mount such as `- ./data:/app/data`.

Common commands:

```bash
docker compose logs -f                        # follow logs
docker compose restart                        # restart
docker compose pull && docker compose up -d   # upgrade
docker compose down                           # stop and remove container (keeps volume)
```

## Docker, one command

```bash
docker run -d --name knockbox -p 8080:8080 -v knockbox-data:/app/data \
  -e IGO_SERVER_EXTERNAL_URL=http://localhost:8080 \
  ghcr.io/aichy126/knockbox
docker logs knockbox
```

Useful for a quick test. For ongoing use, switch to Docker Compose so your configuration stays in a file.

## A prebuilt binary

Every tagged release includes binaries for Linux, macOS, Windows, and FreeBSD across `amd64`, `arm64`, `386`, and `arm`. Download the archive for your platform from the [releases page](https://github.com/aichy126/knockbox/releases):

```bash
tar xzf knockbox_*_linux_amd64.tar.gz
cp config.toml.example config.toml   # set server.external_url
./knockbox serve -c config.toml
```

Each archive contains the binary, `config.toml.example`, both READMEs, and both SECURITY files. The binary is statically linked and requires no external runtime or shared libraries.

Example systemd unit:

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

## From source

```bash
git clone https://github.com/aichy126/knockbox.git
cd knockbox
make build          # outputs ./knockbox
```

Building requires Go 1.26 or newer, plus Node 20+ for the web admin UI (`make build` builds the frontend automatically). The Go build uses `CGO_ENABLED=0` and must stay that way because the SQLite driver is pure Go, which enables static binaries and minimal container images.

The output is still a single binary: the admin UI compiles to `admin/dist` and is embedded via `go:embed`, so release binaries and Docker images already include it without requiring Node/npm at runtime. If you skip the frontend build, the server still compiles and runs normally, except the admin UI displays a "not built" notice.

## The images

| Registry | Image |
|---|---|
| GitHub Container Registry | [`ghcr.io/aichy126/knockbox`](https://github.com/aichy126/knockbox/pkgs/container/knockbox) |
| Docker Hub | [`aichy66/knockbox`](https://hub.docker.com/r/aichy66/knockbox) |

Both registries host multi-arch `linux/amd64` and `linux/arm64` builds of the exact same image (the release workflow builds once and copies the manifest so the digests match). Pull from whichever registry is faster for your network.

Only `latest` and exact version tags (such as `v1.0.3`) are published. Floating tags like `v1` or `1.0` are intentionally omitted so upgrades remain explicit.

```bash
docker pull ghcr.io/aichy126/knockbox:v1.0.3   # pin an exact version
docker pull aichy66/knockbox                   # or pull latest from Docker Hub
```

## First start

On first start, the server initializes the database and an initial admin account, printing the username and generated password to the log **once**:

```bash
docker compose logs | grep -A2 -i password
```

Then:

1. Open `https://push.example.com/login` and sign in.
2. Open the device pairing page to display a QR code.
3. Install [the iOS app](https://apps.apple.com/app/id6811317906) and scan the QR code.
4. Change the initial password on the admin settings page.

If you missed the initial password, reset it from the CLI without touching the database:

```bash
docker compose exec -it knockbox /app/knockbox user passwd admin
```

### `IGO_SERVER_EXTERNAL_URL` is the one to get right

Pairing links and attachment download URLs are built from `IGO_SERVER_EXTERNAL_URL`, so it must be an address your phone can actually reach (not the container's internal address). Two common signs it is misconfigured:

- The app pairs successfully, but images in the message timeline appear blank.
- Scanning the QR code works, but the app cannot connect to the server afterward.

You can verify reachability before pairing by calling `GET /api/v1/server`, which returns the server name and version (the app uses the same endpoint to distinguish a wrong URL from an invalid pairing code).

## Putting it on the internet

Knockbox serves plain HTTP and does not terminate TLS. Keep the container bound to `127.0.0.1` and place a reverse proxy in front of it.

**Caddy** (automatic TLS certificates):

```caddyfile
push.example.com {
	reverse_proxy 127.0.0.1:8080
	request_body {
		max_size 25MB
	}
}
```

**nginx**:

```nginx
server {
    listen 443 ssl http2;
    server_name push.example.com;

    ssl_certificate     /etc/letsencrypt/live/push.example.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/push.example.com/privkey.pem;

    # Set at least as large as storage.max_upload_mb, otherwise text messages
    # work while attachment uploads fail with 413.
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

Make sure `X-Forwarded-For` is forwarded: pairing and public registration rate limits are tracked per client IP, and without it every request appears to originate from the proxy.

Update `IGO_SERVER_EXTERNAL_URL=https://push.example.com` and restart the container.

## Upgrading and rolling back

```bash
docker compose pull && docker compose up -d
```

Database schema migrations run automatically in order on startup, so normal upgrades just require pulling the new image and restarting. Check the release notes beforehand for any configuration changes.

To roll back, pin the previous version tag in `compose.yaml`:

```yaml
image: ghcr.io/aichy126/knockbox:v1.0.2
```

Schema migrations are not rolled back automatically. Rolling back one minor release is usually fine; if jumping back across multiple releases, restore a pre-upgrade backup.

## Backups

All persistent state lives under `/app/data`:

```
data/
  knockbox.db        SQLite database (messages, channels, devices, accounts)
  knockbox.db-wal    write-ahead log
  files/             content-addressed attachments
  logs/              rotated log files
  backup/            automatic database snapshots (see below)
```

Every `retention.backup_every_hours` hours (24 by default), the server creates a snapshot and keeps `retention.backup_keep` copies (7 by default). Snapshots use SQLite's `VACUUM INTO`, producing a consistent standalone database file even while the server is handling writes.

**Snapshots do not include attachments.** For a full backup, stop the container and copy the entire `/app/data` directory, or back up `data/files/` alongside the latest snapshot.

To restore from a snapshot:

```bash
docker compose down
# replace data/knockbox.db with the snapshot and remove any leftover -wal / -shm files
docker compose up -d
```

Avoid copying `knockbox.db` directly while the server is running: without the companion `-wal` file, the copy will miss recent writes.

## When something is wrong

**Check if the server is healthy:**

```bash
curl -fsS https://push.example.com/health          # includes database connectivity
curl -fsS https://push.example.com/api/v1/server   # server name, version, features
```

**The app shows nothing or cannot pair:** Check `IGO_SERVER_EXTERNAL_URL` first. Pairing codes are single-use and expire after `server.pair_ttl` (10 minutes by default), so generate a fresh code instead of reusing an old one.

**Sending returns `"code":1`:** Check `msg` for the reason. Remember that refused sends still return HTTP 200; see [Reading the response](api.md#reading-the-response).

**Sending returns 401:** The channel token is invalid or the channel was deleted. Missing and disabled tokens return the same message intentionally.

**Sending succeeds but the phone stays quiet:** Check in this order:

1. Is the channel muted? Mute state lives on the server, so messages are still stored without ringing.
2. Are notifications enabled for Knockbox in iOS Settings, and does the device still appear in the app's device list?
3. Check `data/logs/knockbox.log`, which logs every push attempt and APNs response. A `410` response means Apple invalidated that device token; reopening the app refreshes it.

**Text messages work but attachment uploads fail:** Your reverse proxy's `client_max_body_size` is lower than `storage.max_upload_mb`.

Set `IGO_LOCAL_LOGGER_LEVEL=DEBUG` when you need more detailed logs.

## Configuration

Copy `config.toml.example` and edit it, or override any setting with environment variables. Variable names use `IGO_` plus the uppercased config path with dots replaced by underscores:

```
server.external_url         ->  IGO_SERVER_EXTERNAL_URL
apns.production.key_base64  ->  IGO_APNS_PRODUCTION_KEY_BASE64
limit.send_qps              ->  IGO_LIMIT_SEND_QPS
```

Use environment variables for secrets instead of writing them into `config.toml`.

Settings under `[public]` behave slightly differently: **once saved from the admin UI, the stored database value takes precedence**, and config files or environment variables only serve as initial defaults on first startup.

<details>
<summary><b>Every setting</b></summary>

### `[server]`

| Key | Default | Description |
|---|---|---|
| `name` | `"My Push"` | Display name shown in the iOS app. |
| `external_url` | `"http://localhost:8080"` | Reachable external URL used to generate pairing and attachment links. |
| `pair_ttl` | `600` | Pairing code lifetime in seconds (single-use). |

### `[local]` (HTTP server)

| Key | Default | Description |
|---|---|---|
| `address` | `":8080"` | Listen address. Omit the host to listen on all interfaces. |
| `debug` | `false` | Enables verbose Gin route dumps and request logs. Useful for local troubleshooting only. |

### `[local.logger]`

| Key | Default | Description |
|---|---|---|
| `dir` | `"./data/logs"` | Log directory (created on startup). |
| `name` | `"knockbox.log"` | Log file name. |
| `access` | `true` | Log one line per HTTP request. |
| `level` | `"INFO"` | `DEBUG`, `INFO`, `WARN`, or `ERROR`. |
| `max_size` | `50` | Max file size in MB before rotation. |
| `max_backups` | `5` | Number of rotated log files to retain. |
| `max_age` | `14` | Days to retain rotated logs. |

### `[sqlite.knockbox]`

| Key | Default | Description |
|---|---|---|
| `data_source` | `./data/knockbox.db?…` | Database path and pragma query string. **Keep the full default pragma chain**: WAL, `busy_timeout`, `secure_delete`, and `auto_vacuum` are required, and startup checks the critical ones. |
| `max_open` / `max_idle` | `4` / `4` | Connection pool limits. |
| `is_debug` | `false` | Log every SQL query. |

### `[bootstrap]` (initial account)

| Key | Default | Description |
|---|---|---|
| `username` | `"admin"` | Admin username created when the database has no accounts. |
| `password` | `""` | Leave empty to generate a random password printed once in the startup log. |

### `[apns]`

| Key | Default | Description |
|---|---|---|
| `enabled` | `true` | Set to `false` to disable APNs delivery (messages are still stored). |
| `topic` | `"com.miramiao.knockbox"` | Target app bundle ID. Only change this when using your own APNs key and your own iOS build. |
| `team_id` | `"258X46W652"` | Apple Developer Team ID for the APNs key. |
| `concurrency` | `8` | Concurrent push workers. |
| `timeout_ms` | `8000` | Per-request APNs timeout in milliseconds. |
| `max_attempts` | `5` | Delivery retries with 5s / 30s / 2m / 10m / 30m backoff. |
| `default_expiration` | `86400` | Seconds APNs should retry offline delivery. **Do not set 0**, which tells APNs to drop the push if the device is offline. |

`[apns.production]` and `[apns.sandbox]` each accept `key_id`, `key_file`, and `key_base64`. Leave `production` empty to use the topic-specific key embedded in this repository (see [Using your own APNs key](#using-your-own-apns-key)). `sandbox` is only needed when building the iOS app yourself in Debug mode.

### `[storage]` (attachments)

| Key | Default | Description |
|---|---|---|
| `dir` | `"./data/files"` | Content-addressed blob directory. |
| `max_upload_mb` | `20` | Max upload size in MB. Your reverse proxy must allow at least this much. |
| `url_ttl` | `604800` | Signed download URL lifetime in seconds. Keep this long enough for delayed notifications so images do not open blank. |
| `image_max_px` | `1600` | Max dimension in pixels for re-encoded images. |
| `thumb_max_px` | `600` | Max thumbnail dimension in pixels (keeps the notification extension within its 24 MB memory limit). |
| `jpeg_quality` | `82` | JPEG re-encoding quality. |

### `[retention]` (history and backups)

| Key | Default | Description |
|---|---|---|
| `days` | `0` | Delete messages older than this many days across the instance (`0` keeps all history). |
| `backup_every_hours` | `24` | Snapshot interval in hours (`0` disables automatic snapshots). |
| `backup_keep` | `7` | Number of snapshots to retain. |
| `backup_dir` | `"./data/backup"` | Directory for snapshots. |

### `[reply]` (reply callbacks)

| Key | Default | Description |
|---|---|---|
| `webhook_timeout_ms` | `5000` | Per-attempt callback timeout in milliseconds. |
| `webhook_max_attempts` | `3` | Retry count with 5s / 30s / 2m backoff. |
| `public_allow_private` | `false` | Allow callbacks to private IP ranges in public mode. Self-hosted mode allows them by default. |

### `[limit]` (rate limits, active in all modes)

| Key | Default | Description |
|---|---|---|
| `send_qps` | `20` | Requests per second per channel token (`0` disables the limit). |
| `send_burst` | `60` | Maximum burst size. |
| `pair_per_min` | `5` | Pairing attempts per IP per minute. Pairing codes are 8 characters (~40 bits of entropy), so single use, a 10-minute TTL, and this IP limit work together to prevent brute-forcing. |
| `body_max_kb` | `1024` | Max message body size in KB. Oversized bodies are rejected rather than truncated. |

### `[public]` (public mode, see [Running it for other people](#running-it-for-other-people))

| Key | Default | Description |
|---|---|---|
| `enabled` | `false` | Turns the home page into a public onboarding page. |
| `register_per_hour` | `3` | New identities allowed per IP per hour. |
| `max_channels` | `20` | Max channels per member. |
| `max_messages_per_day` | `500` | Max messages per member in a rolling 24-hour window. |
| `retention_days` | `30` | Per-member message retention in days (the stricter of this and `retention.days` applies). |
| `site_name` | `"Knockbox"` | Site name shown on public pages. |
| `docs_url` | `"/docs"` | Link target for the documentation button on the onboarding page. |

</details>

## Running it for other people

The same binary supports a public multi-user mode. When `public.enabled = true`, the home page serves a self-service onboarding page where anyone can scan a QR code to get an isolated identity and an initial channel with no sign-up or password. That is how <https://knockbox.miramiao.com/> runs.

The `[public]` settings enforce limits needed for a shared instance: registrations per IP per hour, channels per member, daily message volume, and message retention.

When disabled (the default), the home page redirects to `/login` and all public onboarding endpoints return 404, so nobody can create accounts on your server.

## Using your own APNs key

This repository bundles a public APNs key so you can self-host without an Apple Developer Program membership. The key is **topic-specific**: it can only push to `com.miramiao.knockbox` (the App Store build of the iOS app) and nothing else.

Because this key is public, its security boundary is documented in [SECURITY.md](../SECURITY.md): anyone who also obtains a device's APNs token could send pushes to that device. To remove that exposure, configure your own key:

1. Create an APNs Auth Key in your Apple Developer account.
2. Point `apns.production.key_file` to it (or pass `IGO_APNS_PRODUCTION_KEY_BASE64`), and set `apns.production.key_id` and `apns.team_id`.
3. Set `apns.topic` to your own bundle ID.
4. Build and sign the iOS app yourself with that bundle ID.

Step 4 is required: APNs device tokens are tied to a bundle ID, so your key cannot push to an app signed by someone else.
