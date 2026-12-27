<div align="center">

<img src="assets/logo.svg" alt="Sub2API Xray Logo" width="128" />

# Sub2API Xray

Sub2API Xray is a continuously maintained enhanced fork of [Sub2API](https://github.com/Wei-Shaw/sub2api). While preserving full upstream AI API gateway capabilities, it adds the **"My Resource Pool" private user resource workspace**, an **embedded Xray Core + sing-box dual-engine proxy runtime**, **proxy subscription source synchronization & lifecycle cleanup**, and a **rule-based Retry Filter with real-time Retry Monitoring**.

[![Go](https://img.shields.io/badge/Go-1.27.5-00ADD8.svg)](https://golang.org/)
[![Vue](https://img.shields.io/badge/Vue-3.5+-4FC08D.svg)](https://vuejs.org/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-15+-336791.svg)](https://www.postgresql.org/)
[![Redis](https://img.shields.io/badge/Redis-7+-DC382D.svg)](https://redis.io/)
[![Proxy Runtime](https://img.shields.io/badge/Xray%20%2B%20sing--box-Embedded-7B61FF.svg)](#dual-engine-proxy-runtime--subscription-sources)
[![Docker](https://img.shields.io/badge/Docker-Ready-2496ED.svg)](https://www.docker.com/)

**User-owned resource pools, dual-engine proxy runtime, and smart retry governance for Sub2API**

English | [中文](README_CN.md) | [日本語](README_JA.md)

</div>

## Table of Contents

- [Project Scope](#project-scope)
- [Current Version](#current-version)
- [Differences from Upstream](#differences-from-upstream)
  - ["My Resource Pool" & Ownership Isolation](#my-resource-pool--ownership-isolation)
  - [Dual-Engine Proxy Runtime & Subscription Sources](#dual-engine-proxy-runtime--subscription-sources)
  - [Retry Filter & Retry Monitor](#retry-filter--retry-monitor)
- [Important Notice](#important-notice)
- [Overview & Core Capabilities](#overview--core-capabilities)
  - [Upstream Platform & Protocol Matrix](#upstream-platform--protocol-matrix)
  - [Core Gateway Features](#core-gateway-features)
  - [Ecosystem & Tech Stack](#ecosystem--tech-stack)
- [Deployment](#deployment)
  - [Method 1: Script Installation (Linux Binary)](#method-1-script-installation-linux-binary)
  - [Method 2: Docker Compose (Recommended for Production)](#method-2-docker-compose-recommended-for-production)
  - [Method 3: Apple container (macOS)](#method-3-apple-container-macos)
  - [Method 4: Build from Source & Advanced Configuration](#method-4-build-from-source--advanced-configuration)
- [Run Modes & Gateway Configuration Guides](#run-modes--gateway-configuration-guides)
  - [Simple Mode](#simple-mode)
  - [Nginx Reverse Proxy Note](#nginx-reverse-proxy-note)
  - [Codex Fast/Flex Policy](#codex-fastflex-policy)
  - [Remote Management MCP Server (OAuth)](#remote-management-mcp-server-oauth)
- [Provider & Model Guides](#provider--model-guides)
  - [OpenAI Image Models & Asynchronous Image Tasks](#openai-image-models--asynchronous-image-tasks)
  - [Grok / xAI Support](#grok--xai-support)
  - [TypeSafe / Jev & System One Protocol](#typesafe--jev--system-one-protocol)
  - [Antigravity Support](#antigravity-support)
- [Documentation Index](#documentation-index)
- [Project Structure](#project-structure)
- [Star History](#star-history)
- [Community Acknowledgement & License](#community-acknowledgement)

---

## Project Scope

This repository is independently maintained and is not the upstream project's official distribution channel. Upstream changes are merged after code review, security auditing, and container verification. Xray-specific releases follow the `v<upstream>-xray<revision>` version scheme; online update checks, one-click installers, and container images are distributed exclusively from this repository.

## Current Version

The current formal release is **0.2.32-xray8** (based on upstream `v0.2.32`):

- Syncs process-level blue-green graceful reload, System One protocol decoupling and expansion, Gemini Interactions, per-group 8K image pricing (extended to private user groups), custom account-selection error rules for composite groups, optional server-side `video_read` bridging, and Claude Safeguard / OpenAI content-safety governance.
- Enforces upstream content-safety blocks (`ClaudeSafeguard` / `OpenAICyberPolicy`) first with audit evidence before retry/failover, while keeping explicit Retry Filter rule precedence for all other upstream errors; the `main` branch also extends automatic OpenAI HTTP/2 → HTTP/1.1 proxy fallback to `SOCKS5`/`SOCKS5H` (covering embedded Xray / sing-box local SOCKS5 endpoints and mid-stream reads).
- Upgrades Go to `1.27.5` and `golang.org/x/net` to `v0.64.0`, alongside frontend security updates (`axios`, `es-toolkit`, `parse5`).
- Installers, online updates, and multi-arch container images are published via [SMOOONN/sub2api-xray](https://github.com/SMOOONN/sub2api-xray) and `ghcr.io/smooonn/sub2api-xray`. Release archives are available under [`docs/releases/`](docs/releases/).

---

## Differences from Upstream

| Area | Sub2API Xray Enhancements |
|------|---------------------------|
| **"My Resource Pool" Workspace** | Ordinary users can privately manage their own groups, accounts, proxies, quota grants, custom redeem codes, pool call logs, and upstream error diagnostics under `/my/*`. |
| **Group & Account Parity** | User-facing forms align with administrator workflows, covering routing, quotas, multipliers, 8K image pricing, model sync, custom-prompt testing, multi-file drag-and-drop import/export, and batch actions. |
| **Dual-Engine Proxy Runtime** | Beyond standard `HTTP`/`HTTPS`/`SOCKS5`/`SOCKS5H` proxies, embeds **Xray Core** and **sing-box** runtimes that expose on-demand local SOCKS5 endpoints with global/per-user limits and idle reclamation. |
| **Subscription Source Lifecycle** | Imports node URIs, Base64, Clash YAML, and sing-box JSON; synchronizes subscription sources with traffic/expiry display and automatically cleans up removed nodes while reverting bound accounts to direct connection. |
| **Quota Grants & Redeem Codes** | Distributes private-group quotas by exact registered email (up to 20 per batch, with non-self identity masking) or single-use/repeatable custom redeem codes; subscribers can view pool health and self-unsubscribe. |
| **Usage & Sanitized Diagnostics** | Users inspect their own calls, private account-pool metrics, and sanitized upstream errors with attempt breakdowns while all credentials and proxy secrets remain redacted. |
| **Rule-Based Retry Filter** | Dedicated "Rule Management" and "Retry Monitor" with Account → Request Group → Global precedence to retry, switch accounts, terminate, or observe on status codes, keywords, error codes, models, and empty streams. |
| **Ownership & Outbound Security** | Every private resource is scoped by `owner_user_id`; public proxies expose safe metadata only, and user-owned upstream probes and node outbounds block private/loopback/link-local CIDRs against SSRF. |

### "My Resource Pool" & Ownership Isolation

The private user resource workspace is controlled by the `enable_user_resources` system setting. **It is disabled by default on upgraded installations** and requires explicit administrator opt-in. Once enabled, users see **My Resource Pool** in the sidebar with seven modules:

1. **Private Groups**: Create and maintain personal subscription groups with admin-compatible fields (rate multipliers, concurrency, model allowlists, 8K image pricing, etc.).
2. **Private Accounts**: Maintain a private upstream account pool (covering all 14 concrete upstream platforms and OAuth / Setup Token / API Key / AWS Bedrock / Vertex Service Account types; Composite Groups remain admin-only) bound exclusively to the user's own groups and own or public proxies; supports drag-and-drop multi-file import/export, model sync, Grok model diagnostics, and connectivity testing with custom prompts.
3. **Private Proxies**: Manage standard proxies, node protocols, and subscription sources with single-entry creation, batch import/export, connectivity checks, and batch quality testing.
4. **Quota Grants**: Grant private-group subscriptions to active users by exact email address (up to 20 emails per batch; other users' emails and usernames are masked), with renewal, usage reset, revocation, and restoration. Subscribers can inspect account-pool health under **My Subscriptions** and unsubscribe from unavailable pools.
5. **Custom Redeem Codes**: Generate single-use or repeatable subscription redeem codes backed by private groups, with redemption details, batch edit/expire/delete, owner-scoped filtering, and CSV export.
6. **Pool Call Logs**: Inspect request counts, input/output/cache tokens, costs, and first-token latency across the user's private account pool with CSV export.
7. **Upstream Errors**: Diagnose upstream failure phases, status codes, and per-attempt traces for private accounts and groups without exposing upstream keys or proxy credentials.

**Security Boundary**: All user resource APIs live under `/api/v1/my/*` with strict cross-tenant (User A / User B) isolation. Shared public proxies never return passwords, UUIDs, or reconstructible node URIs to ordinary users. Every user-owned account probe, OAuth token exchange, and private proxy outbound enforces `ProtectUserOwnedUpstreamRequest` and private CIDR blocking.

### Dual-Engine Proxy Runtime & Subscription Sources

Admin **Proxies** and user **My Resource Pool → Private Proxies** share a unified proxy parser, health checker, and subscription synchronizer:

- **Standard Proxies (Direct Dialer)**: `http`, `https`, `socks5`, `socks5h`.
- **Xray Core Engine**: `VMess`, `VLESS` (Reality, XHTTP `downloadSettings`, WebSocket, gRPC, HTTPUpgrade, TCP, TLS), `Trojan` (plus custom Xray `outbound` JSON).
- **sing-box Engine**: `Shadowsocks` (including SS-2022 and SIP003 plugins), `Hysteria`, `Hysteria2` (`hy2`), `TUIC`, `AnyTLS`, `Naive`, `WireGuard`.
- **Import & Subscription Sync**: Single-node form plus batch import/export for node URIs, Base64 subscriptions, Clash YAML, and sing-box JSON. Subscription sources support scheduled refresh, one-click sync-all, enable/disable toggles, provider quota/expiry display, and automatic soft-deletion of removed upstream nodes (reverting bound accounts to direct connection).
- **OpenAI Proxy HTTP/2 Auto-Fallback**: When upstream OpenAI traffic over `http`, `https`, `socks5`, or `socks5h` (including local SOCKS5 ports managed by Xray Core and sing-box) encounters HTTP/2 protocol incompatibility during handshake or stream reading, the transport automatically downgrades that proxy to HTTP/1.1 for the fallback TTL and prunes expired dynamic-port entries.

Managed child processes start on demand, expose ephemeral local loopback SOCKS5 ports to upstream clients, reuse running instances while node fingerprints match, and reclaim idle processes automatically:

| Environment Variable | Container Default | Binary Default | Description |
|----------------------|-------------------|----------------|-------------|
| `XRAY_BIN` | `/usr/local/bin/xray` | Resolved from `PATH` (`xray`) | Path to the Xray Core executable |
| `XRAY_WORK_DIR` | `/app/data/xray` | `<temp-dir>/sub2api-xray` | Working directory for Xray runtime configs and logs |
| `XRAY_MAX_INSTANCES` | `64` | `64` | Global limit of concurrent Xray instances (max `1024`) |
| `XRAY_MAX_INSTANCES_PER_USER` | `16` | `16` | Per-user limit of concurrent Xray instances (max `1024`) |
| `XRAY_RUNTIME_IDLE_TTL` | `15m` | `15m` | Idle timeout before reclaiming an inactive Xray instance (`0` disables idle eviction) |
| `SING_BOX_BIN` | `/usr/local/bin/sing-box` | Resolved from `PATH` (`sing-box`) | Path to the sing-box executable |
| `SING_BOX_WORK_DIR` | `/app/data/sing-box` | `<temp-dir>/sub2api-sing-box` | Working directory for sing-box runtime configs and logs |
| `SING_BOX_MAX_INSTANCES` | `64` | `64` | Global limit of concurrent sing-box instances (max `1024`) |
| `SING_BOX_MAX_INSTANCES_PER_USER` | `16` | `16` | Per-user limit of concurrent sing-box instances (max `1024`) |
| `SING_BOX_RUNTIME_IDLE_TTL` | `15m` | `15m` | Idle timeout before reclaiming an inactive sing-box instance (`0` disables idle eviction) |

> **Tip**: Published `ghcr.io/smooonn/sub2api-xray` container images bundle **Xray Core (`26.3.27`)** and **sing-box (`1.13.14`)** out of the box. For host script or source binary deployments that use node protocols, install `xray` and/or `sing-box` in `PATH` or set `XRAY_BIN` / `SING_BOX_BIN` in the systemd service environment.

### Retry Filter & Retry Monitor

The Retry Filter is disabled by default. Once enabled in **System Settings**, administrators can classify upstream failures and control retry behavior via **Rule Management** and **Retry Monitor** (with a built-in 5-step interactive guide):

- **Rule Sets & Precedence**: Create, duplicate, enable/disable, and reorder rules via drag-and-drop, then assign rule sets to accounts, request groups, or the global default. Resolution follows **Account → Request Group → Global Default**, applying the first enabled rule set without merging across levels (and executing the first matching enabled rule from top to bottom).
- **Multi-Dimensional Matching** (`Any configured dimension` or `All configured dimensions`):
  - HTTP status codes and ascending ranges (e.g. `429, 400-410, 500-529`)
  - Response body keywords, upstream error codes, and custom JSON paths (defaults to `error.type`, `error.code`, `code`, `type`)
  - Requested model names (case-insensitive exact match or trailing `*` wildcard, such as `gpt-5*`)
  - Empty requests (zero-byte/whitespace body or structured empty content) and empty responses (completed without effective text/tool/image output, or interrupted/errored before effective output)
- **Four Actions**:
  - **Retry same account**: Retry on the current account with an optional count (`0–50`) and delay (`0–60000 ms`) override.
  - **Switch account**: Fail over to another available account while suppressing the normal account cooldown penalty.
  - **Return immediately**: Stop retrying/switching and return immediately, with optional HTTP status and message overrides.
  - **Observe only**: Log the rule match in Retry Monitor while preserving default retry decisions.
- **Scope & Safety Precedence**:
  - Applies to **pool-mode** API Key and Bedrock accounts (OAuth accounts are excluded; unmatched failures retain standard pool-mode behavior).
  - Explicit upstream content-safety blocks (`ClaudeSafeguard` or `OpenAICyberPolicy`) always block and record audit evidence first without entering retry or failover.
  - WebSocket same-account retries still require an HTTP `429` response with an upstream retry window; once effective content has been streamed to the client, the gateway never transparently retries and splices another response.
- **Real-Time Retry Monitor**: Records millisecond-precision attempt timestamps, matched rule sets, actions, and error summaries with 15m–24h statistics and filtering by rule set, action, account, group, request ID, or model.

---

<a id="important-notice"></a>

## ⚠️ Important Notice

Please read the following carefully before using this project:

- **🚨 Terms of Service Risk**: Using this project may violate the terms of service of Anthropic and other upstream providers. Please review the relevant providers' user agreements before use; all risks arising from such use are borne solely by the user.
- **⚖️ Compliant Use**: Use this project only in compliance with the laws and regulations of your country or region. Any unlawful use is strictly prohibited.
- **📖 Disclaimer**: This project is provided for technical learning and research purposes only. The authors assume no liability for account bans, service interruptions, data loss, or any other direct or indirect damages resulting from the use of this project.
- **🚫 No Commercial Authorization**: The developers of this project have never authorized any individual or organization to conduct any form of commercial operation based on this project. Any commercial activity conducted in the name of or based on this project is unrelated to this project and its developers, and all resulting disputes, losses, and legal liabilities shall be borne solely by the party conducting such activity.

---

## Overview & Core Capabilities

Sub2API Xray is an enterprise and team-oriented AI API gateway platform designed to pool, schedule, and distribute quotas across multi-provider AI subscriptions and API keys. Downstream clients connect with standard platform-issued API keys from AI coding tools and SDKs while the gateway handles protocol translation, load-aware account scheduling, sticky sessions, granular billing, failover, and security governance.

### Upstream Platform & Protocol Matrix

| Category | Supported Providers | Account Types & Protocols |
|----------|---------------------|---------------------------|
| **Anthropic** | Full Claude lineup (incl. Claude 5.6 catalog) | OAuth / Setup Token / API Key / AWS Bedrock (`bedrock`); native `/v1/messages` & `/v1/messages/count_tokens`, Claude Safeguard governance, pre-first-token passthrough SSE failover |
| **OpenAI / Codex** | GPT, Codex, GPT Image lineup (plus Azure OpenAI & compatible endpoints) | OAuth / API Key; `/v1/responses` (HTTP/SSE & WebSocket pooling/bridging), `/v1/chat/completions`, `/v1/images/*`, `/v1/embeddings`, `/v1/alpha/search`, optional `/v1/files` `video_read` bridge |
| **Google Gemini** | Gemini AI Studio / Code Assist / Vertex AI | OAuth (Code Assist & AI Studio modes) / API Key / Vertex Service Account (`service_account`); native `/v1beta/`, `POST /v1beta/interactions` (Gemini Interactions), explicit context caching billing |
| **Antigravity** | Claude & Gemini models | OAuth authorization; dedicated `/antigravity/v1/messages` & `/antigravity/v1beta/` endpoints plus optional hybrid scheduling |
| **xAI Grok** | Grok text & Imagine image/video models | PKCE OAuth subscription & xAI API Key; `/v1/responses`, `/v1/messages`, `/v1/chat/completions`, and image/video generation endpoints |
| **Regional & Coding Platforms** | DeepSeek, Kimi (Moonshot), Zhipu GLM, MiniMax, OpenCode, Cline, Command Code, Ollama Cloud | Pay-as-you-go (PayG), Coding / Token Plan, and Ollama Cloud (rolling windows / monthly dollar credits) across Chat Completions, Anthropic, Responses, and adaptive forwarding |
| **System One Protocol** | TypeSafe (`jev-*`), Ollama Cloud (`clef-*`, etc.) | API Key; native non-streaming `POST /v1/systemone` structured evaluation protocol (`noul` / `choice` / `score`) |
| **Multi-Provider Routing** | Composite Groups & Channels | Route a single API key across providers by exact/prefix model rules with channel-level pricing overrides, feature flags, and custom selection error rules ([Composite Groups Guide](docs/COMPOSITE_GROUPS.md)) |

### Core Gateway Features

- **Smart Scheduling & High Availability** — Load-aware scoring, sticky sessions (with degraded-health escape and failure rollback), per-user and per-account concurrency controls, `account_proxy` connection pool isolation, TLS fingerprint simulation, and **process-level blue-green graceful reload** without dropping in-flight streams.
- **Granular Billing & Quotas** — Multi-dimensional billing across input/output/cache read-write/cache storage/reasoning effort/image tiers (including 8K pricing)/video, with Redis in-flight balance reservation, fail-closed billing circuit breaker, 5h/1d/7d API-key spending windows, promo codes, and affiliate rebates.
- **Built-in Self-Service Payment System** — Native support for EasyPay, Alipay, WeChat Pay, Stripe, and Airwallex with top-up bonus/discount tiers and subscription plans—no separate payment service required ([Payment Guide](docs/PAYMENT.md)).
- **Authentication & Security Governance** — Email verification, LinuxDo Connect, Generic OIDC, WeChat, and DingTalk SSO; WebAuthn / Passkey, TOTP 2FA (with step-up verification for sensitive actions), Turnstile / Alibaba / Tencent Captcha, Risk Control center, and admin audit logs.
- **Operations, Backup & Extensibility** — Real-time QPS/latency/error/switch-rate Ops dashboard with email alerts, S3-compatible automated DB backups and async image storage (AWS S3 / Cloudflare R2 / Aliyun OSS / MinIO), remote management MCP server ([MCP Guide](docs/mcp.md)), Ed25519-signed local OAuth transport plugins ([Plugin Guide](docs/PLUGIN_DEVELOPMENT.md)), and iframe admin extensions.

### Ecosystem & Tech Stack

Community projects that extend or integrate with Sub2API:

| Project | Description | Features |
|---------|-------------|----------|
| ~~[Sub2ApiPay](https://github.com/touwaeriol/sub2apipay)~~ | ~~Self-service payment system~~ | **Now Built-in** — Payment is natively integrated into the platform; see [Payment Configuration Guide](docs/PAYMENT.md) |
| [sub2api-mobile](https://github.com/ckken/sub2api-mobile) | Mobile admin console | Cross-platform app (iOS / Android / Web) for user management, account management, monitoring dashboard, and multi-backend switching; built with Expo + React Native |

| Component | Technology |
|-----------|------------|
| **Backend** | Go 1.27.5, Gin, Ent, Wire |
| **Frontend** | Vue 3.5+, TypeScript, Vite 5+, Pinia, TailwindCSS |
| **Database** | PostgreSQL 15+ (Docker default: `postgres:18-alpine`) |
| **Cache / Queue** | Redis 7+ (Docker default: `redis:8-alpine`) |
| **Proxy Runtime** | Xray Core `26.3.27` + sing-box `1.13.14` (bundled in official container images) |

---

## Deployment

### Method 1: Script Installation (Linux Binary)

One-click script that downloads pre-built binaries from this repository's GitHub Releases and registers a systemd service.

#### Prerequisites

- Linux server (`amd64` or `arm64`, Bash 4.0+ and root privileges)
- PostgreSQL 15+ (installed and running)
- Redis 7+ (installed and running)
- If using VMess / VLESS / Trojan / Shadowsocks / Hysteria2 / TUIC / WireGuard proxy nodes on a bare-metal host, install `xray` and/or `sing-box` in `PATH` (or configure `XRAY_BIN` and `SING_BOX_BIN` in the systemd unit environment)

#### Installation & Setup

```bash
curl -sSL https://raw.githubusercontent.com/SMOOONN/sub2api-xray/main/deploy/install.sh | sudo bash
```

The script detects your architecture, verifies `checksums.txt`, installs the binary to `/opt/sub2api`, creates a dedicated system user, and configures `sub2api.service`. Afterwards:

```bash
# 1. Start the service and enable auto-start on boot
sudo systemctl start sub2api
sudo systemctl enable sub2api

# 2. Open the Setup Wizard in your browser (database, Redis, and initial admin setup)
# http://YOUR_SERVER_IP:8080
```

#### Online Upgrade & Service Commands

Click **Check for Updates** in the top-left corner of the **Admin Dashboard** for one-click upgrades and rollbacks. Common systemd commands:

```bash
# Check status and follow live logs
sudo systemctl status sub2api
sudo journalctl -u sub2api -f

# Restart service
sudo systemctl restart sub2api

# Uninstall
curl -sSL https://raw.githubusercontent.com/SMOOONN/sub2api-xray/main/deploy/install.sh | sudo bash -s -- uninstall -y
```

---

### Method 2: Docker Compose (Recommended for Production)

Official container images bundle the frontend assets, version-matched PostgreSQL backup tools (`pg_dump`/`psql`), **Xray Core**, and **sing-box**, making Docker Compose the recommended production deployment method.

#### Prerequisites

- Docker 20.10+
- Docker Compose v2+

#### Quick Start (One-Click Preparation Script)

```bash
# Create deployment directory
mkdir -p sub2api-deploy && cd sub2api-deploy

# Download docker-compose.local.yml (saved as docker-compose.yml) and .env.example, and generate secure random secrets
curl -sSL https://raw.githubusercontent.com/SMOOONN/sub2api-xray/main/deploy/docker-deploy.sh | bash

# Start services and follow logs
docker compose up -d
docker compose logs -f sub2api
```

#### Manual Deployment

```bash
# 1. Clone the repository
git clone https://github.com/SMOOONN/sub2api-xray.git
cd sub2api-xray/deploy

# 2. Copy environment configuration and restrict permissions
cp .env.example .env
chmod 600 .env
nano .env
```

**Key settings in `.env`** (generate secrets via `openssl rand -hex 32`):

```bash
# PostgreSQL password (REQUIRED)
POSTGRES_PASSWORD=your_secure_password_here

# JWT Secret (RECOMMENDED - preserves user sessions across restarts)
JWT_SECRET=your_jwt_secret_here

# TOTP Encryption Key (RECOMMENDED - preserves 2FA secrets across restarts)
TOTP_ENCRYPTION_KEY=your_totp_key_here

# Optional: Initial admin account
# Leave empty to auto-generate a random login email and password printed to logs on first startup.
# Avoid guessable values such as admin@example.com.
ADMIN_EMAIL=
ADMIN_PASSWORD=

# Optional: Exposed host port
SERVER_PORT=8080
```

```bash
# 3. Create local data directories (for docker-compose.local.yml)
mkdir -p data postgres_data redis_data

# 4. Start all services (local-directory version recommended for easy backup and migration)
docker compose -f docker-compose.local.yml up -d

# Or use named volumes for a simple setup: docker compose up -d

# 5. Check status and retrieve auto-generated admin credentials
docker compose -f docker-compose.local.yml ps
docker compose -f docker-compose.local.yml logs sub2api | grep "Generated admin"
```

| Compose File | Data Storage | Backup & Migration | Best For |
|--------------|-------------|--------------------|----------|
| **`docker-compose.local.yml`** | Local bind-mounted directories (`./data`, etc.) | Easy (`tar` entire folder) | Production, frequent backups |
| **`docker-compose.yml`** | Docker named volumes | Requires Docker volume commands | Simple single-host testing |

#### Enabling Host Data Management (`datamanagementd`, Optional)

To enable the host-level **Data Management** module in the Admin Dashboard, deploy the companion `datamanagementd` daemon on the host:

- The main server probes `/tmp/sub2api-datamanagement.sock` and enables the feature only when the socket is reachable.
- For Docker deployments, bind-mount the host socket to `/tmp/sub2api-datamanagement.sock` inside the app container. See [`deploy/DATAMANAGEMENTD_CN.md`](deploy/DATAMANAGEMENTD_CN.md) for setup details.

#### Container Upgrade

Back up PostgreSQL, Redis, `data/`, and `.env` first. Select a published tag on [GitHub Releases](https://github.com/SMOOONN/sub2api-xray/releases), pin the application image to `ghcr.io/smooonn/sub2api-xray:<published-tag>` in your Compose file, and **replace only the application service** while keeping existing databases, ports, and volume mounts intact:

```bash
docker compose -f docker-compose.local.yml pull sub2api
docker compose -f docker-compose.local.yml up -d --no-deps sub2api
```

#### Server Migration (Local Directory Version)

Ensure the target server can pull the same published `ghcr.io/smooonn/sub2api-xray` tag (or transfer it via `docker save` / `docker load`, as the data archive does not include container images):

```bash
# On source server
docker compose -f docker-compose.local.yml down
cd ..
tar czf sub2api-complete.tar.gz sub2api-deploy/

# Transfer to target server and start
scp sub2api-complete.tar.gz user@new-server:/path/
# On target server:
tar xzf sub2api-complete.tar.gz
cd sub2api-deploy/
docker compose -f docker-compose.local.yml up -d
```

Common Compose commands: `docker compose -f docker-compose.local.yml restart` (restart), `docker compose -f docker-compose.local.yml logs -f` (follow all logs), and `docker compose -f docker-compose.local.yml down` (stop and remove containers).

---

### Method 3: Apple container (macOS)

Apple-silicon Macs running macOS 26 can run the full Sub2API Xray, PostgreSQL, and Redis stack natively with Apple `container` `1.1.0+` (defaults to `ghcr.io/smooonn/sub2api-xray`; if overriding `APPLE_CONTAINER_SUB2API_IMAGE`, select an `arm64`-compatible published tag):

```bash
git clone https://github.com/SMOOONN/sub2api-xray.git
cd sub2api-xray/deploy
./apple-container.sh init
./apple-container.sh up
./apple-container.sh status
```

This workflow targets local development and operator-managed environments without automatic host-reboot supervision; Docker Compose remains recommended for production. See [`deploy/APPLE_CONTAINER.md`](deploy/APPLE_CONTAINER.md) for lifecycle commands, persistence, and runtime limitations.

---

### Method 4: Build from Source & Advanced Configuration

#### Prerequisites

- Go `1.27.5+`
- Node.js `24+` and `pnpm@9.15.9`
- PostgreSQL `15+` and Redis `7+`

#### Build Steps

```bash
# 1. Clone the repository
git clone https://github.com/SMOOONN/sub2api-xray.git
cd sub2api-xray

# 2. Install pinned pnpm and build frontend (runs i18n checks and typecheck automatically)
npm install -g pnpm@9.15.9
cd frontend
pnpm install --frozen-lockfile
pnpm run build
# Output is written to ../backend/internal/web/dist/

# 3. Build backend binary with embedded frontend
cd ../backend
VERSION="$(./scripts/resolve-version.sh)"
go build -tags embed -ldflags="-X main.Version=${VERSION}" -o sub2api ./cmd/server
```

> **Note**: `-tags embed` is required to bundle the web UI into the binary. After modifying `backend/ent/schema` or Wire providers, regenerate code with `go generate ./ent` and `go generate ./cmd/server`. For hot-reload development, run `go run ./cmd/server` and `pnpm run dev` separately.

#### ⚠️ Creating the Initial Admin Account vs. `config.yaml`

For binary deployments, the initial admin account is **created exclusively via the web Setup Wizard on first run** (`default.admin_email` / `default.admin_password` in `config.yaml` are retained only for historical template compatibility and do not seed an admin user):

1. **Recommended**: Do **not** pre-create `config.yaml`. Run `./sub2api` directly and visit `http://localhost:8080` so the Setup Wizard configures PostgreSQL, Redis, and the admin account and writes `config.yaml` automatically.
2. **If `config.yaml` already exists**: First run skips the wizard and boots with an empty `users` table. Temporarily move `config.yaml` aside to trigger the wizard, then restore your custom settings:
   ```bash
   mv config.yaml config.yaml.bak
   ./sub2api        # Complete the wizard at http://localhost:8080, then stop with Ctrl+C
   mv config.yaml.bak config.yaml
   ./sub2api        # Restart in normal mode and log in with the newly created admin
   ```

**Core `config.yaml` structure** (see [`deploy/config.example.yaml`](deploy/config.example.yaml) for the complete reference):

```yaml
server:
  host: "0.0.0.0"
  port: 8080
  mode: "release"

database:
  host: "localhost"
  port: 5432
  user: "postgres"
  password: "your_password"
  dbname: "sub2api"

redis:
  host: "localhost"
  port: 6379
  username: ""
  password: ""

jwt:
  secret: "change-this-to-a-secure-random-string"
  expire_hour: 24

default:
  user_concurrency: 5
  user_balance: 0
  api_key_prefix: "sk-"
  rate_multiplier: 1.0
```

#### Security, Trust Boundaries & Defense-in-Depth

- **Edge Proxies & Trusted Client IPs**:
  - `security.trust_forwarded_ip_for_api_key_acl`: Controls legacy raw forwarded-header takeover (enabled by default on upgraded systems for compatibility). Disable it (`false`) in hardened production deployments to strictly enforce `server.trusted_proxies` containing only exact reverse-proxy CIDRs directly connected to Sub2API.
  - `security.forwarded_client_ip_headers` (or `SECURITY_FORWARDED_CLIENT_IP_HEADERS=True-Client-IP,X-CDN-Client-IP`): Configures up to 16 validated, canonicalized, de-duplicated CDN client-IP headers (hot-updatable in Admin Security Settings), evaluated before built-in headers only while legacy takeover is active. When takeover is enabled, firewall the origin to CDN/proxy IPs and ensure edge proxies overwrite all trusted client-IP headers. See [`deploy/EDGE_SECURITY.md`](deploy/EDGE_SECURITY.md).
- **URL Allowlist & HTTPS Enforcement**:
  - When `security.url_allowlist.enabled=false`, minimal validation is used and **`http://` URLs are allowed by default** for local development convenience (exposing plaintext credentials and MITM risk). For production, explicitly enforce HTTPS:
    ```yaml
    security:
      url_allowlist:
        enabled: false
        allow_insecure_http: false   # Or env SECURITY_URL_ALLOWLIST_ALLOW_INSECURE_HTTP=false
    ```
  - If disabling URL validation or response header filtering (`security.response_headers.enabled`), enforce network-layer egress allowlists, block private/loopback/link-local ranges, and require outbound TLS.
- **Gateway Defense-in-Depth**:
  - Configure `cors.allowed_origins`, `security.csp`, `turnstile.required`, and `billing.circuit_breaker` (fail-closed on billing errors).
  - `gateway.upstream_response_read_max_bytes` (default `8MB`) and `gateway.proxy_probe_response_read_max_bytes` (default `1MB`) cap non-streaming response memory; keep `gateway.gemini_debug_response_headers: false` outside short debugging sessions.
  - Built-in server-side rate limiters protect `/auth/register`, `/auth/login`, `/auth/login/2fa`, and `/auth/send-verify-code` (fail-closed if Redis fails), ideally paired with an upstream WAF/CDN.

#### OpenAI Responses WebSocket & Upstream HTTP/2 Strategy

- **Client WebSocket Ingress Safeguards** (`gateway.openai_ws`, independent of per-turn user/account concurrency slots):
  ```yaml
  gateway:
    openai_ws:
      # Total deadline (seconds) to receive and decompress the first client message; raise to 120-300 for slow/image-heavy links
      client_first_message_timeout_seconds: 30
      # Close client sockets idle between completed turns (seconds; 0 disables)
      ingress_inter_turn_idle_timeout_seconds: 300
      # Distributed per-API-key live ingress session cap coordinated via 60s Redis leases (0 disables)
      max_ingress_connections_per_api_key: 64
      # Enable the account-level WebSocket mode routing switch (e.g. for account-level http_bridge mode)
      mode_router_v2_enabled: true
  ```
- **Force Upstream HTTP/SSE**: When an egress network or proxy repeatedly drops upstream OpenAI Responses WebSockets, set `GATEWAY_OPENAI_WS_FORCE_HTTP=true` (YAML: `gateway.openai_ws.force_http: true`) in your persisted `.env` or `config.yaml` to route upstream Responses traffic over HTTP/SSE globally without requiring `mode_router_v2_enabled` or changing client-facing protocols.
- **Upstream HTTP/2 & Automatic Proxy Fallback**: `gateway.openai_http2.enabled` (`GATEWAY_OPENAI_HTTP2_ENABLED`) is enabled by default. With `allow_proxy_fallback_to_http1: true`, proxies over `http`, `https`, `socks5`, and `socks5h` (including Xray / sing-box local SOCKS5 endpoints) that trigger HTTP/2 handshake or stream-read protocol errors automatically downgrade to HTTP/1.1 for the fallback TTL. Set `GATEWAY_OPENAI_HTTP2_ENABLED=false` to force HTTP/1.1 globally.

#### Downstream HTTP/2 Cleartext (`h2c`) & HTTP/1.1 Fallback

The plaintext server port enables `h2c` by default (optimizing internal reverse-proxy multiplexing, e.g. Caddy `versions h2c h1`) while retaining full HTTP/1.1 fallback for WebSocket upgrades and legacy clients:

```bash
curl --http2-prior-knowledge -I http://localhost:8080/health
curl --http1.1 -I http://localhost:8080/health
```

---

## Run Modes & Gateway Configuration Guides

### Simple Mode

Simple Mode is tailored for individual developers or trusted internal teams who want streamlined gateway access without SaaS billing UI or balance/subscription deductions:

- **Enable**: Set `RUN_MODE=simple` (in `release` mode, `SIMPLE_MODE_CONFIRM=true` is also required to start).
- **Default Group Seeding**: `SIMPLE_MODE_AUTO_CREATE_DEFAULT_GROUPS` (YAML: `simple_mode.auto_create_default_groups`, default `true`) seeds default groups on startup; set `false` to manage groups manually without deleting existing groups.
- **Group-Scoped Isolation**: Set `SIMPLE_MODE_GROUP_ISOLATION=true` (YAML: `simple_mode.group_isolation: true`) to restrict group-bound API keys to their bound group and unbound keys to ungrouped accounts.
- **Optional API-Key Spending Windows**: Set `SIMPLE_MODE_KEY_RATE_LIMIT_ENABLED=true` (default `false`) to enforce per-key 5-hour, daily, and 7-day spending windows backed by PostgreSQL (a post-request soft cap; concurrent in-flight requests may slightly overshoot, historical usage is not backfilled, and balance/subscription debits remain bypassed).

### Nginx Reverse Proxy Note

When placing Nginx in front of Sub2API (or CRS) for Codex CLI traffic, enable underscore headers inside the `http` block; otherwise Nginx strips headers like `session_id` and breaks multi-account sticky session routing:

```nginx
underscores_in_headers on;
```

### Codex Fast/Flex Policy

`Settings -> Gateway -> OpenAI Fast/Flex Policy` governs the incoming request body's `service_tier` field (covering `priority`/`fast`, `ultrafast`, and `flex`; it does not alter the Codex client's local model catalog):

- `pass`: Preserves the client's `service_tier` (`fast` is normalized to upstream `priority`).
- `filter`: Strips `service_tier` and forwards at standard priority.
- `block`: Rejects matching Fast / Flex requests.
- `force_priority`: Forces matching requests to `priority` (billed at Priority/Fast rates). For upgrade safety, `all` matches only requests with an explicit tier; add a `service_tier=missing + force_priority` rule to upgrade omitted-tier OpenAI requests as well (non-OpenAI providers never inject a default tier).

Codex CLI displays `/fast` only when its active model catalog declares `additional_speed_tiers: ["fast"]`. Even when the UI toggle is hidden, clients can send Fast requests explicitly in `~/.codex/config.toml` and verify `service_tier = priority` in Sub2API usage logs:

```toml
service_tier = "fast"

[features]
fast_mode = true
```

### Remote Management MCP Server (OAuth)

Sub2API embeds a remote management MCP server over **Streamable HTTP + OAuth 2.1 Authorization Code / S256 PKCE**, disabled by default. It activates only when an explicit root-level HTTPS URL is configured (subpath deployments are unsupported and the URL is never inferred from request `Host` headers):

```bash
MCP_PUBLIC_URL=https://api.example.com/api/v1/mcp
```

Compatible MCP clients register dynamically and open a browser consent screen supporting **Personal / Admin scope** and **Read-only / Read-write** permissions (granting Admin Read-write always requires active TOTP and step-up verification)—no static management tokens needed. Users can review and revoke authorized MCP apps under **MCP Connection** (`/settings/mcp`). See [`docs/mcp.md`](docs/mcp.md).

---

## Provider & Model Guides

### OpenAI Image Models & Asynchronous Image Tasks

- **Supported Models & Routing**: Supports `gpt-image-2.6-flare`, `gpt-image-2.6-sunburst`, `gpt-image-2.5-flare`, `gpt-image-2.5-sunburst` (including `2026-09-08` snapshots), and `1.5` / `2` series on `/v1/images/generations` and `/v1/images/edits`. Preserves explicit `complexity` (`low` / `medium` / `high`, never injected when omitted), `quality`, custom dimensions, edit `markup`, GIF frame options, SVG options, and image usage breakdowns.
- **Native Endpoints & Fallback**: OAuth / Setup Token requests for `1.5`, `2`, `2.5`, and `2.6` use Codex-native Images endpoints; models prior to `2.6` fall back to Responses `image_generation` bridging on `404`/`405` (controlled by `SUB2API_IMAGES_MAIN_MODEL`, default `gpt-5.6-luna`), while `2.6` does not fall back to avoid dropping model-specific capabilities. Built-in fallback token/image rates are included; existing explicit group allowlists or account mappings must add new models manually.
- **Output Format Verification**: `output_format` and `output_compression` are forwarded, but upstreams may reject a format with `4xx` or return HTTP `200` with `png` bytes even when `jpeg` or `svg` was requested. Always inspect the returned `output_format` and actual image bytes before setting file extensions or MIME types—successful responses still incur charges, and automatic retries can double-bill.
- **Asynchronous Image Tasks (Avoiding CDN `524` Timeouts)**: When S3-compatible object storage is enabled (`image_storage.enabled: true` or **Database Backup → Async image object storage**), clients can submit long-running OpenAI / Grok image requests to `POST /v1/images/generations/async` or `POST /v1/images/edits/async` and poll `GET /v1/images/tasks/{task_id}` (default terminal TTL `image_task_result_ttl_seconds: 86400`). See [`docs/ASYNC_IMAGE_TASKS.md`](docs/ASYNC_IMAGE_TASKS.md).

### Grok / xAI Support

Sub2API supports both **Grok subscription accounts (xAI PKCE OAuth)** and **standard xAI API-key accounts** (platform `grok`):

- **Endpoints & Models**:
  - Responses: `/v1/responses`, `/responses`, and `/backend-api/codex/responses` (accepts Codex CLI Responses WebSocket ingress and bridges to xAI HTTP/SSE; OAuth defaults to `https://cli-chat-proxy.grok.com/v1`, API Key defaults to `https://api.x.ai/v1`).
  - Claude & Chat Compatibility: `/v1/messages` (translated to xAI Responses and returned as Anthropic Messages), `/v1/chat/completions`, and `/chat/completions`.
  - Text Models: `grok-4.5`, `grok-4.3`, `grok-build-0.1`, `grok-composer-2.5-fast`, `grok-4.20-0309-reasoning`, `grok-4.20-0309-non-reasoning`, `grok-4.20-multi-agent-0309`.
  - Media Endpoints & Models (requires group image-generation permission): `/v1/images/generations`, `/v1/images/edits`, `/v1/videos/generations`, `/v1/videos/edits`, `/v1/videos/extensions`, `/v1/videos/{request_id}` (plus unprefixed aliases), supporting `grok-imagine`, `grok-imagine-image-quality`, `grok-imagine-image`, `grok-imagine-image-2.0`, `grok-imagine-edit`, `grok-imagine-video`, and `grok-imagine-video-1.5` (legacy `image_url` references are normalized to `url`). TTS, transcription, and web scraping are out of scope.
- **Optional OAuth Environment Overrides & Admin Endpoints**: Public PKCE defaults can be overridden via `XAI_OAUTH_CLIENT_ID`, `XAI_OAUTH_SCOPE`, `XAI_OAUTH_REDIRECT_URI`, `XAI_OAUTH_AUTHORIZE_URL`, `XAI_OAUTH_TOKEN_URL`, `XAI_BASE_URL`, and `XAI_GROK_CLI_VERSION` (minimum floor `0.2.114`); Admin API endpoints are available at `/api/v1/admin/grok/oauth/{auth-url,exchange-code,refresh-token}` and `POST /api/v1/admin/grok/accounts/:id/refresh`.
- **Grok Build CLI Configuration**: Click **Use Key → Grok CLI** (or the **OpenCode** tab) on the API Keys page to generate configuration automatically, or save `~/.grok/config.toml` (Windows: `%USERPROFILE%\.grok\config.toml`), then verify with `grok inspect` and `grok -p "Reply with sub2api-ok" -m grok`:
  ```toml
  [models]
  default = "grok"
  web_search = "grok"

  [model."grok"]
  model = "grok-4.5"
  base_url = "https://your-sub2api.example.com/v1"
  name = "Grok 4.5"
  api_key = "sk-your-sub2api-key"
  api_backend = "responses"
  context_window = 1000000
  supports_backend_search = true
  ```
- **Quota & Media Eligibility**: Quota display passively records whitelisted xAI rate-limit headers without inventing totals; `401`/`403`/`429` trigger credential quarantine, entitlement handling, or `Retry-After` cooldowns. Media generation probes billing eligibility automatically (excluding explicit Free/forbidden OAuth accounts from new media tasks without affecting chat or video status lookups; returns HTTP `503` with `grok_media_no_eligible_account` if no eligible account remains; admins can set `extra.grok_media_eligible` to `true`, `false`, or `null`; empty HTTP `200` image responses fail over instead of counting as successes).

### TypeSafe / Jev & System One Protocol

Sub2API supports **TypeSafe** (`typesafe`, default upstream `https://api.typesafe.ai`) and **Ollama Cloud** (`ollama_cloud`) API-key accounts over the native, non-streaming System One endpoint `POST /v1/systemone`:

- **Models & Pricing**: TypeSafe public models come from `credentials.model_mapping` keys (defaulting to `jev-latest` when empty); Ollama Cloud exposes models declared via `model_mapping` keys or `extra.allowed_models` (e.g. `clef-2`). Built-in standard rates are `$0.042 / 1M input tokens` (`$0` output) for `jev-latest` / `jev-*` / `jev-preview`, and `$0.24 / 1M input tokens` (`$0` output) for `clef` / `clef-2` (overridable via base, group, or channel pricing; unpriced models are rejected with HTTP `400` before any upstream call).
- **Schema & Failover**: Requests and responses preserve the native System One JSON schema (TypeSafe OpenAPI / SDK v0.5.7, supporting `noul`, `choice`, and `score` questions) and return `404` on Chat Completions, Messages, or Responses endpoints. Upstream `401`/`402`/`403`/`429`/`529`/`5xx` and transport errors fail over per account error policy, while client request errors (`400`/`413`/`422`) return immediately without switching accounts.

```bash
curl https://your-sub2api.example.com/v1/systemone \
  -H 'Authorization: Bearer sk-your-sub2api-key' \
  -H 'Content-Type: application/json' \
  --data '{"model":"jev-latest","state":"Text to evaluate","questions":{"safety":{"type":"noul","instructions":"Evaluate whether the text is unsafe"}}}'
```

### Antigravity Support

Authorized [Antigravity](https://antigravity.so/) accounts expose dedicated endpoints for Claude (`/antigravity/v1/messages`) and Gemini (`/antigravity/v1beta/`):

```bash
# Claude Code configuration example
export ANTHROPIC_BASE_URL="http://localhost:8080/antigravity"
export ANTHROPIC_AUTH_TOKEN="sk-xxx"
```

Accounts also support optional **hybrid scheduling**, allowing general `/v1/messages` and `/v1beta/` endpoints to schedule Antigravity accounts.

> **⚠️ Warning**: Native Anthropic Claude and Antigravity Claude **cannot be mixed within the same conversation context**. Use separate groups to isolate them.

---

## Documentation Index

| Document | Description |
|----------|-------------|
| [`docs/PAYMENT.md`](docs/PAYMENT.md) / [`docs/PAYMENT_CN.md`](docs/PAYMENT_CN.md) | Built-in payment gateway configuration (EasyPay, Alipay, WeChat Pay, Stripe, Airwallex) |
| [`docs/COMPOSITE_GROUPS.md`](docs/COMPOSITE_GROUPS.md) | Composite Groups cross-provider model route registry and resolution rules |
| [`docs/ASYNC_IMAGE_TASKS.md`](docs/ASYNC_IMAGE_TASKS.md) | Asynchronous image tasks and S3-compatible object storage setup |
| [`docs/mcp.md`](docs/mcp.md) | Remote management MCP server (OAuth 2.1 + PKCE) deployment and tool catalog |
| [`docs/PLUGIN_DEVELOPMENT.md`](docs/PLUGIN_DEVELOPMENT.md) | Local OAuth outbound transport plugin development and signature verification |
| [`deploy/EDGE_SECURITY.md`](deploy/EDGE_SECURITY.md) | Reverse proxy, CDN/WAF trust boundaries, trusted proxy chains, and ingress memory limits |
| [`deploy/APPLE_CONTAINER.md`](deploy/APPLE_CONTAINER.md) | Native macOS 26 Apple `container` deployment and operations guide |
| [`deploy/DATAMANAGEMENTD_CN.md`](deploy/DATAMANAGEMENTD_CN.md) | Host `datamanagementd` daemon deployment and socket mounting guide |
| [`DEV_GUIDE.md`](DEV_GUIDE.md) | Architecture layers, development conventions, and debugging guide |
| [`docs/releases/`](docs/releases/) | Sub2API Xray formal release notes archive |

---

## Project Structure

```text
sub2api-xray/
├── backend/                  # Go backend service (Gin + Ent + Wire)
│   ├── cmd/server/           # Application entrypoint & VERSION file
│   ├── ent/                  # Ent ORM schemas & generated code
│   ├── internal/             # Core application packages
│   │   ├── config/           # Configuration loading & validation
│   │   ├── domain/           # Domain constants & core types
│   │   ├── gateway/          # Multi-protocol API gateway forwarding core
│   │   ├── handler/          # Admin, user & /api/v1/my/* HTTP handlers
│   │   ├── repository/       # PostgreSQL, Redis & upstream HTTP/proxy transports
│   │   ├── service/          # Scheduling, billing, private resources, Retry Filter & Xray/sing-box runtimes
│   │   └── web/              # Embedded frontend dist target
│   ├── migrations/           # Incremental PostgreSQL SQL migrations
│   └── resources/            # Built-in fallback model pricing & static assets
│
├── frontend/                 # Vue 3 + TypeScript + TailwindCSS frontend
│   └── src/
│       ├── api/              # Backend API clients
│       ├── components/       # Shared UI & domain components
│       ├── i18n/             # Localization bundles
│       ├── router/           # Vue Router & permission guards
│       ├── stores/           # Pinia state stores
│       └── views/            # Admin console, user console & "My Resource Pool" views
│
├── deploy/                   # Deployment & orchestration manifests
│   ├── docker-compose.local.yml # Local bind-mount Compose file (recommended)
│   ├── docker-compose.yml    # Named-volume Compose file
│   ├── docker-deploy.sh      # One-click Docker deployment preparation script
│   ├── apple-container.sh    # macOS Apple container lifecycle script
│   ├── install.sh            # Linux one-click binary installer & upgrader
│   ├── .env.example          # Container environment template
│   └── config.example.yaml   # Complete binary configuration template
│
├── docs/                     # Operator guides, compliance docs & release notes
├── tools/                    # Release helper & verification scripts
└── Dockerfile                # Multi-stage image build bundling frontend, Xray Core & sing-box
```

## Star History

<a href="https://star-history.dera.page/#SMOOONN/sub2api-xray&Date">
 <picture>
   <source media="(prefers-color-scheme: dark)" srcset="https://star-history.dera.page/svg?repos=SMOOONN/sub2api-xray&type=Date&theme=dark" />
   <source media="(prefers-color-scheme: light)" srcset="https://star-history.dera.page/svg?repos=SMOOONN/sub2api-xray&type=Date" />
   <img alt="Star History Chart" src="https://star-history.dera.page/svg?repos=SMOOONN/sub2api-xray&type=Date" />
 </picture>
</a>

---

## Community Acknowledgement

- [LINUX DO](https://linux.do/) - A new kind of ideal community.

## License

This project is licensed under the [GNU Lesser General Public License v3.0](LICENSE) (or later).

Copyright (c) 2026 Wesley Liddick

---

<div align="center">

**If you find this project useful, please give it a star!**

</div>
