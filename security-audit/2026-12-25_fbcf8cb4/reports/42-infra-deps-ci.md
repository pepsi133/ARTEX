<!-- Raw report of a read-only audit subagent (claude-opus-5-6). Scope 42-infra-deps-ci: update review, f72dd7bb to upstream/main fbcf8cb4. See ../REPORT.md for the cross-checked conclusions. -->

# Scope 42-infra-deps-ci, f72dd7bb..fbcf8cb4

## 1. Verdict

**No malware found, but risks remain.** The changes in this scope add no backdoor, phone-home, unverified download or persistence. The main risks are new request tools that skip the approval rules (widens N1) and Host override for plain HTTP (widens N3).

## 2. Findings

Some findings rest on code outside my paths, where a changed document or compose file led me there. I name those files. "Beyond the VM" means what an attacker gains past the disposable machine.

| ID | Sev. | file:line | What the code does | Why it matters | Confidence |
|---|---|---|---|---|---|
| U42-1 | MEDIUM | `agent/wiretools.go:73`, `intercept/intercept.go:490`, `guard/guard.go:227`; `docs/identity-diff.md`, `docs/injection-probes.md` | Commits ea151840, 40936f8f and ffa8a89a add `AuthMatrix`, `verify_sqli`, `verify_timing`, `batch_probe` and `probe_body_contract`: `return append(tools, tsx.rawHTTPTool(), ... tsx.authMatrixTool(), ...)`. None is in `defaultEnabledTools`, and the guard evaluates rules only when `IsToolEnabled(ev.ToolName)`. | **N1 gets wider: two unruled tools become seven.** `AuthMatrix` with `allow_mutations` can replay POST, PUT, PATCH and DELETE as other accounts. The agent sets that flag itself. Beyond the VM: a steered agent changes data on in-scope systems with no ask or deny rule. Limits: 4 mutating endpoints per `AuthMatrix` call, plus the target gate, egress policy and host lease. | Confirmed |
| U42-2 | MEDIUM behind a shared front, else LOW | `sandbox/proxy.go` (`handlePlainHTTP`, `checkHostOverride`), `docs/SANDBOX.md:382` | fbcf8cb4: `outReq.Host = override`. The worker proxy now forwards a client Host that differs from the approved URL. Policy, pinning and audit log use the URL only. | **N3 gets wider.** Plain `curl -H "Host: ..."` now works, with and without capture. Removing the wire tools therefore no longer covers plain HTTP. Beyond the VM: requests reach another tenant on an approved address, and the firewall sees only that address. Only a domain **deny** rule stops a Host. An out-of-scope Host is not refused. | Confirmed |
| U42-3 | LOW | `guard/guard.go:388-404` | d881f127 adds, after a denial: `use that shape and request approval again`. The base text ended at "do not reach it another way". | Invites repeat approval requests after an operator's "no". This adds approval fatigue, and Turbo may accept the reshaped request. The gate still applies. | Text confirmed, effect plausible |
| U42-4 | LOW | `agent/cve_lookup.go:33`; `CHANGELOG.md` [Unreleased] | 94552d4b adds a fixed host: `https://raw.githubusercontent.com/cisagov/vulnrichment/develop`. Bound to planner and worker. | Sends only a validated CVE ID. With the sandbox required, the task egress policy must allow the host, so it is blocked by default. The risk is approving it: a scope grant covers all of `raw.githubusercontent.com` for the worker, which can then fetch any public code there. | Confirmed |
| U42-5 | LOW | `docker-compose.ghcr.yml:59,162,241,245` | `${ARTEX_IMAGE_TAG:-0.7.1}` for all four images: tag only, no digest. The changelog lists 0.7.2, and this range is "Unreleased". | Unchanged default. An operator who uses this file runs older code, **without** the fixes in 8be0e9b6. Build from source, as the base report says. | Confirmed |
| U42-6 | LOW | `README.md:314` | Still says "Turbo mode: a per-task switch, off by default". `server/dto.go:74` and `server/server.go:2293` say on, and `server/orchestration.go:359` has `turbo := true`. | N5 is unchanged. The operator is misinformed about the main approval switch. | Confirmed |
| U42-7 | LOW | `SECURITY.md:108`, `server/execpriv_unix.go` (`sandboxTaskDirMode`) | 98f1c0b5: with the sandbox required, `tasks/<id>` becomes 3775 for the executor group instead of root 0755. | Containers can place entries, including symlinks, beside the root-owned run directories. The sticky bit blocks renames. `SECURITY.md` admits a window in which the runner still gives the directory to the worker uid, and says some root path operations follow symlinks. Reach: panel files inside the VM. | Mode confirmed, exploitation plausible |
| U42-8 | LOW, opt-in | `server/tool_usage_otel.go:67-70`, `.env.example:160-178` | a0204f86 exports a span per catalog tool call. With `CAPTURE_CONTENT=SPAN_ONLY` it adds raw arguments and results, with no redaction in this function. | Off until an OTLP endpoint is set. With content capture on, target data reaches that collector. | Confirmed |
| U42-9 | INFO | `go.mod:101`, `go.sum:1-2` | c5534eb7 moves Norma, the agent core, from v0.4.14 to v0.4.15. | The most sensitive dependency change here. The source was not available. The commit message claims a stricter `shell_open`/`shell_send` floor. | Change confirmed, content unknown |
| U42-10 | INFO | `.env.example:115`, `docs/SANDBOX.md:251` | `ARTEX_LLM_REQUEST_TIMEOUT` and `ARTEX_PAUSED_SANDBOX_IDLE_WAIT` are documented, but neither main compose file passes them. | Setting them in `.env` has no effect in Compose. | Confirmed |
| U42-11 | INFO | `CHANGELOG.md` | a5cba1c1 and 98f1c0b5 insert the same entries under dozens of old "Fixed" headings (45 copies of the default-port entry). | Looks like a bad scripted edit. Old release notes now claim fixes they did not ship. | Confirmed |

No text in the added lines addresses an auditor or AI agent. One changelog line mentions "pages that address AI agents", as a feature description.

### Changes that reduce risk

- **8be0e9b6 (egress):**
  - More cloud metadata addresses are refused, on the panel side too (`sandbox/policy.go`, `inNever`). The Helm lists match.
  - A name that resolves to one of the process's own interfaces is refused unless a scope CIDR covers it.
  - Rewrite rules no longer add credentials to clear HTTP by default.
- **88a2a1dd:** `scripts/backup.sh` no longer sources `.env`. It parses it as data, and I found no `eval`.
- **9496ab2b:** `reset-password.sh` keeps a DSN password out of the process list and the printed target. It now follows `ARTEX_PG_*`, so check the printed target before you confirm.
- **f64e4168:** `.env.*` is excluded from git and Docker builds, and `secret.key` from Docker builds.
- **573d0184:** `install.sh` still binds PostgreSQL to `127.0.0.1`. On a failed start it removes only the container it created.
- **3c7e4722 and b750e3f2:** ban handling and a login guard lower the risk of locking client accounts.

### Commits that change a security boundary

| Boundary | Commits |
|---|---|
| Request tools outside the rules | ea151840, 40936f8f, ffa8a89a |
| Egress and sandbox | 8be0e9b6, fbcf8cb4, 98f1c0b5, f039ebab, 21f40896 |
| Approval flow | d881f127, ad9827a0, c177567a, 902cc3d9, 4687350f, 1a42d611, c3f4b554 |
| Outbound connections | 94552d4b, a0204f86 |
| Secrets | f64e4168, 9496ab2b, 88a2a1dd, cf5a6ead, 3b22b388, de0ba4e9, 5a30e0c5, 1419aa79 |
| Dependencies | c5534eb7, ae5b5248 (Helm test module only) |
| Compose wiring | 86ec5e00 |

I read the code of only some of these. I classified the rest from the commit subject and changelog: f039ebab, 21f40896, 902cc3d9, 4687350f, c3f4b554, 1a42d611, 3b22b388, de0ba4e9, 5a30e0c5 and 1419aa79.

### Base findings

| Base | Status |
|---|---|
| N1 | **Worse** (U42-1). Any deny rule on tool names must now cover all seven tools. Capture off still removes them, because they need a live recorder (`agent/wiretools.go:70`). |
| N2 | **Partly reduced** by 8be0e9b6: metadata is now refused on the panel side. A scope CIDR can still open loopback, Docker networks and the VM's own LAN address. `docs/SANDBOX.md:52` confirms the last for workers. |
| N3 | **Worse** (U42-2). |
| N4 | Unchanged: `server/manager.go:505-506` still sets both defaults to `true`. |
| N5 | Unchanged (U42-6). |
| N9 | Unchanged: `docker-compose.yml:196` mounts skills read-only. The GHCR file still does not. |
| N15 | JEPA part unchanged in effect. 693787d7 fixes only a file-tail read. New: a target can also slow or stop work with rate limits, 404 sweeps or an apparent ban. |
| N6-N8, N10-N14, N16 | Not in my paths. Not assessed. |

### New defaults

| Item | Default | Effect on control |
|---|---|---|
| Five new worker tools | On with capture, which is on | **Weakens** (U42-1) |
| Foreign Host on plain HTTP | On, no switch seen | **Weakens** (U42-2) |
| `cve_lookup` | Bound, blocked by egress policy until scoped | Neutral until approved |
| `tasks/<id>` mode 3775 | On with the sandbox required | Slightly weaker (U42-7) |
| `ARTEX_TARGET_BACKOFF`, `ARTEX_NOT_FOUND_STORM` | On, 400 | Safer |
| Clean-room retest, `ARTEX_BUDGET_CACHE_FACTOR` | Off, 1.0 | Neutral |

86ec5e00 also passes the stateful guard (`on`), interactive shell (empty) and extra hosts (empty) settings through the GHCR file. `ARTEX_TASK_EXTRA_HOSTS=host.docker.internal:host-gateway` would add a name for the VM host inside the task network, so leave it empty.

## 3. External destinations

| Destination | file:line | Purpose | Integrity |
|---|---|---|---|
| `raw.githubusercontent.com` | `agent/cve_lookup.go:33` | **New.** CVE record, as data | TLS only, moving branch `develop`, 1 MiB cap |
| Operator's OTLP endpoint | `docker-compose.yml:132-133` | Existing, now also tool spans | Operator's choice |
| `get.docker.com` | `install.sh:159` | Unchanged: `curl -fsSL ... \| sh` | **None beyond TLS** |
| Docker Hub `postgres:16-alpine` | `install.sh:410` | Unchanged image, local install only | Tag only. The compose files pin a digest. |
| `ghcr.io/baarai/*` | `docker-compose.ghcr.yml:59,162,241,245` | Unchanged | Tag only |
| Docker Hub `biniamfd/ghidra-headless-rest` | `docker-compose.ghidra.yml:24` | Unchanged, optional | Digest pinned |
| Go module source | `go.mod`, chartcheck `go.mod` | Builds and CI | `go.sum` |

The new Ghidra health check contacts only `127.0.0.1:9090`. `ci.yml` gains no action, download, secret or permission.

## 4. Coverage

- **Denominator:** 66 files (60 modified, 6 added), from `git diff --name-only f72dd7bb fbcf8cb4 -- <scope paths> | wc -l`. 74 of the 188 commits touch the scope. No binary files.
- **Diff read in full:** all 53 non-test files. I did not re-read unchanged parts of these files, except short sections around some changes.
- **Searched only (13 test files):**
  - `guard/guard_test.go`, `jepa/config_test.go`, `jepa/sink_test.go`, `llmpool/pool_test.go`, `jepa_service/tests/test_auth.py`
  - `scripts/posture_check_test.py`, `scripts/test_xbow_bench.py`, `scripts/benchmark/test_drost.py`
  - `scripts/test-backup-env.sh`, `scripts/test-reset-password.sh`, `scripts/test-rotate-secrets.sh`, `scripts/test-verify.sh`, `scripts/test-extract-changelog-section.sh`

  I saw the JEPA and `llmpool` test diffs as well. Hits were stub binaries in `mktemp` directories, mocks, loopback addresses and fake credentials. I judged most from the matching line and read context for three scripts.
- **Not opened:** none of the 66.

| Absence claim (2,982 added lines) | Result | Positive control |
|---|---|---|
| Invisible or bidirectional Unicode | 0 | Matched a planted sample |
| Base64-like runs of 80+ characters | 0 | Matched a planted sample |
| Private keys, AWS, GitHub or `sk-` keys | 0 | Matched a planted sample |
| `curl`/`wget` with options, `\| sh`, `eval`, `/dev/tcp` | 2, both documentation | Matched a planted sample |

These patterns miss blobs split into short pieces and unusual key formats.

## 5. Not determined

- **Norma v0.4.15.** Settle it with a source diff against v0.4.14 and a check of both `go.sum` lines against `sum.golang.org`.
- **chartcheck dependencies** (`cenkalti/backoff/v7`, OpenTelemetry 1.48, grpc 1.85, others). The hashes were not checked. The module is under `deploy/helm/test`, not in the product build.
- **U42-3:** whether a reshaped request opens a new approval row after a human denial, and whether Turbo then accepts it. A lab test settles it.
- **U42-7:** whether any root path operation follows a symlink planted in `tasks/<id>`. This needs a review of the server file operations.
- **U42-2:** I read the proxy change, but not all of `sandbox/wire_host.go` or the capture side.
- **Published images:** nobody compared them with this source.
