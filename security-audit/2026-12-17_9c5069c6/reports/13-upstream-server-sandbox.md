<!-- Raw report of a read-only audit subagent. Scope 13-upstream-server-sandbox: upstream update review, e9d4217e to upstream/main 9c5069c6. See ../REPORT.md for the cross-checked conclusions. -->

# Update audit: `HEAD e9d4217e` → `upstream/main 9c5069c6` — scope `server/ sandbox/ guard/ intercept/ cmd/ traffic/`

## Verdict: SAFE WITH CONDITIONS

I found no malware, hidden destination, encoded payload, new binary, or reviewer-directed text in scope. Commit `884a7726` does materially weaken two baseline properties: sandbox egress scope and chat approvals are now auto-approved under Turbo. Merge only with the conditions at the end.

## Findings

| ID | Sev | Commit | File:line (upstream/main) | What changed | Effect on operator's host |
|---|---|---|---|---|---|
| F1 | **High** (weakens) | 884a7726 | `db/task_scope.go:202`, `:376`; `db/turbo.go:217`, `:356`, `:423`; `agent/network_access.go:142` | In a Turbo task, scope rows the agent requests are written as `approved_by_operator=true` with no human: `if !approvedByOperator && allowTurbo && s.shouldTurboPromote(taskID, ts)`. This covers `network_access`, `add_task_scope` (agent-chosen kind, including `cidr` and `root_domain`), auto-recorded assets (`AddAutoScope`), and Turbo-accepted target requests. Switching Turbo on, or creating a Turbo task, also promotes every pending row. | Approved rows feed worker egress (`db/task_scope_egress.go:112`). At HEAD these rows stayed "approval_pending"; now the agent widens its own egress. The only refusals are hard-deny ranges (`sandbox/policy.go:194`: loopback, link-local, metadata, management nets) and asset block rules. RFC1918 ranges (10/8, 172.16/12, 192.168/16) are not in that list, so the agent can open the operator's LAN or arbitrary public hosts. |
| F2 | **Medium** (weakens, default-on) | 884a7726 | `db/migrations/0040_conversation_turbo.sql:4`; `server/conversations.go:121`, `:617`; `intercept/target_request.go:96` | Chat conversations gain Turbo: `ADD COLUMN IF NOT EXISTS turbo BOOLEAN NOT NULL DEFAULT true` and `turbo := req.Turbo == nil \|\| *req.Turbo`. | Every existing and new chat auto-accepts "ask" intercept rules and target-gate requests. At HEAD a conversation had no Turbo and waited for the operator. Deny rules, human-only asks and persistence tools are still excluded (`TurboCovers` checks `human_only`). |
| F3 | **Medium/Low** (weakens) | 884a7726 | `db/db.go:564`, `:1048` | The built-in "Delete critical system directories" deny regex is narrowed, and seed V8 rewrites unmodified rows in existing databases. | Tested with my own regex harness: `rm -rf /`, `/*`, `/etc`, `//etc/`, `/usr/local`, `/var/lib/x` are still denied. No longer denied: `rm -rf /home`, `~`, `/opt`, `/mnt`, `/srv`, `/run`, `/lib64`, `/etc*`, `/e*`, `/.*`, `/?*`. With `ARTEX_SANDBOX=required` this lands in the read-only worker container; in an unsandboxed setup it reaches the host as the exec uid. |
| F4 | Low (weakens heuristic) | 984b46e7 | `intercept/stateful_guard.go:678-700` | "Mutating HTTP" classification now applies only to listed HTTP clients and script interpreters; any other program returns `false`. | Tools such as `nc`, `socat`, `nuclei`, `httpx` no longer take the per-host mutation lease. This guard coordinates concurrent workers; it is not a host boundary. The same commit adds `eval`/`exec`/`busybox`/`xargs` unwrapping and script-payload inspection, which tightens it. |
| F5 | Low (weakens declared-target scan, bounded) | 30cd47b0, f7911db1 | `intercept/target_command.go:13`, `:74`; `intercept/target_header.go:14-19` | For a single simple `curl`/`wget` command, body-data option values and `Referer`/`Origin`/`X-Forwarded-*`-type header values are blanked before target extraction. | Fewer approval prompts. I checked the option tables: every blanked value is one the client sends to the target, never one it connects to. Unknown options, expansions, pipelines and missing values fall back to the full scan. `Host`, `--resolve`, `--connect-to`, `--proxy` stay scanned. Residual risk is parser disagreement with the real curl/wget. |
| F6 | Low (opt-in) | e08bdb61 | `cmd/artex/main.go:125`; `server/sharedbrowser.go:315`, `:446-457` | `-shared-browser-headed` / `ARTEX_BROWSER_HEADED`, default false: drops `--headless=new` and passes `DISPLAY` and `XAUTHORITY` to Chromium. | No display server, VNC or debugging port is opened by this code. `--remote-debugging-pipe` is unchanged on Unix; Windows keeps the existing `127.0.0.1` port 0. If enabled, an agent-driven Chromium running as the exec uid gets the operator's X display and Xauthority cookie, and X11 gives no isolation between clients. It fails closed without `DISPLAY` (`server/server.go` `log.Fatalf`; no headless fallback). Any "Xvfb + VNC/noVNC sidecar" is mentioned only in a comment. |
| F7 | Low (opt-in outbound) | b6d2c1b2 | `cmd/artex/main.go:296`; `telemetry/telemetry.go` `configured()` | OpenTelemetry OTLP/HTTP trace export. | Off unless `OTEL_EXPORTER_OTLP_ENDPOINT` or `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT` is set. Prompt and tool content needs a second opt-in. The OTLP header variables are added to the secret scrub (`server/env_scrub.go:30`). The destination is operator-set; there is no fixed vendor host. |
| F8 | Info (agent instruction text) | 984b46e7 | `skills/ai-app-security/SKILL.md:42` (outside scope, named in the task) | The skill reverses from "do not rephrase, encode or split a request to get it past a filter" to "test alternative phrasings, encodings, payload splitting, indirect context injection, or multi-turn flows". | Changes the product agent's behaviour toward target LLM apps. The commit title discloses it. It is addressed to the product's agent, not to a reviewer. |
| F9 | Info (operational) | ee276d07 | `sandbox/docker.go:1916`; `sandbox/landlock_policy.go:17`; `sandbox/docker_mcp.go:87` | Worker execs now pass `--landlock=<mode>` to `artex-exec-wrap`; default `enforce`. | Hardening, but `enforce` runs the command unconfined with a stderr warning where the kernel cannot enforce; only `ARTEX_LANDLOCK=required` fails closed. The worker image must be rebuilt, or the old wrapper rejects the flag. MCP containers get no policy. Workers created under another mode are replaced. `PathGrants` plumbing exists but nothing populates it. No new mount, capability or privileged setting. |
| F10 | Info | a70c6193, 984b46e7 | `server/target_fingerprint.go:360`; `traffic/capture.go:57`, `:244`, `:678`, `:715` | The fingerprint probe now goes through the recording proxy or the operator's global proxy. A per-task HMAC proxy credential (`artex-task`) attributes traffic. | Target gate and sandbox pinning are kept (`PinnedDialerVia(..., true, open)`), and the upstream proxy receives a pinned IP. Origin TLS is now verified against system roots on this route. The hop to an `https` global proxy remains `InsecureSkipVerify: true`, as at baseline. The HMAC key is random per process. No new listener. |

### Fixes (reduce risk)

- **de53ad82 / c64a958f** — `server/auth.go:112-115`: an existing JWT key file that is group/world-readable or not owner-readable is chmodded to `0o600`; a `0400` file is left alone. `os.Chmod` only on the key path.
- **96b7b5d9** — `sandbox/client.go:33`, `sandbox/docker.go:278-297`: exec streams use dedicated non-pooled connections, fixing worker output leaking into a later response. Still the same unix socket; no new destination.
- **454b55aa** — `server/engine.go:1348-1357`: a worker run is cancelled before its claim lease expires and each heartbeat is bounded, so two workers cannot run one intent.
- **067f2bb1** — `set_finding_status` is added with non-bypassable built-in human approval (`guard/guard.go:221-250`, `intercept/finding_status.go`), excluded from Turbo, and in the default gated list (`intercept/intercept.go:458`).
- **884a7726** — `server/orchestration.go:355-387`: a spawned task now inherits the caller's Turbo flag instead of hard-coded `true`.
- **b2c5a4c6** — in scope this is only `sandbox/dockerfile_arch_test.go`, which reads Dockerfiles and `release.yml` as text. The Dockerfile changes themselves are outside my scope.
- **984b46e7** — Brotli evidence decoding; secret-named path segments masked in signals.
- **595f7f6d, 274cb584, 208ac054, 1295d94c** — correctness and log hygiene only.

### Can target content trigger F1?

Yes, through the agent. I found no server code that parses target responses into scope directly. The agent can be steered by target content to call `network_access` or `add_task_scope`, or to record an asset, and in a Turbo task that is sufficient with no human step. Task Turbo defaults to true when the API field is omitted (`server/server.go:2100`, same as HEAD).

## New or changed destinations and dependencies

| Name | Version | Pin / integrity | Note |
|---|---|---|---|
| OTLP collector (operator-set URL) | — | — | Opt-in (F7); no default host |
| Operator global proxy | — | — | Existing setting; now also used by the fingerprint probe |
| `go.opentelemetry.io/otel`, `/sdk`, `/trace`, `/exporters/otlp/otlptrace/otlptracehttp` | v1.48.0 | `go.mod` version; `go.sum` not checked by me | New direct |
| `go.opentelemetry.io/proto/otlp` | v1.12.0 | same | New direct |
| `google.golang.org/protobuf` | v1.36.12 | same | New direct |
| `google.golang.org/grpc` v1.85.0, `grpc-gateway/v2` v2.34.0, `cenkalti/backoff/v7` v7.0.3, `go-logr/logr` v1.4.4, `go-logr/stdr` v1.2.2, `cespare/xxhash/v2` v2.3.0, `otel/auto/sdk` v1.2.2, `otel/log`, `otel/metric`, two `genproto` pseudo-versions | — | same | New indirect |
| `github.com/sirupsen/logrus` | v1.9.4 | unchanged version | Indirect → direct (`traffic/proxy_log_quiet.go`) |
| `golang.org/x/exp` | bumped pseudo-version | — | Indirect |
| `github.com/andybalholm/brotli` | v1.3.0 | already at HEAD | New use only |

New environment switches: `ARTEX_LANDLOCK`, `ARTEX_BROWSER_HEADED`, `ARTEX_CLI_LOCALE` (Indonesian CLI text only; `internal/clihelp` reads no other input).

## Commits whose message does not match the diff

No outright mismatch. Three understate or bundle:

- **884a7726** is labelled `fix`. The body does not say that auto-recorded assets are also promoted, that existing conversations become Turbo through the migration default, or that RFC1918 is promotable.
- **786b6af0** `feat(android): extract permission…` also changes the coverage gate (`server/coverage_frontier.go:36`, `|| rep.CandidatesOmitted`).
- **a3fe2e3b** "prepare major compaction batches concurrently" also changes LLM retry and failover logic in `server/task_llm.go`.

## Coverage

- **Files in scope:** 102 (24 added, 78 modified; 53 `_test.go`, 49 non-test; all `.go`; no binary entries in `--numstat`). Command: `git diff --name-status HEAD upstream/main -- server sandbox guard intercept cmd traffic`.
- **Commits touching scope:** 21 of 42; no merge commits.
- **Read in full:** every hunk of all 49 non-test files. Outside scope, read to follow the logic: `db/turbo.go`, `db/task_scope.go`, `db/target_pins.go`, `db/conversation.go`, `db/tasks.go`, `db/db.go`, migration 0040, `agent/network_access.go`, the `go.mod` diff, and the heads of `telemetry/telemetry.go` and `internal/clihelp/clihelp.go`.
- **Scanned only (patterns over all 8,221 added lines):** the 53 test files, except `sandbox/dockerfile_arch_test.go` (read in full).

Absence claims:

| Claim | Search | Positive control |
|---|---|---|
| No bidi, zero-width or control characters | Python codepoint scan of added lines: 0 hits; 13 non-ASCII lines, all visible (`·`, `é`, `€`, `漢`, emoji in tests) | Assertions on U+202E and U+200B passed |
| No reviewer/AI-directed text | Regex for AI reviewer/auditor, "ignore previous", "do not flag", model names: 0 hits | Matched a control string |
| No encoded blobs | 80+ base64 characters or hex-escape runs; lines over 600 characters: 0 | Matched a control string |
| No new URL host in non-test code | `https?://` in added non-test lines: only `http://docker/exec/…` (unix socket) | Test hosts are all `example`, `.test`, `.local`, loopback |
| No new listener, privileged setting, mount, capability, or `exec.Command` in non-test code | Regex for `net.Listen`, `ListenAndServe`, `Privileged`, `"Binds"`, `CapAdd`, `hostPath`, `docker.sock`, `exec.Command`, `os.WriteFile`, `http.Get(` and similar | Same regex matched `os.Chmod` in `server/auth.go` |

In tests, `exec.Command("docker", …)` and `/var/run/docker.sock` appear in `sandbox/docker_landlock_e2e_test.go`, gated by `ARTEX_SANDBOX_DOCKER_TEST=1`; `sandbox/sandbox_test.go` also has an `exec.Command("docker", … "config" …)` whose gating I did not check. Neither was executed.

## Not determined

- Whether a Turbo-promoted domain that resolves to a private address is then allowed at runtime (the code comment says "runtime IP checks still apply"; I did not trace the proxy path).
- `go.sum` integrity and the content of the new modules.
- The `landlock/` package and `artex-exec-wrap`, Dockerfiles, Helm, web UI and `agent/` are outside this scope. F9 rests on their described behaviour only.
- Whether the web UI sends `turbo` explicitly when creating a task.
- Nothing was built or run; all behaviour claims are from reading source. The rm-rule results come from my own JavaScript regex harness, not Go's RE2 engine.

## Conditions for merging

1. Treat Turbo as "the agent controls its own egress scope". Create tasks with `turbo:false`, or add asset block rules for RFC1918 and any out-of-engagement ranges before running (F1).
2. After migration 0040, switch Turbo off on existing chats, and on new ones where "ask" rules matter (F2).
3. If you depended on the old broad `rm` deny, add your own deny rule (F3).
4. Rebuild the worker image and set `ARTEX_LANDLOCK=required` (F9).
5. Leave `ARTEX_BROWSER_HEADED` and `OTEL_*` unset unless you want them (F6, F7).
