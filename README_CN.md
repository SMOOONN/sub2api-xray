<div align="center">

<img src="assets/logo.svg" alt="Sub2API Xray Logo" width="128" />

# Sub2API Xray

Sub2API Xray 是 [Sub2API](https://github.com/Wei-Shaw/sub2api) 的持续维护增强分支。在完整保留官方 AI API 网关能力的基础上，新增**「我的资源池」用户私有资源工作台**、**Xray Core + sing-box 双内核代理运行时**、**代理订阅源同步与生命周期管理**，以及**规则化重试过滤器与实时重试监控**。

[![Go](https://img.shields.io/badge/Go-1.27.5-00ADD8.svg)](https://golang.org/)
[![Vue](https://img.shields.io/badge/Vue-3.5+-4FC08D.svg)](https://vuejs.org/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-15+-336791.svg)](https://www.postgresql.org/)
[![Redis](https://img.shields.io/badge/Redis-7+-DC382D.svg)](https://redis.io/)
[![Proxy Runtime](https://img.shields.io/badge/Xray%20%2B%20sing--box-Embedded-7B61FF.svg)](#双内核代理运行时与订阅源管理)
[![Docker](https://img.shields.io/badge/Docker-Ready-2496ED.svg)](https://www.docker.com/)

**面向 Sub2API 的用户私有资源池、双内核代理解析与智能重试增强版**

[English](README.md) | 中文 | [日本語](README_JA.md)

</div>

## 目录

- [项目定位](#项目定位)
- [当前版本](#当前版本)
- [与官方版本的主要差异](#与官方版本的主要差异)
  - [「我的资源池」与所有权隔离](#我的资源池与所有权隔离)
  - [双内核代理运行时与订阅源管理](#双内核代理运行时与订阅源管理)
  - [重试过滤器与重试监控](#重试过滤器与重试监控)
- [重要提醒](#important-notice)
- [项目概述与核心能力](#项目概述与核心能力)
  - [上游平台与协议支持矩阵](#上游平台与协议支持矩阵)
  - [核心网关功能](#核心网关功能)
  - [生态项目与技术栈](#生态项目与技术栈)
- [部署方式](#部署方式)
  - [方式一：脚本安装（Linux 二进制）](#方式一脚本安装linux-二进制)
  - [方式二：Docker Compose（生产推荐）](#方式二docker-compose生产推荐)
  - [方式三：Apple container（macOS）](#方式三apple-containermacos)
  - [方式四：源码编译与深度配置](#方式四源码编译与深度配置)
- [运行模式与网关专题配置](#运行模式与网关专题配置)
  - [简易模式（Simple Mode）](#简易模式simple-mode)
  - [Nginx 反向代理注意事项](#nginx-反向代理注意事项)
  - [Codex Fast/Flex 策略说明](#codex-fastflex-策略说明)
  - [远程管理 MCP 服务（OAuth）](#远程管理-mcp-服务oauth)
- [模型与平台专项说明](#模型与平台专项说明)
  - [OpenAI 图片模型与异步生图任务](#openai-图片模型与异步生图任务)
  - [Grok / xAI 使用说明](#grok--xai-使用说明)
  - [TypeSafe / Jev 与 System One 协议](#typesafe--jev-与-system-one-协议)
  - [Antigravity 使用说明](#antigravity-使用说明)
- [进阶文档索引](#进阶文档索引)
- [项目结构](#项目结构)
- [Star History](#star-history)
- [社区致谢与许可证](#社区致谢)

---

## 项目定位

本仓库由独立维护者持续维护，并非上游官方项目的发行渠道。上游更新会在代码合并、安全审计与容器验证后引入；Xray 定制发行版采用 `v<官方版本>-xray<修订号>` 版本命名规则，在线检测更新、一键安装脚本与容器镜像均固定从本仓库分发。

## 当前版本

当前正式发布版本为 **0.2.32-xray8**（基于官方 `v0.2.32`）：

- 同步进程级蓝绿平滑热重启、System One 协议解耦与扩展、Gemini Interactions、分组 8K 图片独立定价（同步覆盖用户私有分组）、复合分组选号错误规则自定义、可选服务端 `video_read` 视频读取桥接，以及 Claude Safeguard / OpenAI 内容安全审计治理。
- 明确上游内容安全拦截（`ClaudeSafeguard` / `OpenAICyberPolicy`）优先阻断并留证，其余上游错误保持重试过滤器显式规则优先；`main` 分支已进一步将 OpenAI HTTP/2 → HTTP/1.1 代理兼容自动回退扩展至 `SOCKS5`/`SOCKS5H`（覆盖内置 Xray / sing-box 本地 SOCKS5 节点与流式读取阶段）。
- Go 升级至 `1.27.5`、`golang.org/x/net` 升级至 `v0.64.0`，并完成前端依赖（`axios`、`es-toolkit`、`parse5`）安全加固。
- 安装脚本、在线升级与双架构容器镜像统一由 [SMOOONN/sub2api-xray](https://github.com/SMOOONN/sub2api-xray) 与 `ghcr.io/smooonn/sub2api-xray` 提供，历次版本说明见 [`docs/releases/`](docs/releases/)。

---

## 与官方版本的主要差异

| 领域 | Sub2API Xray 增强能力 |
|------|-----------------------|
| **我的资源池工作台** | 普通用户可在 `/my/*` 下私有管理专属分组、账号、代理、名额分发、自建兑换码、池子调用日志与上游错误诊断。 |
| **分组与账号同构体验** | 用户侧表单与管理端流程对齐，支持路由配置、额度、倍率、8K 图片定价、模型同步、自定义提示词测活、多文件拖放导入导出与批量操作。 |
| **双内核代理运行时** | 除标准 `HTTP`/`HTTPS`/`SOCKS5`/`SOCKS5H` 外，内置 **Xray Core** 与 **sing-box** 双运行时，按需拉起本地 SOCKS5 端点并支持全局/单用户实例限额与空闲回收。 |
| **订阅源生命周期管理** | 支持节点链接、Base64、Clash、sing-box 批量导入与订阅源定时/一键同步，展示订阅流量与到期信息；订阅移除节点或删除订阅源时自动清理节点并将绑定账号回退直连。 |
| **名额分发与自建兑换码** | 支持按有效注册邮箱精确或批量分发私有分组订阅名额（非本人身份自动脱敏），生成单次/可重复兑换码并按归属筛选导出；订阅用户可查看号池健康度并自助退订。 |
| **调用与脱敏错误诊断** | 用户可查看自有调用、私有号池调用统计及脱敏后的上游错误详情与尝试链路，敏感凭据与代理密钥全程抹除。 |
| **规则化重试过滤器** | 提供独立「过滤规则管理」与「重试监控」，支持按账号 → 请求分组 → 全局优先级绑定规则集，对状态码、关键词、错误码、模型、空请求及空流执行精细化同号重试、切号、终止或观察。 |
| **所有权与出站安全** | 所有私有资源按 `owner_user_id` 严格隔离；公开代理仅暴露安全元数据，用户私有上游探测与节点出站强制阻断私网/回环/链路本地地址以防范 SSRF。 |

### 「我的资源池」与所有权隔离

用户私有资源工作台由系统设置项 `enable_user_resources` 控制。**升级后的既有实例默认关闭**，需由管理员在后台确认后显式开启。开启后，普通用户侧栏会出现「我的资源池」，包含七个子模块：

1. **私有分组**：创建与维护个人专属订阅分组，字段与管理端分组兼容（倍率、并发、模型白名单、8K 图片定价等）。
2. **私有账号**：维护自有上游账号池（覆盖全部 14 类具体平台与 OAuth / Setup Token / API Key / AWS Bedrock / Vertex 服务账号等类型；复合分组仅限管理端），仅可绑定本人私有分组，并可选用本人私有代理或管理员公开代理；支持多文件拖放导入导出、模型列表同步、Grok 模型诊断与自定义提示词连通性测试。
3. **私有代理**：管理自有标准代理、协议节点与订阅源，支持单条添加、批量导入导出、连通性测试与批量质量检测。
4. **名额分发**：按精确活跃注册邮箱向其他用户分发私有分组套餐名额（单次批量上限 20 个，他人邮箱与用户名自动脱敏掩码），支持续期、重置额度、撤销与恢复；被分发用户可在「我的订阅」查看号池健康状态，并在号池不可用时自助退订。
5. **自建兑换码**：生成绑定自有私有分组的单次或可重复使用兑换码，支持查看兑换详情、批量编辑/过期/删除及 CSV 导出。
6. **池子调用日志**：按账号、API Key 与时间范围统计私有号池的请求数、输入/输出/缓存 Token、费用与首字延迟，支持导出 CSV。
7. **上游错误诊断**：查看私有账号与分组关联的上游报错阶段、状态码与尝试记录，不暴露任何上游密钥或节点认证凭据。

**安全边界**：全部用户侧资源接口统一收敛于 `/api/v1/my/*`，执行严格的跨租户（用户 A / 用户 B）读写隔离；管理员共享的公开代理不会向普通用户返回密码、UUID 或可还原的原始节点链接；所有用户私有账号探测、OAuth 换票及私有节点出站连接均经过 `ProtectUserOwnedUpstreamRequest` 与私网 CIDR 封锁校验。

### 双内核代理运行时与订阅源管理

管理端「IP管理」与用户端「我的资源池 → 私有代理」共享统一的代理解析、测活与订阅同步引擎：

- **标准代理（直连拨号）**：`http`、`https`、`socks5`、`socks5h`。
- **Xray Core 内核驱动**：`VMess`、`VLESS`（支持 Reality、XHTTP `downloadSettings`、WebSocket、gRPC、HTTPUpgrade、TCP、TLS）、`Trojan`（及自定义 Xray `outbound` JSON）。
- **sing-box 内核驱动**：`Shadowsocks`（含 SS-2022 与 SIP003 插件参数）、`Hysteria`、`Hysteria2`（`hy2`）、`TUIC`、`AnyTLS`、`Naive`、`WireGuard`。
- **导入与订阅同步**：支持单节点表单创建，以及节点 URI、Base64 订阅文本、Clash YAML、sing-box JSON 的批量导入与导出；订阅源支持定时刷新、一键同步全部、启停开关、机场剩余流量/到期时间解析，以及上游移除节点后的自动软删除与账号直连回退。
- **OpenAI 代理 HTTP/2 自动回退**：当上游走 `http`、`https`、`socks5` 或 `socks5h`（含 Xray / sing-box 生成的本地 SOCKS5 端口）在握手或流读取阶段遇到 HTTP/2 协议不兼容错误时，自动按代理粒度降级至 HTTP/1.1 并定期清理过期动态端口状态。

运行时通过按需启动受管子进程，在本地回环接口暴露临时 SOCKS5 端口供上游客户端调用，配置未变时自动复用进程，空闲超时自动回收。可通过环境变量调整配额：

| 环境变量 | 容器镜像默认值 | 二进制部署默认值 | 说明 |
|----------|---------------|-----------------|------|
| `XRAY_BIN` | `/usr/local/bin/xray` | 从 `PATH` 查找 `xray` | Xray Core 可执行文件路径 |
| `XRAY_WORK_DIR` | `/app/data/xray` | `<系统临时目录>/sub2api-xray` | Xray 运行时临时配置与日志目录 |
| `XRAY_MAX_INSTANCES` | `64` | `64` | 全局同时存活的 Xray 实例上限（最大 `1024`） |
| `XRAY_MAX_INSTANCES_PER_USER` | `16` | `16` | 单个普通用户同时存活的 Xray 实例上限（最大 `1024`） |
| `XRAY_RUNTIME_IDLE_TTL` | `15m` | `15m` | Xray 实例无流量空闲自动回收时间（设为 `0` 禁用空闲回收） |
| `SING_BOX_BIN` | `/usr/local/bin/sing-box` | 从 `PATH` 查找 `sing-box` | sing-box 可执行文件路径 |
| `SING_BOX_WORK_DIR` | `/app/data/sing-box` | `<系统临时目录>/sub2api-sing-box` | sing-box 运行时临时配置与日志目录 |
| `SING_BOX_MAX_INSTANCES` | `64` | `64` | 全局同时存活的 sing-box 实例上限（最大 `1024`） |
| `SING_BOX_MAX_INSTANCES_PER_USER` | `16` | `16` | 单个普通用户同时存活的 sing-box 实例上限（最大 `1024`） |
| `SING_BOX_RUNTIME_IDLE_TTL` | `15m` | `15m` | sing-box 实例无流量空闲自动回收时间（设为 `0` 禁用空闲回收） |

> **提示**：官方发布的 `ghcr.io/smooonn/sub2api-xray` 容器镜像已预装 **Xray Core (`26.3.27`)** 与 **sing-box (`1.13.14`)**，开箱即用；若采用宿主机脚本或源码二进制部署且需要使用上述节点协议，请在宿主机安装 `xray` / `sing-box` 并放入 `PATH`，或在 systemd 服务环境中指定 `XRAY_BIN` 与 `SING_BOX_BIN`。

### 重试过滤器与重试监控

重试过滤器默认关闭。管理员可在「系统设置」中开启后，通过侧栏「过滤规则管理」与「重试监控」对上游异常进行可观测的精细化治理（页面内置五步交互说明，可随时重开）：

- **规则集与生效优先级**：支持创建、复制、启停多套规则集，拖拽调整规则顺序，并绑定到具体账号、请求分组或设为全局默认。运行时按 **账号 → 请求分组 → 全局默认** 顺序查找第一份已启用的规则集执行（各级规则集不合并，规则集内从上到下命中首条规则即生效）。
- **多维匹配条件**（支持「任一配置维度命中」或「全部配置维度命中」）：
  - HTTP 状态码与区间（如 `429, 400-410, 500-529`）
  - 响应正文关键词、上游错误码与自定义错误码 JSON 路径（默认解析 `error.type`、`error.code`、`code`、`type`）
  - 请求模型名称（不区分大小写，支持精确匹配与末尾 `*` 通配，如 `gpt-5*`）
  - 空请求（零字节空白请求体或结构化空内容）与空响应（正常结束但无有效文本/工具/图片输出，或有效输出前异常断流、流内报错）
- **四种命中动作**：
  - **同账号重试**：覆盖同账号追加重试次数（`0–50`）与重试间隔（`0–60000` 毫秒）。
  - **切换账号**：立即切换其他可用账号继续请求，并抑制常规账号冷却惩罚。
  - **直接返回**：停止重试或换号，支持自定义返回给客户端的 HTTP 状态码与错误文案。
  - **仅观察**：在重试监控中记录规则命中事件，保持原有重试/切号判定不变。
- **生效边界与安全优先级**：
  - 适用于开启**池模式**的 API Key 与 Bedrock 账号（OAuth 账号不在生效范围内；未命中规则的错误保留原有池模式行为）。
  - 命中明确的上游内容安全风控拦截（`ClaudeSafeguard` 或 `OpenAICyberPolicy`）时，优先按官方安全审计策略阻断并留证，不进入重试或换号。
  - WebSocket 同账号重试仍需满足上游返回 `429` 且携带重试时间窗口的前置条件；一旦已向客户端流式写出有效内容，网关绝不透明重试拼接另一条回答。
- **实时重试监控**：精确到毫秒记录每次尝试的时间戳、命中规则集、执行动作与错误摘要，支持最近 15 分钟至 24 小时统计及按规则集、动作、账号、分组、请求 ID、模型名检索。

---

<a id="important-notice"></a>

## ⚠️ 重要提醒

使用本项目前，请务必仔细阅读以下内容：

- **🚨 服务条款风险**：使用本项目可能违反 Anthropic 等上游服务商的服务条款。请在使用前仔细阅读相关服务商的用户协议，由此产生的一切风险由用户自行承担。
- **⚖️ 合规使用**：请在符合您所在国家或地区法律法规的前提下使用本项目，严禁将其用于任何违法违规用途。
- **📖 免责声明**：本项目仅供技术学习与研究使用，作者不对因使用本项目导致的账户封禁、服务中断、数据丢失或其他任何直接或间接损失承担责任。
- **🚫 无商业授权**：本项目从未授权任何个人或组织基于本项目开展任何形式的商业化运营。任何以本项目名义或基于本项目从事的商业行为均与本项目及其开发者无关，由此产生的一切纠纷、损失和法律责任由行为主体自行承担。

---

## 项目概述与核心能力

Sub2API Xray 是一个企业与团队级 AI API 网关平台，用于统一托管、调度和分发多平台 AI 订阅账号与 API Key 配额。下游客户端使用平台签发的标准 API Key 即可无缝接入主流 AI 编程工具与 SDK，平台统一完成协议转换、智能选号、粘性会话、精细计费、故障切换与安全审计。

### 上游平台与协议支持矩阵

| 平台类别 | 支持平台 | 账号类型与接入协议 |
|----------|---------|-------------------|
| **Anthropic** | Claude 全系列（含 Claude 5.6 目录） | OAuth / Setup Token / API Key / AWS Bedrock（`bedrock`）；原生 `/v1/messages`、`/v1/messages/count_tokens`，支持 Claude Safeguard 安全审计与透传流首字前切号 |
| **OpenAI / Codex** | GPT、Codex、GPT Image 全系列（及 Azure OpenAI 等兼容上游） | OAuth / API Key；`/v1/responses`（HTTP/SSE 与 WebSocket 池化/桥接）、`/v1/chat/completions`、`/v1/images/*`、`/v1/embeddings`、`/v1/alpha/search`、可选 `/v1/files` 视频读取桥接 |
| **Google Gemini** | Gemini AI Studio / Code Assist / Vertex AI | OAuth（Code Assist / AI Studio 双模式）/ API Key / Vertex 服务账号（`service_account`）；原生 `/v1beta/`、`POST /v1beta/interactions`（Gemini Interactions）、显式上下文缓存计费 |
| **Antigravity** | Claude / Gemini 模型 | OAuth 授权；专用 `/antigravity/v1/messages` 与 `/antigravity/v1beta/` 端点，可选混合调度模式 |
| **xAI Grok** | Grok 文本与 Imagine 图像/视频模型 | PKCE OAuth 订阅账号 / xAI API Key；支持 `/v1/responses`、`/v1/messages`、`/v1/chat/completions` 及图像/视频生成端点 |
| **国产与编程聚合平台** | DeepSeek、Kimi (Moonshot)、智谱 GLM、MiniMax、OpenCode、Cline、Command Code、Ollama Cloud | 支持按量付费（PayG）、Coding / Token Plan 与 Ollama Cloud（滚动窗口 / 月度信用池）等模式，支持 Chat Completions / Anthropic / Responses / 自适应协议转发 |
| **System One 协议** | TypeSafe (`jev-*`)、Ollama Cloud (`clef-*` 等) | API Key；原生非流式 `POST /v1/systemone` 结构化评估协议（`noul` / `choice` / `score`） |
| **跨平台聚合路由** | 复合分组（Composite Groups）与渠道（Channels） | 按模型精确或前缀规则将单一 API Key 动态路由至不同具体平台，支持渠道级定价覆写、功能开关与选号错误规则自定义（[复合分组指南](docs/COMPOSITE_GROUPS.md)） |

### 核心网关功能

- **智能调度与高可用** — 负载感知打分、粘性会话（支持健康恶化自动逃逸与失败回滚）、账号与用户双级并发控制、连接池按「账号+代理」细粒度隔离、TLS 指纹模拟，以及不中断在途长流的**进程级蓝绿平滑热重启**。
- **精细化计费与配额** — 输入/输出/缓存读写/缓存存储/推理强度（Reasoning Effort）/图片分档（含 8K 独立定价）/视频多维计费，支持余额在途预留（In-flight Reservation）、计费异常熔断（Fail-closed）、API Key 多时间窗限额（5 小时 / 日 / 7 天）、优惠码与邀请返利体系。
- **内置自助支付系统** — 原生集成 EasyPay 易支付、支付宝官方、微信支付官方、Stripe 与 Airwallex，支持充值赠送/折扣阶梯与套餐购买，无需额外部署独立支付服务（[支付配置指南](docs/PAYMENT_CN.md)）。
- **多维认证与安全治理** — 支持邮箱验证、LinuxDo Connect、通用 OIDC、微信、钉钉 SSO 登录，支持 WebAuthn / Passkey 通行密钥、TOTP 双因素认证（敏感操作 Step-up 二次验证）、Turnstile / 阿里云 / 腾讯云人机验证、风控中心与管理员操作审计日志。
- **运维监控、备份与扩展** — 内置实时 QPS / 延迟 / 错误分布 / 切号率运维看板与邮件告警，支持 S3 兼容对象存储（AWS S3 / Cloudflare R2 / 阿里云 OSS / MinIO）数据库自动备份与异步生图存储、远程管理 MCP 服务（[MCP 文档](docs/mcp.md)）、Ed25519 签名本地传输插件（[插件开发指南](docs/PLUGIN_DEVELOPMENT.md)）及后台 iframe 外部系统嵌入。

### 生态项目与技术栈

围绕 Sub2API 的社区扩展与集成项目：

| 项目 | 说明 | 功能 |
|------|------|------|
| ~~[Sub2ApiPay](https://github.com/touwaeriol/sub2apipay)~~ | ~~自助支付系统~~ | **已内置** — 支付功能已原生集成到平台中，无需独立部署，详见 [支付配置指南](docs/PAYMENT_CN.md) |
| [sub2api-mobile](https://github.com/ckken/sub2api-mobile) | 移动端管理控制台 | 跨平台应用（iOS / Android / Web），支持用户管理、账号管理、监控看板与多后端切换，基于 Expo + React Native 构建 |

| 组件 | 技术选型 |
|------|---------|
| **后端** | Go 1.27.5, Gin, Ent, Wire |
| **前端** | Vue 3.5+, TypeScript, Vite 5+, Pinia, TailwindCSS |
| **数据库** | PostgreSQL 15+（容器部署默认 `postgres:18-alpine`） |
| **缓存 / 队列** | Redis 7+（容器部署默认 `redis:8-alpine`） |
| **代理运行时** | Xray Core `26.3.27` + sing-box `1.13.14`（官方容器镜像内置） |

---

## 部署方式

### 方式一：脚本安装（Linux 二进制）

一键安装脚本自动从本仓库 GitHub Releases 下载预编译二进制并完成 systemd 服务注册。

#### 前置条件

- Linux 服务器（`amd64` 或 `arm64`，需 Bash 4.0+ 与 Root 权限）
- PostgreSQL 15+（已安装并运行）
- Redis 7+（已安装并运行）
- 若需使用 VMess / VLESS / Trojan / Shadowsocks / Hysteria2 / TUIC / WireGuard 等协议节点，请在宿主机安装 `xray` 和/或 `sing-box`（放入 `PATH` 或在 systemd 服务环境变量中配置 `XRAY_BIN`、`SING_BOX_BIN`）

#### 安装与初始化

```bash
curl -sSL https://raw.githubusercontent.com/SMOOONN/sub2api-xray/main/deploy/install.sh | sudo bash
```

脚本会自动检测系统架构、校验 `checksums.txt`、将程序安装至 `/opt/sub2api`、创建系统用户并配置 `sub2api.service`。安装完成后：

```bash
# 1. 启动服务并设置开机自启
sudo systemctl start sub2api
sudo systemctl enable sub2api

# 2. 浏览器访问初始化设置向导（配置数据库、Redis 并创建初始管理员）
# http://你的服务器IP:8080
```

#### 在线升级与日常运维

可在 **管理后台** 左上角点击 **检测更新** 一键下载新版本、应用升级或执行版本回滚。常用运维命令：

```bash
# 查看运行状态与实时日志
sudo systemctl status sub2api
sudo journalctl -u sub2api -f

# 重启服务
sudo systemctl restart sub2api

# 卸载服务
curl -sSL https://raw.githubusercontent.com/SMOOONN/sub2api-xray/main/deploy/install.sh | sudo bash -s -- uninstall -y
```

---

### 方式二：Docker Compose（生产推荐）

容器镜像已完整内置前端静态资源、PostgreSQL 匹配版本备份工具（`pg_dump`/`psql`）、**Xray Core** 与 **sing-box** 双代理内核，推荐作为首选生产部署方案。

#### 前置条件

- Docker 20.10+
- Docker Compose v2+

#### 快速开始（一键脚本准备）

```bash
# 创建部署目录
mkdir -p sub2api-deploy && cd sub2api-deploy

# 下载 docker-compose.local.yml（保存为 docker-compose.yml）与 .env.example，并自动生成高强度随机密钥
curl -sSL https://raw.githubusercontent.com/SMOOONN/sub2api-xray/main/deploy/docker-deploy.sh | bash

# 启动服务并查看日志
docker compose up -d
docker compose logs -f sub2api
```

#### 手动部署

```bash
# 1. 克隆仓库
git clone https://github.com/SMOOONN/sub2api-xray.git
cd sub2api-xray/deploy

# 2. 创建环境变量配置并收紧文件权限
cp .env.example .env
chmod 600 .env
nano .env
```

**`.env` 关键配置项**（可使用 `openssl rand -hex 32` 生成各密钥）：

```bash
# PostgreSQL 数据库密码（必填）
POSTGRES_PASSWORD=your_secure_password_here

# JWT 签名密钥（强烈建议固定，避免容器重启后登录态失效）
JWT_SECRET=your_jwt_secret_here

# TOTP 加密密钥（强烈建议固定，避免容器重启后双因素认证失效）
TOTP_ENCRYPTION_KEY=your_totp_key_here

# 可选：初始管理员邮箱与密码
# 留空则首次启动时自动生成随机登录邮箱和密码并打印到日志（请勿使用 admin@example.com 等弱凭据）
ADMIN_EMAIL=
ADMIN_PASSWORD=

# 可选：对外监听端口
SERVER_PORT=8080
```

```bash
# 3. 创建本地持久化目录（用于 docker-compose.local.yml）
mkdir -p data postgres_data redis_data

# 4. 启动服务（推荐本地目录版，便于整目录备份与跨机迁移）
docker compose -f docker-compose.local.yml up -d

# 如使用命名卷简化部署，可执行：docker compose up -d

# 5. 查看运行状态与首次自动生成的管理员凭据
docker compose -f docker-compose.local.yml ps
docker compose -f docker-compose.local.yml logs sub2api | grep "Generated admin"
```

| 编排文件 | 数据存储方式 | 备份与迁移 | 适用场景 |
|----------|-------------|-----------|---------|
| **`docker-compose.local.yml`** | 当前目录绑定挂载（`./data` 等） | 极简（打包整个部署目录即可） | 生产环境、高频备份 |
| **`docker-compose.yml`** | Docker 命名卷（Named Volumes） | 需通过 Docker 卷命令导出 | 快速体验、单机简配 |

#### 启用宿主机数据管理守护进程（`datamanagementd`，可选）

如需启用管理后台的宿主机「数据管理」能力，需额外部署宿主机守护进程 `datamanagementd`：

- 主程序固定探测 Unix Socket：`/tmp/sub2api-datamanagement.sock`（仅当 Socket 可连通时功能才会开启）。
- Docker 场景需将宿主机该 Socket 挂载到应用容器相同路径。完整步骤见 [`deploy/DATAMANAGEMENTD_CN.md`](deploy/DATAMANAGEMENTD_CN.md)。

#### 容器升级

升级前请先备份 PostgreSQL、Redis、`data/` 应用目录与 `.env`。前往 [GitHub Releases](https://github.com/SMOOONN/sub2api-xray/releases) 查看实际已发布的版本号，将 Compose 文件中的应用镜像固定为 `ghcr.io/smooonn/sub2api-xray:<已发布标签>`，**仅拉取并替换应用容器**（保留原有数据库、Redis、端口和数据挂载）：

```bash
docker compose -f docker-compose.local.yml pull sub2api
docker compose -f docker-compose.local.yml up -d --no-deps sub2api
```

#### 跨服务器迁移（本地目录版）

迁移前请确保目标服务器可从 `ghcr.io/smooonn/sub2api-xray` 拉取同一已发布版本的应用镜像（或提前通过 `docker save` / `docker load` 离线导入，数据归档中不包含容器镜像）：

```bash
# 源服务器停服打包
docker compose -f docker-compose.local.yml down
cd ..
tar czf sub2api-complete.tar.gz sub2api-deploy/

# 传输至新服务器并恢复启动
scp sub2api-complete.tar.gz user@new-server:/path/
# 登录新服务器执行：
tar xzf sub2api-complete.tar.gz
cd sub2api-deploy/
docker compose -f docker-compose.local.yml up -d
```

常用容器运维命令：`docker compose -f docker-compose.local.yml restart`（重启）、`docker compose -f docker-compose.local.yml logs -f`（查看全部日志）、`docker compose -f docker-compose.local.yml down`（停止并移除容器）。

---

### 方式三：Apple container（macOS）

搭载 Apple 芯片并运行 macOS 26 的 Mac，可使用原生 Apple `container`（`1.1.0` 及以上）运行完整的 Sub2API Xray、PostgreSQL 与 Redis 栈（默认镜像源为 `ghcr.io/smooonn/sub2api-xray`，自定义 `APPLE_CONTAINER_SUB2API_IMAGE` 时请选择支持 `arm64` 的已发布标签）：

```bash
git clone https://github.com/SMOOONN/sub2api-xray.git
cd sub2api-xray/deploy
./apple-container.sh init
./apple-container.sh up
./apple-container.sh status
```

该方式面向本地开发与人工运维，不提供宿主机重启后的自动拉起监管；生产环境仍推荐使用 Docker Compose。生命周期命令、数据持久化与限制说明见 [`deploy/APPLE_CONTAINER.md`](deploy/APPLE_CONTAINER.md)。

---

### 方式四：源码编译与深度配置

#### 前置条件

- Go `1.27.5+`
- Node.js `24+` 与 `pnpm@9.15.9`
- PostgreSQL `15+`、Redis `7+`

#### 编译步骤

```bash
# 1. 克隆仓库
git clone https://github.com/SMOOONN/sub2api-xray.git
cd sub2api-xray

# 2. 安装固定版本 pnpm 并构建前端（构建前自动执行 i18n 完整性与类型检查）
npm install -g pnpm@9.15.9
cd frontend
pnpm install --frozen-lockfile
pnpm run build
# 构建产物自动输出至 ../backend/internal/web/dist/

# 3. 编译嵌入前端的后端二进制
cd ../backend
VERSION="$(./scripts/resolve-version.sh)"
go build -tags embed -ldflags="-X main.Version=${VERSION}" -o sub2api ./cmd/server
```

> **注意**：必须携带 `-tags embed` 才会将前端界面嵌入二进制文件；修改 `backend/ent/schema` 或依赖注入后，需先执行 `go generate ./ent` 与 `go generate ./cmd/server`。本地前后端热重载开发可分别运行 `go run ./cmd/server` 与 `pnpm run dev`。

#### ⚠️ 初始管理员创建与 `config.yaml` 顺序说明

二进制部署的初始管理员账号**只能通过首次启动时的网页 Setup 向导创建**（`config.yaml` 模板中的 `default.admin_email` / `default.admin_password` 仅为历史兼容保留，不会在二进制直接启动时创建管理员）：

1. **推荐做法**：编译后**不要**预先复制 `config.yaml`，直接运行 `./sub2api` 并访问 `http://localhost:8080`，通过向导完成数据库、Redis 与管理员创建，向导会自动生成 `config.yaml`。
2. **若已提前创建 `config.yaml`**：首次启动会跳过向导并因 `users` 表为空导致无法登录。请先临时移走文件以触发向导，完成后再恢复配置重启：
   ```bash
   mv config.yaml config.yaml.bak
   ./sub2api        # 访问 http://localhost:8080 完成向导初始化后 Ctrl+C 停服
   mv config.yaml.bak config.yaml
   ./sub2api        # 以自定义配置正常启动并登录刚创建的管理员账号
   ```

**`config.yaml` 核心结构示例**（完整配置项说明见 [`deploy/config.example.yaml`](deploy/config.example.yaml)）：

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

#### 安全、信任边界与防御纵深配置

- **边缘代理与真实客户端 IP**：
  - `security.trust_forwarded_ip_for_api_key_acl`：旧版原始转发头接管开关（升级兼容默认开启）；生产高安全模式建议设为 `false`，严格通过 `server.trusted_proxies` 仅信任直接连接 Sub2API 的反向代理精确 CIDR。
  - `security.forwarded_client_ip_headers`（或环境变量 `SECURITY_FORWARDED_CLIENT_IP_HEADERS=True-Client-IP,X-CDN-Client-IP`）：最多配置 16 个第三方 CDN 客户端 IP 头（自动校验、规范化与去重，支持后台热更新），仅在旧版接管开启时按顺序优先解析。开启接管时必须通过防火墙限制源站仅允许 CDN/代理访问并强制边缘覆盖转发头，详见 [`deploy/EDGE_SECURITY.md`](deploy/EDGE_SECURITY.md)。
- **URL 白名单与 HTTPS 约束**：
  - `security.url_allowlist.enabled=false` 时处于开发友好模式，**默认允许 `http://` 上游地址**（存在明文传输与中间人攻击风险，不适合生产环境）。生产环境若关闭主机白名单，请务必显式禁止明文 HTTP：
    ```yaml
    security:
      url_allowlist:
        enabled: false
        allow_insecure_http: false   # 或环境变量 SECURITY_URL_ALLOWLIST_ALLOW_INSECURE_HTTP=false
    ```
  - 关闭 URL 校验或响应头过滤（`security.response_headers.enabled`）时，建议在网络层配合出站域名/IP 白名单、私网/回环网段封锁与强制 TLS 出站。
- **网关防御纵深与其它安全开关**：
  - `cors.allowed_origins`、`security.csp`、`turnstile.required`、`billing.circuit_breaker`（计费故障时 fail-closed）。
  - `gateway.upstream_response_read_max_bytes`（默认 `8MB`）与 `gateway.proxy_probe_response_read_max_bytes`（默认 `1MB`）限制非流式响应内存占用；`gateway.gemini_debug_response_headers` 默认 `false`，仅排障时短时开启。
  - `/auth/register`、`/auth/login`、`/auth/login/2fa`、`/auth/send-verify-code` 内置服务端限流（Redis 故障时 fail-closed），建议与前置 WAF/CDN 双层配合。

#### OpenAI Responses WebSocket 与上游 HTTP/2 策略

- **客户端 WebSocket 接入保护**（`gateway.openai_ws`，独立于单轮对话结束后即释放的账号/用户并发槽位）：
  ```yaml
  gateway:
    openai_ws:
      # 完整读取并解压客户端首条消息的总时限（秒）；慢链路大图请求可调至 120-300
      client_first_message_timeout_seconds: 30
      # 两轮对话之间客户端连接空闲超时自动关闭（秒，0 禁用）
      ingress_inter_turn_idle_timeout_seconds: 300
      # 跨实例每 API Key 同时存活的客户端 WebSocket 会话上限（基于 Redis 60s 租约，0 禁用）
      max_ingress_connections_per_api_key: 64
      # 启用账号级 WebSocket 模式路由开关（如配置账号使用 http_bridge 接收客户端 WS 并转上游 HTTP）
      mode_router_v2_enabled: true
  ```
- **强制上游使用 HTTP/SSE**：当出口网络或代理导致上游 OpenAI Responses WebSocket 频繁断连重连时，可在持久化 `.env` 或 `config.yaml` 中设置 `GATEWAY_OPENAI_WS_FORCE_HTTP=true`（YAML：`gateway.openai_ws.force_http: true`），无需开启 `mode_router_v2_enabled` 即可全局将上游切至 HTTP/SSE（不影响客户端协议）。
- **上游 HTTP/2 与代理自动回退**：`gateway.openai_http2.enabled`（`GATEWAY_OPENAI_HTTP2_ENABLED`）默认开启；配合 `allow_proxy_fallback_to_http1: true`，当 `http`、`https`、`socks5`、`socks5h` 代理（含 Xray / sing-box 本地 SOCKS5 节点）出现 HTTP/2 握手或流读取协议错误时自动在 TTL 窗口内回退至 HTTP/1.1，也可直接设 `GATEWAY_OPENAI_HTTP2_ENABLED=false` 全局强制 HTTP/1.1。

#### 下游明文 HTTP/2（h2c）与 HTTP/1.1 回退

后端监听端口默认启用明文 `h2c`（优化反向代理到网关的内网多路复用），同时完整保留 HTTP/1.1 回退以兼容 WebSocket 升级与常规客户端（例如 Caddy 反代可配置 `versions h2c h1`）：

```bash
# 验证 h2c 与 HTTP/1.1 连通性
curl --http2-prior-knowledge -I http://localhost:8080/health
curl --http1.1 -I http://localhost:8080/health
```

---

## 运行模式与网关专题配置

### 简易模式（Simple Mode）

简易模式适合个人开发者或内部可信团队快速使用，隐藏充值/订单等 SaaS 界面并跳过余额与订阅扣费：

- **启用方式**：设置环境变量 `RUN_MODE=simple`（生产模式下须同时设置 `SIMPLE_MODE_CONFIRM=true` 才允许启动）。
- **默认分组补齐**：`SIMPLE_MODE_AUTO_CREATE_DEFAULT_GROUPS`（或 YAML `simple_mode.auto_create_default_groups`，默认 `true`）控制每次启动时是否自动补齐默认分组；设为 `false` 可完全自行管理分组，不会删除既有分组。
- **分组隔离调度**：设置 `SIMPLE_MODE_GROUP_ISOLATION=true`（或 YAML `simple_mode.group_isolation: true`）后，绑定分组的 API Key 仅在该分组内选号，未绑定分组的 Key 仅调度未分组账号。
- **可选密钥消费窗口**：设置 `SIMPLE_MODE_KEY_RATE_LIMIT_ENABLED=true`（默认 `false`）后，按每个 API Key 配置的 5 小时、1 天、7 天消费窗口执行数据库级记账软上限（在途并发请求可能以最终费用轻微超限，启用前的历史调用不回填；余额与订阅扣费仍保持跳过）。

### Nginx 反向代理注意事项

通过 Nginx 反向代理 Sub2API（或 CRS 服务）并搭配 Codex CLI 使用时，必须在 Nginx 配置的 `http` 块中开启下划线请求头透传，否则 `session_id` 等请求头会被默认丢弃，导致多账号粘性会话失效：

```nginx
underscores_in_headers on;
```

### Codex Fast/Flex 策略说明

管理后台 `系统设置 -> 网关服务 -> OpenAI Fast/Flex 策略` 用于治理请求体中的 `service_tier`（覆盖 `priority`/`fast`、`ultrafast` 与 `flex`，不会修改 Codex 客户端本地模型目录）：

- `pass`：保留客户端传入的 `service_tier`（`fast` 自动规范化为上游 `priority`）。
- `filter`：移除 `service_tier`，按普通标准优先级转发。
- `block`：直接拒绝匹配的 Fast / Flex 请求。
- `force_priority`：将匹配请求强制设为 `priority`（按 Priority/Fast 费率计费）。为保持升级兼容，`all` 仅匹配显式携带了 `service_tier` 的请求；如需对未携带该字段的 OpenAI 请求也强制提速，请额外添加 `service_tier=missing + force_priority` 规则（非 OpenAI 平台不注入缺省 tier）。

Codex CLI 的 `/fast` 界面入口取决于客户端模型目录是否声明 `additional_speed_tiers: ["fast"]`。即使 UI 未展示该入口，客户端仍可在 `~/.codex/config.toml` 中显式配置默认发送 Fast 请求，并通过平台使用记录核对最终 `service_tier` 是否为 `priority`：

```toml
service_tier = "fast"

[features]
fast_mode = true
```

### 远程管理 MCP 服务（OAuth）

平台内置符合 **Streamable HTTP + OAuth 2.1 授权码 / S256 PKCE** 标准的远程管理 MCP 服务，默认关闭。仅当显式配置站点根路径下的固定 HTTPS 公开地址后才会启用（不支持挂在子路径下，亦不会从请求 `Host` 自动推断）：

```bash
MCP_PUBLIC_URL=https://api.example.com/api/v1/mcp
```

启用后，支持远程 MCP OAuth 的客户端可直接填入该 URL，通过浏览器完成平台登录与权限确认（支持**个人范围 / 管理员范围**与**只读 / 读写**细分，授予管理员读写权限强制要求已开启 TOTP 并完成二次验证），无需保存静态管理令牌。用户可在侧栏「MCP 接入」（`/settings/mcp`）随时查看或一键撤销已授权应用。详见 [`docs/mcp.md`](docs/mcp.md)。

---

## 模型与平台专项说明

### OpenAI 图片模型与异步生图任务

- **支持模型与路由**：通过 `/v1/images/generations` 与 `/v1/images/edits` 支持 `gpt-image-2.6-flare`、`gpt-image-2.6-sunburst`、`gpt-image-2.5-flare`、`gpt-image-2.5-sunburst`（含 `2026-09-08` 快照）及 `1.5` / `2` 系列模型。保留显式 `complexity`（`low` / `medium` / `high`，省略时不注入）、`quality`、自定义尺寸、编辑 `markup`、GIF 帧参数、SVG 参数与图片 usage 明细。
- **原生端点与回退规则**：OAuth / Setup Token 的 `1.5`、`2`、`2.5`、`2.6` 图片请求优先走 Codex 原生 Images 端点；`2.6` 之前的模型在原生端点返回 `404`/`405` 时可回退至 Responses `image_generation` 工具桥接（默认文本主控模型为 `gpt-5.6-luna`，可通过 `SUB2API_IMAGES_MAIN_MODEL` 覆盖），`2.6` 不回退以避免丢失模型特性。内置官方回退费率，已有显式分组白名单或账号映射的实例需手动将新模型加入白名单。
- **输出格式核验提醒**：`output_format` 与 `output_compression` 会原样透传，但上游可能以 `4xx` 拒绝，或在请求 `jpeg`/`svg` 时仍返回 HTTP `200` 与实际 `png` 数据。客户端落盘或分发前请务必比对响应中的 `output_format` 并校验图片真实字节格式以设置扩展名和 MIME；已返回图片的成功响应仍会计费，盲目自动重试可能产生重复扣费。
- **异步生图任务（防 CDN `524` 超时）**：配置 S3 兼容对象存储（`image_storage.enabled: true` 或后台「数据库备份 → 异步生图对象存储」）后，长耗时 OpenAI / Grok 生图与编辑请求可提交至 `POST /v1/images/generations/async` 或 `POST /v1/images/edits/async`，并通过 `GET /v1/images/tasks/{task_id}` 轮询结果（默认结果保留 TTL `image_task_result_ttl_seconds: 86400`）。完整示例见 [`docs/ASYNC_IMAGE_TASKS.md`](docs/ASYNC_IMAGE_TASKS.md)。

### Grok / xAI 使用说明

平台同时支持 **Grok 订阅账号（xAI PKCE OAuth）** 与 **xAI 标准 API Key 账号**（平台标识 `grok`）：

- **支持端点与模型**：
  - Responses：`/v1/responses`、`/responses`、`/backend-api/codex/responses`（支持 Codex CLI 风格 WebSocket 接入并自动桥接至上游 xAI HTTP/SSE；OAuth 默认走 `https://cli-chat-proxy.grok.com/v1`，API Key 默认走 `https://api.x.ai/v1`）。
  - Claude / Chat 兼容：`/v1/messages`（自动转换为 xAI Responses 并返回 Anthropic Messages 格式）、`/v1/chat/completions` 与 `/chat/completions`。
  - 文本模型：`grok-4.5`、`grok-4.3`、`grok-build-0.1`、`grok-composer-2.5-fast`、`grok-4.20-0309-reasoning`、`grok-4.20-0309-non-reasoning`、`grok-4.20-multi-agent-0309`。
  - 多媒体端点与模型（需分组开启图片生成权限）：`/v1/images/generations`、`/v1/images/edits`、`/v1/videos/generations`、`/v1/videos/edits`、`/v1/videos/extensions`、`/v1/videos/{request_id}`（及对应无 `/v1` 前缀路径），支持 `grok-imagine`、`grok-imagine-image-quality`、`grok-imagine-image`、`grok-imagine-image-2.0`、`grok-imagine-edit`、`grok-imagine-video`、`grok-imagine-video-1.5`（JSON 请求中的旧版 `image_url` 会自动规范化为 `url`）。不涵盖 TTS、语音转写或网页爬虫。
- **OAuth 环境变量与管理接口（可选）**：内置公开 PKCE 客户端参数，可通过 `XAI_OAUTH_CLIENT_ID`、`XAI_OAUTH_SCOPE`、`XAI_OAUTH_REDIRECT_URI`、`XAI_OAUTH_AUTHORIZE_URL`、`XAI_OAUTH_TOKEN_URL`、`XAI_BASE_URL`、`XAI_GROK_CLI_VERSION`（最低版本基线 `0.2.114`）按需覆盖；管理 API 提供 `/api/v1/admin/grok/oauth/{auth-url,exchange-code,refresh-token}` 与 `POST /api/v1/admin/grok/accounts/:id/refresh`。
- **Grok Build CLI 接入配置**：在用户「API 密钥」页点击「使用密钥 → Grok CLI」（或 OpenCode 标签页）即可一键生成配置，也可手动保存至 `~/.grok/config.toml`（Windows 为 `%USERPROFILE%\.grok\config.toml`），随后通过 `grok inspect` 与 `grok -p "Reply with sub2api-ok" -m grok` 验证连通性：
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
- **配额与媒体资格探测**：配额被动采信上游白名单限流响应头，不虚构订阅总额；`401`/`403`/`429` 按凭据失效、权限不足与冷却窗口分级调度。图像/视频生成前会自动执行账单媒体资格探测（明确 Free 或无权限的 OAuth 账号仅隔离多媒体生成，不影响文本对话与已提交视频查询；无可用媒体资格账号时返回 HTTP `503` / `grok_media_no_eligible_account`；管理员可通过账号 `extra.grok_media_eligible` 设为 `true`/`false`/`null` 强制覆写或恢复自动探测；空图片 HTTP `200` 响应会自动触发切号而不计为成功）。

### TypeSafe / Jev 与 System One 协议

平台支持通过 **TypeSafe**（`typesafe`，默认上游 `https://api.typesafe.ai`）与 **Ollama Cloud**（`ollama_cloud`）API Key 账号调用原生非流式 System One 协议端点 `POST /v1/systemone`：

- **公开模型与计费**：TypeSafe 账号公开模型取自 `credentials.model_mapping` 的键（留空默认提供 `jev-latest`）；Ollama Cloud 账号通过 `model_mapping` 键或 `extra.allowed_models` 声明（如 `clef-2`）。内置标准兜底价：`jev-latest` / `jev-*` / `jev-preview` 为输入 `$0.042/百万 tokens`、输出免费；`clef` / `clef-2` 为输入 `$0.24/百万 tokens`、输出免费（支持基础价、分组价、渠道价覆盖；无有效定价的模型在发起上游请求前即返回 HTTP `400`）。
- **协议约束与容错**：请求与响应保持 System One 原生 JSON 结构（遵循 TypeSafe OpenAPI / SDK v0.5.7 规范，支持 `noul`、`choice`、`score` 三类评估问题），不兼容 Chat Completions / Messages / Responses（调用这些端点返回 `404`）。`401`/`402`/`403`/`429`/`529`/`5xx` 与传输错误按账号策略自动故障切换；客户端请求参数错误（`400`/`413`/`422`）直接返回且不切号。

```bash
curl https://your-sub2api.example.com/v1/systemone \
  -H 'Authorization: Bearer sk-your-sub2api-key' \
  -H 'Content-Type: application/json' \
  --data '{"model":"jev-latest","state":"待评估文本","questions":{"safety":{"type":"noul","instructions":"评估文本是否包含不安全内容"}}}'
```

### Antigravity 使用说明

授权接入 [Antigravity](https://antigravity.so/) 账户后，可通过专用端点调用 Claude（`/antigravity/v1/messages`）与 Gemini（`/antigravity/v1beta/`）模型：

```bash
# Claude Code 接入示例
export ANTHROPIC_BASE_URL="http://localhost:8080/antigravity"
export ANTHROPIC_AUTH_TOKEN="sk-xxx"
```

账户支持可选的**混合调度**开关，开启后通用端点 `/v1/messages` 与 `/v1beta/` 也会调度该账户。

> **⚠️ 注意**：Anthropic 原生 Claude 与 Antigravity Claude **不能在同一会话上下文中混用**，请通过分组做好路由隔离。

---

## 进阶文档索引

| 文档 | 内容说明 |
|------|---------|
| [`docs/PAYMENT_CN.md`](docs/PAYMENT_CN.md) / [`docs/PAYMENT.md`](docs/PAYMENT.md) | 内置支付系统（易支付、支付宝、微信支付、Stripe、Airwallex）配置指南 |
| [`docs/COMPOSITE_GROUPS.md`](docs/COMPOSITE_GROUPS.md) | 复合分组跨平台模型路由注册表与优先级指南 |
| [`docs/ASYNC_IMAGE_TASKS.md`](docs/ASYNC_IMAGE_TASKS.md) | 异步生图任务与 S3 兼容对象存储配置说明 |
| [`docs/mcp.md`](docs/mcp.md) | 平台远程管理 MCP 服务（OAuth 2.1 + PKCE）部署与工具目录 |
| [`docs/PLUGIN_DEVELOPMENT.md`](docs/PLUGIN_DEVELOPMENT.md) | 本地 OAuth 出站传输插件开发与签名校验规范 |
| [`deploy/EDGE_SECURITY.md`](deploy/EDGE_SECURITY.md) | 反向代理、CDN/WAF 信任边界、可信代理链与入站内存防护指南 |
| [`deploy/APPLE_CONTAINER.md`](deploy/APPLE_CONTAINER.md) | macOS 26 原生 Apple `container` 部署与运维手册 |
| [`deploy/DATAMANAGEMENTD_CN.md`](deploy/DATAMANAGEMENTD_CN.md) | 宿主机 `datamanagementd` 数据管理守护进程部署与挂载说明 |
| [`DEV_GUIDE.md`](DEV_GUIDE.md) | 项目架构分层、开发规范与调试指南 |
| [`docs/releases/`](docs/releases/) | Sub2API Xray 历次正式版本发布说明归档 |

---

## 项目结构

```text
sub2api-xray/
├── backend/                  # Go 后端服务（Gin + Ent + Wire）
│   ├── cmd/server/           # 服务主入口与 VERSION 版本文件
│   ├── ent/                  # Ent ORM 数据模型与生成代码
│   ├── internal/             # 核心业务模块
│   │   ├── config/           # 配置加载与校验
│   │   ├── domain/           # 领域常量与模型定义
│   │   ├── gateway/          # 多协议 API 网关转发核心
│   │   ├── handler/          # 管理端、用户端及 /api/v1/my/* HTTP 控制器
│   │   ├── repository/       # 数据库、Redis 与上游 HTTP/代理传输层
│   │   ├── service/          # 调度、计费、私有资源、重试过滤器及 Xray/sing-box 运行时
│   │   └── web/              # 前端静态产物嵌入目录
│   ├── migrations/           # PostgreSQL SQL 增量迁移脚本
│   └── resources/            # 内置模型兜底定价与静态资源
│
├── frontend/                 # Vue 3 + TypeScript + TailwindCSS 前端
│   └── src/
│       ├── api/              # 后端接口封装
│       ├── components/       # 通用与业务交互组件
│       ├── i18n/             # 多语言文案词条
│       ├── router/           # 路由与权限守卫
│       ├── stores/           # Pinia 状态管理
│       └── views/            # 管理后台、用户控制台与「我的资源池」页面
│
├── deploy/                   # 部署与运维编排文件
│   ├── docker-compose.local.yml # 本地目录挂载版 Compose（生产推荐）
│   ├── docker-compose.yml    # 命名卷版 Compose
│   ├── docker-deploy.sh      # Docker 一键部署准备脚本
│   ├── apple-container.sh    # macOS Apple container 编排脚本
│   ├── install.sh            # Linux 二进制一键安装与升级脚本
│   ├── .env.example          # 容器部署环境变量模板
│   └── config.example.yaml   # 二进制部署完整配置文件模板
│
├── docs/                     # 专题运维文档、合规文本与版本发布归档
├── tools/                    # 发布辅助与校验脚本
└── Dockerfile                # 内置前端、Xray Core 与 sing-box 的多阶段构建文件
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

## 社区致谢

- [LINUX DO](https://linux.do/) - 新的理想型社区。

## 许可证

本项目基于 [GNU 宽通用公共许可证 v3.0](LICENSE)（或更高版本）授权。

Copyright (c) 2026 Wesley Liddick

---

<div align="center">

**如果觉得有用，请给个 Star 支持一下！**

</div>
