<!-- Raw report of a read-only audit subagent. Scope 09-norma-network: network and data flow of the Go module github.com/BaaRai/Norma v0.4.14 (h1 hash equal to go.sum). See ../REPORT.md for the cross-checked conclusions. -->

## 1. Verdict

No malware found in `github.com/BaaRai/Norma@v0.4.14`: no backdoor, phone-home, telemetry, updater, persistence, miner, obfuscated payload or hard-coded credential in the files I read or searched. It does carry real host risks, chiefly an unverified `npm install -g` triggered by a no-prompt tool and several permission-gate bypasses that let model-driven (so prompt-injectable) actions run on the host without approval.

## 2. Findings

All findings are confirmed by reading the code. Whether each one is reachable in ARTEX depends on how ARTEX wires this module, which is outside this scope (see section 5).

| ID | Sev | Location | What the code does | Why it matters to the host |
|---|---|---|---|---|
| N-01 | HIGH | norma:tool/ripgrep.go:64, called from norma:tool/search.go:225 | `exec.Command("npm", "install", "-g", "@vscode/ripgrep")` runs when `rg` is not on PATH and `npm` is. Grep is `ReadOnly: always` (search.go:162), so the first Grep call triggers it with no approval. No version pin, checksum or signature; the installed binary is then executed (ripgrep.go:148). | Silent global install of unpinned third-party code from the npm registry, including its install scripts, with the operator's privileges. Off only with `NORMA_RIPGREP_NO_INSTALL=1`, `NORMA_DISABLE_RIPGREP=1`, or `rg` pre-installed. |
| N-02 | HIGH | norma:tool/shell_tools.go:28-29; norma:tool/shell_session.go:315 | Every interactive-shell tool (`shell_open`, `shell_send`, …) declares `return permission.Allowed()`. `shell_open` runs `bash -c <model command>` in a PTY. The pipeline returns a tool's own Allow at stage 3 (norma:permission/permission.go:117), before the ask stage. | Arbitrary host commands with no approval prompt in default, dontAsk and auto modes, and without the Bash "catastrophic" regex floor. Only plan mode, a deny rule, or `AGENT_CORE_DISABLE_INTERACTIVE_SHELL` stops it. Opt-in via `ShellSessionTools()`. |
| N-03 | HIGH | norma:tool/deferred.go:240-241, 270 | `ExecuteExtraTool` has `Permissions: … permission.Allowed()` and then calls `return t.Call(ctx, params, tc)` directly on the inner tool. | Any deferred, unlocked tool (for example Bash or MCP tools) runs without its own `CheckPermissions`, the ask callback, or per-tool deny rules. Hooks see only the wrapper name. |
| N-04 | MEDIUM | norma:tool/websearch.go:97; norma:permission/permission.go:114 | `web_search` sets `ReadOnly … return true`; the pipeline auto-allows read-only tools before the tool's `AskUser` at line 104 is considered. The comment "require approval" is false. | Model-chosen query strings go to a third-party search host with no prompt. Combined with auto-allowed Read on any absolute path (norma:tool/files.go:46, norma:tool/helpers.go:117-121), an injected page can make the agent read a local secret and leak it in a query. |
| N-05 | MEDIUM | norma:permission/permission.go:146 | `if i := strings.IndexByte(r, '('); i > 0 && r[:i] == toolName { return true }`. The argument of a rule is ignored. | An allow rule such as `Bash(git:*)` allows every Bash command. |
| N-06 | MEDIUM | norma:tool/webfetch.go:143-147, 241-245 | When a proxy is configured and the proxied fetch fails with a "proxy-like" error (EOF, reset, refused, tls:), the same URL is retried directly with no proxy. On by default. | An operator who routes WebFetch through a proxy for anonymity or recording can have traffic go out from the real host IP. An adversarial target can provoke it by resetting connections. Off with `DisableDirectRetry`. |
| N-07 | MEDIUM | norma:tool/task.go:178 (`base := os.Environ()`); norma:mcp/stdio.go:35 | Bash, background tasks, PTY sessions and MCP servers inherit the full process environment. | `ANTHROPIC_API_KEY`, `OPENAI_API_KEY` and any other secret in the host process are readable by every model-issued command (`env`) and from there reach the LLM context. |
| N-08 | MEDIUM | norma:subagent/subagent.go:137-149, 173-175 | The subagent `QueryInput` carries no `Allowed`/`Disallowed`; empty `Tools` means `return parent`. The `Agent` tool itself is `permission.Allowed()` (line 80). | Parent deny rules do not apply inside a subagent; it gets the whole parent registry. |
| N-09 | LOW | norma:llm/retry.go:29-35; norma:llm/anthropic.go:117; norma:tool/websearch.go:360, 413, 500, 624 | Default `http.Client` follows redirects. Keys are sent as `x-api-key`, `X-Subscription-Token`, `X-API-Key`, or in the JSON body (Tavily `"api_key"`). | Go strips only Authorization/Cookie on cross-host redirects. A configured endpoint that answers 307/308 to another host receives these keys and the full prompt body. Needs a hostile or compromised configured endpoint. |
| N-10 | LOW | norma:llm/provider.go:202, 210, 215, 232, 234 | With empty config, key and base URL fall back to `ANTHROPIC_API_KEY`/`OPENAI_API_KEY` and `ANTHROPIC_BASE_URL`/`OPENAI_BASE_URL`, then to the public endpoints. | Ambient environment variables can redirect all prompts and the key, and a key the embedder did not pass can be picked up silently. |
| N-11 | LOW | norma:tool/webfetch.go:122-123, 224 | `InsecureSkipVerify: true` when `InsecureTLS` is set (opt-in); the only URL check is an `http(s)://` prefix. | No block on localhost, RFC1918 or cloud-metadata addresses; WebFetch does ask for approval. The same client and TLS options serve web_search (websearch.go:118). |
| N-12 | LOW | norma:tool/task.go:223, 232, 269; norma:transcript/transcript.go:77-80; norma:noaadapter/state_store.go:171; norma:noaadapter/archive.go:51; norma:memory/memory.go:111 | Fixed `$TMPDIR/norma` created `0o755`; `os.RemoveAll` of sibling session dirs older than a TTL; transcripts, archives, state and memories written `0o644`. | On a multi-user host, conversation logs (which can hold target credentials) are world-readable, and the predictable temp path can be pre-created by another user. Task output files are `0o600`. |
| N-13 | LOW | norma:tool/bash.go:20-25 | The "catastrophic" floor is four regexes (`rm -rf /`, fork bomb, mkfs, dd). | Trivially bypassed (`rm -rf /*`, `$HOME`); not a sandbox. Bash and Monitor do ask in default mode. |
| N-14 | INFO | norma:go.mod:1 | Module declares `github.com/Autumn-27/norma` but is served from `BaaRai/Norma`. | The code is a third-party fork's copy; I could not diff it against Autumn-27 upstream here. |
| N-15 | INFO | norma:tool/webfetch.go:236; norma:tool/websearch.go:249, 503; norma:mcp/mcp.go:183 | Identifiers sent: UA `norma/0.4` to fetched targets; a spoofed Firefox UA to DuckDuckGo; `X-Keenable-Title: Norma`; MCP clientInfo `norma 0.2`. | Targets can fingerprint the tool. No hostname, username, machine ID or session ID is sent to anyone. |
| N-16 | INFO | norma:skill/skill.go:214-249; norma:memory/memory.go:58; norma:mcp/stdio.go:33 | Skills and memories load only from directories the embedder passes; the MCP stdio client runs `exec.Command(command, args...)` from the embedder's arguments. | The module reads no `~/.claude`, `~/.config`, `~/.ssh`, `~/.aws`, or working-directory config by itself, and executes nothing from skill files (SKILL.md is text for the model). Which directories and commands are used is decided by ARTEX. |

No text addressed to an AI reviewer or auditor was found. The only hits were test fixtures (norma:harness/untrusted_test.go:57, 101) and an example system prompt (norma:examples/security-audit/main.go:51).

## 3. External network destinations

None is contacted at import or startup: there is no `init()`, no package-level goroutine and no blank import.

| Destination | Location | When | Integrity |
|---|---|---|---|
| `https://api.anthropic.com` + `/v1/messages` | norma:llm/provider.go:232; norma:llm/anthropic.go:115, 162 | Default only if BaseURL and `ANTHROPIC_BASE_URL` are empty. Headers: content-type, x-api-key, anthropic-version, accept. Body: model, system, messages, tools, sampling parameters; no metadata or user ID. | TLS system roots, no pin |
| `https://api.openai.com/v1` + `/chat/completions`, `/responses` | norma:llm/provider.go:234; norma:llm/openai.go:324, 417; norma:llm/openai_responses.go:142, 256 | Default only if BaseURL and `OPENAI_BASE_URL` are empty. `Authorization: Bearer`. Responses API sends `store:false` and an optional host-supplied `prompt_cache_key`. | TLS, no pin |
| `https://html.duckduckgo.com/html/` | norma:tool/websearch.go:232 | Default web_search backend, keyless; POST of the query. | TLS, no pin |
| `https://api.search.brave.com/res/v1/web/search` | norma:tool/websearch.go:342 | Backend `brave-free`. | TLS |
| `https://api.tavily.com/search` | norma:tool/websearch.go:401 | Backend `tavily`; key in body. | TLS |
| `https://api.keenable.ai/v1/search/public` and `/v1/search` | norma:tool/websearch.go:462-463 | Backend `keenable` only (explicit opt-in). | TLS |
| `<DeepSeekBaseURL>/v1/messages` | norma:tool/websearch.go:565-575, 618 | Backend `deepseek`, host-configured. | TLS |
| Any model-supplied http(s) URL | norma:tool/webfetch.go:232 | WebFetch, after approval; 2 MiB cap. | none (optional skip-verify) |
| npm registry (indirect) | norma:tool/ripgrep.go:64 | N-01. | none in this code |
| `HTTP(S)_PROXY` environment | norma:llm/provider.go:248; norma:tool/webfetch.go:97-105 | Standard Go proxy-from-environment behaviour. | n/a |

Documentation-only literals, never contacted: `ai.google.dev` (norma:llm/types.go:63, norma:llm/openai.go:49), `api.deepseek.com` (norma:examples/custom-llm/main.go:28, README), `apache.org` (LICENSE).

## 4. Coverage

**Denominator:** 239 files, of which 234 are `.go` (123 of them `_test.go`) and 5 are other (go.mod, go.sum, README.md, LICENSE, .gitignore). Counted with `/usr/bin/find . -type f | wc -l` and the `-name '*.go'` / `'*_test.go'` variants. Zero symlinks; `file` reports every file as text.

| Package | Files | Lines |
|---|---|---|
| agentcore | 10 | 1602 |
| cmd/agentcore | 1 | 196 |
| compaction | 11 | 2280 |
| coordinator | 2 | 253 |
| examples (5 dirs) | 6 | 588 |
| harness | 22 | 3803 |
| hook | 3 | 390 |
| llm | 33 | 5001 |
| mcp | 3 | 414 |
| memory | 4 | 476 |
| noa | 52 | 9887 |
| noaadapter | 31 | 6859 |
| permission | 2 | 209 |
| plan | 2 | 193 |
| skill | 4 | 569 |
| subagent | 2 | 372 |
| tool | 43 | 8059 |
| transcript | 3 | 451 |

**Read in full (19):**
- llm: provider.go, retry.go, readbody.go
- tool: webfetch.go, websearch.go, ripgrep.go, bash.go, helpers.go, task_unix.go, pty_unix.go
- mcp: mcp.go, stdio.go
- agentcore/agentcore.go, skill/skill.go, hook/hook.go, permission/permission.go, memory/memory.go, harness/tools.go, noaadapter/identity.go
- cmd/agentcore/main.go, plus go.mod, go.sum and .gitignore

**Read in part:**
- llm/anthropic.go (20-175), llm/openai.go, llm/openai_responses.go (request structs, header and URL sites)
- tool/task.go (130-360, 685-712), tool/shell_tools.go (1-120), tool/shell_session.go, tool/deferred.go (195-272), tool/tool.go (140-183), tool/files.go, tool/monitor.go
- subagent/subagent.go (20-188), transcript/transcript.go (1-120), noaadapter/state_store.go, noaadapter/archive.go
- README.md (first 80 lines)

**Searched only, not opened:** all of `noa/` and `compaction/`, the rest of `harness/` and `noaadapter/`, `coordinator/`, `plan/`, the remaining `tool/` and `llm/` files, `examples/` (grep hits only), LICENSE, and all 123 test files.

**Absence claims** (each search ran over the whole module with `/usr/bin/grep -rnE`):

| Claim | Search | Positive control |
|---|---|---|
| No other network client, listener, DNS or WebSocket | `http\.(Client\|NewRequest\|Get\|Post\|…ListenAndServe)\|net\.(Dial\|Listen\|Lookup)\|tls\.\|websocket`, plus the import census | Found llm/retry.go:29 and webfetch.go:232. `net`/`net/http` appear only in llm, tool, agentcore (types) and tests (httptest). |
| No other URL or IP literal | `https?://…` and a dotted-quad regex | Found api.anthropic.com and the others above; zero IPv4 literals in non-test code. |
| No reads of home directory, hostname or user | `os\.(Getenv\|Environ\|Hostname\|UserHomeDir\|UserConfigDir…)\|user\.Current\|\.ssh\|\.aws\|\.claude\|\.config\|\.netrc` | Found provider.go:202 `os.Getenv("ANTHROPIC_API_KEY")`. No Hostname, UserHomeDir or user.Current anywhere. |
| No other process execution | `exec\.(Command\|CommandContext\|LookPath)\|syscall\.\|plugin\.Open\|unsafe\.\|go:linkname\|go:embed\|import "C"` | Found bash.go:160 and ripgrep.go:64. 15 hits, all listed in findings or benign (signal handling, kill, taskkill). |
| No `init()`, package-level goroutine or blank import | `^func init\(\|^var .*= func\(\|^\s*go func\|^var _ = ` and `^\s+_ "` | Found coordinator.go:131 `go func`. Every goroutine start is inside a function (task.go:360, 366; shell_session.go:336; mcp.go:93; streaming.go:92). |
| No encoded payloads | `base64\|encoding/hex\|\\x..\|crypto/\|\^=\|gzip\|\[\]byte\{`; base64-like runs of 80+ chars; lines over 1500 chars; bidi and zero-width Unicode | Found hex in transcript.go:240 (ID generation) and one 100-char test fixture (llm/anthropic_redacted_thinking_test.go:14). No base64 import at all; hex and sha256 are used only for IDs and nonces; zero bidi or zero-width characters. |
| No dropper or persistence strings | `curl\|wget\|/dev/tcp\|crontab\|systemctl\|\.bashrc\|authorized_keys\|sudo \|docker\|iptables\|xmrig\|stratum` | The alternation also matches "nc ", which produced hits on `func` lines, so the search ran. No true hit in production code, and a separate count over test files for curl/sudo/docker was zero. |
| Tests do nothing hostile | Test files grepped for exec, non-httptest network, TestMain, RemoveAll | Found `t.Setenv` in llm/prompt_cache_key_test.go:44. No TestMain and no exec. Nothing was executed. |

## 5. Not determined

- **How ARTEX wires this module.** I did not look at whether it enables `ShellSessionTools`, `DeferredTools`, which `PermissionMode`, `AllowedTools` and `CanUseTool` it passes, whether it calls `EnsureRipgrep` at boot, or which skill, memory and MCP paths and commands it supplies. The real severity of N-01 to N-05 and N-08 depends on this; reading the ARTEX call sites of `agentcore.Options`, `mcp.NewStdioClient` and `skill.LoadDir` settles it.
- **Whether BaaRai/Norma differs from Autumn-27/norma at this version.** This needs a file-level diff against the upstream v0.4.14 module zip, which requires network access.
- **Transitive dependencies.** `creack/pty`, `hinshun/vt10x`, `golang.org/x/net` and `gopkg.in/yaml.v3` were not audited; only their go.sum hashes were seen and not compared against sum.golang.org.
- **What `@vscode/ripgrep` downloads at install time.** That behaviour lives in the npm package, not in this module.
- **Files not opened** (`noa/`, `compaction/`, most of `harness/`). They are cleared only by the whole-module greps above; they hold large prompt text sent to the model, which I did not read line by line for manipulative instructions.
