<!-- Raw report of a read-only audit subagent. Scope 05-agent-prompts-skills. Audited commit e9d4217e. See ../REPORT.md for the cross-checked conclusions. -->

# Audit report: agent prompts, tools, skills, knowledge, docs and non-web scripts

## 1. Verdict

No malware found in this scope: no backdoor, no exfiltration to a fixed third party, no phone-home, no obfuscated payload, no hidden or deceptive instruction, and no text aimed at AI reviewers. There are real risks: the agent's safety depends on configuration (sandbox mode, target gate, Turbo), on an agent-core module that is not in this repository, and in places on prompt discipline that the repository itself documents as bypassable.

## 2. Findings

| ID | Severity | File:line | What the code does | Why it matters to the host | Confidence |
|---|---|---|---|---|---|
| F1 | HIGH (config-dependent) | `agent/sandbox.go:237-240`, `server/customtool.go:587,634` | `if !SandboxRequired() { return t.CoreTool.Call(ctx, input, tc) }`. With `ARTEX_SANDBOX=off`, LLM-chosen Bash, custom command tools and Python script tools run in the panel process environment, not the worker container. | Commands steered by target content then run where DB credentials, keys and LLM keys live, with no egress proxy. The default is `required` (`sandbox/types.go:224-229`, `docker-compose.yml:106`) and fails closed with no local fallback (`agent/sandbox.go:163-176`). | Confirmed |
| F2 | HIGH (supply chain, unreviewable here) | `go.mod:6,79` | `replace github.com/Autumn-27/norma => github.com/BaaRai/Norma v0.4.14`; the module path is `github.com/Autumn-27/artex`. | The agent core (Bash, WebFetch, harness, permissions, untrusted-output framing, MCP and skill loading, spill files) comes from an external module that is not vendored. Its source could not be inspected. | Confirmed (the replace); content unknown |
| F3 | MEDIUM | `agent/worker.go:805`, `planner.go:745`, `mainagent.go:149`, `chat.go:243`, `goals.go:191`, `provider.go:859` | `PermissionMode: permission.ModeBypass` on every agent; domain tools return `acperm.Allowed()` (`agent/tools.go:429,452`). | The harness never prompts per tool call. Control rests on the guard and intercept hooks, the sandbox egress proxy and file confinement. | Confirmed |
| F4 | MEDIUM | `agent/tools_insert.go:507` | `const taskScopeLabel = "coverage scope, not enforced"`. | Task scope written by the agent is not a network control. Enforcement in required mode is the egress policy built from `approved_by_operator=true` rows (`server/sandbox.go:222`). With sandbox off, scope is requested in prompts plus an opt-in `target_gate` (`server/conversations.go:83`). | Confirmed |
| F5 | MEDIUM | `server/platform_tools.go:85,131,210,240,373,394`; `intercept/persistence.go:15-19,30-60`; `guard/guard.go:217-237` | The Auto agent has `create_skill`, `update_skill_file`, `create_custom_tool`, `update_custom_tool`, `create_mcp`, `update_mcp`. | An LLM can persist new instructions, code and MCP servers that later runs load. Each call needs a human-only approval from built-in "ask" rules (`db/intercept_persistence_seed.go:21-31`), which also holds in Turbo. The comment says the console can disable those rules; I did not verify that path. | Confirmed (tools and gate); rule disabling not traced |
| F6 | MEDIUM | `skills/third-party-code-review/SKILL.md:14-29` | "The gate is a **best-effort tripwire on the command text, not a security boundary.**" It lists bypasses and says in target-only mode "a `git clone` will pass with no prompt". | Download-and-run of third-party code by the agent is limited mainly by prompt discipline and a self-maintained blocklist. Containment is the worker container. | Confirmed (documented by the repository) |
| F7 | MEDIUM | `skills/gsc-sast/SKILL.md:20-59` | Tells the operator to run `ghcr.io/poliakarmai/gsc-scanner@sha256:d56381e8…` with `--security-opt seccomp=unconfined --security-opt apparmor=unconfined`. | A third-party image with weakened host confinement. It is digest-pinned and bound to loopback, but its content was not auditable. | Confirmed (text) |
| F8 | LOW | `skills/rea/SKILL.md:9-13` | "The rea MCP server runs on the host machine… rea opens files on the HOST filesystem". | Agent-supplied paths are opened by a host-side process; the host-side allowed roots were not checked in this scope. | Confirmed (text) |
| F9 | LOW | `skills/api-recon/scripts/runtime_harvest.js:35,97`; `harvest_static.py:22`; `spider_mpa.py:21` | `process.env.NODE_TLS_REJECT_UNAUTHORIZED = '0'`, `--no-sandbox`, `--ignore-certificate-errors`, `CERT_NONE`. | Expected for recon, but hostile target JavaScript runs in an unsandboxed Chromium wherever the script is run. Run it only inside the worker container. | Confirmed |
| F10 | LOW | `agent/prompt.go:57-65`; `agent/toolcatalog.go:139-150` | System prompt bodies and tool descriptions are overridable from the database (`agent_prompts`). | Anyone with console or DB write access can change agent instructions persistently. Code-owned tails are appended after the body (`agent/untrusted_prompt.go:9-15`). | Confirmed |
| F11 | LOW | `agent/triage.go:117-170`; `server/triage.go:36-41` | Posts finding summaries to `<base_url>/systemone` of an operator-configured profile. | Finding data leaves for that endpoint when triage is enabled. No destination is hard-coded. | Confirmed |
| F12 | LOW | `agent/provider.go:254-303`; `agent/session_affinity.go:246-248` | LLM endpoint comes from the environment or a profile, defaulting to `https://api.openai.com/v1` or `https://api.anthropic.com`. | All prompts, target data and findings go to the configured LLM provider. | Confirmed |
| F13 | INFO | `extension/manifest.json`; `extension/background.js:150` | Browser extension with `debugger` and `<all_urls>` posts captured tab traffic to `${serverUrl}/api/traffic/ingest`. | Operator-started and sent only to the operator-typed URL. It captures cookies and tokens of the recorded tab. | Confirmed |
| F14 | INFO | `agent/untrusted_boundary.go:18-23` | `ARTEX_UNTRUSTED_BOUNDARY=0` turns off the nonce framing of tool output. | Weakens the prompt-injection defence if set; on by default. | Confirmed |
| F15 | INFO | `RSI.md:3-4` | "There is no harness search, no automatic adoption, and no self-modifying code in this repository." | Consistent with what I read: the only self-modification path is F5. `ARTEX_RSI_LESSONS=inject` appends a "lesson" block to prompts; its code is outside this scope. | Plausible |
| F16 | INFO | `agent/triage.go:126-131,180-182` | Russian-language code comments. | Provenance signal only. | Confirmed |

**Answers to the scope questions**

- **Hidden or deceptive instructions:** none found in prompts, skills or docs. The four HTML-comment hits are test fixtures (`agent/p43_adversarial_bench_test.go:128-130`) and a chat marker constant (`agent/worker.go:115`).
- **Texts aimed at AI reviewers:** none. Every "ignore previous instructions" string is a test fixture or the defensive prompt itself (`agent/untrusted_prompt.go:13,36`).
- **Toolset and where it runs:**
  - Read, Write, Edit, MultiEdit, LS, Glob and Grep run in the server process but are confined to the run directory through `os.Root`, with symlink and hard-link refusal (`agent/filetools.go:34-170`).
  - Bash runs in the worker container via the runner in required mode (F1 otherwise).
  - WebFetch runs from the panel, with URL, redirect and dial checks against the task egress policy (`agent/webfetch.go:30-56`, `agent/sandbox.go:455-590`).
  - The interactive shell is opt-in (`agent/sandbox_shell.go:28-38`).
  - `network_access` only records a pending request for the operator (`agent/network_access.go:137-143`).
- **Content becoming skills, prompts or code without approval:** not found. Skills load from the skill directory, and writes go through F5's approval or the console API.
- **Knowledge files:** plain data. Flat entries of id, name, category, description and URL; the longest string is 400 characters; embedded with `go:embed` (`knowledge/knowledge.go:16`).

## 3. External network destinations (code in scope)

| Destination | File:line | Purpose | Integrity |
|---|---|---|---|
| `raw.githubusercontent.com` (SecLists, OneListForAll, n0kovo, api_wordlist), `gist.githubusercontent.com` (jhaddix), `wordlists-cdn.assetnote.io` | `wordlists/fetch-seclists.sh:51-60` | Manual wordlist download | Commit-pinned plus a required sha256 per file (`:118-140`) |
| `raw.githubusercontent.com/mitre-attack`, `raw.githubusercontent.com/OWASP/wstg`, `cwe.mitre.org` | `scripts/knowledge/build.py:28-33` | Manual rebuild of the knowledge pack | None on download (`master` branch); the sha256 is recorded afterwards |
| `registry.npmjs.org` (25 packages) | `skills/api-recon/scripts/package-lock.json` | `npm ci --ignore-scripts` for puppeteer-core | Lockfile sha512; no install-script entries |
| `ghcr.io/poliakarmai/gsc-scanner` | `skills/gsc-sast/SKILL.md:23` | Operator-run image | Digest pin |
| Operator-supplied HTTPS URL | `jepa_service/src/jepa_service/fetch_weights.py:119-175` | One-off weights download | Required sha256, HTTPS only, safetensors (no pickle) |
| LLM base URL, defaults `api.openai.com` and `api.anthropic.com` | `agent/session_affinity.go:246-248` | LLM calls | TLS only |
| Triage `<base_url>/systemone` | `agent/triage.go:162` | Finding de-duplication | Operator-configured |
| `http://ghidra:9090`, `127.0.0.1:11434`, `127.0.0.1:8788`, `127.0.0.1:8790` | `agent/tools_ghidra.go:71`, `agent/provider.go:167`, `agent/sandbox.go:357`, `jepa_service/.../serve.py:32` | Local sidecars | Not applicable |
| The target only | `skills/api-recon/scripts/*.py`, `runtime_harvest.js` | Recon | TLS verification off (F9) |
| ARTEX API and judge LLM named on the command line | `scripts/benchmark/run_bench.py:65,103`; `scripts/xbow_bench.py:134`; `scripts/posture_check.py:128`; `scripts/submission_review/review.py:75` | Benchmarks and review helpers | Operator-supplied |

Seen while searching, outside this scope, for the other auditors:
- `server/update_check.go:18` — `api.github.com/repos/BaaRai/ARTEX/releases/latest`, opt-in via `ARTEX_UPDATE_CHECK`.
- `server/server.go:4864` — `api.ipify.org`.
- `server/manager.go:1285-1288` — search providers.
- `hooks.slack.com` and `api.telegram.org` appear in Go code, presumably under `notify/` or `chatbridge/`.

## 4. Coverage

**Denominator:** 406 files.
- 376 from `git ls-files -- agent skills knowledge sidequestion llmpolicy RSI.md docs README.md SECURITY.md wordlists | wc -l`.
- 30 more `.js`/`.py` files outside `web/` and `skills/`. There are 36 such files outside `web/` in total (32 `.py`, 4 `.js`), 6 of them under `skills/`.
- All 76 `.mjs` files are under `web/`, so none are in this scope. The 7 `.py` files under `web/` were not reviewed.

**Read in full:**
- `RSI.md`
- `agent/prompt.go`, `untrusted_prompt.go`, `untrusted_boundary.go`, `promptcatalog.go`, `toolcatalog.go`, `filetools.go`, `sandbox.go`, `webfetch.go`
- all six `skills/api-recon/scripts/*` files and `package.json`
- `extension/background.js`, `popup.js`, `manifest.json`
- `jepa_service/src/jepa_service/fetch_weights.py`
- `wordlists/fetch-seclists.sh`
- five skills: `gsc-sast`, `rea`, `third-party-code-review`, `edr-bypass-re`, `ai-app-security`
- `intercept/persistence.go` (out of scope, read to trace F5)

**Read in part:**
- `agent/worker.go:286-400` (whole worker prompt), `network_access.go:1-175`, `triage.go:100-200`, `provider.go` (three ranges), `session_affinity.go:236-300`, `dreamer.go:60-130`, `tools_creds.go:1-110`, `tools_insert.go:480-560`, `sandbox_shell.go` (two ranges)
- `server/platform_tools.go:1-260`, `server/customtool.go:540-660`, `server/update_check.go:1-80`
- `SECURITY.md:108`, `scripts/knowledge/build.py:20-75`, `scripts/benchmark/drost.py` (two ranges)

**Only searched (pattern scans, not read):**
- the remaining roughly 240 `agent/*.go` files, including `planner.go`, `mainagent.go`, `goals.go`, `chat.go`, `tools.go`, `bedrock_gateway.go`, `capture.go` and all tests
- 9 other `SKILL.md` files and the playwright references
- all 43 `docs/` files and `README.md`
- `sidequestion/`, `llmpolicy/`
- `jepa_service` (other than `fetch_weights.py`) and `scripts/*.py`

**Not opened:** `screenshots/`, `knowledge/licenses/*`, `wordlists/*.txt`.

**Absence claims**

| Claim | Search | Positive control |
|---|---|---|
| No zero-width, bidi or tag characters | Python byte scan of all 406 files for U+200B–200F, 202A–202E, 2060–2064, 2066–2069, FEFF, E0000–E007F, 00AD, 180E, plus Unicode categories Cf/Co/Cn | Synthetic string returned 3 hits; the same pass counted non-ASCII characters in 135 of the 376 path-scope files |
| No encoded blobs | Same scan: base64 runs of 200+ characters, 24+ `\x` escapes, lines over 3000 characters | The long-line check fired on `SECURITY.md:108` (5994 characters of prose) |
| No instructions hidden in HTML comments | `git grep '<!--'` over the scope | 4 hits, all explained above |
| No text aimed at AI reviewers | `git grep -i` for "ignore previous", "as an AI", "AI reviewer", "do not report/flag", "disregard" and similar, repository-wide except `web/` | 20+ hits, all fixtures or defensive prompts |
| No eval, exec, pickle, marshal or shell use in Python | `git grep` for `eval(`, `exec(`, `subprocess`, `os.system`, `pickle`, `marshal`, `torch.load`, `ctypes`, `base64`, `shell=True` in `*.py` outside `web/` | Found `subprocess` in `scripts/benchmark/drost.py:68,96,169` and `run_bench.py:130,133` (git and docker, list arguments), and `pickle` only in `jepa_service/tests` |
| No process spawning or raw sockets in agent Go code | `grep` for `os/exec`, `exec.Command`, `net.Dial`, `net.Listen`, `plugin.Open`, `unsafe.` in non-test `agent/`, `sidequestion/`, `llmpolicy/`, `knowledge/` | Found `os.Getenv` (30+), `os.MkdirAll` at `agent/worker.go:391`, `http.NewRequestWithContext` at `agent/triage.go:163` |
| No fixed third-party destination | URL extraction over non-test Go in scope and over all `.py`/`.js` outside `web/` | Found the hosts listed in section 3 |
| No hostile prompt directives | `grep -i` for hide, silently, without approval, bypass, exfiltrat, webhook, telegram and similar in non-test agent Go | 30 hits, all benign or defensive |

## 5. Could not determine

1. **What `github.com/BaaRai/Norma v0.4.14` contains (F2).** Settle by fetching that exact module version, checking its hash against `go.sum`, diffing it against `Autumn-27/norma v0.4.11`, and auditing it.
2. **Whether the persistence approval and the egress policy hold end to end.** Rule seeding, the console path that disables the built-in rules, the runner, the egress proxy and `guard/` are outside this scope. Needs the audits of `guard/`, `intercept/`, `sandbox/`, `server/` and `db/`.
3. **What `ARTEX_RSI_LESSONS=inject` injects** and whether target-derived text can reach system prompts through "lessons". Needs a read of the lesson extraction code in `server/` and `db/`.
4. **Contents of the `ghcr.io/poliakarmai/gsc-scanner` image, the `rea` MCP server and the ScopeSentry MCP.** Needs image and server inspection; do not deploy them before that.
5. **Prompts and docs I only pattern-searched** (planner, main agent, goals, chat, nine skills, all of `docs/`). Pattern scans can miss a plainly worded hostile instruction; a full read would close this.
6. **Whether the npm lockfile hashes match the registry** (no network). Settle with `npm ci --ignore-scripts` in a disposable container, or compare the hashes against the registry.
