<div align="center">

<img src="assets/logo.svg" alt="Sub2API Xray Logo" width="128" />

# Sub2API Xray

Sub2API Xray は [Sub2API](https://github.com/Wei-Shaw/sub2api) を継続的に保守・拡張するフォークです。公式の AI API ゲートウェイ機能を完全に維持しつつ、**「マイリソースプール」ユーザー専用リソースワークスペース**、**Xray Core + sing-box デュアルエンジンプロキシランタイム**、**プロキシサブスクリプション同期・ライフサイクル管理**、および**ルールベースのリトライフィルターとリアルタイムリトライ監視**を追加しています。

[![Go](https://img.shields.io/badge/Go-1.27.5-00ADD8.svg)](https://golang.org/)
[![Vue](https://img.shields.io/badge/Vue-3.5+-4FC08D.svg)](https://vuejs.org/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-15+-336791.svg)](https://www.postgresql.org/)
[![Redis](https://img.shields.io/badge/Redis-7+-DC382D.svg)](https://redis.io/)
[![Proxy Runtime](https://img.shields.io/badge/Xray%20%2B%20sing--box-Embedded-7B61FF.svg)](#デュアルエンジンプロキシランタイムとサブスクリプション管理)
[![Docker](https://img.shields.io/badge/Docker-Ready-2496ED.svg)](https://www.docker.com/)

**Sub2API 向けユーザー専用リソースプール・デュアルプロキシランタイム・スマートリトライ拡張版**

[English](README.md) | [中文](README_CN.md) | 日本語

</div>

## 目次

- [プロジェクトの位置付け](#プロジェクトの位置付け)
- [現在のバージョン](#現在のバージョン)
- [公式版との主な違い](#公式版との主な違い)
  - [「マイリソースプール」と所有権の分離](#マイリソースプールと所有権の分離)
  - [デュアルエンジンプロキシランタイムとサブスクリプション管理](#デュアルエンジンプロキシランタイムとサブスクリプション管理)
  - [リトライフィルターとリトライ監視](#リトライフィルターとリトライ監視)
- [重要なお知らせ](#important-notice)
- [概要とコア機能](#概要とコア機能)
  - [対応上流プラットフォーム・プロトコル一覧](#対応上流プラットフォームプロトコル一覧)
  - [コアゲートウェイ機能](#コアゲートウェイ機能)
  - [エコシステムと技術スタック](#エコシステムと技術スタック)
- [デプロイ](#デプロイ)
  - [方法1: スクリプトによるインストール（Linux バイナリ）](#方法1-スクリプトによるインストールlinux-バイナリ)
  - [方法2: Docker Compose（本番推奨）](#方法2-docker-compose本番推奨)
  - [方法3: Apple container（macOS）](#方法3-apple-containermacos)
  - [方法4: ソースからのビルドと詳細設定](#方法4-ソースからのビルドと詳細設定)
- [実行モードとゲートウェイ詳細設定](#実行モードとゲートウェイ詳細設定)
  - [シンプルモード（Simple Mode）](#シンプルモードsimple-mode)
  - [Nginx リバースプロキシに関する注意](#nginx-リバースプロキシに関する注意)
  - [Codex Fast/Flex ポリシー](#codex-fastflex-ポリシー)
  - [リモート管理 MCP サーバー（OAuth）](#リモート管理-mcp-サーバーoauth)
- [プロバイダー・モデル別ガイド](#プロバイダーモデル別ガイド)
  - [OpenAI 画像モデルと非同期画像生成タスク](#openai-画像モデルと非同期画像生成タスク)
  - [Grok / xAI サポート](#grok--xai-サポート)
  - [TypeSafe / Jev と System One プロトコル](#typesafe--jev-と-system-one-プロトコル)
  - [Antigravity サポート](#antigravity-サポート)
- [詳細ドキュメント一覧](#詳細ドキュメント一覧)
- [プロジェクト構成](#プロジェクト構成)
- [スター履歴](#スター履歴)
- [コミュニティへの謝辞とライセンス](#コミュニティへの謝辞)

---

## プロジェクトの位置付け

本リポジトリは独立したメンテナーによって保守されており、公式プロジェクトの配布チャネルではありません。公式の更新はコードレビュー・セキュリティ監査・コンテナ検証を経た上で取り込まれます。Xray 独自リリースは `v<公式バージョン>-xray<リビジョン>` 形式を採用し、オンライン更新確認・インストールスクリプト・コンテナイメージはすべて本リポジトリからのみ配信されます。

## 現在のバージョン

現在の正式リリースバージョンは **0.2.32-xray8**（公式 `v0.2.32` ベース）です：

- プロセスレベルのブルーグリーン無停止リロード、System One プロトコルの分離と拡張、Gemini Interactions、グループ別 8K 画像独立課金（ユーザーのプライベートグループにも同期対応）、コンポジットグループのアカウント選択エラールール設定、オプションのサーバー側 `video_read` ブリッジ、および Claude Safeguard / OpenAI コンテンツ安全監査ガバナンスを同期しました。
- 明示的な上流コンテンツ安全ブロック（`ClaudeSafeguard` / `OpenAICyberPolicy`）ではリトライや切り替えを行わず優先的に遮断・証跡記録し、それ以外の上流エラーではリトライフィルターの明示ルールを優先します。また `main` ブランチでは OpenAI HTTP/2 → HTTP/1.1 自動フォールバックを `SOCKS5`/`SOCKS5H`（内蔵 Xray / sing-box ローカル SOCKS5 ノードおよびストリーム読み取り時を含む）へ拡張しています。
- Go `1.27.5` および `golang.org/x/net v0.64.0` への更新に加え、フロントエンド依存パッケージ（`axios`、`es-toolkit`、`parse5`）のセキュリティ修正を適用しました。
- インストーラー、オンライン更新、マルチアーキテクチャイメージは [SMOOONN/sub2api-xray](https://github.com/SMOOONN/sub2api-xray) および `ghcr.io/smooonn/sub2api-xray` から提供されます（過去のリリースノートは [`docs/releases/`](docs/releases/) を参照）。

---

## 公式版との主な違い

| 領域 | Sub2API Xray の拡張機能 |
|------|-------------------------|
| **マイリソースプール** | 一般ユーザーは `/my/*` 配下で専用グループ、アカウント、プロキシ、枠配布、カスタム引換コード、プール呼び出しログ、上流エラー診断を非公開で管理できます。 |
| **管理者同等のグループ・アカウント操作** | ユーザー向けフォームは管理者ワークフローと統一され、ルーティング、クォータ、倍率、8K 画像価格、モデル同期、カスタムプロンプト疎通テスト、複数ファイルドラッグ＆ドロップ入出力、一括操作に対応します。 |
| **デュアルエンジンプロキシランタイム** | 標準 `HTTP`/`HTTPS`/`SOCKS5`/`SOCKS5H` に加え、**Xray Core** と **sing-box** の両ランタイムを内蔵し、オンデマンドのローカル SOCKS5 エンドポイント起動、全体/ユーザー別上限、アイドル回収を提供します。 |
| **サブスクリプション同期と自動整理** | ノード URI、Base64、Clash YAML、sing-box JSON の一括取込と定期/一括同期、通信量・有効期限表示に対応。上流で削除されたノードや削除済みサブスクリプションのノードを自動整理し、紐付くアカウントを直連へ戻します。 |
| **枠配布とカスタム引換コード** | 登録済み有効メールアドレス指定での枠配布（1 回最大 20 件、他ユーザーのメール・ユーザー名は自動マスク）や単回/複数回利用の引換コード発行に対応。購読者はプール健全性の確認と自己解約が可能です。 |
| **利用ログとマスク済み診断** | 自身の利用統計、プライベートアカウントプールのメトリクス、認証情報を完全マスクした上流エラー詳細・試行履歴を確認できます。 |
| **ルールベースのリトライフィルター** | 専用の「ルール管理」と「リトライ監視」を備え、アカウント → リクエストグループ → グローバルの優先順でステータスコード、キーワード、エラーコード、モデル、空ストリームに応じた同一アカウント再試行・切替・即時返却・観察を制御します。 |
| **所有権分離と出力先 SSRF 防御** | すべての非公開リソースを `owner_user_id` で厳格に分離。公開プロキシは安全なメタデータのみを返し、ユーザー所有アカウントの検証およびノード出力ではプライベート/ループバック CIDR を遮断して SSRF を防止します。 |

### 「マイリソースプール」と所有権の分離

ユーザー専用リソースワークスペースはシステム設定の `enable_user_resources` で制御されます。**アップグレード環境では既定で無効**となっており、管理者が明示的に有効化すると一般ユーザーのサイドバーに「マイリソースプール」が表示され、7 つのモジュールを利用できます：

1. **プライベートグループ**：管理者互換フィールド（倍率、同時実行数、モデル許可リスト、8K 画像価格など）を備えた専用サブスクリプショングループを作成・管理します。
2. **プライベートアカウント**：上流アカウントプール（全 14 種類の具体的な上流プラットフォームおよび OAuth / Setup Token / API キー / AWS Bedrock / Vertex サービスアカウント種別に対応。コンポジットグループは管理者専用）を管理し、自身のグループおよび自身のプロキシまたは公開プロキシに紐付けます。複数ファイルドラッグ＆ドロップ入出力、モデル同期、Grok モデル診断、カスタムプロンプトでの接続テストに対応します。
3. **プライベートプロキシ**：標準プロキシ、各種ノード、サブスクリプションソースの単体追加、一括インポート/エクスポート、接続テスト、一括品質チェックを行います。
4. **枠の配布**：有効な登録メールアドレスを指定してプライベートグループの枠を配布します（一括最大 20 件、本人以外のメールとユーザー名はマスク表示）。更新、使用量リセット、取消、復元に対応し、購読者は「マイサブスクリプション」からプールの健全性確認や利用不能時の解約を行えます。
5. **カスタム引換コード**：プライベートグループに紐付く単回/繰り返し利用可能な引換コードを発行し、引換履歴確認、一括編集/失効/削除、所有者フィルタリング、CSV エクスポートを行えます。
6. **プール呼び出しログ**：プライベートアカウントプールのリクエスト数、入出力/キャッシュトークン、コスト、初回トークン遅延を集計し、CSV エクスポートが可能です。
7. **上流エラー診断**：上流キーやプロキシ認証情報を一切露出させずに、プライベートアカウントやグループに関するエラー発生フェーズ、ステータスコード、試行詳細を確認できます。

**セキュリティ境界**：ユーザーリソース API はすべて `/api/v1/my/*` に集約され、テナント間（ユーザー A / ユーザー B）の厳格な分離を強制します。共有公開プロキシは一般ユーザーにパスワード、UUID、復元可能な生ノード URI を返しません。ユーザー所有アカウントの疎通確認、OAuth トークン交換、プライベートノード出力はすべて `ProtectUserOwnedUpstreamRequest` とプライベート CIDR ブロックを通過します。

### デュアルエンジンプロキシランタイムとサブスクリプション管理

管理画面の「IP 管理（Proxies）」とユーザー画面の「マイリソースプール → プライベートプロキシ」は共通のプロキシ解析・疎通検査・サブスクリプション同期エンジンを使用します：

- **標準プロキシ（直接ダイヤル）**：`http`、`https`、`socks5`、`socks5h`。
- **Xray Core エンジン**：`VMess`、`VLESS`（Reality、XHTTP `downloadSettings`、WebSocket、gRPC、HTTPUpgrade、TCP、TLS 対応）、`Trojan`（およびカスタム Xray `outbound` JSON）。
- **sing-box エンジン**：`Shadowsocks`（SS-2022 および SIP003 プラグイン対応）、`Hysteria`、`Hysteria2`（`hy2`）、`TUIC`、`AnyTLS`、`Naive`、`WireGuard`。
- **インポートとサブスクリプション同期**：単体フォーム作成のほか、ノード URI、Base64、Clash YAML、sing-box JSON の一括入出力に対応。サブスクリプションソースの定期同期・一括同期、有効/無効切替、通信量・期限表示、上流から削除されたノードの自動ソフト削除およびアカウントの直連フォールバックを備えます。
- **OpenAI プロキシ HTTP/2 自動フォールバック**：`http`、`https`、`socks5`、`socks5h`（Xray Core / sing-box が起動するローカル SOCKS5 ポートを含む）経由の OpenAI 通信でハンドシェイクまたはストリーム読み取り中に HTTP/2 互換性エラーが発生した場合、プロキシ単位で自動的に HTTP/1.1 へフォールバックし、期限切れの動的ポートエントリを自動整理します。

管理対象の子プロセスはオンデマンドで起動してローカルループバック上に一時 SOCKS5 ポートを公開し、設定フィンガープリントが同一の間は再利用され、アイドル時間経過後に自動回収されます：

| 環境変数 | コンテナ既定値 | バイナリ既定値 | 説明 |
|----------|---------------|---------------|------|
| `XRAY_BIN` | `/usr/local/bin/xray` | `PATH` から `xray` を検索 | Xray Core 実行ファイルのパス |
| `XRAY_WORK_DIR` | `/app/data/xray` | `<一時ディレクトリ>/sub2api-xray` | Xray 一時設定・ログ用作業ディレクトリ |
| `XRAY_MAX_INSTANCES` | `64` | `64` | 全体で同時稼働可能な Xray インスタンス上限（最大 `1024`） |
| `XRAY_MAX_INSTANCES_PER_USER` | `16` | `16` | ユーザーあたりの同時稼働 Xray インスタンス上限（最大 `1024`） |
| `XRAY_RUNTIME_IDLE_TTL` | `15m` | `15m` | 無通信状態の Xray インスタンスを自動回収するまでの時間（`0` で無効） |
| `SING_BOX_BIN` | `/usr/local/bin/sing-box` | `PATH` から `sing-box` を検索 | sing-box 実行ファイルのパス |
| `SING_BOX_WORK_DIR` | `/app/data/sing-box` | `<一時ディレクトリ>/sub2api-sing-box` | sing-box 一時設定・ログ用作業ディレクトリ |
| `SING_BOX_MAX_INSTANCES` | `64` | `64` | 全体で同時稼働可能な sing-box インスタンス上限（最大 `1024`） |
| `SING_BOX_MAX_INSTANCES_PER_USER` | `16` | `16` | ユーザーあたりの同時稼働 sing-box インスタンス上限（最大 `1024`） |
| `SING_BOX_RUNTIME_IDLE_TTL` | `15m` | `15m` | 無通信状態の sing-box インスタンスを自動回収するまでの時間（`0` で無効） |

> **ヒント**：公式配布の `ghcr.io/smooonn/sub2api-xray` コンテナイメージには **Xray Core (`26.3.27`)** と **sing-box (`1.13.14`)** が同梱されており追加設定不要で動作します。ホストへのスクリプト/バイナリデプロイでノードプロトコルを利用する場合は、ホストの `PATH` に `xray` / `sing-box` を配置するか、systemd サービスの環境変数で `XRAY_BIN` / `SING_BOX_BIN` を指定してください。

### リトライフィルターとリトライ監視

リトライフィルターは既定で無効です。「システム設定」で有効化すると、管理画面の「ルール管理」および「リトライ監視」（5 ステップの対話型ガイド内蔵）から上流エラーの分類と再試行ポリシーをきめ細かく制御できます：

- **ルールセットと優先順位**：ルールセットの作成・複製・有効/無効化・ドラッグ＆ドロップによる優先順変更に対応し、アカウント、リクエストグループ、またはグローバル既定に割り当てます。実行時は **アカウント → リクエストグループ → グローバル既定** の順で最初に有効なルールセットのみを適用します（階層間のマージは行わず、セット内で上から最初に一致した有効ルールを実行）。
- **多次元マッチ条件**（「設定したいずれかの条件に一致」または「すべての条件に一致」）：
  - HTTP ステータスコードおよび昇順レンジ（例：`429, 400-410, 500-529`）
  - レスポンス本文キーワード、上流エラーコード、カスタム JSON パス（未指定時は `error.type`、`error.code`、`code`、`type`）
  - リクエストモデル名（大文字小文字を区別しない完全一致または末尾 `*` ワイルドカード、例：`gpt-5*`）
  - 空リクエスト（0 バイト/空白ボディまたは構造的な空コンテンツ）および空レスポンス（有効なテキスト/ツール/画像出力なしで完了、または有効出力前の切断・ストリーム内エラー）
- **4 つのアクション**：
  - **同一アカウントで再試行**：追加再試行回数（`0–50`）と待機間隔（`0–60000` ミリ秒）を上書きして再試行します。
  - **アカウント切替**：通常のアカウントクールダウンペナルティを抑止しつつ別の利用可能なアカウントへ切り替えます。
  - **即時返却**：再試行や切替を停止し、任意のステータスコードとメッセージでクライアントへ即座にエラーを返します。
  - **観察のみ**：既存のリトライ判定を維持したまま、リトライ監視にルール一致イベントを記録します。
- **適用範囲と安全優先ルール**：
  - **プールモード**が有効な API キーアカウントおよび Bedrock アカウントに適用されます（OAuth アカウントは対象外。未一致エラーは既存のプールモード動作を維持）。
  - 明示的な上流コンテンツ安全ブロック（`ClaudeSafeguard` または `OpenAICyberPolicy`）に一致した場合は公式の安全監査ポリシーが優先され、再試行やアカウント切替を行わず即座に遮断・証跡記録します。
  - WebSocket の同一アカウント再試行には引き続き上流の HTTP `429` と再試行可能時間枠が必要です。クライアントへ有効な出力をストリーミング開始した後は、別回答を透過的に繋ぎ合わせる再試行は行いません。
- **リアルタイムリトライ監視**：試行ごとのミリ秒単位タイムスタンプ、一致ルールセット、実行アクション、エラー要約を記録し、直近 15 分〜24 時間の集計およびルールセット・アクション・アカウント・グループ・リクエスト ID・モデル名での検索が可能です。

---

<a id="important-notice"></a>

## ⚠️ 重要なお知らせ

本プロジェクトをご利用になる前に、以下の内容を必ずよくお読みください：

- **🚨 利用規約のリスク**：本プロジェクトの使用は、Anthropic をはじめとする上流プロバイダーの利用規約に違反する可能性があります。ご利用前に各プロバイダーのユーザー規約を必ずご確認ください。使用により生じるすべてのリスクはユーザーご自身が負うものとします。
- **⚖️ 法令遵守**：お住まいの国または地域の法令を遵守した上で本プロジェクトをご利用ください。いかなる違法な目的での使用も固く禁じます。
- **📖 免責事項**：本プロジェクトは技術的な学習および研究の目的でのみ提供されます。本プロジェクトの使用により生じたアカウントの停止、サービスの中断、データの損失、その他一切の直接的または間接的な損害について、作者は一切の責任を負いません。
- **🚫 商用利用の非許諾**：本プロジェクトの開発者は、いかなる個人または組織に対しても、本プロジェクトを利用したいかなる形態の商業運営も一切許諾していません。本プロジェクトの名義で、または本プロジェクトに基づいて行われる商業行為はすべて本プロジェクトおよびその開発者とは無関係であり、それにより生じる一切の紛争、損失、法的責任は行為者自身が負うものとします。

---

## 概要とコア機能

Sub2API Xray は、複数プロバイダーの AI サブスクリプションアカウントおよび API キーのクォータを一元管理・スケジューリング・配布するための AI API ゲートウェイプラットフォームです。クライアントは発行された標準 API キーを AI コーディングツールや SDK に設定するだけで利用でき、プロトコル変換、負荷認識スケジューリング、スティッキーセッション、精密課金、フェイルオーバー、セキュリティ監査をゲートウェイが処理します。

### 対応上流プラットフォーム・プロトコル一覧

| カテゴリ | 対応プロバイダー | アカウント種別・プロトコル |
|----------|-----------------|---------------------------|
| **Anthropic** | Claude 全シリーズ（Claude 5.6 カタログ含む） | OAuth / Setup Token / API キー / AWS Bedrock（`bedrock`）；ネイティブ `/v1/messages`・`/v1/messages/count_tokens`、Claude Safeguard 監査、初回トークン前のパススルー SSE 切替 |
| **OpenAI / Codex** | GPT、Codex、GPT Image 全シリーズ（および Azure OpenAI 等の互換上流） | OAuth / API キー；`/v1/responses`（HTTP/SSE および WebSocket プール/ブリッジ）、`/v1/chat/completions`、`/v1/images/*`、`/v1/embeddings`、`/v1/alpha/search`、オプションの `/v1/files` `video_read` ブリッジ |
| **Google Gemini** | Gemini AI Studio / Code Assist / Vertex AI | OAuth（Code Assist / AI Studio 両モード）/ API キー / Vertex サービスアカウント（`service_account`）；ネイティブ `/v1beta/`、`POST /v1beta/interactions`（Gemini Interactions）、明示的コンテキストキャッシュ課金 |
| **Antigravity** | Claude / Gemini モデル | OAuth 認証；専用 `/antigravity/v1/messages` および `/antigravity/v1beta/` エンドポイント、オプションのハイブリッドスケジューリング |
| **xAI Grok** | Grok テキストおよび Imagine 画像/動画モデル | PKCE OAuth サブスクリプション / xAI API キー；`/v1/responses`、`/v1/messages`、`/v1/chat/completions`、画像/動画生成エンドポイント |
| **リージョナル・コーディング集約基盤** | DeepSeek、Kimi (Moonshot)、Zhipu GLM、MiniMax、OpenCode、Cline、Command Code、Ollama Cloud | 従量課金（PayG）、Coding / Token Plan、Ollama Cloud（ローリング枠 / 月額クレジットプール）に対応し、Chat Completions / Anthropic / Responses / アダプティブ転送をサポート |
| **System One プロトコル** | TypeSafe (`jev-*`)、Ollama Cloud (`clef-*` 等) | API キー；ネイティブ非ストリーミング `POST /v1/systemone` 構造化評価プロトコル（`noul` / `choice` / `score`） |
| **マルチプロバイダールーティング** | コンポジットグループ & チャネル | 単一 API キーをモデル完全一致/プレフィックスルールで具体的なプロバイダーへ動的ルーティングし、チャネル別価格上書きや選択エラールールを設定可能（[コンポジットグループガイド](docs/COMPOSITE_GROUPS.md)） |

### コアゲートウェイ機能

- **スマートスケジューリングと高可用性** — 負荷スコアに基づく選択、スティッキーセッション（健全性悪化時の自動退避・失敗時ロールバック対応）、ユーザー/アカウント単位の同時実行制御、`account_proxy` 単位の接続プール分離、TLS フィンガープリント擬似、および進行中ストリームを切断しない**プロセスレベルのブルーグリーン無停止リロード**。
- **精密な課金とクォータ管理** — 入出力・キャッシュ読み書き・キャッシュ保管・推論強度（Reasoning Effort）・画像ティア（8K 独立価格含む）・動画の多次元課金に加え、Redis による進行中残高予約、課金障害時のフェイルクローズ遮断器、API キー別 5 時間/日次/7 日間利用枠、プロモコード、アフィリエイト還元機能を搭載。
- **内蔵セルフサービス決済システム** — EasyPay、Alipay、WeChat Pay、Stripe、Airwallex を標準統合し、チャージ特典/割引ティアやプラン購入に対応。別途決済サービスのデプロイは不要です（[決済設定ガイド](docs/PAYMENT.md)）。
- **多要素認証とセキュリティガバナンス** — メール認証、LinuxDo Connect、汎用 OIDC、WeChat、DingTalk SSO ログイン、WebAuthn / Passkey、TOTP 二要素認証（重要操作時の Step-up 再認証）、Turnstile / Alibaba / Tencent キャプチャ、リスク制御センター、管理者監査ログをサポート。
- **運用監視・バックアップ・拡張性** — リアルタイム QPS/レイテンシ/エラー分布/切替率を可視化する Ops ダッシュボードとメールアラート、S3 互換ストレージ（AWS S3 / Cloudflare R2 / Aliyun OSS / MinIO）への自動 DB バックアップおよび非同期画像保存、リモート管理 MCP サーバー（[MCP ガイド](docs/mcp.md)）、Ed25519 署名付きローカル OAuth トランスポートプラグイン（[プラグイン開発ガイド](docs/PLUGIN_DEVELOPMENT.md)）、管理画面への外部システム iframe 埋め込みに対応。

### エコシステムと技術スタック

Sub2API を拡張・連携するコミュニティプロジェクト：

| プロジェクト | 説明 | 機能 |
|-------------|------|------|
| ~~[Sub2ApiPay](https://github.com/touwaeriol/sub2apipay)~~ | ~~セルフサービス決済システム~~ | **内蔵済み** — 決済機能はプラットフォーム本体に統合されました。[決済設定ガイド](docs/PAYMENT.md)をご参照ください |
| [sub2api-mobile](https://github.com/ckken/sub2api-mobile) | モバイル管理コンソール | ユーザー管理、アカウント管理、監視ダッシュボード、マルチバックエンド切り替えに対応したクロスプラットフォームアプリ（iOS / Android / Web、Expo + React Native 製） |

| コンポーネント | 採用技術 |
|---------------|---------|
| **バックエンド** | Go 1.27.5, Gin, Ent, Wire |
| **フロントエンド** | Vue 3.5+, TypeScript, Vite 5+, Pinia, TailwindCSS |
| **データベース** | PostgreSQL 15+（コンテナ既定：`postgres:18-alpine`） |
| **キャッシュ / キュー** | Redis 7+（コンテナ既定：`redis:8-alpine`） |
| **プロキシランタイム** | Xray Core `26.3.27` + sing-box `1.13.14`（公式コンテナイメージに内蔵） |

---

## デプロイ

### 方法1: スクリプトによるインストール（Linux バイナリ）

本リポジトリの GitHub Releases からビルド済みバイナリを取得し、systemd サービスを自動構成するワンクリックスクリプトです。

#### 前提条件

- Linux サーバー（`amd64` または `arm64`、Bash 4.0+ および root 権限）
- PostgreSQL 15+（インストール済みかつ稼働中）
- Redis 7+（インストール済みかつ稼働中）
- ホスト上で VMess / VLESS / Trojan / Shadowsocks / Hysteria2 / TUIC / WireGuard などのノードプロトコルを利用する場合は、ホストの `PATH` に `xray` および/または `sing-box` をインストール（または systemd 環境変数 `XRAY_BIN`、`SING_BOX_BIN` を設定）してください

#### インストールと初期セットアップ

```bash
curl -sSL https://raw.githubusercontent.com/SMOOONN/sub2api-xray/main/deploy/install.sh | sudo bash
```

スクリプトはアーキテクチャの検出、`checksums.txt` の検証、`/opt/sub2api` への配置、専用システムユーザーと `sub2api.service` の作成を行います。完了後：

```bash
# 1. サービスの起動と自動起動の有効化
sudo systemctl start sub2api
sudo systemctl enable sub2api

# 2. ブラウザでセットアップウィザードを開く（DB・Redis・初期管理者の設定）
# http://YOUR_SERVER_IP:8080
```

#### オンラインアップグレードと基本コマンド

**管理ダッシュボード**左上の**アップデートを確認**ボタンからワンクリックで更新およびロールバックを実行できます。主な運用コマンド：

```bash
# ステータス確認とリアルタイムログ表示
sudo systemctl status sub2api
sudo journalctl -u sub2api -f

# サービス再起動
sudo systemctl restart sub2api

# アンインストール
curl -sSL https://raw.githubusercontent.com/SMOOONN/sub2api-xray/main/deploy/install.sh | sudo bash -s -- uninstall -y
```

---

### 方法2: Docker Compose（本番推奨）

公式コンテナイメージにはフロントエンド資産、バージョン整合済みの PostgreSQL バックアップツール（`pg_dump`/`psql`）、**Xray Core**、および **sing-box** がすべて同梱されており、本番環境での第一選択肢として推奨されます。

#### 前提条件

- Docker 20.10+
- Docker Compose v2+

#### クイックスタート（自動準備スクリプト）

```bash
# デプロイ用ディレクトリを作成
mkdir -p sub2api-deploy && cd sub2api-deploy

# docker-compose.local.yml（docker-compose.yml として保存）と .env.example を取得し、安全なランダムシークレットを自動生成
curl -sSL https://raw.githubusercontent.com/SMOOONN/sub2api-xray/main/deploy/docker-deploy.sh | bash

# サービスを起動してログを確認
docker compose up -d
docker compose logs -f sub2api
```

#### 手動デプロイ

```bash
# 1. リポジトリをクローン
git clone https://github.com/SMOOONN/sub2api-xray.git
cd sub2api-xray/deploy

# 2. 環境設定ファイルを作成しパーミッションを制限
cp .env.example .env
chmod 600 .env
nano .env
```

**`.env` の主要設定**（各シークレットは `openssl rand -hex 32` で生成可能）：

```bash
# PostgreSQL パスワード（必須）
POSTGRES_PASSWORD=your_secure_password_here

# JWT シークレット（推奨 - 再起動後もログインセッションを維持）
JWT_SECRET=your_jwt_secret_here

# TOTP 暗号化キー（推奨 - 再起動後も二要素認証設定を維持）
TOTP_ENCRYPTION_KEY=your_totp_key_here

# オプション: 初期管理者アカウント
# 空欄の場合、初回起動時にランダムなメールアドレスとパスワードが自動生成されログに出力されます。
# admin@example.com のような推測されやすい値は避けてください。
ADMIN_EMAIL=
ADMIN_PASSWORD=

# オプション: 公開ポート
SERVER_PORT=8080
```

```bash
# 3. ローカルデータディレクトリの作成（docker-compose.local.yml 用）
mkdir -p data postgres_data redis_data

# 4. 起動（バックアップ・移行が容易なローカルディレクトリ版を推奨）
docker compose -f docker-compose.local.yml up -d

# 名前付きボリューム版を使用する場合: docker compose up -d

# 5. 稼働確認と自動生成された管理者認証情報の確認
docker compose -f docker-compose.local.yml ps
docker compose -f docker-compose.local.yml logs sub2api | grep "Generated admin"
```

| Compose ファイル | データ保存先 | バックアップ・移行 | 推奨用途 |
|------------------|-------------|-------------------|----------|
| **`docker-compose.local.yml`** | ローカルバインドマウント（`./data` 等） | 容易（ディレクトリ丸ごと `tar`） | 本番運用、定期バックアップ |
| **`docker-compose.yml`** | Docker 名前付きボリューム | Docker ボリューム操作が必要 | 簡易検証・単一ホスト |

#### ホストデータ管理デーモン（`datamanagementd`、任意）の有効化

管理画面のホスト側「データ管理」機能を利用する場合は、ホスト上に `datamanagementd` を追加デプロイします：

- メインプロセスは `/tmp/sub2api-datamanagement.sock` を固定でプローブし、接続可能な場合のみ機能を有効化します。
- Docker 環境ではホスト側の同ソケットをコンテナ内の同一パスへマウントしてください。手順は [`deploy/DATAMANAGEMENTD_CN.md`](deploy/DATAMANAGEMENTD_CN.md) を参照してください。

#### コンテナのアップグレード

事前に PostgreSQL、Redis、`data/`、`.env` をバックアップしてください。[GitHub Releases](https://github.com/SMOOONN/sub2api-xray/releases) で公開済みタグを確認し、Compose ファイルのアプリイメージを `ghcr.io/smooonn/sub2api-xray:<公開済みタグ>` に設定した上で、既存の設定・ポート・データマウントを維持したまま**アプリサービスのみを更新**します：

```bash
docker compose -f docker-compose.local.yml pull sub2api
docker compose -f docker-compose.local.yml up -d --no-deps sub2api
```

#### サーバー間移行（ローカルディレクトリ版）

移行先サーバーで起動する前に、同じ公開済みバージョンの `ghcr.io/smooonn/sub2api-xray` イメージをプル（または `docker save` / `docker load` で転送）してください。データアーカイブにイメージは含まれません：

```bash
# 移行元サーバーで停止・アーカイブ
docker compose -f docker-compose.local.yml down
cd ..
tar czf sub2api-complete.tar.gz sub2api-deploy/

# 移行先サーバーへ転送して起動
scp sub2api-complete.tar.gz user@new-server:/path/
# 移行先サーバーにて:
tar xzf sub2api-complete.tar.gz
cd sub2api-deploy/
docker compose -f docker-compose.local.yml up -d
```

よく使う Compose コマンド：`docker compose -f docker-compose.local.yml restart`（再起動）、`docker compose -f docker-compose.local.yml logs -f`（全ログ表示）、`docker compose -f docker-compose.local.yml down`（コンテナ停止・削除）。

---

### 方法3: Apple container（macOS）

Apple シリコン搭載 Mac（macOS 26）では、Apple `container` `1.1.0` 以降を使用して Sub2API Xray、PostgreSQL、Redis スタックをネイティブ実行できます（既定イメージは `ghcr.io/smooonn/sub2api-xray`。`APPLE_CONTAINER_SUB2API_IMAGE` を指定する場合は `arm64` 対応の公開済みタグを選択してください）：

```bash
git clone https://github.com/SMOOONN/sub2api-xray.git
cd sub2api-xray/deploy
./apple-container.sh init
./apple-container.sh up
./apple-container.sh status
```

ローカル開発および手動運用向けの構成であり、ホスト再起動時の自動起動監視は行いません。本番環境では引き続き Docker Compose を推奨します。詳細は [`deploy/APPLE_CONTAINER.md`](deploy/APPLE_CONTAINER.md) を参照してください。

---

### 方法4: ソースからのビルドと詳細設定

#### 前提条件

- Go `1.27.5+`
- Node.js `24+` および `pnpm@9.15.9`
- PostgreSQL `15+`、Redis `7+`

#### ビルド手順

```bash
# 1. リポジトリをクローン
git clone https://github.com/SMOOONN/sub2api-xray.git
cd sub2api-xray

# 2. 固定バージョンの pnpm を導入しフロントエンドをビルド（i18n 検査と型チェックを自動実行）
npm install -g pnpm@9.15.9
cd frontend
pnpm install --frozen-lockfile
pnpm run build
# 出力先: ../backend/internal/web/dist/

# 3. フロントエンドを組み込んだバックエンドバイナリをビルド
cd ../backend
VERSION="$(./scripts/resolve-version.sh)"
go build -tags embed -ldflags="-X main.Version=${VERSION}" -o sub2api ./cmd/server
```

> **注意**：Web UI をバイナリに組み込むには `-tags embed` が必須です。`backend/ent/schema` や DI 定義を編集した場合は `go generate ./ent` と `go generate ./cmd/server` を実行してください。ホットリロード開発時は `go run ./cmd/server` と `pnpm run dev` を個別に起動します。

#### ⚠️ 初期管理者アカウント作成と `config.yaml` の順序

バイナリデプロイにおける初期管理者は**初回起動時の Web セットアップウィザード経由でのみ作成**されます（`config.yaml` テンプレート内の `default.admin_email` / `default.admin_password` は歴史的互換用のため管理者作成には使用されません）：

1. **推奨手順**：事前に `config.yaml` をコピーせず、`./sub2api` を直接起動して `http://localhost:8080` にアクセスし、ウィザードで DB・Redis・管理者を設定して `config.yaml` を自動生成させます。
2. **すでに `config.yaml` を作成した場合**：ウィザードがスキップされ空の `users` テーブルで起動してしまいます。一時的に退避してウィザードを完了させた後、設定を戻して再起動してください：
   ```bash
   mv config.yaml config.yaml.bak
   ./sub2api        # http://localhost:8080 でウィザード完了後、Ctrl+C で停止
   mv config.yaml.bak config.yaml
   ./sub2api        # 通常モードで再起動し、作成した管理者でログイン
   ```

**`config.yaml` 基本構成例**（全項目は [`deploy/config.example.yaml`](deploy/config.example.yaml) を参照）：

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

#### セキュリティ・信頼境界・多層防御設定

- **エッジプロキシと信頼済みクライアント IP**：
  - `security.trust_forwarded_ip_for_api_key_acl`：従来の生転送ヘッダー優先モード（アップグレード互換のため既定で有効）。高セキュリティな本番環境では `false` に設定し、Sub2API に直接接続するリバースプロキシの正確な CIDR のみを `server.trusted_proxies` で許可することを推奨します。
  - `security.forwarded_client_ip_headers`（または環境変数 `SECURITY_FORWARDED_CLIENT_IP_HEADERS=True-Client-IP,X-CDN-Client-IP`）：最大 16 個のサードパーティ CDN クライアント IP ヘッダーを検証・正規化・重複排除して設定可能（管理画面から無停止更新可）。従来モード有効時のみ組み込みヘッダーより先に評価されます。有効時はオリジンへの接続元を CDN/プロキシ IP にファイアウォール制限し、エッジ側で対象ヘッダーを必ず上書きしてください。詳細は [`deploy/EDGE_SECURITY.md`](deploy/EDGE_SECURITY.md) を参照してください。
- **URL 許可リストと HTTPS 強制**：
  - `security.url_allowlist.enabled=false` の場合、開発向けに最小限の検証のみを行い**既定で `http://` URL を許可**します（平文通信・中間者攻撃リスクあり）。本番環境でホスト許可リストを無効化する場合は、必ず明示的に HTTPS のみに制限してください：
    ```yaml
    security:
      url_allowlist:
        enabled: false
        allow_insecure_http: false   # または環境変数 SECURITY_URL_ALLOWLIST_ALLOW_INSECURE_HTTP=false
    ```
  - URL 検証やレスポンスヘッダーフィルタリング（`security.response_headers.enabled`）を無効化する場合は、ネットワーク層での出力先制限・プライベート/ループバック範囲遮断・TLS 強制を併用してください。
- **ゲートウェイ多層防御**：
  - `cors.allowed_origins`、`security.csp`、`turnstile.required`、`billing.circuit_breaker`（課金異常時のフェイルクローズ）を設定可能です。
  - `gateway.upstream_response_read_max_bytes`（既定 `8MB`）および `gateway.proxy_probe_response_read_max_bytes`（既定 `1MB`）で非ストリーミング応答のメモリ消費を制限します。`gateway.gemini_debug_response_headers` は既定 `false` とし、デバッグ時のみ一時的に有効化してください。
  - `/auth/register`、`/auth/login`、`/auth/login/2fa`、`/auth/send-verify-code` にはサーバー側レート制限（Redis 障害時はフェイルクローズ）が組み込まれており、前段の WAF/CDN との併用を推奨します。

#### OpenAI Responses WebSocket と上流 HTTP/2 戦略

- **クライアント WebSocket 接続保護**（`gateway.openai_ws`、ターン終了ごとに解放される同時実行枠とは独立して動作）：
  ```yaml
  gateway:
    openai_ws:
      # 初回クライアントメッセージの受信・展開完了までの総制限時間（秒）。低速回線や大容量画像では 120-300 に調整可
      client_first_message_timeout_seconds: 30
      # ターン完了間でアイドル状態のクライアント接続を閉じるまでの秒数（0 で無効）
      ingress_inter_turn_idle_timeout_seconds: 300
      # Redis の 60 秒リースで協調する API キー単位の同時接続上限（0 で無効）
      max_ingress_connections_per_api_key: 64
      # アカウント単位の WebSocket モードルーティングスイッチ（http_bridge 等の利用時に有効化）
      mode_router_v2_enabled: true
  ```
- **上流 HTTP/SSE の強制**：出口ネットワークやプロキシの相性で上流 OpenAI Responses WebSocket が頻繁に切断される場合は、永続化された `.env` または `config.yaml` で `GATEWAY_OPENAI_WS_FORCE_HTTP=true`（YAML：`gateway.openai_ws.force_http: true`）を設定すると、`mode_router_v2_enabled` 不要かつクライアント側プロトコルを維持したまま上流通信を HTTP/SSE に切り替えられます。
- **上流 HTTP/2 と自動プロキシフォールバック**：`gateway.openai_http2.enabled`（`GATEWAY_OPENAI_HTTP2_ENABLED`）は既定で有効です。`allow_proxy_fallback_to_http1: true` により、`http`、`https`、`socks5`、`socks5h`（Xray / sing-box ローカル SOCKS5 ノード含む）で HTTP/2 ハンドシェイクまたはストリーム読み取りエラーが発生すると TTL 期間中自動的に HTTP/1.1 へフォールバックします。全体で HTTP/1.1 を強制する場合は `GATEWAY_OPENAI_HTTP2_ENABLED=false` を設定してください。

#### 下流 HTTP/2 Cleartext（`h2c`）と HTTP/1.1 フォールバック

平文リスニングポートは既定で `h2c` をサポートし（Caddy `versions h2c h1` 等の内部リバースプロキシ多重化に有効）、WebSocket アップグレードや従来クライアント向けの HTTP/1.1 フォールバックも維持します：

```bash
curl --http2-prior-knowledge -I http://localhost:8080/health
curl --http1.1 -I http://localhost:8080/health
```

---

## 実行モードとゲートウェイ詳細設定

### シンプルモード（Simple Mode）

フル SaaS の決済画面や残高・サブスクリプション引き落としを省略し、個人開発者や社内チームが素早く利用するためのモードです：

- **有効化**：環境変数 `RUN_MODE=simple` を設定（本番 `release` モードでは起動確認のため `SIMPLE_MODE_CONFIRM=true` も必須）。
- **デフォルトグループ自動作成**：`SIMPLE_MODE_AUTO_CREATE_DEFAULT_GROUPS`（YAML：`simple_mode.auto_create_default_groups`、既定 `true`）で起動時のデフォルトグループ補完を制御します。`false` にすると手動管理となり、既存グループは削除されません。
- **グループ分離スケジューリング**：`SIMPLE_MODE_GROUP_ISOLATION=true`（YAML：`simple_mode.group_isolation: true`）を設定すると、グループ紐付き API キーはそのグループ内のみ、未紐付けキーは未分類アカウントのみを選択します。
- **オプションの API キー利用枠制限**：`SIMPLE_MODE_KEY_RATE_LIMIT_ENABLED=true`（既定 `false`）を設定すると、残高引き落としをスキップしたまま DB ベースで各 API キーの 5 時間・1 日・7 日間の消費枠制限（リクエスト完了後計上のソフトキャップ。並行リクエストによるわずかな超過の可能性あり、有効化前の過去分は遡及計算なし）を適用できます。

### Nginx リバースプロキシに関する注意

Sub2API（または CRS）の前段に Nginx を配置して Codex CLI を利用する場合、Nginx の `http` ブロックに以下を追加してください。未設定だと `session_id` などアンダースコアを含むヘッダーが破棄され、マルチアカウントのスティッキーセッションが機能しなくなります：

```nginx
underscores_in_headers on;
```

### Codex Fast/Flex ポリシー

管理画面の `システム設定 -> ゲートウェイ -> OpenAI Fast/Flex ポリシー` はリクエストボディ内の `service_tier`（`priority`/`fast`、`ultrafast`、`flex` を対象）を制御します（Codex クライアント側のモデルカタログ自体は書き換えません）：

- `pass`：クライアント指定の `service_tier` を維持（`fast` は上流向けの `priority` に正規化）。
- `filter`：`service_tier` を除去し通常優先度で転送。
- `block`：一致する Fast / Flex リクエストを拒否。
- `force_priority`：一致するリクエストを強制的に `priority` に設定（Priority/Fast 料金で課金）。アップグレード互換性のため `all` は明示指定された tier のみに一致します。`service_tier` 省略時の OpenAI リクエストも強制昇格させる場合は `service_tier=missing + force_priority` ルールを追加してください（OpenAI 以外のプロバイダーには注入されません）。

Codex CLI 上の `/fast` 表示はクライアント側モデルカタログの `additional_speed_tiers: ["fast"]` 宣言に依存します。UI に表示されない場合でも `~/.codex/config.toml` で明示指定でき、Sub2API の利用履歴から最終的な `service_tier` が `priority` になっているか確認できます：

```toml
service_tier = "fast"

[features]
fast_mode = true
```

### リモート管理 MCP サーバー（OAuth）

**Streamable HTTP + OAuth 2.1 認可コード / S256 PKCE** 準拠のリモート管理 MCP サーバーを内蔵しています（既定で無効）。サイトルート直下の固定 HTTPS 公開 URL を明示設定した場合のみ有効化されます（サブパス配置は非対応、リクエスト `Host` からの自動推測も行いません）：

```bash
MCP_PUBLIC_URL=https://api.example.com/api/v1/mcp
```

対応 MCP クライアントにこの URL を登録するとブラウザでログイン・同意画面が開き、**個人範囲 / 管理者範囲**および**読み取り専用 / 読み書き**権限を選択して認可できます（管理者読み書き権限の付与には TOTP 有効化と Step-up 認証が必須）。静的トークンの保存は不要で、サイドバーの「MCP 接続」（`/settings/mcp`）からいつでも確認・失効できます。詳細は [`docs/mcp.md`](docs/mcp.md) を参照してください。

---

## プロバイダー・モデル別ガイド

### OpenAI 画像モデルと非同期画像生成タスク

- **対応モデルとルーティング**：`/v1/images/generations` および `/v1/images/edits` で `gpt-image-2.6-flare`、`gpt-image-2.6-sunburst`、`gpt-image-2.5-flare`、`gpt-image-2.5-sunburst`（`2026-09-08` スナップショット含む）、および `1.5` / `2` シリーズに対応。明示指定された `complexity`（`low` / `medium` / `high`、省略時は非注入）、`quality`、カスタムサイズ、編集 `markup`、GIF フレーム設定、SVG パラメータ、画像 usage 内訳を透過転送します。
- **ネイティブエンドポイントとフォールバック**：OAuth / Setup Token の `1.5`、`2`、`2.5`、`2.6` 画像リクエストは Codex ネイティブ Images エンドポイントを使用し、`2.6` 未満のモデルは `404`/`405` 時に Responses の `image_generation` ツールブリッジ（主制御モデル既定 `gpt-5.6-luna`、`SUB2API_IMAGES_MAIN_MODEL` で変更可）へフォールバック可能です（`2.6` は機能欠落防止のためフォールバックしません）。フォールバック単価を内蔵しており、明示的なグループ許可リストやモデルマッピング運用時は新モデルを手動追加してください。
- **出力フォーマット検証の注意**：`output_format` と `output_compression` は転送されますが、上流が `4xx` で拒否する場合や、`jpeg`/`svg` を要求しても HTTP `200` で実際には `png` データを返す場合があります。保存・配信前に返却された `output_format` と実際の画像バイト形式を検証して拡張子と MIME を決定してください。画像が返却された成功応答は課金対象となるため、自動リトライは二重課金を招く恐れがあります。
- **非同期画像生成タスク（CDN `524` タイムアウト回避）**：S3 互換オブジェクトストレージ（`image_storage.enabled: true` または管理画面「データベースバックアップ → 非同期画像オブジェクトストレージ」）を有効化すると、長時間の OpenAI / Grok 画像生成・編集を `POST /v1/images/generations/async` または `POST /v1/images/edits/async` に投入し、`GET /v1/images/tasks/{task_id}` でポーリング取得できます（結果保持 TTL 既定 `image_task_result_ttl_seconds: 86400`）。詳細は [`docs/ASYNC_IMAGE_TASKS.md`](docs/ASYNC_IMAGE_TASKS.md) を参照してください。

### Grok / xAI サポート

**Grok サブスクリプションアカウント（xAI PKCE OAuth）**と**標準 xAI API キーアカウント**の両方をサポートします（プラットフォーム名 `grok`）：

- **対応エンドポイントとモデル**：
  - Responses：`/v1/responses`、`/responses`、`/backend-api/codex/responses`（Codex CLI 形式の WebSocket 接続を受け付け、上流 xAI HTTP/SSE へ自動ブリッジ。OAuth 既定上流は `https://cli-chat-proxy.grok.com/v1`、API キー既定上流は `https://api.x.ai/v1`）。
  - Claude / Chat 互換：`/v1/messages`（xAI Responses へ変換し Anthropic Messages 形式で返却）、`/v1/chat/completions`、`/chat/completions`。
  - テキストモデル：`grok-4.5`、`grok-4.3`、`grok-build-0.1`、`grok-composer-2.5-fast`、`grok-4.20-0309-reasoning`、`grok-4.20-0309-non-reasoning`、`grok-4.20-multi-agent-0309`。
  - メディアエンドポイント・モデル（グループの画像生成権限が必要）：`/v1/images/generations`、`/v1/images/edits`、`/v1/videos/generations`、`/v1/videos/edits`、`/v1/videos/extensions`、`/v1/videos/{request_id}`（および `/v1` なしエイリアス）にて、`grok-imagine`、`grok-imagine-image-quality`、`grok-imagine-image`、`grok-imagine-image-2.0`、`grok-imagine-edit`、`grok-imagine-video`、`grok-imagine-video-1.5` に対応（JSON 内の旧 `image_url` は自動的に `url` へ正規化）。TTS・音声文字起こし・Web スクレイピングは対象外です。
- **OAuth 環境変数オーバーライドと管理 API（任意）**：公開 PKCE 既定値は `XAI_OAUTH_CLIENT_ID`、`XAI_OAUTH_SCOPE`、`XAI_OAUTH_REDIRECT_URI`、`XAI_OAUTH_AUTHORIZE_URL`、`XAI_OAUTH_TOKEN_URL`、`XAI_BASE_URL`、`XAI_GROK_CLI_VERSION`（下限バージョン `0.2.114`）で上書き可能です。管理 API として `/api/v1/admin/grok/oauth/{auth-url,exchange-code,refresh-token}` および `POST /api/v1/admin/grok/accounts/:id/refresh` も提供されます。
- **Grok Build CLI 設定**：ユーザー API キー画面の「キーを使用 → Grok CLI」（または OpenCode タブ）から自動生成するか、`~/.grok/config.toml`（Windows：`%USERPROFILE%\.grok\config.toml`）に保存し、`grok inspect` および `grok -p "Reply with sub2api-ok" -m grok` で動作確認します：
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
- **クォータ表示とメディア適格性判定**：クォータは上流の許可済みレート制限ヘッダーを受動的に記録します。`401`/`403`/`429` は認証不備・権限エラー・クールダウンとして適切に分離処理されます。画像・動画生成では事前に課金適格性をプローブし、明示的な Free または権限なしの OAuth アカウントをメディア生成のみから除外します（チャットや送信済み動画のステータス照会には影響せず、適格アカウントがない場合は HTTP `503` / `grok_media_no_eligible_account` を返却。管理者は `extra.grok_media_eligible` を `true`/`false`/`null` に設定して上書き・自動復帰が可能。画像が空の HTTP `200` 応答は成功扱いせずフェイルオーバーします）。

### TypeSafe / Jev と System One プロトコル

**TypeSafe**（`typesafe`、既定上流 `https://api.typesafe.ai`）および **Ollama Cloud**（`ollama_cloud`）の API キーアカウントによるネイティブ非ストリーミング System One エンドポイント `POST /v1/systemone` をサポートします：

- **公開モデルと価格**：TypeSafe アカウントの公開モデルは `credentials.model_mapping` のキー（空の場合は `jev-latest`）、Ollama Cloud は `model_mapping` のキーまたは `extra.allowed_models`（例：`clef-2`）で宣言します。内蔵標準価格は `jev-latest` / `jev-*` / `jev-preview` が入力 `$0.042 / 100万トークン`（出力無料）、`clef` / `clef-2` が入力 `$0.24 / 100万トークン`（出力無料）で、ベース・グループ・チャネル価格での上書きに対応します（価格未定義モデルは上流呼び出し前に HTTP `400` で拒否）。
- **スキーマとフェイルオーバー**：リクエストとレスポンスは System One ネイティブ JSON 構造（TypeSafe OpenAPI / SDK v0.5.7 準拠、`noul`・`choice`・`score` 質問タイプ）を保持し、Chat Completions / Messages / Responses エンドポイントへの呼び出しは `404` を返します。上流の `401`/`402`/`403`/`429`/`529`/`5xx` および通信エラーはアカウントエラーポリシーに従ってフェイルオーバーし、クライアント側のリクエストエラー（`400`/`413`/`422`）はアカウントを切り替えず即座に返却します。

```bash
curl https://your-sub2api.example.com/v1/systemone \
  -H 'Authorization: Bearer sk-your-sub2api-key' \
  -H 'Content-Type: application/json' \
  --data '{"model":"jev-latest","state":"評価対象テキスト","questions":{"safety":{"type":"noul","instructions":"テキストに安全でない内容が含まれるか評価してください"}}}'
```

### Antigravity サポート

[Antigravity](https://antigravity.so/) アカウントを認証すると、Claude（`/antigravity/v1/messages`）および Gemini（`/antigravity/v1beta/`）向けの専用エンドポイントを利用できます：

```bash
# Claude Code 設定例
export ANTHROPIC_BASE_URL="http://localhost:8080/antigravity"
export ANTHROPIC_AUTH_TOKEN="sk-xxx"
```

オプションの**ハイブリッドスケジューリング**を有効にすると、汎用エンドポイント `/v1/messages` および `/v1beta/` からも Antigravity アカウントへルーティングされます。

> **⚠️ 警告**：Anthropic ネイティブ Claude と Antigravity Claude は**同一会話コンテキスト内で混在させることはできません**。グループを分けて適切に分離してください。

---

## 詳細ドキュメント一覧

| ドキュメント | 内容 |
|-------------|------|
| [`docs/PAYMENT.md`](docs/PAYMENT.md) / [`docs/PAYMENT_CN.md`](docs/PAYMENT_CN.md) | 内蔵決済システム（EasyPay、Alipay、WeChat Pay、Stripe、Airwallex）の設定ガイド |
| [`docs/COMPOSITE_GROUPS.md`](docs/COMPOSITE_GROUPS.md) | コンポジットグループのマルチプロバイダーモデルルーティング設定ガイド |
| [`docs/ASYNC_IMAGE_TASKS.md`](docs/ASYNC_IMAGE_TASKS.md) | 非同期画像生成タスクと S3 互換オブジェクトストレージ設定 |
| [`docs/mcp.md`](docs/mcp.md) | リモート管理 MCP サーバー（OAuth 2.1 + PKCE）のデプロイとツール一覧 |
| [`docs/PLUGIN_DEVELOPMENT.md`](docs/PLUGIN_DEVELOPMENT.md) | ローカル OAuth 出力トランスポートプラグインの開発・署名検証仕様 |
| [`deploy/EDGE_SECURITY.md`](deploy/EDGE_SECURITY.md) | リバースプロキシ、CDN/WAF 信頼境界、信頼済みプロキシチェーン、入力メモリ保護 |
| [`deploy/APPLE_CONTAINER.md`](deploy/APPLE_CONTAINER.md) | macOS 26 ネイティブ Apple `container` デプロイ・運用ガイド |
| [`deploy/DATAMANAGEMENTD_CN.md`](deploy/DATAMANAGEMENTD_CN.md) | ホスト `datamanagementd` デーモンのデプロイとソケットマウント手順 |
| [`DEV_GUIDE.md`](DEV_GUIDE.md) | アーキテクチャ構成、開発規約、デバッグガイド |
| [`docs/releases/`](docs/releases/) | Sub2API Xray 正式リリースノートアーカイブ |

---

## プロジェクト構成

```text
sub2api-xray/
├── backend/                  # Go バックエンドサービス（Gin + Ent + Wire）
│   ├── cmd/server/           # アプリケーションエントリポイント & VERSION ファイル
│   ├── ent/                  # Ent ORM スキーマ & 生成コード
│   ├── internal/             # コアモジュール
│   │   ├── config/           # 設定読み込み・バリデーション
│   │   ├── domain/           # ドメイン定数・モデル定義
│   │   ├── gateway/          # マルチプロトコル API ゲートウェイ転送コア
│   │   ├── handler/          # 管理者・ユーザー・/api/v1/my/* HTTP ハンドラー
│   │   ├── repository/       # PostgreSQL、Redis、上流 HTTP/プロキシ通信層
│   │   ├── service/          # スケジューリング、課金、専用リソース、リトライフィルター、Xray/sing-box ランタイム
│   │   └── web/              # フロントエンドビルド成果物の埋め込み先
│   ├── migrations/           # PostgreSQL SQL 増分マイグレーション
│   └── resources/            # 内蔵フォールバック価格データ & 静的リソース
│
├── frontend/                 # Vue 3 + TypeScript + TailwindCSS フロントエンド
│   └── src/
│       ├── api/              # バックエンド API クライアント
│       ├── components/       # 共通・業務 UI コンポーネント
│       ├── i18n/             # 多言語リソース
│       ├── router/           # ルーティング & 権限ガード
│       ├── stores/           # Pinia 状態管理
│       └── views/            # 管理画面、ユーザーコンソール、「マイリソースプール」画面
│
├── deploy/                   # デプロイ・オーケストレーションファイル
│   ├── docker-compose.local.yml # ローカルディレクトリマウント版 Compose（本番推奨）
│   ├── docker-compose.yml    # 名前付きボリューム版 Compose
│   ├── docker-deploy.sh      # Docker ワンクリック準備スクリプト
│   ├── apple-container.sh    # macOS Apple container 管理スクリプト
│   ├── install.sh            # Linux ワンクリックバイナリインストーラー
│   ├── .env.example          # コンテナ環境変数テンプレート
│   └── config.example.yaml   # バイナリデプロイ用フル設定テンプレート
│
├── docs/                     # 運用ガイド、法務ドキュメント、リリースノート
├── tools/                    # リリース補助・検証スクリプト
└── Dockerfile                # フロントエンド、Xray Core、sing-box を統合するマルチステージビルド定義
```

## スター履歴

<a href="https://star-history.dera.page/#SMOOONN/sub2api-xray&Date">
 <picture>
   <source media="(prefers-color-scheme: dark)" srcset="https://star-history.dera.page/svg?repos=SMOOONN/sub2api-xray&type=Date&theme=dark" />
   <source media="(prefers-color-scheme: light)" srcset="https://star-history.dera.page/svg?repos=SMOOONN/sub2api-xray&type=Date" />
   <img alt="Star History Chart" src="https://star-history.dera.page/svg?repos=SMOOONN/sub2api-xray&type=Date" />
 </picture>
</a>

---

## コミュニティへの謝辞

- [LINUX DO](https://linux.do/) - 新しい理想的なコミュニティ。

## ライセンス

本プロジェクトは [GNU Lesser General Public License v3.0](LICENSE)（またはそれ以降のバージョン）の下でライセンスされています。

Copyright (c) 2026 Wesley Liddick

---

<div align="center">

**このプロジェクトが役に立ったら、ぜひスターをお願いします！**

</div>
