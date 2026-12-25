<!-- Raw report of a read-only audit subagent (claude-opus-5-6). Scope 49-norma-module-diff: module diff v0.4.14 to v0.4.15, f72dd7bb to upstream/main fbcf8cb4. See ../REPORT.md for the cross-checked conclusions. -->

# Scope 49: Norma v0.4.14 to v0.4.15

## 1. Verdict

**No malware was found in the difference. The risks that remain are weak guardrails that already existed in v0.4.14.** The update adds no network destination, dependency, process launch, persistence, telemetry or obfuscated content, and its security changes mostly tighten v0.4.14. However, ARTEX runs Norma in bypass mode, so the new approval prompts never fire there and only a narrow deny list applies.

This verdict covers the difference, not the 228 files that are identical in both versions.

### What changed
- **Shell gates:** `shell_open` and `shell_send` were always allowed. They now pass the Bash deny list and then ask for approval.
- **Deferred tools:** `ExecuteExtraTool` was always allowed. It now applies the inner tool's own permission check and read-only status.
- **Notifications:** Raw PTY output is no longer copied into task notifications, and summaries are XML-escaped.
- **LLM:** Anthropic requests ask for automatic prompt caching. A rejected `thinking: disabled` request is sent once more with another mode. A nil HTTP client now has a fallback.

## 2. Findings

Paths are relative to the v0.4.15 module root unless marked "ARTEX". ARTEX references are to commit fbcf8cb4.

| ID | Severity | File:line | What the code does | Why it matters, and gain beyond the VM | Confidence |
|---|---|---|---|---|---|
| N1 | MEDIUM, pre-existing | `permission/permission.go:98-99`; ARTEX `agent/worker.go:912`, `agent/planner.go:913`, `agent/chat.go:243`, `agent/mainagent.go:149` | `case ModeBypass: return Allowed()`. ARTEX sets `permission.ModeBypass`, so the new `AskUser` decisions in `tool/shell_tools.go:73,119` are discarded. Only a hard Deny survives. | Hostile target content that steers the model can run commands with no Norma prompt. **Beyond the VM:** whatever the VM's network and credentials reach. ARTEX's own guard and interceptor are separate controls, outside this scope. | Confirmed |
| N2 | MEDIUM, pre-existing; now covers more tools | `tool/bash.go:20-25`, used at `tool/shell_tools.go:50-57` | The deny list has four regexes. I tested the `rm` pattern: it matches `rm -rf /`, but not `rm -rf /*`, `rm -rf ~`, `rm -rf /home`, `rm -rf /;id` or `rm -rf --no-preserve-root /`. | This is the only Norma gate left in bypass mode, and it does not contain a destructive command. **Beyond the VM:** data on any writable shared folder or mount. | Confirmed (Python `re`, not Go) |
| N3 | LOW | `tool/shell_tools.go:82-91,102-104` | Key-only sends return `permission.Allowed()`. The code comments admit that a command split over several sends evades the deny list, and that up+enter replays history. | The new gate can be bypassed by design. **Beyond the VM:** nothing more than N1. | Confirmed |
| N4 | LOW | `permission/permission.go:88,108`; `tool/deferred.go:273-288` | Allow and deny rules match only the outer name, `ExecuteExtraTool`. A deny rule for an inner tool is not applied, and an allow rule for the wrapper overrides an inner Ask. An inner tool's own Deny does hold. | A name-based deny rule gives false assurance for deferred tools. I found no `Disallowed:` setting in ARTEX's non-test Go code, so this looks latent. **Beyond the VM:** nothing by itself. | Confirmed in Norma |
| N5 | LOW, pre-existing | `tool/task.go:186`; `tool/shell_session.go:317` | `base := os.Environ()`. Every local Bash, Monitor and PTY child inherits the full process environment. | API keys or database credentials in the ARTEX environment are readable by any agent command. **Beyond the VM:** use of those credentials elsewhere. ARTEX's container-backed shell is a different path. | Confirmed for Norma's local tools |
| N6 | INFO | `llm/anthropic.go:89-91` | `body.CacheControl = map[string]any{"type": "ephemeral"}` is on by default. ARTEX does not set `DisableAutoCache`. | The provider is asked to cache the conversation prefix, which can include pentest data. The same content already went to the same endpoint, so there is no new recipient. | Confirmed |
| N7 | INFO | `llm/anthropic.go:137-140,150-167` | On a 400 that mentions "thinking", the request is posted once more. Mode values are fixed strings (`adaptive` or `between_tools`), not copied from the error. | A hostile endpoint can cause one extra logical request to the same URL. It cannot choose the destination or inject a value. | Confirmed |
| N8 | INFO | `llm/retry.go:31-34` | `client = http.DefaultClient` when the client is nil. This would ignore `Config.Proxy`. | A proxy bypass in theory only. `NewProvider` always sets a client (`llm/provider.go:198-204`), and the provider types are constructed directly only in tests. | Confirmed |
| N9 | INFO, improvement | `tool/shell_session.go:369-377,391-411`; `tool/task.go:117-131` | Notifications now say "Read its output with shell_read" instead of carrying up to 8 KB of PTY output. | Removes a prompt-injection path for remote hosts. Output still reaches the model through `shell_read`, framed only when the boundary is on. ARTEX has it on by default; `ARTEX_UNTRUSTED_BOUNDARY=0` turns it off. | Confirmed |

**Gate check against execution:** the bytes `shell_send` checks are built in the same order as the bytes it writes. The only difference is that the check omits the bracketed-paste markers (`tool/shell_tools.go:106-115` against `294-315`). I found no practical bypass from that.

**Text addressed to agents or auditors:** I found none in the changed lines. The compaction prompt contains model instructions, but that is its normal function and it did not change.

## 3. External network destinations

The difference adds no destination. The changed LLM code contacts these:

| File:line | Destination | Purpose | Integrity |
|---|---|---|---|
| `llm/anthropic.go:130`; default at `llm/provider.go:241` | `Config.BaseURL`, else `ANTHROPIC_BASE_URL`, else `https://api.anthropic.com`, plus `/v1/messages` | Prompts and API key (`x-api-key`) | Standard TLS checks for https; a configured `http://` URL is not refused here |
| `llm/provider.go:243` (unchanged) | `Config.BaseURL`, else `OPENAI_BASE_URL`, else `https://api.openai.com/v1` | Prompts and API key | Same |

- **Proxy:** Norma's built-in client uses the configured proxy, or the standard proxy environment variables (`llm/provider.go:254-273`). ARTEX supplies its own client.
- **Redirects:** Norma's built-in client sets no redirect policy. ARTEX's client sets one, either `sameOriginRedirect` or a configured policy (ARTEX `agent/provider.go:432,438`).
- **Unchanged code outside this review:** `tool/websearch.go` contains DuckDuckGo, Brave, Tavily and Keenable URLs (lines 232, 250, 342, 401, 462-463). I located them by search only.

## 4. Coverage

**Denominator**
- `/usr/bin/diff -rq` reports 15 entries: 11 modified files and 4 new test files. No other file differs.
- `find -type f` counts 239 files in v0.4.14 and 243 in v0.4.15, which agrees with 4 additions.
- Neither tree contains symlinks or special files.
- `go.mod` and `go.sum` have identical SHA-256 values in both versions, so no dependency changed.
- At fbcf8cb4, `go.mod` line 101 replaces the module with v0.4.15. The local checkout still says v0.4.14, so I read ARTEX through git objects.

**Changed files (every changed line of all 15 was read)**
- **Read in full:** `llm/provider.go`, `llm/retry.go`, `tool/shell_session.go`, `tool/shell_tools.go`, `tool/task.go` and the 4 new test files.
- **Read in part:** `llm/anthropic.go` (lines 18-260 of 499), `tool/deferred.go` (from line 25), `llm/types.go`, `compaction/summarizer.go`, `compaction/spec3_test.go`, `tool/shell_session_test.go`.

**Unchanged context**
- **Read in full:** `permission/permission.go`, `tool/bash.go`, `tool/monitor.go`, `harness/tools.go`, `harness/untrusted.go`, `llm/readbody.go`.
- **Read in part:** `tool/tool.go`, `harness/streaming.go`, `harness/query.go`, `agentcore/agentcore.go`.
- **Everything else:** covered by pattern searches only, not opened.

**Absence claims**

| Claim | Search | Positive control |
|---|---|---|
| No new process, file, socket or encoding code | Added lines of `diff -ruN` for `exec\.`, `os\.`, `net\.`, `http\.`, `https?://`, `unsafe`, `base64`, `syscall`, `go:`, `init\(` | The same search hit the added `http.DefaultClient` line. The `exec.` hits were a test variable, not `os/exec`. |
| No hidden Unicode in added lines | Non-ASCII byte search | It found one em dash, in a test comment |
| No binary payloads | NUL-byte search and executable-bit search over v0.4.15: none. All non-Go files are `go.mod`, `go.sum`, `README.md`, `LICENSE`, `.gitignore` | None run for these two searches |
| No `init()`, `go:generate`, `go:embed`, `go:linkname` or cgo import in v0.4.15 | `rg --no-ignore` over the module | None run for this pattern |

## 5. Not determined

1. **Is unchanged Norma code clean?** This review does not establish that. A full review of the module is needed, starting with `mcp/stdio.go`, `hook/hook.go`, `tool/webfetch.go`, `tool/websearch.go` and `skill/skill.go`.
2. **Do ARTEX's guard and interceptor make up for bypass mode (N1, N2)?** Settle this by reviewing `guard/` and `intercept/` at fbcf8cb4.
3. **Which shell does the deployment use?** Norma's local PTY tools run on the ARTEX host when the sandbox is not required (ARTEX `server/assembly.go:495-503`). The deployed `ARTEX_SANDBOX` value and each agent's `interactive_shell` flag settle it.
4. **Do ARTEX `agent/goals.go:191` and `agent/provider.go:852` handle untrusted tool output?** Both use bypass mode, and my search showed no `UntrustedOutputBoundary` setting in either file. Reading their tool lists would settle it.
5. **Does every Anthropic-compatible gateway accept the new cache field?** Norma's own comment says some reject it. This is a reliability question; a test request to the chosen endpoint settles it.
6. **Module authenticity:** I relied on the lead's hash check and did not recompute the h1 value.
