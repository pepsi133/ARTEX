<!-- Raw report of a read-only audit subagent. Scope 08-published-indicators: published indicators checked against commit e9d4217e. See ../REPORT.md for the cross-checked conclusions. -->

# Published-indicator audit: `artex` at `e9d4217e` (`v0.7.2-50-ge9d4217e`)

None of the published malware indicators are present in this tree, but three things need attention before use. The guard allows unmatched tool calls by default, the GHCR compose file defaults to pre-0.7.2 images, and the Norma dependency could not be read at all.

- **Method:** static reading only; nothing from the repository was executed.
- **Scope:** 2072 files, excluding `.git`, `security-audit/` and the ignored `.remember/`.
- **Search tool:** `/usr/bin/grep -r -a` throughout, because `rg` in this shell is a wrapper function with no real binary behind it.
- **Text addressed to an AI or auditor:** none found. The only "ignore previous instructions" strings are the product's own prompt-injection test fixtures and defensive prompt text in `agent/untrusted_prompt.go:13,36`.

| # | Item | Verdict |
|---|------|---------|
| 1 | Flagged image namespaces | ABSENT in every image and FROM line; two prose-only string hits |
| 2 | `verifyCaptcha` / captcha in login / pre-auth exec | ABSENT |
| 3 | `go.mod` replace, Norma, vendor | PRESENT: Norma replaced to `github.com/BaaRai/Norma v0.4.14`; no vendor directory; Norma source CANNOT TELL |
| 4 | Hard-coded User-Agents, self-update | Update check PRESENT and opt-in; self-update ABSENT; `artex-enrich`, `artex-selfupdate`, `norma/` ABSENT |
| 5 | Telemetry | No network telemetry found; context telemetry PRESENT, on by default, local PostgreSQL only |
| 6 | Exact indicators | All ABSENT, except one `curl … \| sh` in `install.sh:151` (Docker's official installer) |
| 7a | Guard default | NOT FIXED: unmatched call is allowed |
| 7b | Monitor / TaskOutput / TaskStop / TaskList | FIXED: disabled when sandbox is required; default is `required`, fail closed |
| 7c | `POST /api/auth/init` setup token | FIXED |
| 7d | Bind address | FIXED for the binary and compose (127.0.0.1); `dev.sh` and the bench compose bind all interfaces |
| 7e | File modes | FIXED (0600 files, 0700 directories) |
| 7f | Executor uid | 10001 for agent processes; panel and runner containers themselves run as root |
| 7g | Version | At or after 0.7.2 in source; `docker-compose.ghcr.yml` defaults to 0.7.1 images |
| 8 | Lines over 1000 characters | 15 found, none whitespace-padded |

## 1. Images

No flagged namespace appears in any `image:`, `repository:` or `FROM` line.

**Search:** `/usr/bin/grep -r -a -n -i -E 'tomicdd|congdonglinux|autumn27|autumn26|mianhuatang11|andy1099zz|dgddw|ylh440104|mhtsec|ruoji6|toandbd1|trhhubsd'` over 2072 files. Positive control in the same pass: `baarai` matched 32 files.

String hits, all prose:
- `CHANGELOG.md:588`: "`docker-compose.yml` no longer references the `autumn27/artex` namespace, whose repository is gone" (records the removal).
- `README.md:1239`, `CHANGELOG.md:877,933,1069`, `docs/vulnerability-traffic-evidence.md:26`: links to the GitHub user `RuoJi6` (credits).

The Go module path is `github.com/Autumn-27/artex` and every import uses `github.com/Autumn-27/...`. This is the hyphenated GitHub name, not the Docker namespace `autumn27`, but it is the same upstream author.

**FROM lines** (all Docker Hub official library images, all digest-pinned):

| File:line | Image | Digest |
|---|---|---|
| `Dockerfile:16` | `node:22-bookworm-slim` | `sha256:bb1bfa8e…` |
| `Dockerfile:31`, `Dockerfile.egress-proxy:2`, `Dockerfile.mcp-rea:3`, `Dockerfile.runner:3`, `Dockerfile.worker:5` | `golang:1.26.12-bookworm` | `sha256:3b99e9aa…` |
| `Dockerfile:75`, `Dockerfile.egress-proxy:14`, `Dockerfile.runner:17`, `Dockerfile.worker:51` | `debian:bookworm-slim` | `sha256:e67eeead…` |
| `Dockerfile:166`, `Dockerfile.jepa:15` | `python:3.12-slim-bookworm` | `sha256:44cf1793…` |
| `Dockerfile.mcp-rea:20` | `eclipse-temurin:21-jdk-jammy` | `sha256:d8f38a1b…` |
| `Dockerfile.mcp-rea:22` | `node:24.22.1-bookworm-slim` | `sha256:be8204d4…` |
| `egress-guard/Dockerfile:4` | `alpine:3.20` | `sha256:d9e853e8…` |

`Dockerfile.mcp-rea:50` is `FROM runtime AS rea`, an internal stage.

**Compose and Helm `image:` lines:**

| File:line | Image | Pin |
|---|---|---|
| `docker-compose.yml:12`, `.ghcr.yml:28`, `.orbstack.yml:7`, `deploy/helm/artex/values.yaml:218` | `postgres:16-alpine` | digest `sha256:f2f98726…` |
| `docker-compose.yml:44,134,209,216`; `.sandbox.yml:38,95,102`; `.egress.yml:19` | `artex:local`, `artex-runner:local`, `artex-worker:local`, `artex-egress-proxy:local`, `artex-egress-guard:local` | built locally |
| `docker-compose.jepa.yml:41,83,118` | `${ARTEX_JEPA_IMAGE:-artex-jepa:local}` | built locally by default |
| `docker-compose.ghcr.yml:44,119,192,196` (and env at 150–151) | `ghcr.io/baarai/artex`, `-runner`, `-worker`, `-egress-proxy` at `${ARTEX_IMAGE_TAG:-0.7.1}` | **tag only, no digest** |
| `docker-compose.ghidra.yml:24` | `biniamfd/ghidra-headless-rest:1.2.1` | digest `sha256:971591a3…` |
| `docker-compose.bench.yml:16` | `artex-bench:latest` | built from `Dockerfile.bench` |
| `deploy/helm/artex/values.yaml:26,32,38,42,50` | `ghcr.io/baarai/artex`, `-runner`, `-worker`, `-egress-proxy`, `-jepa` | tag and digest empty; the chart refuses to render without one (`_helpers.tpl`) |
| `.github/workflows/ci.yml:81,168` | `postgres:16-alpine` | unpinned, CI only |

The Helm test values use `registry.example.com:5000/...` placeholders.

Findings:
- `docker-compose.ghcr.yml` pulls prebuilt images by mutable tag, and the default tag is 0.7.1, which predates the 0.7.2 fixes (see 7g).
- `biniamfd/ghidra-headless-rest` is a third-party Docker Hub namespace. It is not on the flagged list, is digest-pinned, opt-in, and attached only to an internal network.
- `docker-compose.bench.yml:15` references `Dockerfile.bench` and `bench/.env`. Neither exists in the tree, and the service uses `network_mode: host`.
- Dockerfile downloads are mostly checksum-verified (`sha256sum`, `--require-hashes`, `npm ci --ignore-scripts`). Exceptions are pinned by version only: `git clone --branch` of sqlmap and nuclei-templates (`Dockerfile:136,156`), `pip install requests==…` without hashes (`Dockerfile:177`), and `npm install -g @playwright/…` (`Dockerfile:307`).

## 2. Login backdoor

**ABSENT.** Search `captcha` (case-insensitive, 2072 files) returned no `verifyCaptcha` and no hit in `server/auth.go`. Positive control in the same pass: `server/sharedbrowser.go:94` `type sbCaptcha struct`, the shared-browser CAPTCHA detector.

The login request struct in `server/auth.go:1183-1186` has only two fields:
```go
Username string `json:"username"`
Password string `json:"password"`
```
`login()` (`server/auth.go:1175-1241`) does an IP rate limit, a bcrypt comparison and session issue. `server/auth.go`, `server/routes.go` and `server/perm/perm.go` contain no `exec.Command`, `os/exec`, `sh -c` or `bash`. Control: the same search finds `exec.Command` in `server/customtool.go`, `execpriv.go`, `execpriv_unix.go`, `isolation_unix.go` and `sharedbrowser.go`. I did not trace every helper the public handlers call (for example `issueSession`), so the pre-auth claim rests on the handlers themselves.

**Middleware chain** (`server/server.go:1240-1262`): `securityHeaders(limitRequestBody(root))`, then `/api/` goes through `cors(requireAuth(requirePerm(mux)))`. The token is bearer-only, never a cookie (`auth.go:718`). A route with no recorded permission answers 403 (`routes.go:57`).

**Routes needing no authentication** (7 of 317; the other 310 are `perm.Authenticated`), `server/server.go:879-887`:
- `GET /api/auth/status`
- `POST /api/auth/init` (needs the setup token)
- `POST /api/auth/login`
- `POST /api/auth/change-password` (checks the session inside the handler, per its comment)
- `POST /api/auth/logout` (calls `authenticate` itself)
- `GET /api/health` (returns only `{"ok":true}` without a session)
- `GET /api/ready`
- Plus `/`, the embedded static web UI.

The runner API (`sandbox/runner.go:55-59`) wraps every route in a constant-time bearer check. I did not review the other listeners (traffic proxy on 8788, SOCKS5, adb broker and relay, egress proxy) for authentication.

## 3. go.mod

- **Module path:** `module github.com/Autumn-27/artex` (not BaaRai).
- **Requires:** `github.com/Autumn-27/norma v0.4.11`.
- **The only replace directive:** `replace github.com/Autumn-27/norma => github.com/BaaRai/Norma v0.4.14`. So `BaaRai/Norma` is the replacement target, substituted for `Autumn-27/norma`, and it is three patch versions newer than the required version.
- **go.sum:**
  - `github.com/BaaRai/Norma v0.4.14 h1:MzJpsiBmbIofBSamk8YM5bZW9RPfXSvX6tyV4QK6iRc=`
  - `github.com/BaaRai/Norma v0.4.14/go.mod h1:BudWrf7iHl96FgHqFr/HwN3mKYmGjJDt+xL2ZHXfFZw=`
  - There is no line for `Autumn-27/norma`.
- **Vendor directory:** none (`git ls-files | grep -c '^vendor/'` returns 0; `find -type d -name vendor` is empty).
- **Second module:** `deploy/helm/test/chartcheck/go.mod`, a test tool with Kubernetes dependencies and no replace.

**CANNOT TELL for Norma itself.** Its source is not in the tree and not in the local module cache. Norma is the agent harness (sessions, tools, hooks, LLM transport), so the largest piece of executing code is unaudited here. One fact visible from ARTEX's side: `server/datadir_private.go:11-18` says Norma's Grep "runs an unpinned `npm install -g @vscode/ripgrep`, install scripts included" unless `NORMA_RIPGREP_NO_INSTALL` is set. ARTEX sets it to `1` (called at `server/manager.go:463`).

## 4. User-Agents and updates

| String | Where | Default |
|---|---|---|
| `artex-update-check` | `server/update_check.go:69`, GET to `https://api.github.com/repos/BaaRai/ARTEX/releases/latest` | off; needs `ARTEX_UPDATE_CHECK=1` |
| `artex-proxy-check` | `server/proxy_check.go:248,361`, sent to an operator-configured proxy and echo URL | on operator action |
| `ARTEX-Assessment/1.0` | `config/task_user_agents.go:15`, applied to target requests by `intercept/assessment_identification.go:16` | per-task opt-in (`task_user_agents`) |
| `artex-jepa-fetch` | `jepa_service/src/jepa_service/fetch_weights.py:36`, one-off HTTPS weight download checked against a SHA-256 | manual command |
| `Mozilla/5.0 (spa-api-recon)` and `(spa-api-recon spider)` | `skills/api-recon/scripts/harvest_static.py:23`, `spider_mpa.py:22` | only when the agent runs the skill |
| Custom LLM User-Agent | `agent/provider.go:664` | empty unless configured |

**ABSENT:** `artex-enrich`, `artex-selfupdate`, `selfupdate`, `self-update` and `norma/` in code. Same pass, positive control: `artex-update-check` found at `server/update_check.go:69`. The enrich probe uses `intercept.ApplyAssessmentUserAgent(req)` (`enrich/enrich.go:463`) and has no literal string.

**Update check:** PRESENT and opt-in. `updateCheckEnabled()` accepts only `1/true/on/yes`. It runs from the authenticated branch of `/api/health`, at most once per 24 hours. It reads only `tag_name` and downloads nothing.

**Self-update:** ABSENT. There are no `/api/update` routes, and no `os.Executable()` call feeds a rename or replace of the running binary. `CHANGELOG.md:642` records the removal of the `selfupdate` package. `update.sh` is a manual script that asks before `git pull --ff-only` and then rebuilds locally.

## 5. Telemetry

No network telemetry was found. Search: `telemetry|opentelemetry|\botel\b|analytics|sentry|posthog|segment\.io|mixpanel|amplitude|datadog|gtag|googletagmanager|plausible|umami` (case-insensitive).

- No telemetry package or directory exists.
- `web/package.json` has no such dependency; `Dockerfile:17` sets `NEXT_TELEMETRY_DISABLED=1`.
- "sentry" hits are the ScopeSentry asset-sync feature, which is operator-configured and disabled by default (`db/schema.sql:939`), and a tracker-domain list in `android/surface.go:582,589`.
- "otel" appears only as indirect dependencies of the chartcheck test module.

**Context telemetry** is PRESENT in `llmrec/context_telemetry.go:24-31`: "ON by default"; off with `ARTEX_CONTEXT_TELEMETRY=0|false|off|no`. Its destination is the local PostgreSQL table `llm_context` (`db/llm_context.go:147`, `InsertLLMContext`). It stores byte counts and token usage, no content. The `llmrec` package has no `net/http`, dial or URL use (the search returned only the `os.Getenv` line). Stale comment: `db/migrations/0009_llm_context.sql:1` still says "Opt-in".

## 6. Indicators

Each pattern was counted separately in one loop (`grep -r -a -l -i`, 2072 files):

| Pattern | Files |
|---|---|
| `moooooooooooops` | 0 |
| `192.162.199.167` (and the `192.162.` prefix) | 0 |
| `216.126.225.129` (and the `216.126.` prefix) | 0 |
| `SysDiag` | 0 |
| `Optimize-Build` | 0 |
| `build-bot` | 0 |
| `ci-bot@` | 0 |
| Control: `BaaRai` | 32 |
| Control: `dependabot` | 5 |

- The loose pattern `mooo` matched 4 PNG files, which is binary noise.
- Git history (3037 commits): the only bot author is `dependabot[bot]`, and no commit message matches the three bot indicators.
- `base64 -d | bash/sh`: ABSENT as executed code. It appears only in test fixtures and comments for the intercept rules (for example `db/intercept_seed_test.go:126`). `agent/sandbox_shell.go:228` builds `cmd=$(printf %s <b64> | base64 -d) && exec bash -c "$cmd"` to pass the agent's own command into the sandbox shell.
- `curl | sh`: PRESENT once in product code, `install.sh:151`: `curl -fsSL https://get.docker.com | sh`. It runs only when Docker is missing on listed distributions. It is Docker's official installer, unpinned and run as root.
- `README.md` has no password-protected archive link. Its hosts are github.com, raw.githubusercontent.com, img.shields.io, badgen.net, discord.gg, x.com and API documentation. Line 581 links to `github.com/BaaRai/ARTEX/releases` for zips, with no password mentioned.

## 7. Fix state

**(a) NOT FIXED: default allow.** In `guard/guard.go:216-218`, a tool outside the enabled set with no gate returns an empty result (allow):
```go
if !rules && !innerRules && !gated && !persist && !innerPersist {
    return hook.Result{}
```
At `guard/guard.go:239-244`, when no rule matches: "Ask the LLM fallback judge (if enabled); when it is off or unwired, keep current behavior and allow." Mitigations: the default gated tool set includes Bash, WebFetch, the shell tools, Write/Edit, ExecuteExtraTool and Monitor (`intercept/intercept.go:451-457`), and a failed rule load fails closed (`intercept.go:568`).

**(b) FIXED.** `agent/session.go:26-28`:
```go
if SandboxRequired() || !hasShellTool(opts.Tools) {
    opts.DisableBackgroundTasks = true
```
- All five session builders go through `newSession`, and `agentcore.NewSession` is called nowhere else.
- The default is `required`: `sandbox/types.go:224`, "Unset/empty defaults to \"required\""; an invalid value is a startup error.
- With no runner or Docker, tasks are refused and paused: "task paused, no local fallback" (`server/engine.go:957-975`; `agent/sandbox.go:171` errors instead of running on the host).
- `ARTEX_SANDBOX=off` logs a banner, runs agent commands locally in the panel container, and re-enables Norma's background tools for sessions that have a shell (`server/sandbox.go:58-64`).
- `ARTEX_ALLOW_UNISOLATED=1` (or `-dev-insecure-no-isolation`) lets the server start when the isolation self-test fails. Without it startup stops (`server/isolation.go:77-91`).
- Not verifiable: what Norma does with `DisableBackgroundTasks`.

**(c) FIXED.** `server/auth.go:981`: `if !s.checkSetupToken(req.SetupToken)` returns 403. The token is 16 random bytes, printed to stderr only, compared in constant time, and cleared after use.

**(d)**
- The binary defaults to loopback: `cmd/artex/main.go:114-116`, `-addr` default `"127.0.0.1:8787"`, proxy `"127.0.0.1:8788"`.
- In the container, `Dockerfile:351` uses `CMD ["-addr", ":8787", "-proxy", ":8788"]`.
- Compose publishes on loopback: `docker-compose.yml:115-116`, `"${ARTEX_BIND_ADDR:-127.0.0.1}:8787:8787"` and `"127.0.0.1:8788:8788"`.
- Exceptions: `dev.sh:18` uses `-addr :8787` (all interfaces), and the bench compose uses host networking.

**(e) FIXED.**
- `jwt.key` is created `O_EXCL` with 0600 inside a 0700 directory (`server/auth.go:92-96,162`).
- Transcripts, noa and the traffic index are narrowed to 0700/0600 at every start (`server/datadir_private_unix.go:41-73`, called at `cmd/artex/main.go:269`).
- Traffic blobs are 0600 (`traffic/traffic.go:1137`).
- Task workspace directories are 0775 by design, because they are shared with the executor.

**(f)**
- Agent processes run as uid/gid 10001 (`server/execpriv.go:26-27`; `Dockerfile:322-323`).
- The worker, egress-proxy and mcp-rea images end with `USER 10001:10001`; jepa uses 10002.
- The panel `Dockerfile` and `Dockerfile.runner` have no `USER` line. Both run as root: the panel so it can drop privileges, the runner so it can drive Docker.

**(g)** `CHANGELOG.md:5` is `## [Unreleased]` and line 21 is `## [0.7.2] - 2026-12-14`. Read-only `git describe --tags` gives `v0.7.2-50-ge9d4217e`. The version constant is `"dev"`, injected at build time (`cmd/artex/main.go:67`, `server/server.go:48`). The source is therefore at or after 0.7.2. `docker-compose.ghcr.yml` still defaults to 0.7.1 images.

## 8. Long lines

I scanned 1832 files with the listed extensions and found 15 lines over 1000 bytes. None contains a run of 80 or more spaces or tabs. A second scan of all 2055 text files for 150 or more whitespace characters between code found nothing.

| File:line | Length | Content |
|---|---|---|
| `server/ssrf_verification_test.go:22` | 1033 | URL test table |
| `web/src/components/ui/drawer.tsx:59` | 1168 | Tailwind class string |
| `web/src/components/ui/input-group.tsx:17` | 1120 | Tailwind class string |
| `web/src/components/ui/sheet.tsx:78` | 1160 | Tailwind class string |
| `web/src/components/ui/navigation-menu.tsx:90` | 1456 | Tailwind class string |
| `web/src/lib/mock/data.ts:758`, `:831` | 1018, 1100 | mock finding reports |
| `.github/scripts/bot.sh:131` | 1091 | LLM prompt for the project's CI triage bot |
| `deploy/helm/artex/templates/admission.yaml:106` | 1347 | CEL admission expression |
| `agent/worker.go:295`, `:296` | 1839, 1306 | agent prompt text |
| `agent/tools.go:1691` | 1069 | tool description |
| `agent/promptcatalog.go:65` | 1527 | agent prompt text |
| `agent/finding_workflow.go:223` | 1641 | agent prompt text |
| `agent/planner.go:190` | 1556 | agent prompt text |

Also found:
- `server/skill_upload_test.go` contains two U+202E (right-to-left override) characters, in a test fixture.
- `.gitattributes` has `skills/edr-bypass-re/ export-ignore`, so that skill is left out of source archives.
- `web/package.json:14` has `"prepare": "cd .. && husky web/.husky"`, so `npm install` in `web/` installs a git pre-commit hook.

## Open questions

1. The Norma source (`github.com/BaaRai/Norma v0.4.14`) is needed to settle items 3, 4 (`norma/` User-Agent) and 7b fully. This needs a network fetch or a populated module cache, both outside this task's rules.
2. Whether the published `ghcr.io/baarai/*` images match this source cannot be told from the tree.
