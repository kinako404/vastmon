# <img src="internal/panel/web/favicon.svg" alt="vastmon icon" width="40" align="top"> vastmon

[简体中文](README.md) | **English**

vastmon is a self-hosted monitoring and rental panel for [vast.ai](https://cloud.vast.ai/). It keeps an eye on the GPU market for you, folds bandwidth charges into the real cost so the genuinely cheap machines rise to the top, and — once a machine is rented — lets you check the card is real, open a terminal, move files, pull models automatically and get browser notifications when an instance misbehaves or your balance runs low, all from one web page.

It is a single Go binary and a single SQLite file: no database server, no Node, no Docker.

> The web interface is currently in Chinese only. This guide explains every screen, and browser translation works well on it.

![Machine list: ranked by estimated daily cost, bandwidth prices colored cheap / fair / expensive, favorites highlighted](docs/images/machines.png)

---

## Why

The vast.ai search page filters by GPU, bandwidth and reliability, but **not by bandwidth price**. Two machines at the same hourly rate can charge under $1 or over $40 per TB of download; pulling a 30 GB model can quietly add a dollar or two to the bill, and nothing in the list tells you.

vastmon polls the offers every two minutes, applies your filters, and ranks machines by an **estimated daily cost** — hourly price × 24 plus your expected daily traffic × the machine's bandwidth price — so the expensive surprises are visible up front.

## Features

**Finding machines**
- Filter by model, GPU count, VRAM, CPU cores, RAM, disk, CUDA version, reliability, rental duration, open ports, up/down bandwidth, **up/down bandwidth price** and hourly price
- Estimated daily / weekly / monthly cost, sortable by any column; per-machine price history
- Save filter sets as presets and switch with one click
- Favorites and a blacklist (mutually exclusive), highlighted green / red with your notes; favorites are re-checked for availability on every poll, and with 等卡模式 (wait mode) on, any of them freeing up pushes a notification
- Rent watch: click the blue star after a machine id to record every 5 minutes how many of its GPUs are rented, kept for 30 days, with rented rates over 24 hours / 7 days / 30 days and an hourly chart

**Renting and managing instances**
- Rent with a template and disk size of your choice; the price is re-checked against the latest offer before renting
- Instance cards modeled after vast.ai's: status, usage, cost, port mappings (click to copy `IP:port`)
- Start, stop, reboot, recycle, destroy, rename, logs, SSH key management
- Account balance, spend today / last 7 days / last 30 days, per-instance GPU / disk / traffic breakdown
- Turns off the vast images' "jump into tmux on SSH login" behavior after boot

**Spotting fake or broken GPUs**
- One-click benchmark: FP16 / BF16 / FP32 matmul, memory bandwidth, fill-and-verify VRAM, GPU-vs-CPU result check, model / SM count / VRAM identity check, retired pages and ECC errors, sustained power draw and throttling
- Built-in performance baseline database per model and power tier; verdicts are *normal / low / likely fake / broken*, with one-click blacklisting

**Web terminal and files**
- Tabbed terminal (xterm.js) showing the panel-to-instance SSH latency, with a one-click clear; the shells are kept by the panel, so reloading the page, a network drop or another browser brings you back to the same shell with whatever was running in it — only closing a tab ends it
- Quick commands (*命令* in the terminal's status bar, as in FinalShell): saved commands in categories, one click sends a command to the terminal (or only types it without running it), ⚙ edits, drag to reorder or onto another category; kept on the server so every browser shares them, with a few vast / ComfyUI commands to start with (ComfyUI log, service status, GPU, disk…)
- File browser: upload, download, delete files, change permissions, preview images and videos; double-click a text file to edit it in a popup, and files you opened stay on tabs to come back to; it has a folder tree and can sit beside the terminal or under it (tree on the left, files on the right, as in FinalShell), or be folded away
- System monitor: a column next to the terminal with uptime, load, CPU / memory / swap, the busiest processes, network speed and SSH latency charts, and disk space (CPU and memory are measured against the container's quota, not the whole host); the *GPU 监控* switch at the bottom adds what nvtop shows — per-card usage, memory, temperature, power, fan, a chart and the processes on the card

**Startup downloader**
- Define one or more download lists (URL + target directory) in the settings; Hugging Face and Civitai are supported, tokens included
- aria2 downloads on the instance with multiple connections; each file shows progress and speed; existing files are skipped, interrupted ones resume, and files that will not fit are flagged
- Tick "start the downloader after boot" when renting and the download begins as soon as the machine is up
- *下载* (download) on the instance card: paste links without adding them to a list (Hugging Face / Civitai get the tokens, any other http(s) link works too), check names and sizes first; while a download is running they queue behind it
- ComfyUI-specific: syncs the `input` folder (your uploaded images and videos) to new instances, and pulls it back into a local backup before stop / recycle / destroy

**Startup scripts**
- Write bash scripts in the settings; they run on the instance in order after boot, or whenever you click "run scripts" on an instance card
- Programs and config files are stored in the panel itself and pushed to the instance before a script runs; every file also gets a download link with a random token
- Put tokens and passwords in *variables*: they stay on the server and reach scripts as environment variables
- The instance card shows each script's live output and exit code; scripts can be cancelled and are stopped on timeout

**Browser notifications** (HTTPS required)
- Instance created, running, stopped, offline, destroyed
- Startup downloader finished or failed
- Startup scripts finished or failed
- Balance below a threshold, or not enough to last N hours at the current burn rate
- Today's spend above a threshold
- With wait mode on, a favorite can be rented again

## Screenshots

> All machines, instances and bills in the screenshots are demo data.

**Instances** — cards modeled after vast.ai's, with the cost breakdown, port mappings, live startup-downloader progress and the latest benchmark verdict.

![Instances](docs/images/instances.png)

**Renting** and **benchmarking** — pick a template and disk size, optionally start the downloader after boot; the benchmark compares measured throughput with the baseline for the same model and power tier to tell real cards from fakes.

<p align="center">
  <img src="docs/images/rent.png" alt="Rent dialog" width="40%">
  &nbsp;
  <img src="docs/images/bench.png" alt="Benchmark report" width="55%">
</p>

**Web terminal and files** — tabbed terminals next to a file browser that uploads, downloads, deletes files, changes permissions, edits text and previews images and videos.

![Web terminal](docs/images/terminal.png)

**Startup downloader** — several download lists to switch between, with Hugging Face and Civitai support.

![Startup downloader configuration](docs/images/downloads.png)

## Quick start

You need a Linux server with systemd (x86_64 or arm64) and a vast.ai API key ([cloud.vast.ai](https://cloud.vast.ai/) → Account → API Keys).

```bash
curl -fsSL https://raw.githubusercontent.com/kinako404/vastmon/main/install.sh | sudo bash
```

The script downloads the binary for your architecture, verifies its SHA-256, creates a `vastmon` system user and a systemd service, and asks three questions: your API key, the listen address (default `0.0.0.0:8090`) and a panel password (press Enter to have one generated and printed). Then open `http://<server-ip>:8090` and sign in.

For an unattended install, pass the answers as environment variables:

```bash
curl -fsSL https://raw.githubusercontent.com/kinako404/vastmon/main/install.sh \
  | sudo VAST_API_KEY=your-key VASTMON_PASSWORD='at-least-8-chars' VASTMON_ADDR=0.0.0.0:8090 bash
```

Pin a release with `VASTMON_VERSION=v0.1.0`.

## After installing

1. **Sign in.** Everything in the panel requires a login.
2. **Add an SSH private key** (设置 / Settings → SSH 私钥 / SSH key). The benchmark, terminal, file browser and startup downloader all log in to instances over SSH. Paste the key; it stays on the server. The page shows the matching public key and whether it is in your vast account — if it is not, new instances will not accept it.
3. **Set up your filters**, save them as a preset, and start browsing machines.
4. For browser notifications, or for long-term use over the internet, **put HTTPS in front** (next section) and enter that address under Settings → 站点 (Site).

## Serving over HTTPS (recommended)

The panel itself speaks plain HTTP. Browsers only allow notifications on HTTPS, and a panel that can rent machines and spend credit deserves encryption anyway. Any reverse proxy or CDN works; two things matter:

- **Allow WebSocket.** The terminal uses `/api/term/<id>/ws`. If it is blocked, the terminal tells you so: "SSH from the panel to the instance is fine, the browser-to-panel WebSocket cannot connect".
- **Do not cache `/api/`.** Static files are already served with `Cache-Control: no-store`, so upgrades are never hidden behind a stale cache.

An Nginx example:

```nginx
server {
    listen 443 ssl http2;
    server_name vastmon.example.com;
    # ssl_certificate / ssl_certificate_key ...

    client_max_body_size 0;            # large uploads in the file browser

    location / {
        proxy_pass http://127.0.0.1:8090;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_read_timeout 1d;          # long-lived terminal sessions
        proxy_buffering off;
    }
}
```

On Cloudflare, make sure Network → WebSockets is on. When the panel sits directly behind Cloudflare it takes the visitor address from `CF-Connecting-IP` — only for requests coming from Cloudflare's published ranges — so login rate limiting counts real client IPs.

## Day-to-day operation

| Task | Command |
|---|---|
| Status | `systemctl status vastmon` |
| Logs | `journalctl -u vastmon -f` |
| Restart | `systemctl restart vastmon` |
| Upgrade to the latest release | `curl -fsSL https://raw.githubusercontent.com/kinako404/vastmon/main/install.sh \| sudo bash -s upgrade` |
| Reset a forgotten password | `curl -fsSL …/install.sh \| sudo bash -s passwd` |
| Uninstall, keep data | `curl -fsSL …/install.sh \| sudo bash -s uninstall` |
| Uninstall and delete data | `curl -fsSL …/install.sh \| sudo bash -s uninstall --purge` |

Signed-in users can also change the password under Settings → 面板密码 (Panel password); every other session is signed out.

**Where things live**

| Path | Contents |
|---|---|
| `/opt/vastmon/vastmon` | the binary |
| `/etc/vastmon/vastmon.env` | API key, listen address, extra flags (mode 600) |
| `/var/lib/vastmon/vastmon.db` | all data (SQLite) |
| `/var/lib/vastmon/backups/input.tar.gz` | ComfyUI input backup |

**Flags** (set them in `VASTMON_ARGS` in `vastmon.env`, then restart)

| Flag | Default | Meaning |
|---|---|---|
| `-addr` | `0.0.0.0:8090` | listen address (the installer manages it via `VASTMON_ADDR`) |
| `-interval` | `2m` | how often offers are polled |
| `-disk` | `96` | disk size in GB used for pricing, and the minimum free disk a listed machine must have |
| `-db` | `vastmon.db` | database file |
| `-key` | | API key file (by default the `VAST_API_KEY` environment variable is used) |
| `-api` | `https://console.vast.ai` | vast API base URL |

## Using the panel

### Machine list (机器)

Each row is *one machine at one GPU count*: an 8-GPU host lists 1-, 2- and 4-GPU offers at the same time, so with the GPU count filter left open you will see the same machine ID on several rows. That is expected.

- **$/h** already includes disk charges for `-disk` GB.
- **Est. $/day** = hourly price × 24 + daily download GB × download price + daily upload GB × upload price. Your expected daily traffic is set at the bottom of the filters. The traffic part on its own is the sortable *预估流量费 $/天* (estimated bandwidth $/day) column.
- **各项最佳 (best by measure)**, a row of cards above the table: among the online machines that match the filters, the best one for each measure against the median, with no combined score — lowest $/day, fastest download per $ (download bandwidth ÷ $/h), cheapest bandwidth (for your expected daily traffic), most reliable, and most power per $ (power limit × GPUs ÷ $/h; a power-limited card of the same model is slower under sustained load). Ties go to the lower $/day.
- Hover over the GPU name to see vast's reference compute figures: **DLPerf** (vast's generic deep-learning benchmark score for the whole machine), TFLOPS and **DLP/$/h** (= DLPerf ÷ $/h, higher is better value). They are vast's estimates, not measurements. The machine page shows them too.
- Bandwidth price colors: green < 8, orange 8–20, red ≥ 20 ($ per TB).
- A machine counts as online if it appeared in any of the last three polls. Tick 显示已下架 (show gone) to see vanished machines and their last price.
- *显示被租走的* (show rented) also lists machines that are rented out on vast right now (tagged *被租走*, or *你在租* when your own instance is on it), after the rentable ones and without a rent button — to watch prices and note good machines until they free up. vast returns only a random part of the rented offers per search, so a machine counts as rented when it was seen rented in the last hour and has had no rentable offer in the last three polls; as soon as a rentable offer shows up it is back online.
- The blue star after a machine id is the rent watch. Filled (★): every 5 minutes (20 seconds past each 5-minute mark) the panel queries vast by machine id and records the machine's GPU count and how many are rentable, kept for 30 days; the figure next to the star is the 30-day rented rate. Rented rate = rented GPUs ÷ listed GPUs (a multi-GPU machine with some GPUs rented counts proportionally; samples with no offer at all, "not listed", are left out; your own rental counts as rented). Querying by machine id returns every offer, unlike the random sample a model search returns, so each sample is exact. The machine page charts the last 24 hours (5-minute cells) and day × hour; the 收藏 (favorites) page lists every watched machine. Clicking back to the hollow ☆ only stops sampling; records already taken stay until they expire.
- With a GPU count in the filters, polling asks vast for that count only (for multi-GPU machines vast otherwise returns a random count each time), which makes the online status more accurate; changing the models or the GPU count polls right away.

### Renting (开机)

Click 开机 (rent), pick a template (yours, vast's recommended ones, or a raw hash_id), a disk size and a label. The panel looks up the machine's latest offer and refuses to rent if the price went up since you confirmed. Two options in the dialog:

- **Turn off auto-tmux on login** — vast images drop every SSH login into tmux, which gets in the way of the web terminal; this switches it off once the instance is up.
- **Start the downloader after boot** — choose a download set and it runs as soon as the instance is reachable.

### Benchmark (算力检测)

The benchmark button on an instance card runs a PyTorch script on the instance over SSH; it takes about a minute. It tries `/opt/vastmon/bin/python`, `/venv/main/bin/python` and `python3` in turn and uses the first one with working CUDA, so the image needs PyTorch with CUDA (ComfyUI and PyTorch templates have it). Results are compared against the same model and power tier in Settings → 性能基准数据库 (baseline database); a result judged normal can be saved as a new baseline for future comparisons.

### Startup downloader (启动下载器)

Under Settings → 启动下载配置 (download configuration), create one or more lists. Each entry is a download URL plus a target directory, relative to the *working directory* (default `/workspace/ComfyUI`):

- Hugging Face `/blob/` links are rewritten to `/resolve/`; gated models need an HF token.
- For Civitai you can paste a model page, a version download link or just a model ID; most models need a Civitai token.
- The panel resolves the real download URL with your token first and hands only that to the instance, so tokens normally never reach the instance.
- Any other http(s) link is downloaded as it is (put a token in the link if the site needs one); a link that opens a web page instead of a file fails with that reason.

One-off downloads do not need a list: *下载* on the instance card takes one link per line and a target directory (and a file name when there is a single link); *解析* (resolve) shows the file names, sizes and whether they fit before you start. If the instance is already downloading, the links join the end of that job; otherwise a new *下载* job starts and shows its progress on the card, skipping existing files, resuming and flagging files that do not fit just like the downloader. A Civitai `token=` in a link moves into the settings (if none is set there) and is not kept in the job record.

aria2 is installed with `apt-get` if the instance does not have it. *ComfyUI input sync* only makes sense for ComfyUI: on start it unpacks `backups/input.tar.gz` into `input/` under the working directory, and before stop / recycle / destroy it pulls the instance's `input/` back and merges it in (adding and updating, never deleting). The pull runs as a background job shown on the instance card, and the action only happens once the backup is in; if the link from the instance is slow and the pull is still going after the configured time (3 minutes by default), the card asks whether to keep waiting, give the backup up and go ahead, or cancel. *清空 input 备份* in the settings empties the panel's backup (the old one is kept once as `input.tar.gz.prev`), so new instances no longer receive the old files.

### Startup scripts (开机脚本)

Settings → 开机脚本 has three parts:

- **Scripts** — each is a piece of bash run as root in the working directory. Scripts marked *run after boot* (开机自动) run in list order as soon as the instance is up, when 开机后自动运行脚本 (run scripts after boot) is ticked in the rent dialog; 运行脚本 (run scripts) on an instance card runs any of them on demand. A non-zero exit counts as a failure, and a script is stopped after its timeout (30 minutes by default).
- **Variables** — `KEY = value` pairs handed to every script as environment variables. Use them for tokens and passwords; values stay on the server and the page shows only the last 4 characters.
- **File library** — upload programs and config files to the panel. Files attached to a script are pushed to `/opt/vastmon/files/` on the instance before it runs (unchanged files are not sent again). Every file also has a download link that needs no login, `https://your-site/f/<token>/<name>`, for use elsewhere; the token can be renewed at any time.

Scripts can also use `VASTMON_FILES` (where attached files are), `VASTMON_WORKDIR` (the working directory), `VASTMON_INSTANCE_ID`, `VASTMON_LABEL`, `VASTMON_GPU` and `VASTMON_SITE`.

Example: forward every image ComfyUI generates to Telegram with [filebot](https://github.com/kinako404/filebot) — upload the filebot binary to the file library, set `TG_TOKEN` and `TG_CHAT_ID` as variables, and use a script along these lines:

```bash
set -euo pipefail
install -m 755 "$VASTMON_FILES/filebot-linux-amd64" /usr/local/bin/filebot
export FILEBOT_TG_TOKEN="$TG_TOKEN" FILEBOT_TG_CHAT_ID="$TG_CHAT_ID"
filebot check -d "$VASTMON_WORKDIR/output"
setsid nohup filebot run -d "$VASTMON_WORKDIR/output" > /var/log/filebot.log 2>&1 < /dev/null &
```

vast containers have no systemd: run long-lived programs in the background as above, or, if the image ships supervisor, drop a `/etc/supervisor/conf.d/*.conf` so it restarts them when they crash.

### Browser notifications (浏览器通知)

Open the panel at its HTTPS address, go to Settings → 浏览器通知 and click 在这个浏览器开启通知 (enable notifications in this browser). Each browser and device is enabled separately; after that notifications arrive even with the panel closed. Delivery goes through the browser vendor's push service: Chrome uses Google FCM (may be unreachable from mainland China), Edge uses Microsoft's and Firefox uses Mozilla's.

The 收藏 (favorites) page has one 等卡模式 (wait mode) switch at the top. While it is on, every favorites check (each poll, 2 minutes by default) that finds any favorite rentable after it was not pushes a notification (machine id, GPUs, price, bandwidth prices, your note) that opens the favorites page, where you can rent it. It fires only on the change from not rentable to rentable, so a machine that stays free is not repeated; several machines freeing up in one check share one notification. If you rent one of your favorite machines within 10 minutes after a notification (from the panel: right away; on the vast website: at the next instance check), the wait is over and wait mode switches itself off; the favorites page says when and which machine. Switch it on again to keep waiting. The page warns when wait mode is on but no browser is set up to receive notifications.

## Security notes

- **Your vast API key can rent machines and spend credit.** It lives only in `vastmon.env` on the server and is never sent to the browser.
- **`vastmon.db` is sensitive**: it holds the panel password hash, sessions, the SSH key passphrase (if set), HF / Civitai tokens, startup-script variables and the VAPID private key used for push; the file library lives in `files/` under the data directory. Keep backups private.
- Sign-in is locked for 15 minutes after 5 failures from one IP or 30 in total; every write request must carry an `X-Requested-With` header to block cross-site form posts.
- Files served by the file browser carry `Content-Security-Policy: sandbox`, so HTML or SVG on an instance cannot run scripts on the panel's origin.
- The service runs as its own `vastmon` user with a read-only system, no privilege escalation and other systemd restrictions.

## Building from source

Go 1.26 or newer; no CGO needed (SQLite is pure Go).

```bash
git clone https://github.com/kinako404/vastmon.git
cd vastmon
go build -trimpath -ldflags "-s -w -X main.version=$(git describe --tags --always)" -o vastmon ./cmd/vastmon
./vastmon passwd                        # set the panel password first
VAST_API_KEY=your-key ./vastmon         # then open http://<server-ip>:8090
```

The front end is plain JavaScript modules embedded in the binary; there is no build step.

**Project layout**

```
cmd/vastmon/          entry point
internal/panel/       the panel (Go):
  panel.go              flags and subcommands (passwd / version)
  vast.go               vast.ai API client
  monitor.go filter*.go offer polling, filters and presets
  rent.go instance_*.go renting, instance actions, post-boot setup
  favorites.go blacklist.go         favorites and blacklist
  rentwatch.go                      rent watch (5-minute samples, 30-day rented rate)
  bench.go bench.py baselines*.go   benchmark and baseline database
  term.go quickcmds.go files.go sshpool.go ssh_settings.go   web terminal, quick commands, file browser, SSH
  sysmon.go             system monitor on the terminal page
  downloads*.go comfy_input.go input_jobs.go   startup downloader, ComfyUI input sync and backup jobs
  scripts.go            startup scripts, variables, file library
  notify.go webpush.go billing.go   browser notifications, billing
  auth.go store.go web.go           sign-in, SQLite, HTTP routes
  web/                  front end (plain JS, embedded with go:embed)
docs/images/          README screenshots
install.sh            one-click installer
```

## FAQ

**The terminal keeps saying "connection lost".** Read the message: if it says SSH from the panel is fine, your reverse proxy or CDN is blocking WebSocket; if it shows an SSH error, check under Settings → SSH key whether the public key is in your vast account.

**I cannot enable notifications.** The panel must be opened over HTTPS. Also check that notifications are not blocked in the browser's site settings.

**The machine list is empty.** The first poll takes up to two minutes after start-up (or click 立即抓取, *poll now*). Otherwise your filters may be too strict, or nobody is renting out the selected models right now.

## License

[MIT](LICENSE). The bundled [xterm.js](https://github.com/xtermjs/xterm.js) used by the web terminal is also MIT-licensed; its license is in `internal/panel/web/vendor/xterm/`.
