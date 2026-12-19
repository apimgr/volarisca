# Installation

The Volarisca API ships as a single self-contained static binary with the airport dataset (48,069 records) embedded. It does not require a database server. Tor and I2P integrations use their local daemons when available.

## Docker (recommended)

```bash
mkdir -p volumes/config volumes/data
docker run --rm -d \
  --name volarisca \
  -p 172.17.0.1:64580:80 \
  -v ./volumes/config:/config:z \
  -v ./volumes/data:/data:z \
  ghcr.io/apimgr/volarisca:latest
```

The container listens on the Docker bridge address at <http://172.17.0.1:64580>. Configure a reverse proxy to reach that address and port for public access.

### Docker Compose

A production compose file ships in the repository at `docker/docker-compose.yml`. Copy it to a working directory and run:

```bash
mkdir -p volumes/config volumes/data
docker compose -f docker/docker-compose.yml up -d
```

The compose file ships with sane hardcoded defaults — **no `.env` file is required or supported.** Edit the compose file directly to override.
The production compose file binds port `64580` to the Docker bridge address `172.17.0.1`; configure the reverse proxy to reach that address and port.

## Binary Install (Linux / macOS / FreeBSD)

Download the platform binary from the [latest release](https://github.com/apimgr/volarisca/releases) page:

| Platform | Asset |
|----------|-------|
| Linux x86_64 | `volarisca-linux-amd64` |
| Linux ARM64 | `volarisca-linux-arm64` |
| macOS Intel | `volarisca-darwin-amd64` |
| macOS Apple Silicon | `volarisca-darwin-arm64` |
| Windows x86_64 | `volarisca-windows-amd64.exe` |
| Windows ARM64 | `volarisca-windows-arm64.exe` |
| FreeBSD x86_64 | `volarisca-freebsd-amd64` |
| FreeBSD ARM64 | `volarisca-freebsd-arm64` |

```bash
curl -q -LSsf -o volarisca-linux-amd64 \
  https://github.com/apimgr/volarisca/releases/latest/download/volarisca-linux-amd64
curl -q -LSsf -o sha256.txt \
  https://github.com/apimgr/volarisca/releases/latest/download/sha256.txt
grep '  volarisca-linux-amd64$' sha256.txt | sha256sum -c -
sudo install -m 0755 volarisca-linux-amd64 /usr/local/bin/volarisca
```

Verify with `volarisca --version`.

## First Run

Run the binary with no arguments:

```bash
volarisca
```

On first run the binary will:

1. Detect your OS and resolve config/data/log directories.
2. Auto-create `server.yml` with sane defaults at `~/.config/apimgr/volarisca/server.yml` (or OS equivalent).
3. Create required directories.
4. Download GeoIP databases (~80 MB) to `~/.local/share/apimgr/volarisca/security/geoip/`.
5. Print a startup banner with the version, mode, active overlay services, resolved listen URLs, and start time. On the
   first start only, print the generated admin token immediately after the banner.
6. Begin serving on a randomly selected `64xxx` port by default. Set `PORT` or `server.port` to choose a fixed port.

## systemd Service (Linux)

The binary can install and manage its own systemd unit:

```bash
sudo volarisca --service --install
sudo volarisca --service start
sudo volarisca --status
```

Logs are written to journald and to `/var/log/apimgr/volarisca/`.

If you decline the privilege prompt or cannot escalate, Linux systemd installs a user unit instead:

```bash
volarisca --service --install
volarisca --status
```

The user unit is stored in `~/.config/systemd/user/volarisca.service`, runs as your account, and uses your user config/data paths. It can bind only ports `1024` and higher. It starts at login; enable systemd lingering separately if it must survive logout.

On Linux with OpenRC, runit, s6, or SysVinit, no user service is installed. The command prints how to start the server with `volarisca --daemon` or ask an administrator to install the system service.

## launchd Service (macOS)

```bash
sudo volarisca --service --install
sudo volarisca --service start
```

The launchd plist is installed at `/Library/LaunchDaemons/io.github.apimgr.volarisca.plist`.

Without admin access, the same install command creates a LaunchAgent in `~/Library/LaunchAgents/`, runs as your account, and writes logs under `~/Library/Logs/apimgr/volarisca/`.

## Windows Service

```powershell
volarisca --service --install
volarisca --service start
```

Without administrator access, install creates and starts a Task Scheduler task named `volarisca` at the current user's logon.

## Build from Source

The build runs entirely inside Docker — you do not need Go installed on the local machine.

```bash
git clone https://github.com/apimgr/volarisca.git
cd volarisca
make build        # build debug binaries for all supported platforms
make release      # build production binaries and checksums locally
```

## Upgrade

```bash
# Docker
docker pull ghcr.io/apimgr/volarisca:latest
docker compose -f docker/docker-compose.yml up -d

# Binary self-update (downloads, verifies, replaces in place)
sudo volarisca --update
```

The self-update path refuses to run inside Docker — pull the new image instead.

## Uninstall

```bash
sudo volarisca --service --uninstall   # remove service and all server data (confirms first)
sudo rm /usr/local/bin/volarisca         # remove binary
rm -rf ~/.config/apimgr/volarisca ~/.local/share/apimgr/volarisca ~/.cache/apimgr/volarisca
```

Uninstall removes config, data, cache, logs, backups, the PID file, and the service user after confirmation. The binary remains and must be removed manually.
