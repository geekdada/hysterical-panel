# AGENTS.md — hysterical-panel

面向 AI 协作者的项目概要与开发注意事项。动手前先读完本文件。

> `CLAUDE.md` 是指向本文件的符号链接——两者是同一份内容，编辑 `AGENTS.md` 即可。

## 这是什么

一个**轻量级 Hysteria 2 管理面板**，分前后端两部分：

- `./backend` — Go + **PocketBase（framework 方式）** 后端。所有业务逻辑、采集、鉴权都在这里。
- `./frontend` — **TanStack Start (React 19) + HeroUI v3** 前端，通过后端 OpenAPI 生成的类型化 client 调用 `/api/panel/*`。

后端职责边界（务必遵守，不要擅自扩张）：

- 保存 Hysteria 节点的**接口信息**（API 地址 + secret），不部署节点、不管理服务器。
- 自主轮询采集各节点流量与最新在线设备数，做用户级 / 节点级聚合 + admin 全局看板。
- 用户管理（分页/排序/筛选列表）+ 实时诊断面板。
- 作为 Hysteria 2 / anytls 节点的 `auth.type: http` 回调端点，按 `auth_string`（anytls 按其 hash）鉴权客户端连接。
- 面板登录支持密码 + passkey（WebAuthn）+ PocketBase 邮箱验证码 OTP（免密码，非 MFA）+ PocketBase OAuth2（只登录已有账号，不注册）；可选开启 Management API（Bearer token）供外部系统建号 / 查号、管理订阅、管理节点、发布公告与管理上传文件。
- 可选的 OIDC Provider：admin 登记 Connected App 后，其他站点可用面板账号登录（Authorization Code + PKCE，见 ADR-0010）。只发 `sub` / `email` / `email_verified`，不发 Auth String。
- 可选的 Email Sendout：admin 在面板里写事务邮件，经 PocketBase SMTP 发给一个或全部可用 User；持久化队列、只发一次、失败手动重发，见 ADR-0008。
- 可选的 Automatic Emails：admin 为 low allowance / allowance exhausted / allowance restored 三种 Kind 各存一份模板并开关，面板每 60s 扫描并经 Email Sendout 队列发给触发状态变化的 User；失败可在 Sendout 历史手动重发，见 ADR-0014。
- 可选的 Daily Traffic Report（全站一份）：每天在 admin 选定的整点，把最近 24 个完整小时有流量的节点与用户流量前 10 发给选中的 admin；内置中英文模板由后端渲染，经 Email Sendout 队列投递，见 ADR-0017。
- Resource Links：admin 维护一组对所有已登录 User 可见的有序外链；保存时抓取一次标题与 favicon，点击经公开端点计数后跳转，面板只保存元数据与图标副本。
- **不做**：支付/账单、节点部署。订阅仅作为节点访问与流量额度门禁，见 `docs/subscriptions.md`。Monitoring 支持基于 Observation 的 Node Monitor（offline / high-traffic）和基于订阅状态的 User Monitor（low allowance / expiring subscription，ADR-0009），共用 Alert 生命周期与自动 Notification；投递异步且只尝试一次，不做重试队列、提醒、确认或审计日志。

## 常用命令

### 仓库根（pnpm workspace）

根目录是 pnpm workspace，`frontend` 是唯一的 package；`pnpm-lock.yaml`、`pnpm-workspace.yaml`、`packageManager` 都在根目录。

| 命令 | 说明 |
|---|---|
| `pnpm install` | 安装整个 workspace 的依赖（在 `frontend/` 下执行效果相同） |
| `pnpm dev` | 用 `run-p`（npm-run-all2）同时启动后端 `make -C backend serve` 和前端 `vite dev`，输出带 `[dev:backend]` / `[dev:frontend]` 前缀 |

### backend（`cd backend`，命令需 `PANEL_MASTER_KEY` 在进程环境）

| 命令 | 说明 |
|---|---|
| `make serve` | 启动 dev server（`go run . serve`），缺 `PANEL_MASTER_KEY` 会拒绝启动 |
| `make build` | `CGO_ENABLED=0` 构建到 `dist/` |
| `make test` | `go test ./...` |
| `make vet` / `make fmt` / `make tidy` | go vet / fmt / mod tidy |
| `make migrate` / `make migrate-create name=add_foo` | 应用 / 新建迁移 |
| `make openapi` | 生成 `openapi.json`（内部跑 `PANEL_MASTER_KEY=skip go run . openapi-schema -o openapi.json`，不启动 server） |

- 跑单个测试：`go test ./internal/api -run TestName`（包路径 + `-run` 正则）。
- **改动后至少跑 `go build ./...` 和 `go vet ./...`，确保零告警。**
- `make serve` 走 direnv/.env 注入环境变量（见下方“运行与安全”）；PocketBase **不读 `.env`**。

### frontend（`cd frontend`，用 **pnpm**）

| 命令 | 说明 |
|---|---|
| `pnpm dev` | Vite dev server（端口 3000）；连后端地址取自 `.env.local` 的 `VITE_API_BASE_URL`（默认 `http://localhost:8090`） |
| `pnpm build` | 生产构建 |
| `pnpm typecheck` | `tsc --noEmit`——**没有独立 lint/test，typecheck 是唯一门禁** |
| `pnpm i18n:check` | 校验每个 message key 在所有 locale（`en` / `zh-cn`）都有非空翻译（`scripts/i18n-check.mjs`，CI 门禁） |
| `pnpm api:sync` | 重生成后端 `openapi.json` 再生成 `src/api/schema.d.ts`（= `api:schema` + `api:types`） |

- TypeScript 按官方方式并装：`@typescript/native` 别名指向 TS 7，提供 `tsc`（`pnpm typecheck` 用它）；`typescript` 别名指向 `@typescript/typescript6`，提供 `tsc6` 与 TS 6 API，供 openapi-typescript、Paraglide 等直接 import `typescript` 的工具使用。TS 7 不带 API，别把 `typescript` 改回 7。
- **改了后端 DTO / 路由后必须 `pnpm api:sync`**，否则前端类型与后端契约漂移。
- `src/routeTree.gen.ts`（已提交）、`src/api/schema.d.ts` 与 `src/paraglide/`（后两者 gitignore）是**生成产物，勿手改**。
- **i18n 由 Paraglide 经 vite 插件编译进 `src/paraglide/`**：全新 checkout 直接 `pnpm typecheck` 会因该目录不存在而失败，先跑一次 `pnpm dev` / `pnpm build` 生成它再 typecheck。改了 `messages/*.json` 务必两个 locale 同步加键，并 `pnpm i18n:check`。

### release（GitHub Actions）

全部在 GitHub Actions 中完成（适配 `master` 分支保护）：手动运行 **Prepare Release**（`.github/workflows/prepare-release.yml`，可选 `patch` / `minor` / `major` 或自定义版本号，也可 `gh workflow run prepare-release.yml -f bump=patch`），自动改 `VERSION` + `frontend/package.json`、开 release PR 并触发 CI；PR 绿灯合并进 `master` 后，**Release**（`.github/workflows/release.yml`）自动构建并推送镜像、打 `v<VERSION>` tag 并发布 GitHub Release。详见 `RELEASING.md`。

## 核心架构决策（不要推翻，除非需求方明确要求）

1. **两层模型，没有 Account 抽象。**
   `users` 既是登录面板的人，也是节点认证的主体；凭据独立保存在 `user_auth_strings`。每个 User 恰有一个 `current` Auth String 可用于新连接，所有旧值转为 `retired`、永不再认证或复用，但继续用于旧 Node Client ID 归属。Auth String 与登录 `email` **完全独立**，不要把 email 当节点凭据用。Node Client Auth 成功后返回稳定的 `user.id`，而不是凭据。
   PocketBase 后台 `/_/` 是首个面板 admin 的受支持创建入口：`OnRecordCreateRequest("users")` hook 会把 User 与随机 Current Auth String 放在同一事务中创建，失败一起回滚。面板、自助注册与 Management API 的自定义创建路径不触发该 request hook，继续显式走自己的事务 helper。

2. **节点对用户的可见性全员开放。**
   所有 `enabled` 节点默认对所有用户生效。这个逻辑收口在 `internal/api/api.go` 的 `nodesForUser(userID)` 函数里——目前返回全部 enabled 节点。**将来要做用户组，只改这一个函数**，不要在 handler 或采集器里散落过滤逻辑。

3. **采集走 counter 模式，不用 `/traffic?clear=1`。**
   多节点对账场景下，丢量比逻辑复杂更可怕。counter 模式漏采一轮不丢量。详见下方采集器说明。

4. **节点接口走自定义 Go 路由，不裸用 PocketBase 自动 API。**
   纯粹为了在返回前剥掉 `api_secret`。PocketBase 自动 collection API 会把字段全返回，因此 nodes/users 一律走 `/api/panel/*`。

5. **角色当前只有 `admin` / `user`。**
   `admin` 可管理节点和用户；`user` 只能查看自己的账号详情、用量和实时诊断。新增管理接口默认走 `requireAdmin`；新增用户自查接口才走 admin-or-self 守卫。后端守卫共四个（`internal/api/api.go`）：`requireAdmin`、`requireAdminOrSelf`，以及对 passkey 等敏感自助操作额外要求 `status=active` 的 `requireActiveAdminOrSelf` / `requireActiveSelf`。前端 `src/api/guards.ts` 的 `requireAdmin` / `requireAdminOrSelf` 与后端守卫对应。

6. **`status` 是用户启停的单一来源，且真正生效；`verified` 是附加门禁。**
   `active`/`disabled` 两态。落地在三处：登录鉴权 `bindAuthGate`（`OnRecordAuthRequest("users")`，非 active 一律 403 `account is disabled`，覆盖登录与 token 刷新）；Hysteria 回调 `hysteriaAuth`（非 active 返回 403，拒绝客户端新连接）；采集器 `pollNode` 里非 active 用户**仍推进 cursor 但不计量**（避免重新启用时把停用期间的 counter 一次性灌进单个 bucket）。`disabled` 同时挡新连接 + 面板登录 + 停止记账；写 `status` 经 `validUserStatus` 校验。
   **停用时（status `active`→`disabled`）与轮换 Auth String 时会触发一次 best-effort `/kick` 扇出**：`updateUser` 检测到停用或 `auth_string` 变更、`resetUserAuthString` 轮换成功后，起一个**后台 goroutine**（**不阻塞 PATCH 响应**），以 **3 并发**（信号量 `kickConcurrency`）对 `nodesForUser(userID)` 返回的每个节点 `POST /kick [user.id]`（5s/节点超时，整体 30s 上限）。失败只记日志（`[kick] ...`）、单个失败不影响其余、`nodesForUser` 返回空也直接结束。落地在 `internal/api/kick.go` 的 `kickUser` / `fanOutKicks`，Hysteria client 在 `internal/hysteria/client.go` 的 `Kick`。**只清新 Node Client ID 下的存量会话**：迁移前以 Auth String 为 ID 的短期连接自然排空；`node_client_auth.go` 的 401/403 继续阻止重连。节点不会重新校验已建立的会话，所以轮换后必须 kick；新 Auth String 此时尚未下发给任何客户端，kick `user.id` 只断开旧凭据的会话。其他状态转换不触发 `/kick`。
   **账号「可用」= `status=active` 且 `verified=true`**：`bindAuthGate` 与 `hysteriaAuth` 都在 status 检查后再判 `verified`（非 verified → 403 `email not verified`）。admin 建号与邀请码注册者恒 `verified=true`，新门禁只挡「开放注册且无邀请码」的未验证用户，直到其点开验证邮件。

7. **注册访问由 `app_settings` 三开关 + `registrationDecision` 收口，三开关是严格层级。**
   公开 `POST /api/panel/register`（见 `register.go`）。三开关层级：`open_registration`（总开关）> `invitations_enabled`（依赖总开关）> `require_invite_for_open`（依赖邀请系统）。判定：`open_registration=false` → 403（无论邀请系统开否）；`open_registration=true` → `require_invite_for_open` 决定是否要码。`PATCH /settings` 强制校验该嵌套（`invitations_enabled` 需 `open_registration`；`require_invite_for_open` 需 `invitations_enabled`，违反 400）；前端关父开关时在同一 PATCH 里级联把子开关置 false。`verified := codeRequired`（经码即验证并自动登录；开放无码 → `verified=false`、发验证邮件、依赖 SMTP、未配则 503）。新用户固定 `role=user`/`status=active`、`auth_string` 由 `internal/token` 随机生成并查重，**不信任客户端传入的 role/auth_string/status**。`registrationDecision` / `invalidInviteReason` 有单测（`register_test.go`），改判定逻辑务必同步测试。邀请码是通用码（`max_uses`/`expires_at`/`revoked`）。存量「仅邀请」部署（`invitations_enabled=true && open_registration=false`）由迁移 `1730000017` 提升为三开关全开以保持行为不变。

8. **后端是 OpenAPI 契约的唯一来源。**
   `internal/api/dto.go` 的结构体 + `internal/api/openapi.go` 生成 `/api/openapi.json`（也可 `make openapi` 落地成文件），前端据此生成 TS 类型。**新增/改动 `/api/panel/*` 接口时同步更新 DTO 并重生成 schema**。`/api/hysteria/auth`、`/api/anytls/auth`、`/api/oidc/*` 故意不进 schema（它们由节点 / Connected App 调用，不是前端 client 的一部分）。`/api/mgmt/*` 同样不进 `/api/openapi.json`，但有自己的 spec：`openapi_management.go` 的 `BuildManagementOpenAPISpec()` 生成，经 `/api/mgmt/openapi.json`（mgmt token）与 `/api/panel/management-api/openapi.json`（admin）提供。

9. **Passkey（WebAuthn）可单独登录；有 passkey 的 User 用密码登录还需 Passkey Confirmation（ADR-0016）。**
   基于 `go-webauthn/webauthn`，落在 `internal/api/passkeys.go` + 两张 collection：`passkey_credentials`（每凭据一行，私有 `credential` JSON `Hidden`）、`passkey_sessions`（challenge 暂存，`passkeyChallengeTTL` 5min，用后即焚）。登录走公开的 `POST /api/panel/passkeys/login/{options,finish}`（finish 成功签发与密码登录同形的 token+record，同样过 `bindAuthGate` 的 status/verified 门禁）；密码登录：`OnRecordAuthRequest` 里的 `requirePasskeyConfirmation`（`passkey_confirmation.go`）在密码正确、passkey 已启用且 User 有当前 RP ID 下的 passkey 时，不发 token，而是返回 401 `passkey confirmation required` + `passkey_confirmation.{challenge_id,options}`（`passkey_sessions.kind=password_confirmation`，`scope` = tokenKey 的 sha256），前端再调公开的 `POST /api/panel/passkeys/confirmation/finish` 换 token。challenge 单次有效，断言失败、改过密码或已无可用 passkey 都要重新输入密码；OTP / OAuth2 登录不需要确认。不用 PocketBase 原生 MFA，原因见 ADR。注册/列举/删除挂在 `/users/{id}/passkeys/*`，受 `requireActiveSelf` / `requireActiveAdminOrSelf` 守。**RP ID 与允许的 origin 由 `PANEL_WEBAUTHN_RP_ID` / `PANEL_WEBAUTHN_ORIGINS` 配置；未配（且无静态面板 origin）则 passkey 整体禁用**，`/config` 的 `passkeys` 标志据此告诉前端是否渲染入口。

10. **Management API 是「默认不存在」的外部管理通道。**
    `/api/mgmt/*`（`management_api.go`）公开无面板登录，唯一门禁是 `Authorization: Bearer <token>`。**功能未启用时一律返回 404（不泄露其存在）**，启用但 token 错返回 401。开关与 token **哈希**存在 `app_settings`（`management_api_enabled` / `management_api_token_hash`，只存 `sha256` hex，明文 token 仅在启用/轮换响应里回显一次）：admin 经 `PATCH /settings` 首次启用时自动生成，或 `POST /management-api/rotate` 轮换。用户只有 `GET /api/mgmt/users`（按 id、email 或 auth_string 精确查）与 `POST /api/mgmt/users`（建号，自动生成密码与 auth_string、均不返回）。订阅有 `GET /subscription-types`、`GET|POST /users/{id}/subscriptions`、`POST /users/{id}/subscriptions/{subscriptionId}/top-up`、`DELETE /users/{id}/subscriptions/{subscriptionId}`，复用面板生命周期，不开放 Type 写操作或 Reschedule；Grant / Top-up 不幂等，mgmt 状态冲突返回 409（面板保持原状态码，ADR-0013）。节点有 `GET|POST /api/mgmt/nodes`、`GET|PATCH|DELETE /api/mgmt/nodes/{id}`、`POST /api/mgmt/nodes/{id}/test`，直接复用面板 handler（开启 / 关闭即 PATCH `enabled`，DELETE 为软删除）；唯一差别在 `management_api_nodes.go` 的 `mgmtUpdateNode`：`api_url` 变了必须同时传新 `api_secret`，否则 400（ADR-0011）。公告有 `GET|POST /api/mgmt/announcements`、`GET|PATCH|DELETE /api/mgmt/announcements/{id}`，文件有 `GET|POST /api/mgmt/files`、`GET|PATCH|DELETE /api/mgmt/files/{id}`（ADR-0018）：公告正文收 `html` 或 `markdown`（二选一），只存 HTML，详情里的 `markdown` 每次由 HTML 现转；不收也不返回编辑器文档，改正文会清空 `content`；PATCH 可带 `expected_updated`，与当前 `updated` 不符返回 409；置顶已隐藏的公告返回 409；文件 PATCH 只改 `name`、不能替换内容，仍被公告引用时删除返回 409。路由在 `management_api.go` 的 `managementRoutes()` 表里声明；改 mgmt 接口时同步改 `openapi_management.go` 的 spec，测试会检查路由与 spec 一一对应、示例符合 schema。前端文档页 `/settings/management-api` 直接渲染这份 spec。

11. **OIDC Provider 是手写的窄 profile，只服务 admin 登记的 Connected App（ADR-0010）。**
    后端在 `internal/oidc`（状态、密钥、token、授权）+ `internal/api/oidc_*.go`（HTTP）。只有 Authorization Code + PKCE `S256`（每个请求都必须带），只有 confidential client（`client_secret_basic` / `client_secret_post`，secret 只存 sha256、只回显一次）。`/api/oidc/*` 不进 OpenAPI，`app_settings.oidc_enabled=false` 时一律 404；issuer = `PANEL_BACKEND_URL_BASE + "/api/oidc"`，须 https（loopback 可 http），开启时固定到 `oidc_issuer`，之后地址变了就 404 直到 admin 关了再开。
    **谁能登录只在 `oidc.UserMayUse` 一处判断**（应用 enabled + User active + verified），授权、换 token、刷新、userinfo 每步都调它；将来按应用限制用户只改这个函数。User 停用或取消验证时 `bindOIDCGrantRevocation` 的 record hook 在保存后尽力撤销其全部授权（`/_/` 改动同样生效；失败只记日志、不阻止保存，停用期间 `UserMayUse` 照样拒绝所有 token）；改密码、删 passkey 不撤销。
    同意按 User + 应用 + scope 记住（`oidc_grants`），scope 变多才重问；应用可设跳过同意页（默认关）。`prompt=login` / `max_age` 走前端 `/login?reauth=true&redirect=`，`auth_time` 来自 `oidc_session_auth_times` 记录的真实登录时间，token 刷新时沿用。有效期写死在 `internal/oidc/oidc.go`。签名密钥 RS256，私钥经 `cryptobox` 加密，**手动轮换只有 CLI `oidc rotate-signing-key`**，面板无入口；换 `PANEL_MASTER_KEY` 后服务端会在下次签名或请求 JWKS 时自动退役解不开的旧密钥并生成新的，CLI 此时拒绝执行是为了发现 shell 环境与服务端不一致。code 或已轮换 refresh token 被重放时撤销整条 family。

## 技术栈与版本

- Go（go.mod 锁 1.27.3，PocketBase v0.40 起要求 1.27；`backend/Dockerfile` 的 `golang` 镜像版本与根目录 `.tool-versions`（asdf）要同步）。
- **PocketBase v0.43.1**，以 **framework 方式**引入（不是当二进制用；v0.41 起模块迁至 `ganigeorgiev.com/pocketbase/*`）。
  - 用的是 v0.23+ 的 API：`core.App`、`app.OnServe().BindFunc`、`core.RequestEvent`、`core.NewBaseCollection`、`se.Router.Group(...).Bind(...)`、`hook.Handler[*core.RequestEvent]`。
  - 升级 PocketBase 大版本前务必查 [CHANGELOG](https://ganigeorgiev.com/pocketbase/pocketbase)；0.22→0.23 改动很大，0.23→0.39 对本项目主要是依赖与 `pb_data` 系统迁移。
  - v0.40 起 `e.JSON` / `e.BindBody` 走 `encoding/json/v2`：nil slice / map 输出 `[]` / `{}` 而不是 `null`；`omitempty` 不再省略 `false` 和 `0`，但会省略指向 `""` 的指针。要表达「没有值」用 nil 指针，要省略零值用 `omitzero`。自己调用的 `encoding/json` 仍是 v1 语义。
  - v0.42 起全局 `pbRejectUnknownToken` 中间件会对无法解析为 PocketBase auth record 的 `Authorization` 头返回 401；使用自定义鉴权头的路由组（`/api/mgmt/*`、`/api/oidc/*`）及允许携带失效 token 的公开路由需显式 `Unbind(apis.DefaultRejectUnknownTokenMiddlewareId)`。
- SQLite（PocketBase 自带 modernc 驱动，纯 Go，无 CGO）。
- 关键依赖：`caarlos0/env/v11`（环境变量）、`oschwald/maxminddb-golang/v2`（IP 元数据 MMDB）、`getkin/kin-openapi`（OpenAPI 生成）、`go-webauthn/webauthn`（passkey）、`yuin/goldmark` + `tats-u/goldmark-cjk-friendly`（Markdown → HTML，后者修正中文标点旁的加粗）、`JohannesKaufmann/html-to-markdown/v2`（HTML → Markdown）、`spf13/cobra`（PocketBase 自带，`main.go` 加了 `openapi-schema` 子命令）。
- 前端：TanStack Start / Router（React 19，SSR，文件式路由）、HeroUI v3（beta，基于 React Aria，**Tailwind v4**，无 Provider）、`@tanstack/react-query`（数据获取，`src/api/queries.ts` + `query-provider.tsx`）、`@tanstack/react-table`（用户列表）、`@tanstack/react-form`、recharts、`openapi-fetch` + `openapi-typescript`、`@simplewebauthn/browser`（passkey）、`@inlang/paraglide-js`（i18n，`en` / `zh-cn`）。

## 目录结构

```text
hysterical-panel/
├── AGENTS.md / CLAUDE.md       本文件（CLAUDE.md 是指向 AGENTS.md 的符号链接）
├── PRODUCT.md                  设计语言 + 产品定位唯一来源（曾在 frontend/，已移到根）
├── package.json                pnpm workspace 根：全局脚本（`pnpm dev` 同时起前后端）
├── pnpm-workspace.yaml / pnpm-lock.yaml  workspace 定义（packages: frontend）与唯一锁文件
├── VERSION                     全应用版本号（frontend/package.json 必须与之一致）
├── RELEASING.md                GitHub Actions 发布流程说明
├── .github/workflows/          ci.yml（PR / master 测试与构建检查）；prepare-release.yml（手动触发生成版本 PR 并跑 CI）；release.yml（release PR 合入 master 或 push `v*` tag 后构建并推 GHCR 镜像、打 tag 并发布 release）
├── backend/
│   ├── main.go                 启动：migration + openapi-schema 子命令 + ipmeta + 采集器 + 路由
│   ├── Makefile / README.md    命令与人类向运行说明 + 接口表
│   ├── Dockerfile / .dockerignore
│   ├── go.mod / go.sum         module 名为 hysterical-panel
│   ├── mmdb/                    ipinfo_lite.mmdb（ipmeta 读取）
│   ├── migrations/             代码式迁移，启动自动应用（1730000001..43）
│   └── internal/
│       ├── config/             环境变量（caarlos0/env）+ test
│       ├── cryptobox/          AES-GCM 加解密节点 secret
│       ├── authstrings/        Current/Retired Auth String + Node Client ID 统一解析
│       ├── token/              URL-safe 随机 token（邀请码 / auth_string）+ test
│       ├── hysteria/           Traffic Stats API 客户端
│       ├── notifications/      Shoutrrr URL 校验 + 单 Channel 测试投递（Beszel allowlist）
│       ├── ipmeta/             IP 字面量 → ASN/国家（MMDB）+ test
│       ├── collector/          counter-to-delta 采集核心
│       ├── onlinedevices/      最新在线设备投影的共享持久化操作
│       ├── currentspeed/       User×Node Current Speed 的按节点清零
│       ├── oidc/               OIDC Provider 核心：授权请求、同意、code / token、签名密钥、清理 cron、`oidc rotate-signing-key` CLI
│       ├── sendouts/           Email Sendout 队列（创建/取消/重发/计数）+ 单 worker 限速投递
│       ├── automaticemails/    Automatic Email Kind、状态转换判定、模板校验与渲染、扫描服务
│       ├── trafficreport/      Daily Traffic Report：设置校验、排程、24h 聚合、内置中英文模板渲染与入队
│       ├── linkmeta/           外链页面标题与 favicon 抓取（体积/重定向/超时上限）+ test
│       ├── announcements/      公告正文清洗（bluemonday 白名单）、HTML 与 Markdown 互转（`markdown.go` 逐块转回比对，失真则保留 HTML 标签；`canonical.go` 定义「内容相同」）、置顶 / 隐藏规则与读者查询 + test
│       ├── uploads/            通用公开文件（`files` collection）保存与相对路径 + test
│       └── api/                /api/panel 路由（+ /api/mgmt、公开回调）
│           ├── api.go          路由注册 + 4 个鉴权守卫（含 verified / active 门禁）+ 脱敏辅助 + nodesForUser
│           ├── auth_cookie.go  服务端 HttpOnly `hp_auth` cookie 签发/清除、cookie 鉴权中间件 + CSRF 校验、`GET /session`、`POST /logout`
│           ├── config.go       公开 GET /api/panel/config（静态字段 + 实时 app 名称与注册开关 + passkeys 标志）
│           ├── nodes.go        节点 CRUD + 连通性测试 + 软删除（deleted_at）+ reset-api-secret
│           ├── node_speed_stats.go 基于 Observation 的 Node 24h/1h Peak Speed 与 1h Average Speed 聚合
│           ├── users.go        用户 CRUD + reset-auth-string
│           ├── password.go     本人修改面板密码（不校验旧密码，返回新 token）
│           ├── users_list.go   分页 / 排序 / 筛选的用户列表 + /users/stats
│           ├── recent_connections.go 用户最近连接 IP 的派生与脱敏序列化
│           ├── recent_logins.go 面板登录时间 / IP 记录（OnRecordAuthRequest，跳过 token 刷新）与序列化
│           ├── passkeys.go     WebAuthn 注册 / 登录 / 列举 / 删除（go-webauthn）
│           ├── oauth2_login.go OAuth2 只登录已有账号（拒绝新建用户）+ provider 回调转发
│           ├── oauth2_links.go 用户 OAuth2 关联列举 / 取消（admin 或本人）
│           ├── otp_login.go    邮箱验证码登录门禁：无 SMTP 返回 503，停用用户不发信
│           ├── oidc_protocol.go  /api/oidc/* 协议端点（discovery / jwks / authorize / token / userinfo / revoke）+ 限流
│           ├── oidc_clients.go   Connected App CRUD + secret 轮换（admin）
│           ├── oidc_consent.go   同意页用的 /oidc/requests/{handle} 读取 / approve / deny / abort
│           ├── oidc_grants.go    用户已授权应用列举 / 撤销（admin 或本人）
│           ├── oidc_settings.go  oidc_enabled 开关、issuer 固定与可用性判断
│           ├── oidc_session.go   面板登录时记录 session auth_time（供 max_age / prompt=login）
│           ├── oidc_user_hook.go User 停用 / 取消验证时撤销授权
│           ├── settings.go     app_settings 读写（注册开关 + management API token + email sendout 发送速率）
│           ├── management_api.go 公开 /api/mgmt/* 路由表 managementRoutes + requireMgmtToken（未启用 404）
│           ├── management_api_nodes.go Management API 节点 PATCH（改 api_url 须同时换 secret）
│           ├── management_api_subscriptions.go Management API 可用 Type 列表 + 订阅写操作的 409 转换
│           ├── management_api_announcements.go Management API 公告 CRUD（正文收 HTML 或 Markdown，`expected_updated` 版本检查）
│           ├── management_api_files.go Management API 上传文件 CRUD（被公告引用时拒绝删除）
│           ├── openapi_management.go Management API 独立 OpenAPI spec（示例用 DTO 值写）
│           ├── openapi_management_announcements.go 同一 spec 的公告与文件部分
│           ├── database.go     GET /database/stats + POST /database/prune（90 天留存，只裁剪小时数据）
│           ├── invitations.go  邀请码 CRUD + inviteValid
│           ├── ignored_connection_ips.go 全局忽略 IP CRUD
│           ├── resource_links.go 外链 CRUD / 重排 / 公开访问计数与 favicon 服务
│           ├── announcements.go 公告读者 / admin 接口 + requireUsableAccount（每次请求查 active + verified）
│           ├── files.go        admin multipart 上传（只对该路由放开 PocketBase 32 MiB 请求体上限）
│           ├── notification_channels.go 通知 Channel CRUD / 测试 / passkey URL reveal
│           ├── email_sendouts.go Email Sendout 接口（校验、收件人展开、历史、取消/重发）
│           ├── daily_traffic_report.go Daily Traffic Report 设置读写 + 给自己发一封
│           ├── register.go     公开自助注册 + registrationDecision + auth_string 生成
│           ├── mailer.go       邀请信 / 验证信（PocketBase SMTP，含 link 兜底）
│           ├── traffic_panel.go admin 全局用量看板（GET /traffic、/traffic/series、/nodes/traffic/summary、/users/traffic/summary）
│           ├── traffic.go      用户用量 summary / series
│           ├── traffic_source.go 流量查询共用读取：小时数据完整的日期读 hourly，更早的日期读 daily
│           ├── node_traffic.go 节点维度用量 summary / series
│           ├── current_speed.go User×Node 当前速度（GET /users/{id}/current-speed、/nodes/{id}/current-speed）
│           ├── live.go         用户实时诊断（重点）
│           ├── node_live.go    节点维度实时诊断
│           ├── node_client_auth.go 节点 HTTP 鉴权共用契约（handleNodeClientAuth）
│           ├── hysteria_auth.go  公开 /api/hysteria/auth 回调
│           ├── anytls_auth.go    公开 /api/anytls/auth 回调
│           ├── kick.go         停用 / 轮换 Auth String 时 best-effort /kick 扇出（kickUser / fanOutKicks，3 并发）
│           ├── dto.go          OpenAPI 用的响应/请求结构体
│           ├── openapi.go      生成 OpenAPI 3.1 spec
│           └── *_test.go       register / kick / database / users_list / recent_connections / auth_string_anytls_hash / live / resource_links / openapi_resource_links 等单测
└── frontend/
    ├── vite.config.ts          TanStack Start + react + tailwind + paraglide 插件；从 ../VERSION 注入 __APP_VERSION__
    ├── tsconfig.json           路径别名 ~/* → src/*
    ├── project.inlang/         Paraglide i18n 配置（baseLocale en，locales en/zh-cn）
    ├── messages/               i18n 文案（en.json / zh-cn.json）；编译产物落 src/paraglide/（gitignore）
    ├── scripts/                i18n-check.mjs（校验翻译完整）等
    └── src/
        ├── api/                client.ts(openapi-fetch) / auth.ts(login/register/passkey/OTP/OAuth2/密码找回) / queries.ts + query-provider.tsx(react-query) / session.ts / cookie.ts / guards.ts / panel-config.ts / schema.d.ts(生成)
        ├── routes/             文件式路由（index / login / oauth-callback / register / verify / forgot-password / reset-password / analytics / l/$id / announcements / settings / settings/emails / settings/automatic-emails / settings/connected-apps / settings/resource-links / settings/announcements / oidc/authorize / oidc/error / invitations / nodes / users）
        ├── components/         traffic.tsx / traffic-range-picker.tsx / resource-links.tsx / announcements.tsx / social-logins.tsx / oauth-provider-icon.tsx / email-code-login.tsx / ui.tsx / breadcrumbs.tsx / theme-toggle.tsx / locale-toggle.tsx / user-menu.tsx / email-sendouts.tsx / current-speed.tsx / authorized-apps.tsx / openapi-operation.tsx（按 OpenAPI 渲染单个接口）
        ├── announcements/      公告编辑器（TipTap StarterKit + 图片 / 附件上传，XHR 显示进度）与发布 / 编辑表单
        ├── emails/             Email Sendout 编辑器（@react-email/editor）+ 固定服务邮件外框（serializerPlugin.BaseTemplate）
        ├── paraglide/          Paraglide 编译产物（生成，gitignore，勿手改）
        ├── lib/                展示与工具 helper（format / theme / locale / timezone / cn / openapi-doc 解析 spec / use-* hooks 等）
        └── styles/globals.css  设计 token（覆盖 HeroUI v3 默认）
```

## 数据模型

`users`（扩展 PocketBase 内置 auth collection）：

- `role` (select [admin, user])、`status` (select [active, disabled]) — `status` 是用户启停的单一来源（active = 启用）
- `verified` (PocketBase 内置 auth 字段) — 账号可用的附加门禁；admin 建号与邀请注册者恒 true，仅开放无码注册者初始 false
- `subscription_required` (bool) — 存量用户迁移时为 false，首次授予订阅后永久为 true；新用户默认 true。`used_tx`、`used_rx` (number, int64) 仍为用户终身累计流量
- `subscription_types` — 额度（字节）、固定 30/360 天重置周期、隐藏状态；已授予过的类型不可删除或修改重置周期
- `user_subscriptions` — 360 天的用户授予记录、当前窗口按 tx / rx 分开的使用量与手动加额，以及跨窗口不清零的整期 tx / rx 用量（Grant Usage）；门禁只看 tx+rx 总和，见 `docs/subscriptions.md` 与 ADR-0007
- 通用 record API 规则（List/View/Create/Update/Delete）由迁移 `1730000030` 锁为仅 superuser，防止用户自改 `role` / `status` / 用量或匿名建号；面板一律走 `/api/panel/*`
- `last_connected_at` (date)、`recent_connections` (json) — Hysteria 鉴权成功后更新；`recent_connections` 只保留最近 10 个唯一客户端 IP（不含端口），MMDB ASN / 国家等信息在 API 序列化时临时补充，不落库
- `last_login_at` (date)、`last_login_ip` (text)、`recent_login_ips` (json, string 数组) — 每次面板登录成功后同步写入（`recent_logins.go`），token 刷新不算；`recent_login_ips` 只保留最近 5 个唯一 IP、不带时间，不受 `ignored_connection_ips` 过滤。只由 `GET /users/{id}`（admin 或本人）返回，ASN / 国家同样在序列化时补充。IP 取自 `e.RealIP()`，反代后须配置 PocketBase 的 User IP proxy headers

`user_auth_strings`：

- `user` (relation→users, cascade delete)、`auth_string` (text, unique, hidden)、`auth_string_anytls_hash` (text, unique, hidden)、`state` (`current`/`retired`)
- 每个 User 最多一个 `current`；正式创建路径在同一事务中保证实际恰有一个。轮换会原子地 retire 旧值并插入从未使用过的新值，历史值永不恢复、转让或复用
- Auth String 与 User ID 是互斥命名空间：任何 Auth String 都不得等于任何 `user.id`；写入、迁移与 Resolver 都会拒绝冲突，避免节点统计错误归属
- Hysteria 只用 Current 原始值认证，AnyTLS 只用 Current hash 认证；普通 User/Management API 也只展示或查询 Current。所有历史原始值仍参与 Node Client ID → User 归属

`nodes`：

- `name`、`api_url` (url)、`api_secret` (text, **AES-GCM 加密存储**)
- `poll_interval` (number, 秒，默认 30)、`enabled` (bool)
- `last_polled_at` (date)、`last_error` (text) — 用于 health 判断
- `current_tx_speed`、`current_rx_speed` (number, int64, B/s) — Current Speed：采集器每轮把该 Node 上各 User 的 `traffic_cursor` 速度加总得出，禁用/删除/采集失败置 0
- `online_devices` (number, int64)、`online_devices_observed_at` (date) — 最近一次成功 `/online` 的 Node 总数与观测时间；总数包含无法映射到现有用户的 auth string，首次成功前 API 返回 `null`，禁用/删除时置 0
- `deleted_at` (date) — **软删除**：`DELETE /nodes/{id}` 只写此字段，不真删；`nodesForUser` 与采集器都用 `deleted_at = '' && enabled = true` 过滤，保留历史流量归属

`traffic_cursor` (user+node 唯一)：`last_tx`、`last_rx` —— counter-to-delta 的游标；`current_tx_speed`、`current_rx_speed` (int64, B/s) —— 该 User 在该 Node 上的 Current Speed，等于本轮已计量增量除以距上次成功采集的秒数。非 active User、本轮 `/traffic` 未出现或事务失败的 User 置 0；Node 采集失败、禁用、软删除时按 Node 整体清零（`internal/currentspeed`）
`traffic_hourly` / `traffic_daily` (user+node+bucket 唯一)：`bucket` (date, **UTC**)、`tx`、`rx`。采集器在同一事务里写两表，daily 恒等于当日 hourly 之和；只有 hourly 会被裁剪，daily 永久保留。所有用量 summary / series 都经 `traffic_source.go` 的 `findTrafficRows` 读取：从小时数据完整的第一个 UTC 日起读 hourly，更早的日期读 daily（daily 行按「当日中点落在查询范围内」计入）。迁移 `1730000035` 补回了旧版 30 天裁剪误删的边界日 daily 行
`online_device_counts` (user+node 唯一)：仅保存最近一次成功 `/online` 中可映射到现有用户的正数计数；每轮按 Node 整体替换，不保留历史。用户详情只汇总 Enabled Node，同一物理设备连接多个 Node 时会重复计数。

`invitations`：`code` (text, unique) — 通用邀请码；`email`（可选，仅记录/发信，不绑定）、`max_uses`（0=不限）、`used_count`、`expires_at` (date, 空=永不)、`revoked` (bool)、`note`、`created_by` (relation→users)、`last_used_at`。

`ignored_connection_ips`：`ip` (text, unique, required) — 全局忽略的客户端 IP；命中后不再写入 `users.recent_connections`（`last_connected_at` 仍更新），API 返回时过滤历史记录。admin 通过 `GET|POST /ignored-connection-ips`、`DELETE /ignored-connection-ips/{id}` 管理。

`resource_links`：admin 维护、对所有已登录 User 可见的有序外链。`url` (text, required)、`title`（手动标题，优先）、`fetched_title`、`favicon_data`（base64 图标副本，**`Hidden`**）、`favicon_type`、`favicon_hash`（16 位，作 ETag 与前端缓存键）、`sort_order`、`visit_count`、`last_visited_at`、`created` / `updated`。新建与改 URL 时用 `internal/linkmeta` 同步抓取一次：页面 ≤512 KiB、图标 ≤100 KiB、最多 3 次重定向、整体 10s 上限，接受任意 `image/*`（含 SVG）；无图标时清空 favicon 三字段，抓取失败不阻止保存。展示标题为 `title` → `fetched_title` → hostname。

`announcements`：admin 写的站内公告（ADR-0015）。`title`（≤200 字）、`html`（后端经 `internal/announcements` 的 bluemonday 白名单清洗后保存，≤256 KiB，清洗后须有文字或图片）、`content`（TipTap JSON，供再次编辑；Management API 写入的公告为 null，编辑器改从 `html` 载入，ADR-0018）、`pinned`、`hidden`、`created_by`、`created` / `updated`。发表时间即 `created`，读者一律按 `created` 倒序。隐藏会在同一次修改里取消置顶，隐藏状态下不能置顶，取消隐藏不恢复置顶。读者看不到隐藏的公告。删除是硬删除，不动已上传文件。正文里的 `img src` 只允许 `/api/files/files/{id}/{name}` 相对路径，`img width` 只允许 1–9999 的整数像素（编辑器拖角等比缩放，只存宽度，高度由 CSS 跟随），`a href` 另外允许 `http(s):` / `mailto:`。

`files`：通用上传文件。`file`（单文件、**不 protected**、`MaxSize` 1 GiB，任何拿到 URL 的人免登录可下载，便于 CDN 缓存）、`name`（原文件名）、`mime`、`size`、`uploaded_by`、`created`。不自动清理；列出、改名、删除只在 Management API（ADR-0018）。

`notification_channels`：admin 管理的一条出站目的地配置。`name` + 隐藏的大小写归一化 `name_key` 唯一；`service` 是非秘密的 Beszel-compatible Shoutrrr service；完整 URL 落在隐藏的 **AES-GCM 密文** `url_encrypted`，普通 API 永不返回。`enabled` 默认 false；`last_test_status`（`never`/`succeeded`/`failed`）及安全错误码记录显式测试结果。**一条 Channel 只含一个 URL；触发逻辑属于 Monitor。** 已保存 URL 只可经当前 admin 的新鲜、单次、Channel-scoped passkey assertion reveal。

`monitor_observations`：Collector 成功采集后写入的 Node 时间区间点（`observed_at`、`elapsed_seconds`、`tx_bytes`、`rx_bytes`），保留 25 小时，供 Node Monitor 及 Node 的 24h/1h Peak Speed、1h Average Speed 读时聚合共用。漏采不补零；首轮没有可靠 elapsed 时不写。

`monitors` / `alerts` / `alert_deliveries`：Monitor 以 `kind + typed config JSON` 定义条件、severity 与可选 Channels。Node Monitor（offline / high-traffic）另有 1m–24h evaluation window 与 Node scope，每 5s 评估；User Monitor（`low_allowance` 的 `threshold_percent` 1–99、`expiring_subscription` 的 `threshold_days` 1–90）没有这两个字段（API 返回 null），每 60s 评估所有 active、verified、有当前订阅的 User。Alert 按 Monitor+Node 或 Monitor+User 维护 `firing`→`resolved|cancelled` 生命周期，`node` / `user` 恰有其一；User Alert 存 `user_email_snapshot`，User 被删除时先以 `user_deleted` cancel 再由 PocketBase 清空引用，停用/未验证以 `user_unavailable`、无当前订阅以 `subscription_ended` 静默 cancel。历史保留 30 天；Notification 异步、3 并发、每 Channel 只尝试一次，失败只存安全错误码。

`passkey_credentials`：每个已注册 passkey 一行。`user` (relation→users)、`credential_id`、`user_handle`、`rp_id`、`name`、`credential` (json, **`Hidden`，私有凭据**)、`transports`、`sign_count`、`backup_eligible`/`backup_state`/`clone_warning` (bool)、`last_used_at`。
`passkey_sessions`：WebAuthn challenge 暂存（`login` / `registration` / 可复用的敏感字段 reveal `sensitive_field_reveal` / 密码登录后的 `password_confirmation` 四种 `kind`）。`challenge_id`、`user` (relation)、隐藏的 `scope`（reveal 绑定目标记录；`password_confirmation` 绑定 User 当前 tokenKey 的 sha256）、`session_data` (json, **`Hidden`**)、`expires_at`（TTL 5min）、`consumed_at`（用后即焚）。

`email_sendouts` / `email_sendout_recipients`：Email Sendout 与每个收件人一行。Sendout 保存浏览器生成、原样发送的 `html` / `text` 与 editor JSON `content`、`language`、`audience`（`single`/`all`）、`created_by` + `created_by_email` 快照、`cancelled_at`；状态不落库，由 Recipient 计数推导。Recipient 的 `status` 为 `pending`/`sending`/`sent`/`failed`/`skipped`/`cancelled`，`reason` 为安全错误码，`email` 记录最近一次投递的地址；User 删除后 `user` 置空而行保留。历史永久保留。

`email_sendouts` 另有 `source`（`manual`/`automatic`，必填）与可选 `automatic_kind`；自动邮件的 `language` 为 `bilingual`。`automatic_email_templates`：每个 Kind 一行（迁移 seed 三行），`kind`、`enabled`、`threshold_percent`（`low_allowance` 默认 10，其余 0）、`subject`、`html`、`text`、`content`（json）；Kind 无模板（subject/html/text 任一为空）时不可启用。`automatic_email_states`：每个 User 一行，以 `low` / `exhausted` 布尔值记录上次扫描观察到的状态，用于判定转换。

`daily_traffic_report`（单例，迁移 seed 一条）：`enabled`、`language`（`en`/`zh-cn`，首次保存前为空）、`send_hour`（0–23，默认 9）、`time_zone`（IANA 名称，首次保存前为空）、`recipients`（relation→users，多选，删除 User 时自动移除）、`next_send_at`、`auto_disabled_at`。每 30s 检查一次；到点 5 分钟内仍发送，更晚则跳过、不补发。发送时跳过非 active / 未验证 / 非 admin 的收件人但保留勾选；一个都不剩则关闭并写 `auto_disabled_at`。产生的 Sendout 为 `source=automatic`、`automatic_kind=daily_traffic_report`、`audience=admins`（测试发送为 `single`）；worker 投递与重发时再次检查 admin 身份，不符合则 `skipped` / `not_admin`。

`oidc_clients`：Connected App。`client_id`（unique）、`name`、`secret_hash`（**Hidden**，sha256 hex）、`redirect_uris` / `allowed_scopes`（json）、`refresh_enabled`、`skip_consent`、`enabled`、`created_by`、`last_used_at`。
`oidc_grants`：User 对 Connected App 的已记住同意（Authorized App）。`user` + `client` 在 `revoked_at = ''` 时唯一，`scopes`、`revoked_at`、`revoke_reason`、`last_used_at`。
`oidc_auth_requests`（10min）/ `oidc_codes`（60s，单次）/ `oidc_tokens`（`kind` access 10min / refresh 闲置 30 天、最长 90 天，按 `family` 整条撤销）：handle、code、token 都只存 sha256（**Hidden**）。
`oidc_signing_keys`：RS256 密钥，`private_key` 经 `cryptobox` 加密（**Hidden**），`state` active 唯一、retired 在 JWKS 保留 24h。
`oidc_session_auth_times`：面板 session token hash → 真实登录时间，供 `auth_time`。以上 `oidc_*` collection 五条 API rule 全为 nil（仅 superuser），30 分钟一次的 cron 清理：过期授权请求与登录时间立即删；过期 code / token 再留 7 天供重放检测撤销 family；退役签名密钥退役 24 小时后删；已撤销的 `oidc_grants` 不清理。

`app_settings`（单例，迁移时 seed 一条全 false 记录）：`invitations_enabled`、`open_registration`、`require_invite_for_open` (bool)；`management_api_enabled` (bool) + `management_api_token_hash` (text, 仅存 token 的 sha256 hex，**绝不存明文**)；`email_sendout_rate_per_minute`（1–600，默认 30）；`oidc_enabled` (bool) + `oidc_issuer`（开启时固定的 issuer）。运行期可变，注册与 `/config` 实时读。

> 字节一律 int64，禁止 float。

### 时间（UTC）

- **库内一律 UTC**：`bucket`、`last_polled_at` 及所有 date 字段写入时用 `time.Now().UTC()`；`traffic_hourly` 按 **UTC 小时**、`traffic_daily` 按 **UTC 日** 分桶（与服务器本地时区无关）。
- **API 返回**：datetime 保持 UTC（PocketBase 常见为带 `Z` 的 ISO 字符串）；`traffic/series` 的 `from` / `to` 查询参数也传 **UTC**，与 `points[].bucket` 同格式。
- **前端**：解析 API 时间为 UTC，图表/列表用浏览器或用户偏好时区 **仅做展示**；向 `series` 发范围前先把本地起止时间换算成 UTC。不要要求后端按用户时区重算 bucket。

## 采集器（internal/collector）

- `main.go` 在 `OnServe` 里启动一个后台 goroutine，`OnTerminate` 时 cancel。
- 每 5s 统一 tick，按各节点 `poll_interval` 判断是否到点（不是每节点一个 ticker，便于增删节点）。最小采集粒度因此是 5s。
- 每个节点每轮并发请求 `GET /traffic` 与 `GET /online`。两者独立提交：Node 上报 key 先按 `user.id` 或任意历史 Auth String 统一解析为 User；`/traffic` 对同一 User 的混合 key counters 求和后只推进一次 user+node cursor、累计 `users.used_*` 并 upsert hourly/daily；`/online` 同样合并 User 计数，事务替换该 Node 的最新投影并更新含未知 ID 的 Node 总数。
- **counter reset 处理**（关键，别动）：

  ```go
  func delta(cur, last int64) int64 {
      if cur >= last { return cur - last } // 正常累加
      return cur                           // Hysteria 重启 counter 归零 → 当前值即增量
  }
  ```

- `/traffic` 失败时写 `node.last_error` 且**不更新 cursor**，下一轮自然补回（counter 模式特性）；不阻止同轮成功的 `/online` 更新。
- `/online` 失败时保留最后成功投影且不改变 Traffic health；`/dump/streams` 不进采集循环，只由 live 接口实时拉。

## 接口

### 面板接口（前缀 `/api/panel/`，需登录；除标注外需 admin）

详见 backend/README.md。要点：

- 凡是返回 node 的响应**必须经过 `publicNode()` 剥除 api_secret**。新增 node 相关接口时务必走这个函数。
- `PATCH /nodes/{id}` 的 `api_secret`：**缺省=不变，传空字符串=报错**（防止误清空）。
- `GET /users/{id}`、`GET /users/{id}/traffic/*` 允许 admin 或本人访问；`GET /users/{id}/live` 仅 admin。用户列表、创建、修改、删除仍仅 admin。`PATCH /users/{id}` 在状态从 `active`→`disabled` 或 `auth_string` 变更时，**异步**对 `nodesForUser(userID)` 返回的每个节点扇出 `POST /kick [user.id]`（3 并发，5s/节点，best-effort，失败只记日志，不阻塞响应）；详见核心决策 #6。
- `GET /users`（仅 admin）是**分页 / 排序 / 筛选**列表（`users_list.go`：`page`、`perPage`∈{25,50,100}、`search`、`sort` 白名单），`GET /users/stats` 给看板汇总。`POST /users/{id}/reset-auth-string`（`requireActiveAdminOrSelf`，设置页供所有人自助重置）、`POST /nodes/{id}/reset-api-secret`（仅 admin）重新随机生成对应凭据并返回（节点 secret 仍脱敏）；重置 Auth String 同样异步扇出 `/kick`。
- `POST /users/{id}/password`（`requireActiveSelf`，`password.go`）：本人设置新面板密码，请求体 `{ password, password_confirm }`，**不要求旧密码**（明确接受的风险）。长度等规则沿用 users collection 的 password 字段，错误码映射为固定消息。保存会刷新 `tokenKey`，其他会话全部失效；响应以空 auth method 返回与登录同形的 `{token, record}` 以保留当前会话，因此不计入 `last_login_*`，OIDC `auth_time` 沿用原会话。不撤销 OIDC 授权、不 kick 节点。
- **admin 全局看板**：`GET /traffic`、`GET /traffic/series`（`from`/`to` 必填，UTC）、`GET /nodes/traffic/summary`、`GET /users/traffic/summary` 是跨用户跨节点的全局聚合（`traffic_panel.go`），与下面单节点维度接口区分。`GET /users/traffic/summary` 按 `sort=total|tx|rx`（默认 `total`，其他值 400）降序，只返回范围内有流量的前 10 个 User，不含其余 User 的汇总。
- `GET /database/stats`、`POST /database/prune`（仅 admin，`database.go`）：查看库体量并按 **90 天 UTC 留存**裁剪 `traffic_hourly`；`traffic_daily` 不裁剪，超过 90 天的查询自动改读日汇总。
- OAuth2 社交账号关联：`GET /users/{id}/oauth-links`、`DELETE /users/{id}/oauth-links/{linkId}`（`requireActiveAdminOrSelf`，`oauth2_links.go`），设置页（本人）与用户详情页（admin）共用。
- passkey：`GET /users/{id}/passkeys`、`DELETE /users/{id}/passkeys/{passkeyId}`（`requireActiveAdminOrSelf`）；注册 `POST /users/{id}/passkeys/registration/{options,finish}`（`requireActiveSelf`）。详见核心决策 #9。
- 节点维度接口 `GET /nodes/{id}/traffic/summary|series`、`GET /nodes/{id}/live` 是**单节点跨用户**视角，仅 admin。
- Current Speed：`GET /users/{id}/current-speed`（admin 或本人）返回该 User 在各可见 Node 上非零的速度与合计；`GET /nodes/{id}/current-speed`（admin）返回 Node 自身速度与速度最高的 10 个 User。两者直接读 `traffic_cursor`，不请求节点，与 Live 无关。
- `GET|PATCH /settings`、`POST /management-api/rotate`、`GET /management-api/openapi.json`、`GET|POST /invitations`、`DELETE /invitations/{id}`、`GET|POST /ignored-connection-ips`、`DELETE /ignored-connection-ips/{id}` 均 admin。`PATCH /settings` 校验注册开关层级（`invitations_enabled` 依赖 `open_registration`；`require_invite_for_open` 依赖 `invitations_enabled`），并在首次置 `management_api_enabled=true` 时生成明文 token 回显一次（见决策 #10）；`POST /invitations` 在 `invitations_enabled=false` 时 400。邀请响应含 `link`（`frontend_url + /register?code=`，未设前端域名则相对路径）。
- Resource Links 接口 `GET /resource-links`（任意已登录用户，只返回 `id` / `title` / `favicon_version`，**不含目标 URL**）；`GET /resource-links/manage`、`POST /resource-links`、`PUT /resource-links/order`、`PATCH|DELETE /resource-links/{id}` 仅 admin、进 OpenAPI。`PUT /order` 的 `{ ids }` 必须恰好覆盖全部链接各一次，否则 409 `resource link order is out of date`，不会半应用。新建与改 URL 时同步抓取标题与 favicon（`internal/linkmeta`，10s 上限）；`title` 缺省用抓取结果，再回退 hostname。
- 公告接口 `GET /announcements`（`page`，每页 20）、`GET /announcements/pinned`、`GET /announcements/{id}` 走 `requireUsableAccount`：**每次请求**都查 `status=active && verified`，因为停用前签发的 token 仍有效；隐藏公告对读者 404。`GET /announcements/manage[/{id}]`、`POST /announcements`、`PATCH|DELETE /announcements/{id}`、`POST /files` 仅 admin。PATCH 的 `html` 与 `content` 必须一起传。`POST /files` 与 `POST /api/mgmt/files` 绑定 `apis.BodyLimit` 覆盖全局 32 MiB 上限，nginx 对这两个路径单独放到 1025m；改上限时三处（迁移 `MaxSize`、`uploads.MaxBytes`、nginx）一起改。
- 通知 Channel 接口 `GET|POST /notification-channels`、`PATCH|DELETE /notification-channels/{id}`、`POST /notification-channels/{id}/test`、`POST /notification-channels/{id}/reveal/{options,finish}` 均仅 admin、进 OpenAPI。列表/CRUD 永不返回 URL 或密文；测试同步调用 pinned `github.com/nicholas-fedor/shoutrrr v0.16.1` 的单 URL 10s timeout，禁用 Channel 也可测试，失败仅返回 `timed_out`/`delivery_failed`。允许服务严格匹配 Beszel 通知指南；私网目标允许（admin 与 node API URL 同一信任边界）。`reveal` 要求已配置且至少一枚 passkey，并用 5min、用后即焚的 `passkey_sessions.kind=sensitive_field_reveal` + `scope=<channel id>` 绑定单一 URL；普通 edit 只能替换、不能预填已保存 URL。
- Monitoring 接口 `GET|POST /monitors`、`GET|PATCH|DELETE /monitors/{id}`、`GET /alerts`、`GET /alerts/summary`、`GET /nodes/{id}/alerts`、`GET /users/{id}/alerts` 均仅 admin、进 OpenAPI。Monitor 可无 Channel；修改 evaluation 字段（含 kind、阈值）会静默 cancel 旧 Alert 并立即重评估。User Monitor 请求传 `evaluation_window_seconds` / `node_scope` / 非空 `node_ids` 返回 400。
- OIDC 接口均进 OpenAPI：`GET|POST /oidc-clients`、`PATCH|DELETE /oidc-clients/{id}`、`POST /oidc-clients/{id}/rotate-secret` 仅 admin；同意页用的 `GET /oidc/requests/{handle}`、`POST /oidc/requests/{handle}/approve` 要求已登录且通过 `oidc.UserMayUse`，`deny` 只要求已登录；`POST /oidc/requests/{handle}/abort` 公开，持有 handle 即可结束请求（`prompt=none` 回 `login_required`，其余回 `access_denied`），与 `/authorize` 共用每 IP 60 次/分钟额度。这四个同意页接口在提供方关闭时 404。`GET /users/{id}/oidc-grants`、`DELETE /users/{id}/oidc-grants/{grantId}` 走 `requireActiveAdminOrSelf`。见决策 #11。
- Email Sendout 接口 `GET /email-sendouts/context`、`GET /email-sendouts/eligible-recipients`、`GET|POST /email-sendouts`、`GET /email-sendouts/{id}`、`GET /email-sendouts/{id}/recipients`、`POST /email-sendouts/{id}/cancel|resend` 均仅 admin、进 OpenAPI。创建与重发在 SMTP 未启用时 503；worker 语义见 backend/README.md 与 ADR-0008。
- Automatic Emails 接口 `GET /automatic-emails`、`GET /automatic-emails/{kind}`、`PUT /automatic-emails/{kind}/template`、`PATCH /automatic-emails/{kind}` 均仅 admin、进 OpenAPI；未知 Kind 404。保存模板时 `ValidateTemplate` 的错误映射为 400；无模板启用、`threshold_percent` 越界（1–99）或用于非 low Kind 均 400。`GET /email-sendouts?source=manual|automatic` 过滤历史，其他值 400，响应带 `source` 与 `automatic_kind`。
- Daily Traffic Report 接口 `GET|PATCH /daily-traffic-report`、`POST /daily-traffic-report/test` 均仅 admin、进 OpenAPI。PATCH 只能新增符合条件的 admin 为收件人，已保存但失去资格的可以保留；开启时须至少有一位符合条件的收件人，否则 400。只有开启或改时间 / 时区才重算 `next_send_at`。`/test` 按请求里的语言与时区发给调用者本人，不读也不改已保存的设置，SMTP 未启用时 503。
- `GET /api/panel/config`（公开）回静态字段（`api_url` 来自 `PANEL_BACKEND_URL_BASE`、`frontend_url`、`version`、`passkeys_enabled`）+ **实时**读 `app_settings` 的 `registration_open` / `registration_require_invite` / `invitations_enabled`，供 `/login`、`/register` 渲染入口；`app_name` 实时取 PocketBase `Settings → Application Name`，前端品牌名、徽标首字母与 `<title>` 都用它（`src/lib/use-app-name.ts`，取不到时回退 `m.app_title()`）。迁移 `1730000031` 把 PocketBase 默认的 `Acme` 改为 `Hysterical Panel`，已自定义的名称不动。
- `live` 接口（用户：`GET /users/{id}/live`；节点：`GET /nodes/{id}/live`）是实时 streams 诊断核心：并发拉可见节点的 `/dump/streams`（5s 超时），把稳定 `user.id` 与全部历史 Auth String 统一归属后，聚合出 `active_streams` / `by_node` / `top_domains`（按 hooked_req_addr 域名聚合）/ `by_connection`（按客户端连接分组）。单节点失败在 `by_node` 标 `error`，不阻塞整体。**不缓存、不入库。** 在线设备数来自 Collector 的最新 `/online` 投影，不属于 live 响应。Top domains 只对已是 IP 字面量的目标做本地 MMDB 查询（`internal/ipmeta`），补 ASN / 国家与 IPv4 的 ipinfo.io 链接，**不做 DNS 解析**。

### OpenAPI

- `GET /api/openapi.json`（无需登录，不含 secret）实时返回 spec；`make openapi` 落地成 `backend/openapi.json` 供前端 `pnpm api:types` 消费。
- spec 由 `dto.go` 结构体 + `openapi.go` 生成。`openapi.go` 对每个 type 用独立 generator，避免 enum 在共享 schema 间串味——加字段枚举时照此模式。

### 公开接口（无需登录）

`POST /api/panel/register` — 自助注册（进 OpenAPI，标记无需鉴权）。访问与是否要码由 `app_settings` + `registrationDecision` 决定；`verified := codeRequired`；经码自动登录（返回 token+record），开放无码发验证邮件并返回 `{requires_verification:true}`（依赖 SMTP，未配 503）。强制 `role=user`/`status=active`，`auth_string` 系统生成。按 IP 限流。邮箱验证由前端 `/verify` 调 PocketBase 内置 `POST /api/collections/users/confirm-verification` 完成（非本项目自建端点）。

`POST /api/panel/passkeys/login/{options,finish}` — passkey 无密码登录（公开，无需先登录）。`options` 发 challenge，`finish` 校验断言成功后签发与密码登录同形的 token+record（仍过 `bindAuthGate` 的 status/verified 门禁）。passkey 未配置时（见决策 #9）这两个端点不可用。

`POST /api/panel/passkeys/confirmation/finish` — 完成密码登录的 Passkey Confirmation（公开）。`challenge_id` 来自密码登录的 401 响应，断言须来自该 User 的 passkey；成功签发与密码登录同形的 token+record（仍过 `bindAuthGate`）。

**OAuth2 登录**：provider 在 `/_/` 的 users collection 里配置。前端登录页读内置 `GET /api/collections/users/auth-methods` 渲染按钮；provider 回调公开的 `GET|POST /api/panel/oauth2-redirect`（不进 OpenAPI），它把 `code` / `state` / `error` 303 转发到 `PANEL_FRONTEND_URL_BASE + /oauth-callback`，前端再调内置 `auth-with-oauth2`。`oauth2_login.go` 拒绝新建用户（403 `no account matches this sign-in`），只按已绑定身份或邮箱匹配已有账号；仍过 `bindAuthGate`。各 provider 回调地址须登记为 `<后端公开地址>/api/panel/oauth2-redirect`，不是 PocketBase 的 `/api/oauth2-redirect`；前后端不同源时须设 `PANEL_FRONTEND_URL_BASE`。Apple 的 `form_post` 由 POST 分支接收。「社交账号登录」区域的关联管理走 `/users/{id}/oauth-links`，见上方面板接口。设置页可主动关联未关联的 provider：前端带当前 session token 调 `auth-with-oauth2`，PocketBase 优先关联到 token 对应用户，与邮箱无关；身份已属于其他用户时 hook 返回 409，不切换账号。详见 backend/README.md。

`POST /api/mgmt/users`、`GET /api/mgmt/users`、`/api/mgmt/subscription-types`、`/api/mgmt/users/{id}/subscriptions*`、`/api/mgmt/nodes*`、`/api/mgmt/announcements*`、`/api/mgmt/files*` — Management API（公开但 Bearer 鉴权，未启用返回 404；见决策 #10）。供外部系统按 id/email/auth_string 查号或建号，读取可用 Type、列出 / 授予 / 加额 / 终止或取消订阅，以及新增 / 修改 / 开启 / 关闭 / 测试 / 软删除节点，**不进 `/api/openapi.json`**，契约见 `GET /api/mgmt/openapi.json`（同一个 token）。Connected App 拿到的 `sub` 即 User ID，用 `?id=` 查。

`/api/oidc/*` — OIDC Provider 协议端点（discovery、jwks、authorize、token、userinfo、revoke），由 Connected App 与浏览器调用，**不进 OpenAPI**，关闭时 404。`/authorize` 校验后 303 到前端 `/oidc/authorize?request=<handle>`，同意页响应头带 `frame-ancestors 'none'` 与 `Referrer-Policy: no-referrer`。见决策 #11 与 backend/README.md。

`POST /api/resource-links/{id}/visit` — 公开、无鉴权：单条 SQL UPDATE 原子地把 `visit_count += 1`、写 `last_visited_at`，返回 `{ url }`；未知 id 404。列表响应不含目标 URL，前端 `/l/{id}` 服务端路由调用它拿到 URL 后再跳转。

`GET /api/resource-links/{id}/favicon` — 公开、无鉴权：返回保存的图标字节，`Content-Type` 用抓取结果，`Cache-Control: public, max-age=86400`，`ETag` 为 `favicon_hash`；`If-None-Match` 命中返回 304，未知 id 或无图标 404。**已接受的风险**：图标原样从面板 origin 提供，SVG 也在允许范围内，而 `/api/resource-links/*` 不带 CSP；浏览器实际加载的是前端代理 `/l/:id/favicon`，它同样不带 CSP；面板 token cookie 不是 HttpOnly，恶意 SVG 因此可在面板 origin 执行脚本。这是明确的产品取舍（链接由 admin 添加，但目标站点内容仍是外部输入），不要擅自加内容消毒或收紧格式而破坏图标保真。

**邮箱验证码登录**：在 `/_/` 的 users collection 启用 OTP（不是 MFA），登录页读 `auth-methods` 的 `otp.enabled` 显示入口，走内置 `request-otp` → `auth-with-otp`，仍过 `bindAuthGate`。`otp_login.go` 在 SMTP 未启用时返回 503，并让非 active 用户拿到与未知邮箱相同的假 `otpId`、不发信。未验证用户用验证码登录后 PocketBase 会置 `verified=true` 并重置密码。登录页与设置页的 OAuth2 按钮按 PocketBase provider 名显示单色品牌图标（`components/oauth-provider-icon.tsx`，`simple-icons`），通用 `oidc*` 等认不出的 provider 不显示图标。详见 backend/README.md。

**找回密码**（无自建后端代码，纯走 PocketBase 内置）：前端 `/forgot-password` 调内置 `POST /api/collections/users/request-password-reset`（`{email}`，恒 204，内置反枚举 + 2 分钟重发节流）；`/reset-password?token=` 调内置 `POST /api/collections/users/confirm-password-reset`（`{token,password,passwordConfirm}`，成功且 token 邮箱匹配会顺带置 `verified=true`）。两端点不触发 `OnRecordAuthRequest`，不受 `bindAuthGate` 阻挡（`disabled` 用户可重置但仍无法登录）。前端函数在 `src/api/auth.ts` 的 `requestPasswordReset`/`confirmPasswordReset`。**部署须一次性配置**：把 PocketBase `Settings → Application URL` 设为前端域名，并把 users collection 的 **Reset password** 邮件模板链接由默认的 `{APP_URL}/_/#/auth/confirm-password-reset/{TOKEN}` 改成 `{APP_URL}/reset-password?token={TOKEN}`，否则邮件链接落到 PocketBase 后台而非前端重置页。该模板邮件走内置 SMTP，不经 `mailer.go`。

`POST /api/hysteria/auth` — Hysteria 2 节点 `auth.type: http` 回调，每次客户端连接时触发。按请求体 `auth` 匹配 Current Auth String，命中且 `status=active` 且 `verified=true` → `200 {"ok":true,"id":"<user.id>"}`；Retired/未知值 401；存在但 disabled、未验证或无可用订阅 403；缺 `auth`/非法 JSON 400；所有拒绝的 body 都是 `{"ok":false}`。返回稳定 User ID，使节点统计与 Kick 不再持有凭据。成功鉴权仍异步更新 `last_connected_at` / `recent_connections`。两个回调都把原始请求体（最多 2000 字节）经 `pbLogMeta` 写进 PocketBase 请求日志的 `data.meta.body`，**其中包含明文凭据**，这是产品决定；stdout 日志仍不写凭据值。该路由不进 OpenAPI。

`POST /api/anytls/auth` — [anytls fork](https://github.com/geekdada/anytls-go/tree/feat/stats-and-http-auth) 节点 `auth.type: http` 回调。与 Hysteria 回调共用 `handleNodeClientAuth`；唯一区别是 AnyTLS 发送 `hex(sha256(password))`，后端匹配 Current `auth_string_anytls_hash`。成功同样返回 `user.id`，Retired hash 不再认证；用户的 AnyTLS password 仍与 Hysteria Auth String 共用。同样不进 OpenAPI。

> 邮件走 PocketBase 内置 SMTP（`/_/` 后台配置，无新增 env）。`mailer.go` 在 `SMTP.Enabled=false` 时不发信：邀请接口仍返回 `link` 供手动分享，开放无码注册因依赖验证邮件而不可用。

## 前端（./frontend）

- 设计语言以**仓库根** `PRODUCT.md` 的 **Design Language** 为唯一来源（Linear 风、默认 follow `prefers-color-scheme`，**但提供 Light / Dark / System 手动切换**——`theme-toggle.tsx` 写 localStorage `hp:theme`，`__root.tsx` 内联 head 脚本做 SSR 防闪 + 跟随系统切换）。token 落在 `src/styles/globals.css`（覆盖 HeroUI v3 默认），改设计就改那里。`PRODUCT.md` 的“Avoid”列了要躲开的 AI-dashboard 套路（hero metric 卡片、卡片网格、渐变文字、玻璃拟态、UI 文案里的破折号等）。
- **类型化 API**：`src/api/client.ts` 用 `openapi-fetch` + 生成的 `schema.d.ts`（`paths`）。不要手写请求/响应类型；改后端契约后跑 `pnpm api:sync`。
- **数据获取走 TanStack Query**：query/mutation 集中在 `src/api/queries.ts`，`query-provider.tsx` 挂 client。组件别直接调 `client.ts`，复用既有 hooks。
- **表单一律用 TanStack Form**：字段值与校验放进 `@tanstack/react-form` 的 `useForm`，用 `form.Field` 渲染字段，用 `form.Subscribe` 读取派生状态（如提交按钮是否可用）。不要用 `useState` 拼表单状态。参考 `src/routes/nodes/new.tsx`、`src/routes/settings/emails/new.tsx`。
- **i18n 走 Paraglide**：UI 文案全部来自 `~/paraglide/messages.js`（如 `m.theme_light()`），源在 `messages/{en,zh-cn}.json`。**新增文案必须两个 locale 同步加键**，否则 `pnpm i18n:check` / CI 失败；locale 由 `locale-toggle.tsx` 切换。不要在组件里硬编码可见文案。
- **Email Sendout 编辑器**：`src/emails/` 用 `@react-email/editor`（TipTap）在浏览器里生成最终邮件 HTML/text（自定义 `serializerPlugin.BaseTemplate` 套固定外框，en/zh-cn 文案走 Paraglide 的 `{ locale }` 参数），后端原样存储发送（ADR-0008）。编辑器只在客户端加载（`lazy` + `useMounted`），画布恒为浅色，浮层菜单的 `--re-*` 变量在 `globals.css` 映射到面板 token。邮件 HTML 只在 `sandbox=""` 的 iframe 中展示。
- **鉴权**：登录、刷新、改密与经邀请码注册均由后端 `auth_cookie.go` 通过 `Set-Cookie` 下发 **`HttpOnly`、`SameSite=Lax` 的 `hp_auth` cookie**，`Max-Age` 直接对齐 PocketBase JWT 剩余有效期（上限 400 天，无 7 天人为封顶，且不受 Safari `document.cookie` 7 天限制）。浏览器端 API 与 XHR 上传以 `credentials: "include"` 自动携带 cookie，JS 不保存也不读取 token；后端 cookie 中间件校验同源 / 受信任 `Origin` 与 `Sec-Fetch-Site` 防 CSRF，并在 OAuth2 关联时凭 `X-Panel-OAuth-Link: 1` 区分登录与关联。SSR 端通过 `createIsomorphicFn` 读入站请求 cookie 并以 `Authorization` 转发给内部后端，经 `GET /api/panel/session` 校验并把 `{ user, iat, exp }` 注入 `QueryClient` 脱水到客户端；登出调公开的 `POST /api/panel/logout`。兼容旧版 JSON `hp_auth` / `pb_auth` cookie，旧会话在挂载时自动触发一次 `auth-refresh` 无感升级为 `HttpOnly`。
- **路由守卫**：`src/api/guards.ts`，在路由 `beforeLoad` 里用，与后端守卫对齐（非 admin 访问 admin 页 → 跳自己的账号页）。
- 路径别名 `~/*` → `src/*`；`VITE_API_BASE_URL` 指向后端（dev 默认 `http://localhost:8090`，见 `.env.local`）；`__APP_VERSION__` 由 vite 从根 `VERSION` 注入。
- `vite.config.ts` 有一条仅 dev 生效的 `server.proxy`：把 `/l/:id/favicon` 转到后端 `/api/resource-links/:id/favicon`。Nitro 的 dev 中间件把带 `Sec-Fetch-Dest: image` 的请求当静态资源处理、不进应用路由，不加代理图标在 `pnpm dev` 下 404；生产构建不受影响。
- **公告编辑器**（`src/announcements/`）：文档里只存后端接受的相对路径 `/api/files/files/...`，画布经 node view 拼上面板 API origin 显示（前后端可能不同源）。图片类型插入 `img`，其他文件插入带 `download` 与 `?download=1` 的链接。上传走 `src/api/uploads.ts` 的 XHR（fetch 拿不到上传进度），插入位置随后续编辑映射。正文样式 `.announcement-body` 在 `globals.css`，编辑器与阅读页共用。阅读页 `/announcements/$id` 用 `withPanelFileOrigin` 给正文里的 `/api/files/` 路径补上 API origin 后直接渲染（后端已清洗）；用户页的置顶列表在 `components/announcements.tsx`。
- 资源链接排序用 `react-aria-components` 的 `GridList` + `useDragAndDrop`（HeroUI 没有 GridList）；拖动只从左侧把手开始。`react-aria-components` 仍锁定为 HeroUI 依赖的同一版本，升级时两者一起升。

## 运行与安全

本地推荐：`cp .env.example .env` → 编辑 `PANEL_MASTER_KEY` → `direnv allow` → `make serve`（详见 `backend/README.md`）。PocketBase 不读 `.env`；变量须进入进程环境。`internal/config` 用 caarlos0/env 解析。

| 变量 | 必填 | 说明 |
|---|---|---|
| `PANEL_MASTER_KEY` | 是 | 经 SHA-256 派生 256 位 AES key，加解密节点 secret、通知 Channel URL 与 OIDC 签名私钥。**换 key → 已存 secret 全部解不开**，迁移环境要带原 key。生成 schema 时可传占位（`make openapi` 用 `PANEL_MASTER_KEY=skip`） |
| `PANEL_FRONTEND_URL_BASE` | 否 | 面板 UI 的 CORS 来源（`http://` / `https://`，无路径）；未设置则 `*`。写入 `apis.ServeConfig.AllowedOrigins` |
| `PANEL_BACKEND_URL_BASE` | 否 | 公开 API 来源，经 `GET /api/panel/config` 的 `api_url` 回给前端；未设置则省略该字段，前端回退同域 / 构建期配置 |
| `PANEL_POCKETBASE_ADMIN_URL` | 否 | 用户菜单「PocketBase 管理」打开的地址，用于公网访问不到 `/_/` 的部署；填完整 URL，原样使用、不补路径。未设置则用面板 API 来源的 `/_/`。可能是内网地址，因此只经仅 admin 的 `GET /settings`（`pocketbase_admin_url`）返回，**不要放进公开的 `/config`** |
| `PANEL_SSR_API_BASE_URL` | 否 | 前端 Nitro SSR 进程访问后端的运行期地址；Docker Compose 默认 `http://backend:8090` |
| `PANEL_LOG_LEVEL` | 否 | 前端 Nitro SSR 服务端日志级别（`error` / `warn` / `info` / `debug`），默认 `info`；只影响服务端 stdout/stderr，不进浏览器 |
| `PANEL_CORS_MAX_AGE` | 否 | 预检缓存 `Access-Control-Max-Age`（秒），默认 `7200`；`0` 关闭 |
| `PANEL_COOKIE_DOMAIN` | 否 | `HttpOnly` 登录 cookie 的可选 `Domain`（前后端分属同一父域的不同子域时配置，如 `.example.com`；留空为 host-only） |
| `PANEL_WEBAUTHN_RP_ID` | 否 | passkey 的稳定 Relying Party ID（通常是面板域名，无端口/协议）|
| `PANEL_WEBAUTHN_ORIGINS` | 否 | passkey 允许的精确前端 origin，逗号分隔。**与 `PANEL_WEBAUTHN_RP_ID` 都未设、且无静态面板 origin 时 passkey 整体禁用** |
| `PB_DATA_DIR` | 否 | PocketBase 数据目录，默认 `./pb_data`；CLI `--dir` 优先级更高 |
| `MMDB_DIR` | 否 | IP 元数据 MMDB 目录，默认 `./mmdb`，需含 `ipinfo_lite.mmdb`。缺失/损坏会让服务**启动失败**（避免静默丢 ASN/国家信息） |
| `PB_ENCRYPTION_KEY` | 否 | PocketBase 设置库加密密钥，须 **32 字符**；未设则设置库明文存储 |

- `api_secret` 绝不能明文返回给前端，也不要写进日志。Hysteria API 调用都带 `Authorization: <secret>` header。
- 首次启动先按提示创建 PocketBase superuser，再在后台 `/_/` 的 `users` collection 创建首个面板用户（`role=admin`、`status=active`、`verified=true`）；create request hook 自动生成 Current Auth String。

### Docker / 发布

- `backend/Dockerfile` 多阶段构建（`CGO_ENABLED=0`，alpine，非 root `panel` 用户），监听 `0.0.0.0:8090`，数据卷 `/app/pb_data`，把 `mmdb/` 拷进镜像。`PANEL_MASTER_KEY` 仍必填。
- `frontend/Dockerfile` 多阶段构建（Go 生成 OpenAPI → pnpm build → Nitro `.output`，非 root `panel` 用户），监听 `0.0.0.0:3000`。构建上下文为仓库根目录，按根目录的 workspace 锁文件 `--filter` 安装前端依赖；CI 默认空 `VITE_API_BASE_URL`（同域反代）。
- 镜像由 `.github/workflows/release.yml` 在 release PR（变更 `VERSION`）合入 `master`、push `v*.*.*` tag 或手动 `workflow_dispatch` 时构建并推 GHCR（`ghcr.io/<repo>-backend` / `-frontend`，多架构 amd64+arm64）；两个镜像都推成功后自动打 `v<VERSION>` tag（如尚不存在）并发布 GitHub Release（正文含各镜像 `docker pull` 命令）。不改 `VERSION` 的普通提交与 PR 不触发。CI 会校验 `VERSION` == `frontend/package.json` version。
- 根目录 `docker-compose.yml` + `deploy/nginx/default.conf`：本地全栈（nginx 反代 `/api` 与 `/_/` 到后端，其余到前端）。

## 开发约定

- 新增或写入 datetime 字段时默认 **UTC**；勿用 `time.Now()` 无 `.UTC()` 落库。
- 改动后端后至少跑 `go build ./...` 和 `go vet ./...`，确保零告警；改了接口契约要 `make openapi` + 前端 `pnpm api:sync`。
- 验证启动：带 `PANEL_MASTER_KEY` 跑 `serve`，确认 collection 建出、未授权访问 `/api/panel/*` 返回 401。
- 已有测试覆盖 `internal/config`、`internal/ipmeta`、`internal/linkmeta`（标题 / 图标抓取与各项上限）、`internal/sendouts`（queue/worker），及 `internal/api` 的 live 聚合 / register / kick / database / users_list / recent_connections / auth_string_anytls_hash / email_sendouts / resource_links / openapi_resource_links，`internal/monitoring` 的 User Monitor 生命周期与通知文案，以及 `internal/oidc`（授权请求、同意、code / token、重放、签名密钥、清理）与 `internal/api` 的 `oidc_*` / management_api 接口；继续补测优先 `collector.delta`（reset 边界）和 live 聚合逻辑。
- **改前端可见文案务必 `messages/en.json` 与 `messages/zh-cn.json` 同步加键**，并 `pnpm i18n:check`；新增组件不要硬编码文案。
- 字段名、collection 名、API 契约一旦定下前端会依赖，改动需同步更新 `dto.go` / OpenAPI / README 并通知前端。

## Agent skills

### Issue tracker

GitHub Issues via `gh`; external PRs are not a triage surface. See `docs/agents/issue-tracker.md`.

### Triage labels

Canonical names: `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: root `CONTEXT.md` + `docs/adr/`. See `docs/agents/domain.md`.
