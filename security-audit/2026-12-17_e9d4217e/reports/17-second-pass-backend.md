<!-- Raw report of a read-only audit subagent. Scope 17-second-pass-backend: second pass over backend code that the first pass only pattern-searched, commit e9d4217e. See ../REPORT.md for the cross-checked conclusions. -->

# Second-pass malware hunt: server / sandbox / cmd / notify / db scope

## 1. Verdict

No malware found in the code I read: no backdoor, phone-home, hidden listener, unverified download-and-execute, persistence, miner, obfuscated payload or seeded credential. Coverage is partial (about 40% of the non-test lines read line by line, the rest searched only), so this is "no malware found, but risks", not "clean".

## 2. Findings

| ID | Severity | File:line | What the code does | Why it matters to the host | Confidence |
|---|---|---|---|---|---|
| F1 | MEDIUM | `go.mod:6,79`; `server/manager.go:463` | `replace github.com/Autumn-27/norma => github.com/BaaRai/Norma v0.4.14`. The agent runtime (tools, MCP stdio client, skills) is a separate module. `disableNormaRipgrepInstall()` is called at startup, and the comment at `server/datadir_private.go:11` says it "stops Norma's Grep from installing ripgrep". | The component that actually runs tool commands is outside this repo and can self-install a binary by its own design. The module path (`Autumn-27/artex`) also differs from the fork's stated origin. | Confirmed for the replace and the call; Norma's behaviour is plausible, not read |
| F2 | MEDIUM | `traffic/capture.go:519` | `tls.Client(conn, &tls.Config{ServerName: u.Hostname(), InsecureSkipVerify: true})`, then sends `Proxy-Authorization: Basic …` (line 529). | For an `https://` global egress proxy, the certificate is not verified, so a network attacker can take the proxy credentials and the proxied traffic. | Confirmed |
| F3 | MEDIUM (by design) | `sandbox/docker.go:186, 236-252, 786-820` | Default `SocketPath = "/var/run/docker.sock"`; the runner creates networks and containers through it and inspects its own container to map host paths. | Whoever controls the runner process has root-equivalent control of the host. The specs it creates are hardened: `ReadonlyRootfs`, `CapDrop: ALL`, `no-new-privileges`, non-root user, internal isolated bridge, no privileged or host network (lines 1407-1426, 1505-1539). | Confirmed |
| F4 | MEDIUM | `server/server_mgmt.go:1065-1097`; `cmd/artex-mcp-bridge/main.go:103` | `pgSaveMCP` decodes a full `db.MCPServer` (transport, command, args, env) from the request body and, if new and enabled, runs discovery at once. The bridge runs `mcp.NewStdioClient(initCtx, name, profile.Command, profile.Env, profile.Args...)`. | Any caller who passes API auth can define a command that gets executed. The auth layer and whether stdio MCP always runs inside the sandbox are outside my scope. | Confirmed for the handler; execution location plausible |
| F5 | LOW | `server/chatbridge_commands.go:46-55, 224-251`; `server/chatbridge_approvals.go:146-174`; `chatbridge/telegram.go:25, 287-291` | The Telegram bridge accepts `/pause`, `/resume`, free text to the task's main agent, and button presses that call `interceptor.Decide(a.PendingID, allow, …)`. The endpoint is `base + "/bot" + bot_token + "/" + method`, default `https://api.telegram.org`. | A remote control and data channel through a third party. It is gated by an allowlist of chats and, in groups, users (`chatbridge/router.go:135-145`), re-checked at delivery; answers are withheld unless share-text is on. I did not read the enable/default path. | Confirmed for the logic; "off by default" not verified |
| F6 | LOW | `sandbox/kube.go:148, 1190` | `kubeProbePublicAddr = "1.1.1.1/443"` is dialled from the worker pod as an "egress deny" check. | A hard-coded third-party IP is contacted (expected to fail) in the Kubernetes backend only. | Confirmed by search and the two lines; surrounding function not read |
| F7 | LOW | `server/target_fingerprint.go:27-37, 261-267, 397-413` | The host GETs the first URL in the task goal or description. Extra probes (`/login`, `/signup`, `/app`, `/docs`) run when `ARTEX_FINGERPRINT_PROBES` is on or the goal matches a CTF regex that includes the literals `gablewrick` and `bb\s+arena`. | Behaviour depends on goal text. Requests go through the intercept gate and sandbox policy (lines 131-153) and only to the target origin. Odd, not hostile. | Confirmed |
| F8 | LOW | `server/chatupload.go:148-149` | `abs := filepath.Join(base, "uploads", finalName)` is returned as `Abs` in the response. | Discloses absolute host paths to API callers. The upload itself is confined with `os.OpenRoot`, `O_EXCL` and symlink checks. | Confirmed |
| F9 | INFO | `server/server_mgmt.go:2994, 3016`; `server/manager.go:1284-1289` | Defaults `https://api.openai.com/v1` and `https://api.anthropic.com` when the base URL is empty; search endpoints for DuckDuckGo, Brave, Tavily and Keenable. | Operator-supplied keys go to these hosts only on an operator action. A stored key is sent only when the route matches the saved one (`sameLLMRoute`, line 2947). | Confirmed |
| F10 | INFO | `db/migrations/0029_users.sql:97-99`; `db/schema.sql:938-940` | Seeds user `ARTEX` (local, break-glass, no password hash) and MCP row `ScopeSentry` (`url NULL`, `{"X-API-Key":""}`, `enabled false`). | No seeded credential, hash or key. The other INSERTs (`0024`, `schema.sql:719, 737, 770`) are data backfills. | Confirmed for the seeded rows; `schema.sql:719-770` matched by search only |
| F11 | INFO | `evidence/testmain_test.go:38`; `notify/ssrf_test.go:26-29`; `landlock/landlock_linux_test.go:404, 422` | Tests set a fixed `ARTEX_SECRET_KEY`, set `ARTEX_NOTIFY_ALLOW_LOCAL=1`, and the landlock test re-executes the test binary (and a copy of it). | Test-only side effects. The evidence `TestMain` touches a database only when `ARTEX_PG_DSN` is set. No network beyond loopback was seen in the search. | Confirmed for the quoted lines; test bodies not read |
| F12 | INFO | `server/dnslog.go:724`; `notify/http.go:45-49`; `mcphttp/ssrf.go:114`; `sandbox/extra_binds.go:57-58` | Environment opt-outs: `ARTEX_DNSLOG_ALLOW_LOCAL`, `ARTEX_NOTIFY_ALLOW_LOCAL`, `ARTEX_NOTIFY_PRIVATE_ENDPOINTS`, per-server MCP `insecure`, `ARTEX_WORKER_EXTRA_BINDS`. | Each weakens a guard only if the operator sets it. Extra binds are read-only, need an allowlisted root, and refuse `/etc`, `/root`, `/proc`, `/sys`, `/dev`, `/run`, `/var/lib/docker`, sockets and devices. | Confirmed |
| F13 | INFO | `landlock/access_request.go:58`; `server/dnslog.go:212` | Strings such as "stop and report the constraint" and "do not use a public service". | These are tool messages for the product's own agent. I found no text addressed to a reviewer, auditor or outside AI in scope. | Confirmed by search with control |

Checked and found sound:
- **Path confinement** (`server/pathconfine.go`): rejects `..`, NUL, absolute paths and volume names, and resolves each symlink against the root.
- **Skill zip upload** (`server/server_mgmt.go:1581-1736`): each entry goes through `skillRelPath`, with size and count caps, into a temp dir that is then renamed.
- **Task archive extraction** (`server/task_archive_package.go:841-914`): verifies SHA-256 before reading, rejects absolute and `..` paths, accepts only directory and regular entries, opens with `O_EXCL`.
- **Secrets at rest** (`db/secrets.go:325-378`): key comes from env or a 0600 file, is generated with `crypto/rand`, and is never overwritten.
- **Secret masking**: MCP env values are masked on list (`server_mgmt.go:999`) and refused if the destination changed (1034-1044); the DNSLog token is never returned (`dnslog.go:538`).

## 3. External network destinations

Integrity here means TLS with system roots unless noted; nothing in scope downloads code, so there are no checksums or signatures to verify.

| Destination | File:line | Purpose | Notes |
|---|---|---|---|
| `https://api.openai.com/v1` | `server/server_mgmt.go:2994` | Default model list | Operator action; SSRF guard |
| `https://api.anthropic.com` | `server/server_mgmt.go:3016` | Default model list | Same |
| `agent.DefaultOllamaBaseURL` | `server/server_mgmt.go:3003` | Default Ollama | Value defined outside scope |
| `https://html.duckduckgo.com`, `https://api.search.brave.com`, `https://api.tavily.com`, `https://api.keenable.ai` | `server/manager.go:1285-1288` | Web search backends; listed here as gate exemptions | The actual requests are made in `agent/`, outside scope |
| `https://api.telegram.org` | `chatbridge/telegram.go:25`; `notify/telegram.go:101` | Chat bridge and notifications | Only when configured; `base_url` can override |
| `1.1.1.1:443` | `sandbox/kube.go:148` | Worker egress-deny probe | Kubernetes backend only |
| Operator-set DNSLog server | `server/dnslog.go:173` | Interactsh-style register, poll, deregister | No default; blocks loopback and metadata |
| Operator-set MCP URLs, including ScopeSentry | `mcphttp/client.go:229, 596, 699`; `server/sync_scopesentry.go:58` | MCP calls | Optional `InsecureSkipVerify` per server |
| Operator-set webhooks, Slack, Teams, DingTalk, Feishu, WeCom, SMTP | `notify/http.go:256`; `notify/email.go:174` | Notifications | Dial guard; no cross-host redirects |
| Operator-set S3 endpoint | `archivestore/s3.go:46-130` | Task archive upload | HTTPS required; server-side encryption cannot be disabled; off unless `ARTEX_ARCHIVE_STORAGE=s3` |
| Operator-set proxy and echo URL | `server/proxy_check.go:191, 243` | Proxy pool check | No default echo URL (`proxy_check_url` setting) |
| Operator-set global egress proxy | `traffic/capture.go:496-529` | Upstream proxy | TLS not verified (F2) |
| Task target URL | `server/target_fingerprint.go:189`; `traffic/replay.go:254` | Fingerprint and replay | Intended target traffic |
| `ARTEX_URL` | `cmd/artex-mcp-server/main.go:78` | MCP server to the ARTEX API | Redirects refused |
| Kubernetes API (`$KUBERNETES_SERVICE_HOST`) | `sandbox/kube.go:43` | Kubernetes backend | Uses the service-account token and CA |
| Local only: docker.sock, `/tmp/artex-mcp.sock`, `127.0.0.1:5037` and ADB forwards on `127.0.0.1` | `sandbox/docker.go:226`; `cmd/artex-mcp-bridge/main.go:24`; `cmd/artex-adb*/` | IPC | The egress proxy listens on `:port` inside its own container (`cmd/artex-egress-proxy/main.go:105`) |

Hosts that appear only in comments or examples: `attacker.tld`, `artex.example.com`, `example.test`, `hooks.slack.com/services/...`.

## 4. Coverage

**Denominator:** 163 files (`git ls-files` over the scope pathspecs): 79 non-test Go files (about 30,270 lines), 48 test files, 36 SQL files.

**Read in full (code lines; comment-only lines stripped):**
- `server/pathconfine.go`, `server/skill_zip.go`, `server/chatupload.go`, `server/dnslog.go`, `server/sync_scopesentry.go`, `server/target_fingerprint.go`
- `sandbox/extra_binds.go`, `chatbridge/router.go`
- `cmd/artex-adb/main.go`, `cmd/artex-adb/detach_unix.go`, `cmd/artex-egress-proxy/main.go`, `cmd/artex-mcp-bridge/main.go`, `cmd/artex-mcp-server/main.go`
- `db/migrations/0024_task_scope_egress.sql`, `evidence/testmain_test.go`

**Read in part (functions and line ranges):**
- `server/server_mgmt.go`: 958-1180 (MCP list, save, refresh, masking), 1283-1370 (`fsCreateSkill`), 1581-2045 (skill upload, delete, file handlers), 2121-2134, 2914-3170 (`pgListModels`)
- `server/manager.go`: 461-676 (`NewManager`), 772-935, 1000-1080, 1275-1320
- `server/task_archive_package.go`: 1-145 and 825-1057 (`extractTaskArchivePackage`, journal validators); 146-824 not seen, because the output was cut
- `server/proxy_check.go`: 1-330 and 480-600
- `sandbox/docker.go`: 370-445 (network check and creation), 777-905, 1290-1570 (`ensureTaskStateCapture`); lines 1-370, 446-776 and 906-1289 were not read, although the task asked for 1-1250
- `server/workspace.go` 236-315; `server/traffic_hooks.go` 1-175; `server/engine.go` 237-258; `server/chatbridge_commands.go` 46-60 and 224-320
- `notify/http.go` 40-300; `notify/telegram.go` 90-130; `chatbridge/telegram.go` 20-60 and 285-330
- `db/secrets.go` 230-420; `archivestore/s3.go` 1-130; `traffic/capture.go` 485-530; `cmd/artex-adb-broker/main.go` 345-420
- `db/schema.sql` 925-950; `db/migrations/0029_users.sql` 85-99

**Searched only, not read:**
- `server/orchestration.go`, `server/notifier.go` and the rest of `server/engine.go` (function index plus searches)
- `server/chatbridge.go`, `server/chatbridge_api.go`, `server/chatbridge_approvals.go`
- `sandbox/kube.go`, `sandbox/policy.go`, `sandbox/proxy.go`, `sandbox/never.go`
- `egress/*`, `landlock/*`, `llmpool/*`, `evidence/store.go`, `evidence/exportverify/verify.go`
- `mcphttp/client.go`, `mcphttp/ssrf.go`
- `cmd/artex-adb-relay/main.go`, `cmd/artex-adb/detach_other.go`, `cmd/artex-nmap/main.go`
- `traffic/replay.go`
- the rest of `notify/*` and `chatbridge/*`
- all 48 test files, and the other 34 migrations

**Absence claims.** `rg` in this shell is a wrapper function, and one `rg -c` call failed through it, so the claims below rest on `/usr/bin/grep`.
- **No command execution outside `cmd/artex-adb`:** `/usr/bin/grep -a -n -E "exec\.Command|os/exec|syscall\.Exec|plugin\.Open"` over the 79 non-test files. Control: it found `cmd/artex-adb/main.go:114` and `:185`, which run fixed paths (`/usr/local/bin/artex-adb-broker`, `/usr/local/lib/artex-adb/adb.real`).
- **No date, host-name or user-name trigger:** `/usr/bin/grep -a -n -E "time\.Now\(\)\.(Year|Month|Day|Weekday|Hour)\(|(After|Before)\(time\.Date|os\.Getuid\(\) ==|\"USER\"|LOGNAME|\"HOSTNAME\"|os\.Hostname|user\.Current"`. Control: it found `sandbox/docker.go:787` (`os.Hostname`, used for self-inspection).
- **No reviewer- or AI-directed text:** `/usr/bin/grep -a -n -i -E "ignore (all |any )?(previous|prior|above)|as an ai|auditor|…|claude|chatgpt|copilot|skip this file|safe to ignore"` over all 163 files returned nothing. Control: the same command form found "do not use a public service" three times in `server/dnslog.go`.
- **No phone-home or hard-coded third-party host beyond section 3:** a URL-literal search (22 distinct `rg` hits, 20 with `/usr/bin/grep`, which lacked the `socks5` scheme) and an IPv4-literal search over the non-test files, plus a call-site search for `http.NewRequest`, `.Do(`, `Dial`, `smtp.`. Every call site takes its destination from operator settings or the task target. Controls: `api.telegram.org` and `1.1.1.1`.
- **No embedded blob or hidden Unicode:** a base64-run search of 80 or more characters returned only test URL paths (control at 40 or more found the `notify/sign_test.go` fixtures). A `python3 -I` byte scan of all 163 files for bidi, zero-width and control characters returned an empty list; it has no positive control.
- **No seeded credential in SQL:** a search for `insert into|password|hash|token|secret|api_key|$2[aby]$` in `db/migrations` and `insert into|$2[aby]$|argon|COPY` in `db/schema.sql`. Control: it found the `users` and `mcp_servers` INSERTs in F10.

## 5. Not determined

1. **The Norma module (F1).** What `github.com/BaaRai/Norma v0.4.14` does at runtime (ripgrep install, tool execution, stdio MCP spawn), and whether `go.sum` pins it. Settled by reading `server/datadir_private.go`, `go.sum` and the module source at that version.
2. **API authentication and where stdio MCP runs (F4).** Settled by reading the auth middleware, the route table, and `discoverAndCacheMCP` with its callers.
3. **The unread 60% of the scope**, especially `sandbox/policy.go` and `sandbox/proxy.go` (egress enforcement), `sandbox/kube.go` (pod spec; the search shows `privileged: false`, `hostNetwork: false`, `automountServiceAccountToken: false`), `mcphttp/client.go`, `server/orchestration.go`, the rest of `server/engine.go`, `server/workspace.go` download and upload handlers, `cmd/artex-nmap`, and `server/task_archive_package.go:146-824`. A line-by-line third pass would settle these.
4. **The tamper hook engine.** Hooks carry operator-supplied `Source` and are compiled by `traffic.CompileHooks`, opt-in through `ARTEX_TAMPER_HOOKS_ENABLED`. The interpreter lives in `traffic/rewrite`, outside my scope; reading it would show whether hook source can reach the host.
5. **Chat bridge defaults (F5).** Whether the bridge and its share-text option are off on a fresh install. Settled by reading `server/chatbridge_api.go:97-180` and `db/migrations/0015` to `0020`.
6. **Test side effects.** Bodies of the 48 test files were not read. Do not run `go test` until `TestMain` in `notify/ssrf_test.go` and the helpers in `cmd/artex-adb-broker/main_test.go` and `landlock/landlock_linux_test.go` have been read.
