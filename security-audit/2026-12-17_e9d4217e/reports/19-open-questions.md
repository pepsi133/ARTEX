<!-- Raw report of a read-only audit subagent (Claude Opus 5.5). Scope 19-open-questions: stdio MCP over the HTTP API, Turbo default for new tasks, chat bridge defaults, uid drop in compose, commit e9d4217e. See ../REPORT.md for the cross-checked conclusions. -->

# Scope 19 audit report: the four open questions (Q-a to Q-d) on MCP stdio, Turbo defaults, the chat bridge and the uid drop

## 1. Verdict

**No malware found, but there are risks.** In default mode the panel does not start a stdio MCP command, the chat bridge is off, and agent processes drop to uid 10001. The main risk: Turbo mode, which approves a task's approval requests automatically, is on by default for new tasks, and the web form says "Off by default".

## 2. Findings and answers

| ID | Severity | file:line | What the code does | Why it matters to the operator | Confidence |
|---|---|---|---|---|---|
| Q-a | INFO (answer) | `server/server_mgmt.go:1065-1097`, `server/mcpdiscover.go:53-55,86-89` | In default mode `POST /api/mcp` stores a stdio row and returns 200, but does not start it. Discovery refuses first: `if sandboxBlocksStdioMCP(m) { return fmt.Errorf("stdio MCP servers are not started on the panel while ARTEX_SANDBOX=required...` | The command never runs in the panel in default mode. The failure is only logged (`slog.Error` at `server_mgmt.go:1092`). | Confirmed |
| Q-b | **MEDIUM** | `server/server.go:2095`, `web/.../tasks/_state/create-task-sheet.reducer.ts:123`, `server/orchestration.go:383` | `Turbo: req.Turbo == nil \|\| *req.Turbo`. The web form starts at `turbo: true`. Tasks that agents spawn are always `Turbo: true`. The form text says the opposite: "Off by default" (`tasks/page.tsx:3718`), and `api.ts:448` says `// omitted = off`. | Every new task approves its tool "ask" prompts and its target-gate requests automatically (it pins new target addresses) unless the operator switches Turbo off. Upstream commit `782f13fd` (2026-12-12) made this change on purpose: "enable task-level Turbo mode by default". | Confirmed |
| Q-c | INFO (answer) | `db/migrations/0015_chat_bridges.sql:19`, `0018_chat_bridge_share_text.sql:9`, `server/chatbridge_api.go:120` | `enabled BOOLEAN NOT NULL DEFAULT false` and `share_text BOOLEAN NOT NULL DEFAULT false`. No `chat_bridges` row is seeded, and the poll loop does nothing without one (`server/chatbridge.go:199-203`). | Off on a fresh install. Nothing is sent to Telegram until an operator enables a bridge. | Confirmed |
| Q-d | INFO (answer) | `cmd/artex/main.go:118,252,280`, `server/execpriv.go:26,51-66`, `server/isolation_unix.go:66-67`, `server/isolation.go:85-86` | The default `-exec-uid` is `server.DefaultExecUID` (10001). The panel runs as root, so the drop is on. If the drop is off, the isolation self-test fails and startup stops unless `ARTEX_ALLOW_UNISOLATED=1` is set. | The uid drop is active by default. Compose does not set the escape variable. | Confirmed |
| N1 | MEDIUM | `server/orchestration.go:373-384` | `spawn_task` creates child tasks with `Turbo: true, TurboChangedBy: "system"`, whatever the parent task's setting. | A task the model creates starts with automatic approvals, even when the operator turned Turbo off on the parent. | Confirmed |
| N2 | LOW | `server/sharedbrowser_guard.go:27-33,59-84`, `server/assembly.go:104-124`, `server/mcpdiscover.go:62-66` | The shared-browser exception to the stdio ban checks only `m.Name == "browser"`, `Transport == "stdio"`, the substring `@playwright/mcp` or `playwright-mcp` in the command line, and a loopback `--cdp-endpoint`. It never checks `m.Command`. | Needs the opt-in `ARTEX_SHARED_BROWSER=1` (default false, `cmd/artex/main.go:122`). A signed-in user can then edit the `browser` row (for example command `sh`, args `-c "<cmd> # @playwright/mcp"`), and the panel container runs that command as uid 10001 in required mode. The agent tools `create_mcp` and `update_mcp` cannot do this: they refuse stdio (`platform_tools.go:382,402`). | Confirmed by reading; not executed |
| N3 | INFO | `server/perm/perm.go:12-17`, `server/routes.go:43-60` | There are only two permission levels, `Public` and `Authenticated`, and no roles. | Any signed-in user can manage MCP servers, chat bridges and tasks. | Confirmed |
| N4 | INFO | `mcphttp/ssrf.go:66-67` | The block list for panel-side HTTP/SSE MCP dials covers loopback, link-local, metadata, unspecified and multicast addresses, but not RFC1918. | An HTTP MCP URL can reach private compose services from the panel. Agents can only set one through `create_mcp`/`update_mcp`, which need a human approval even in Turbo (`intercept/persistence.go:17,55-58`). | Plausible |
| N5 | INFO | `docker-compose.yml:139-151`, `Dockerfile.runner:17-21` | The runner image has no `USER` line, so it runs as root. It mounts `/var/run/docker.sock` with `cap_drop: ALL` + `CHOWN` and `no-new-privileges`. | Access to docker.sock is equivalent to root on the host. This is by design, and the runner is the only service that holds the socket. | Confirmed |
| N6 | INFO | `server/isolation.go:23-25` vs `:85-86` | The comment says a non-root start goes on degraded "without any flag". The code fails closed. | Only the documentation is wrong; the code is the stricter of the two. | Confirmed |
| N7 | INFO | `create-task-sheet.reducer.ts:64` vs `:123` | The comment says "off by default, and only sent when on". The value is `true`, and `page.tsx:3282` always sends it. | Misleading text next to a safety switch. | Confirmed |

I found no text in the files I read that addresses an AI agent, a reviewer or an auditor.

### Q-a in detail: MCP routes, callers and exec chain

**Is the mode really "required" by default?**
- `sandbox/types.go:224-233`: `case "", ModeRequired: return ModeRequired`.
- `cmd/artex/main.go:311` passes the mode to `server.WithSandbox`.
- `server/server.go:242-249` installs `agent.SetSandboxExecutor(&agent.SandboxExecutor{Mode: s.sandboxMode,...})` whenever the mode is non-empty, which it always is.
- So `agent.SandboxRequired()` (`agent/sandbox.go:60-63`) is true. Compose also sets `ARTEX_SANDBOX: ${ARTEX_SANDBOX:-required}` (`docker-compose.yml:106`).
- The check `m.Transport == "" || m.Transport == "stdio"` is exact. Any other transport string (for example `STDIO`) falls to `unknown transport` in `connectMCP` and is not executed.

**Callers of `discoverAndCacheMCP`.** All of them pass through the check at `mcpdiscover.go:87`:
1. `POST /api/mcp` → `pgSaveMCP` (`server.go:1130`, `perm.Authenticated`). Runs only on a new, enabled row (`server_mgmt.go:1088-1091`).
2. `POST /api/mcp/{id}/refresh` → `pgRefreshMCP` (`server.go:1133`, Authenticated). For stdio it returns 502 with the refusal (`server_mgmt.go:1138`).
3. `POST /api/sync/scopesentry/datasource` → `syncSSDatasource` (Authenticated). Creates an `http` row and calls discovery at `sync_scopesentry.go:158`.
4. Startup: `discoverEmptyMCPsOnStartup` (`server.go:381`) skips blocked rows (`mcpdiscover.go:124`).

There is no separate test-connection route for MCP. The routes at `server.go:1129-1133` are list, save, delete, tools and refresh.

**Callers of `sandboxBlocksStdioMCP`:**
- `connectMCP` (`mcpdiscover.go:26`): sends stdio to `connectTaskMCP`, which goes to the runner.
- `discoverAndCacheMCP` (`:87`), startup (`:124`).
- The agent tools `create_mcp` and `update_mcp` (`platform_tools.go:382,402`).

**Later paths that use a stored stdio row:**
- Agent session build (`server/assembly.go:93-124`). `connectMCP` → `connectTaskMCP` (`mcp_sandbox.go:100-121`) sends a `sandbox.MCPRequest{Server, Method, Name, Input,...}` (`sandbox/mcp.go:73-84`). The request carries no command. The runner uses its own `ARTEX_MCP_PROFILES_FILE` profiles (`cmd/artex-runner/main.go:154`), so the stored `command` is never executed in required mode.
- The only panel-side stdio exec is the shared-browser exception (N2, opt-in). Its chain is: agent run → `wireAgentAugment` closure (`assembly.go:93`) → `isSharedBrowserMCP` → `prepareSharedBrowserMCP` → `connectPreparedSharedBrowserMCP` (`mcpdiscover.go:62`) → `connectLocalStdioMCP` (`:73`) → `execDropCommand` (`execpriv.go:122-131`, which wraps the command in `artex __artex-exec-drop 10001 10001 -- <cmd>`) → `mcp.NewStdioClient` (`mcpdiscover.go:81`) → `runDropShim` (`execpriv_unix.go:786-809`) → `syscall.Exec`.

**Who can reach these routes:** any signed-in session. There are no roles (N3).

### Q-b in detail: effective Turbo default for each creation path

| Creation path | Effective Turbo | Evidence |
|---|---|---|
| Database column | `DEFAULT false` | `db/schema.sql:587`. Never used for a new task, because the INSERT always passes `opts.Turbo` (`db/tasks.go:322-327`). |
| API, field omitted or null | **ON** | `server.go:2095`. The test at `server/turbo_test.go:18` asserts "omitted means on". |
| Web UI, untouched form | **ON** | The reducer starts at `turbo: true` (`reducer.ts:123`). After a task is created the form resets to `initialCreateTaskForm`, still true (`:183`). The value is always sent (`page.tsx:3282`). The label says "Off by default" (`page.tsx:3718`). |
| Web templates | **ON** | `templateApplied` replaces only description, goal, category and intercept rules (`reducer.ts:90,158-160`). |
| Agent `spawn_task` | **ON**, always | `orchestration.go:383` |
| `Manager.CreateTask` (legacy) | off | `server/manager.go:1364-1366` leaves Turbo unset. Only tests call it. |
| Chat bridge, scheduler | none | Neither creates tasks. The only non-test callers of `CreateTaskWithOptions` are `server.go:2084` and `orchestration.go:373` (via `manager.go:1374`). |

**What Turbo approves.** It approves classic "ask" decisions and target-gate requests: `intercept/intercept.go:1366-1405`, `db/turbo.go:45-101`. It never approves:
- persistence tools (custom tools, MCP, skills), which are marked `HumanOnly` (`intercept/persistence.go:55-58`);
- asks next to a deny rule (`intercept.go:1003,1011`).

It does not widen sandbox egress. `taskSandboxRunInfoChecked` reads only `task_scope ... approved_by_operator=true`, frozen company grants and task allow rules (`server/sandbox.go:222-288`). It does not read target pins.

### Q-c in detail: chat bridge and notifications

- **Telegram bridge.** Starts off: `enabled` defaults to false (migration 0015:19), and the web form defaults to `enabled: b?.enabled ?? false` and `shareText: b?.share_text ?? false` (`chat-bridge-page.reducer.ts:18,23`).
- **What turns it on:** a signed-in user's `PUT /api/chat-bridges/{kind}` with `enabled=true`, a `bot_token` and an allow-list (`chatbridge_api.go:120-172`).
- **Who is served:** only chats in `allowed_chats`. An empty list serves no one (migration 0015:7-8).
- **`share_text`:** defaults to false (migration 0018:9, `chatbridge_api.go:120`). With it off, the bot sends only fixed wording.
- **Approval push loop** (`server.go:350`): uses `openBridge`, which fails with `errChatBridgeGone` when the bridge is disabled (`chatbridge.go:352-353`).
- **Notification channels** (Telegram, DingTalk, Feishu, WeCom, webhook, email): the channel row defaults to `enabled DEFAULT true` (`db/schema.sql:1501`), but no channel row is seeded. A grep for `INSERT INTO notification_channels` finds only the API path `db/notification.go:169` and a test. So nothing is sent until an operator creates a channel.

### Q-d in detail: the uid drop in the default compose deployment

**Startup path:**
- Compose does not override the entrypoint.
- The Dockerfile has `ENTRYPOINT ["/app/start.sh"]` and `CMD ["-addr", ":8787", "-proxy", ":8788"]` (`Dockerfile:350-351`).
- `start.sh:46` runs `"$BIN" "$@"`.
- `-exec-uid` is not passed. Its flag default is 10001 (`main.go:118`), so `explicit` is false. `ResolveExecPrivilege` enables the drop because the panel runs as root (`execpriv.go:59-66`).

**How the drop is applied:**
- Custom tools: `SysProcAttr.Credential` (`execpriv_unix.go:44-51`, called at `customtool.go:694`).
- Shared-browser Chromium: the same mechanism (`sharedbrowser.go:423-424`).
- Norma's Bash and shell: a `bash` symlink placed first on PATH (`execpriv_unix.go:687-723`). The shim calls `setgroups`, `setgid` and `setuid`, then checks the result (`:823-842`).
- MCP stdio: the drop shim (`:786-809`).
- `no_new_privs` is set by the shims. The code itself says it is missing for custom tools (`:765-766`); `no-new-privileges:true` in compose (`docker-compose.yml:47-48`) and the setuid strip (`Dockerfile:337`) cover that gap.

**Default paths that skip the drop:**
- `-exec-uid=-1`, or a server that is not root: the self-test then fails (`isolation_unix.go:66-67`) and startup stops (`isolation.go:85-86`) unless `ARTEX_ALLOW_UNISOLATED=1` or `-dev-insecure-no-isolation` is set. Neither appears in `docker-compose.yml`.

**Processes that run as root:**
- Panel: `/bin/sh /app/start.sh` (PID 1) and `/app/artex` (root by design, `execpriv.go:12`).
- Runner: `artex-runner`, root in its container, with only CHOWN and with docker.sock.
- Postgres: the upstream image entrypoint starts as root (plausible; the image is pinned by digest, `docker-compose.yml:12`).

**Processes that run as 10001:** the worker (`Dockerfile.worker:151`), the egress proxy (`Dockerfile.egress-proxy:18`), and all agent children of the panel.

## 3. External network destinations in scope

| Destination | file:line | Purpose | Integrity |
|---|---|---|---|
| `https://api.telegram.org` (or a configured `base_url`) | `chatbridge/telegram.go:25`, `notify/telegram.go:101` | Bot polling and notifications, only when configured | TLS only, no pin. Changing `base_url` forces the token to be entered again (`chatbridge/config.go:55-69`). |
| npm registry: `@playwright/mcp@0.0.86`, `@playwright/cli@0.1.25`, `playwright@1.65.1`, and Chromium downloads | `Dockerfile:300-312` | Image build only | Versions pinned; no hash or signature check visible |
| Base images (node, golang, debian, python, postgres) | `Dockerfile:16,31,75,166`, `Dockerfile.runner:3,17`, `docker-compose.yml:12` | Build and run | Pinned by sha256 digest |
| User-configured MCP HTTP/SSE URLs | `server/mcpdiscover.go:37,42` | MCP tools | TLS unless `insecure`; SSRF guard as in N4 |

## 4. Coverage

- **Denominator:** this scope is four questions, not a file set. The repository has 2072 tracked files (`git ls-files | wc -l`).
- **Read in full:**
  - Server: `server/mcpdiscover.go`, `server/mcp_sandbox.go`, `server/routes.go`, `server/perm/perm.go`, `server/execpriv.go`, `server/execpriv_unix.go`, `server/execpriv_other.go`, `server/isolation.go`, `server/chatbridge.go`
  - Chat bridge and Turbo storage: `chatbridge/config.go`, `db/chat_bridges.go`, `db/turbo.go`
  - Deployment: `start.sh`, `Dockerfile.runner`, `docker-compose.yml`
  - Migrations: `db/migrations/0015_chat_bridges.sql`, `db/migrations/0018_chat_bridge_share_text.sql`
  - Web: `create-task-sheet.reducer.ts`
- **Read in part:**
  - `server/server_mgmt.go:1040-1160`; `server/server.go` (200-300, 340-352, 1100-1160, 1985-2135); `cmd/artex/main.go:100-360`
  - `server/assembly.go` (1-140, 488-520); `server/platform_tools.go:340-420`; `server/sync_scopesentry.go:120-170`; `server/sharedbrowser_guard.go` (1-140, 270-310)
  - `server/orchestration.go:330-400`; `server/engine.go` (210-245, 1670-1750); `server/sandbox.go` (40-60, 140-320); `server/chatbridge_api.go:100-175`; `server/isolation_unix.go:55-75`
  - `sandbox/types.go:215-290`; `sandbox/mcp.go:73-90`; `agent/sandbox.go:50-80`; `db/config.go:960-1010`; `db/tasks.go:300-335`
  - `intercept/intercept.go` (990-1015, 1340-1425); `intercept/persistence.go:17-75`; `mcphttp/ssrf.go:55-70`; `Dockerfile:280-351`
  - Web: `tasks/page.tsx` (3195-3290, 3700-3722); `web/src/lib/api.ts:440-475`; the chat-bridge reducer (1-40)
- **Searched only:** the other compose overlays and Dockerfiles (USER, ENTRYPOINT, privileged and similar keys), and the `exec.Command` sites under `server/`, `agent/`, `cmd/artex/`, `intercept/`, `db/`, `mcphttp/`, `config/`, `notify/` and `chatbridge/`.
- **Not opened:** Helm charts, `sandbox/docker.go` (only grepped), `cmd/artex-runner`, the egress-guard overlay.

**Absence claims, each with the search and a positive control:**
- *No other route starts MCP discovery:* `/usr/bin/grep -rn "discoverAndCacheMCP"`. Control: it found `server_mgmt.go:1091` and `sync_scopesentry.go:158`.
- *No other panel exec site in non-test code:* `/usr/bin/grep -rnE 'exec\.Command(Context)?[(]|syscall\.Exec[(]|os\.StartProcess'`. Control: it found `customtool.go:685`, `sharedbrowser.go:422`, `isolation_unix.go:368`, `execpriv_unix.go:848`, `envseal_linux.go:36`.
- *No other task creator:* `/usr/bin/grep -rnE '[.]CreateTask(WithOptions)?[(]' --exclude=*_test.go`. Control: it found `server.go:2084` and `orchestration.go:373`.
- *No seeded chat bridge or notification channel:* grep for `INSERT INTO chat_bridges` and `INSERT INTO notification`. Control: it found the API inserts at `db/chat_bridges.go:101` and `db/notification.go:169`.

## 5. Things I could not determine

- **The Norma library** (`github.com/Autumn-27/norma`) is not in the repository: `NewStdioClient`, Bash and Monitor. Reading the module source at the version pinned in `go.sum` would settle what they do.
- **Whether the runner validates `MCPRequest.Server` against its profile file and refuses unknown names.** Reading `sandbox/docker_mcp.go` and `cmd/artex-runner/main.go` would settle it.
- **Whether the Postgres image drops root**, and what actually runs at runtime. Running `docker top` on a test deployment would settle it.
- **Whether the Turbo default and the "Off by default" text were meant to disagree.** Only the upstream maintainers can answer. The operator should send `"turbo": false` explicitly, or switch it off in the form, for every task.
