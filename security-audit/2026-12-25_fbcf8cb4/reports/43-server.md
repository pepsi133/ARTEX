<!-- Raw report of a read-only audit subagent (claude-opus-5-6). Scope 43-server: update review, f72dd7bb to upstream/main fbcf8cb4. See ../REPORT.md for the cross-checked conclusions. -->

# Update review, scope 43-server (`f72dd7bb..fbcf8cb4`)

## 1. Verdict

No malware found, but risks remain: I saw no backdoor, phone-home, obfuscated payload, persistence, miner or real hard-coded credential in the changed code of this scope. The range mostly hardens the product, but it adds request tools that the ask/deny rules do not see (F1), and base findings N1, N4, N5, N6, N8, N12 and parts of N2, N3 and N11 stay open.

## 2. Findings

No finding is CRITICAL or HIGH.

| ID | Severity | File:line | What the code does | Why it matters | Confidence |
|---|---|---|---|---|---|
| F1 | MEDIUM | `intercept/intercept.go:490`, `agent/auth_matrix.go:24,480`, `agent/probe_tools.go:22-23` | `defaultEnabledTools` is unchanged. It lists Bash, WebFetch and others, but not `RawHTTP` or `RaceHTTP`. The new tools `AuthMatrix`, `verify_sqli` and `verify_timing` are also absent. `AuthMatrix` sends through `wire.DoRawHTTP`, and its permission function returns `permission.Allowed()`. | N1 gets wider. A steered agent can set `allow_mutations` itself and send POST, PUT, PATCH or DELETE with recorded account credentials. No ask/deny rule sees the call. **Gain beyond the VM:** state changes on hosts that the task can already reach. Four limits remain: request validation, the wire dial policy, the host lease, and one origin per `AuthMatrix` call. | Confirmed for the list and for `AuthMatrix`. The probe tools use the same sender type. I read them only through search hits. |
| F2 | LOW | `server/tool_usage_otel.go:67,70`, `telemetry/telemetry.go:131` | In content mode, spans carry full tool input and output: `AttrToolCallArguments, string(input)`. The value limit is 16384. | An operator who already set `OTEL_INSTRUMENTATION_GENAI_CAPTURE_CONTENT` for LLM text now also exports target data and credentials to the collector. Nothing leaves without an OTLP endpoint. **Gain:** the collector owner reads engagement data. | Confirmed |
| F3 | LOW | `agent/cve_lookup.go:33` | New agent tool. Base URL: `"https://raw.githubusercontent.com/cisagov/vulnrichment/develop"`. | New third-party destination. It sends only a CVE ID, but this shows the third party which CVEs interest you. The data comes from a moving branch without a signature. **Gain:** a party that controls that branch can put text into the agent context. The code marks this text as untrusted. | Confirmed for the code. Default agent binding not determined. |
| F4 | LOW | `server/target_ban.go:40,490,509`, `server/target_health_probe.go:287` | After a cooldown, the panel itself sends `GET /` with `User-Agent: artex-health-check`. TLS uses `InsecureSkipVerify: true`. No off switch seen. | The request identifies the tool to the target. A hostile target can imitate a ban and hold its intents. If every host in play looks banned, the task pauses, for at most 6 hours when it has no deadline. **Gain:** delay and a fingerprint, no code execution. The probe passes the target gate, block rules and scope policy. | Confirmed |
| F5 | INFO | `server/draft_promote.go:71,255,275` | The source file opens through `os.OpenRoot`. The destination uses `os.MkdirAll(destDir, 0o755)` and `os.OpenFile(dest, ...O_TRUNC, 0o644)`. | The comment says that the workspace root resolves both paths. This is wrong for the destination. A symlink there can redirect a panel write. The copy runs before the task starts, so an attack needs a leftover `tasks/<id>` directory. | Code confirmed, exploit path plausible only |
| F6 | INFO | `server/execpriv_unix.go:406` | `const sandboxTaskDirMode = runDirMode \| os.ModeSticky` | In sandbox mode, a worker can create names in `tasks/<id>` before the panel does. Symlinks are refused (`O_NOFOLLOW`), and the sticky bit protects existing directories. **Gain:** disruption inside the task. | Confirmed |
| F7 | INFO | `server/clean_room.go:42,60` | Opt-in through `ARTEX_CLEAN_ROOM_RETEST`, off by default. High and critical findings then start an automatic retest that replays recorded exchanges. | When on, stored target credentials are used again without a click. Limits: 2 concurrent runs, 5 per finding, 30 minutes per session. | Confirmed |
| F8 | INFO | `server/sandbox_release.go:25,136` | New default: a sweep every 15 minutes removes containers of tasks that are paused for 30 minutes or more. | Container state outside the workspace is lost. Workspace files stay. | Confirmed |
| F9 | INFO | `server/customtool.go:605` | Custom command tools now honor `timeout_ms` above 120 seconds. | In host mode, an operator-defined command can run longer on the host. | Confirmed |
| F10 | INFO | `db/aimlapi_mcp.go:11,43` (outside scope) | Seeds an MCP preset for `https://mcp.aimlapi.com/mcp` with `enabled` = `false` and an empty key. | A third-party service appears in the UI. The seed contacts nothing. The risk starts only if the operator enables it. | Confirmed |

### Commits that change a security boundary

**Harden:**
- 8be0e9b6:
  - Cloud metadata addresses are always refused.
  - Names that resolve to host interfaces need a scope CIDR.
  - Tunnels get limits.
- 7be41948, f01e246b: NAT64 and 6to4 forms of blocked addresses are refused in the browser, notification and MCP paths (`mcphttp/ssrf.go`).
- 0aa8e972: notification text is sanitized before it leaves (`server/notifier.go`).
- e8da3386: overlapping secrets are masked correctly.
- 3b22b388: credentials inside custom tool URLs are refused and masked.
- ad53660b: skill archives get size checks before extraction.
- 0fa71e53: settings are validated, then saved atomically.
- d9e5ea58: a pause that exists only in the database is respected.
- dcbce537: archive cleanup keeps files if the commit result is unknown.
- 04fc27cd: the planner gets a run budget.
- f95dfe9d: temporary upload files are removed.

**Mixed or neutral:**
- ea151840, 40936f8f, ffa8a89a: new request tools (F1).
- b750e3f2: adds a login guard against account lockout and changes the request tools.
- 9fcfc19e: adds the clean-room retest (F7). It also binds the retest browser to the scope of its source task.
- fbcf8cb4: keeps the Host header of plain-HTTP worker requests. The egress proxy checks that header against denied domains (`sandbox/proxy.go:422`).
- ae4169ff: accepts the `Bearer` scheme in any letter case. I see no bypass.
- 8c283998: changes the approval text. The chat bridge shows only the reason and the target.
- c177567a, 902cc3d9, 4687350f: human decisions wake the planner but grant nothing.
- 9b6ab874: adds a worker Grep tool.
- 465826cb: Unicode scope names also match their punycode form.
- a0204f86 (F2), 94552d4b (F3), 3c7e4722 (F4), e3008fa9 (F5), 98f1c0b5 (F6), 21f40896 (F8), 24a787de (F9), 79be7cd3 (F10).

**Dependencies:** the `go.mod` diff only moves the Norma replacement from v0.4.14 to v0.4.15. I did not review that module.

### New defaults that weaken operator control

- The three new request tools run without ask/deny rules (F1).
- The panel sends its own health request after a ban (F4).
- Idle paused containers are deleted (F8).
- Outside scope, b9ba882a shows more shipped skills to the pentest and worker agents by default, for example `edr-bypass-re`, `nuclei-scan` and `bbot-recon`.

### Status of the base findings

| Base | Status | Evidence |
|---|---|---|
| N1 | Open, worse | F1. |
| N2 | Reduced, not fixed | 8be0e9b6. A scope CIDR that covers Docker networks still opens them. `admit` in `traffic/capture.go` still accepts a client without credentials. |
| N3 | Open for wire tools as far as seen | fbcf8cb4 adds a Host check only for plain-HTTP worker traffic. I did not check `wire/`. |
| N4 | Unchanged | `server/manager.go:505-506`, both defaults are `true`. |
| N5 | Behavior unchanged | Turbo is on by default (`server/server.go:2408`, `server/conversations.go:121`, `server/orchestration.go:359`). dc2d5287 corrects the UI text, but `README.md:314` still says "off by default". |
| N6 | Unchanged | `server/initial_scope.go` and `db/initial_scope.go` are not in the diff. |
| N7 | Smaller effect | `server/target_egress_grant.go` is unchanged. 8be0e9b6 stops a scope entry from opening metadata addresses. |
| N8 | Unchanged | `agent/path_access.go` is not in the diff. |
| N9 | No fix seen | The `docker-compose.yml` diff does not change the skills mount. |
| N10 | No fix | Only an unused helper was removed. |
| N11 | (a), (b), (c) open. (e) not fully re-checked. (f) improved. | For (c), `server/sharedbrowser_guard.go` changed only the task ID. The metadata lists in `internal/managementnet/addresses.go` and `intercept/target_exempt.go` are wider (8be0e9b6). |
| N12 | Open | `server/browser_proxy.go:73`, `AllowUnauthenticated: true`. Retests now use this proxy too, but their dials are bound to the task scope (9fcfc19e). |
| N13, N14 | No change seen | From the diffs of `intercept/intercept.go` (partly read) and `server/engine.go`. |
| N15 | Changed | 9657aabb stops only the looping intent. 3c7e4722 adds the ban hold and pause (F4). |
| N16 | Not re-checked | Mostly outside this scope. |

**Section 6 conditions of the base report:** I found no commit that lets you drop one. Still turn Turbo off for each task, keep the sandbox required, and keep Docker networks out of the scope CIDRs. Do not set an OTLP content mode unless you own the collector.

## 3. External destinations

**New in this range:**

| Destination | File:line | Purpose | Integrity |
|---|---|---|---|
| `raw.githubusercontent.com` | `agent/cve_lookup.go:33`, wired in `server/assembly.go` | CVE data | TLS and a CVE ID match, no signature. No redirects, 1 MiB limit. |
| The target itself, from the panel | `server/target_ban.go:509` | Ban check | None. The certificate is not verified. |
| `mcp.aimlapi.com` | `db/aimlapi_mcp.go:11` | Disabled MCP preset | Not contacted by default |
| Operator OTLP collector | `server/tool_usage_otel.go` | Tool spans, a new data type on an existing channel | Operator setting |

**Already present before this range:**

| Destination | File:line | Purpose |
|---|---|---|
| `api.telegram.org` | `chatbridge/telegram.go:25` | Chat bridge |
| `html.duckduckgo.com`, `api.search.brave.com`, `api.tavily.com`, `api.keenable.ai` | `server/manager.go:1431-1434` | Web search |
| `api.deepseek.com` | `server/server.go:5270` | LLM default |
| `api.ipify.org` | `server/server.go:5342` | Proxy test, shows your public IP address |
| `api.openai.com`, `api.anthropic.com` | `server/server_mgmt.go:3179,3201` | LLM defaults |
| `api.github.com` | `server/update_check.go:18` | Update check, only with `ARTEX_UPDATE_CHECK=1` |

These use normal HTTPS. I saw no download of code for execution in the scope diffs. This list covers URL literals. Addresses that come from settings do not appear in it.

## 4. Coverage

**Denominator:** `git diff --numstat f72dd7bb fbcf8cb4 -- server mcphttp chatbridge cmd` gives 127 files: 64 non-test and 63 `_test.go`. `git log` over the same paths gives 64 commits. No file was deleted, renamed or copied.

- **Diff read:** all 64 non-test files (server 58, chatbridge 3, mcphttp 2, cmd 1).
- **Read in full, all in `server/`:** `clean_room.go`, `draft_promote.go`, `draft_promote_open_unix.go`, `draft_promote_open_other.go`, `target_ban.go`, `task_archive_commit.go`, `tool_usage_otel.go`, `login_guard.go`, `skill_zip.go`, `rundir_root_linux_test.go`.
- **Only searched:** the other 62 test files.
- **Not opened:** none in scope, if a pattern search counts as opened.
- **Read in part, outside scope:** files in `agent/`, `intercept/`, `sandbox/`, `traffic/`, `db/`, `guard/`, `telemetry/` and `internal/managementnet/`.

| Absence claim | Search on added lines | Result | Positive control |
|---|---|---|---|
| No hostile test code | Process starts, dials, file writes, URLs, keys, `.ssh`, `crontab`, `curl` | About 204 hits, all displayed hits read. Fixtures, reserved hosts and temporary directories only. | The hits themselves |
| No encoded blobs | `[A-Za-z0-9+/=]{80,}` or 8 or more `\x..` | 0 | The Base64 part finds files elsewhere in the tree, for example `jepa_service/uv.lock`. With `{40,}`, the same pipe finds long test names. The `\x` part had no control. |
| No text that addresses an AI or reviewer | `ignore previous`, `system prompt`, `AI agent`, `you are a/an/the` | 0 | The same pattern hits `agent/auth_matrix_test.go:81`, an injection fixture outside scope |
| No new URL destination in non-test scope files | `https?://` | Comments and one `url.Parse("https://" + raw)` only | The hits themselves |

The blob search does not find short or split payloads. I ran nothing from the repository, wrote no file and used no network.

## 5. Not determined

1. **Default agents for `cve_lookup`:** the seeded agent-tool bindings in `db/` settle this.
2. **Mutation checks in `verify_sqli` and `verify_timing`:** I saw the refusal at `agent/probe_tools.go:142`, but a full read of that file must confirm every path.
3. **Host header check:** `checkHostOverride` refuses denied domains. It does not itself require that the Host is in scope. A review of the callers in `sandbox/proxy.go` settles whether a worker can reach another virtual host on an allowed address.
4. **N3 for wire tools, and N16:** these need a review of `wire/` and of the web and image scopes.
5. **Norma v0.4.15:** this needs a source diff against v0.4.14 and a check of the `go.sum` hash.
6. **Large diffs outside scope:** I read `db/db.go`, `traffic/capture.go`, `traffic/traffic.go` and `intercept/intercept.go` only in part. The reviews of those scopes must cover them.
