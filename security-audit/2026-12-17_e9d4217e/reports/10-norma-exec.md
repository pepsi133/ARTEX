<!-- Raw report of a read-only audit subagent. Scope 10-norma-exec: local execution and file access of the Go module github.com/BaaRai/Norma v0.4.14 (h1 hash equal to go.sum). See ../REPORT.md for the cross-checked conclusions. -->

# Audit report: norma v0.4.14, local execution and file access

## 1. Verdict

No malware found: no backdoor, phone-home, telemetry, persistence, obfuscated payload, hard-coded credential or hidden remote control in the files I read or searched. There are real host risks: an unprompted, unpinned `npm install -g`, command tools that always run on the host with no sandbox redirect, and several ways around the permission prompt.

## 2. Findings

| ID | Sev | Location | What the code does | Why it matters to the host | Confidence |
|---|---|---|---|---|---|
| F1 | HIGH | norma:tool/ripgrep.go:50-72, called from norma:tool/search.go:225 | With no `rg` on PATH and `npm` present, the first `Grep` call runs `exec.Command("npm", "install", "-g", "@vscode/ripgrep")`. | Installs unpinned third-party software globally with no version, checksum or prompt (`Grep` is auto-allowed). It then executes the resulting binary. Disabled only by `NORMA_RIPGREP_NO_INSTALL` or `NORMA_DISABLE_RIPGREP`. | Confirmed |
| F2 | HIGH | norma:tool/monitor.go:46-51, norma:tool/task.go:330-336, norma:agentcore/agentcore.go:346-352 | `Monitor` runs `bash -c <command>` on the host, detached, via `Manager.Spawn`. `NewSession` appends `TaskOutput`, `TaskStop`, `TaskList` and `Monitor` after the host's tools, and `Registry.Add` (norma:tool/registry.go:21-26) lets the later tool win. | No executor or sandbox hook exists anywhere in the module. A host can swap in its own sandboxed `Bash` through `Options.Tools`, but a host-supplied `Monitor` is overwritten by the built-in. This matches the root cause of the Monitor sandbox-escape advisory. `Monitor` also omits `Env: tc.Env` (Bash passes it at norma:tool/bash.go:105), so host proxy/CA env is not applied. | Confirmed |
| F3 | HIGH | norma:tool/shell_tools.go:28-30, norma:tool/shell_session.go:314-318 | `shell_open`, `shell_send` and `shell_close` return `permission.Allowed()` unconditionally, then run `bash -c <command>` in a PTY. | In default mode `Evaluate` (norma:permission/permission.go:117) accepts the tool's own Allow before the ask stage, so these run arbitrary host commands with no prompt and no catastrophic-command floor. `shell_send` writes raw bytes to the PTY. They are opt-in (`ShellSessionTools()`, not added by `NewSession`); whether ARTEX registers them is outside this module. | Confirmed |
| F4 | HIGH | norma:tool/deferred.go:240-269 | `ExecuteExtraTool` has `Permissions: Allowed()` and calls `t.Call(ctx, params, tc)` on the inner tool directly. | The inner tool's `CheckPermissions`, the ask callback, and deny rules on the inner name are all skipped. `reg.Get` looks up the whole registry; the only gate is `UnlockSet`. If a host unlocks `Bash` or an MCP tool, it runs unprompted. Active only when `Options.DeferredTools` is non-empty. | Confirmed |
| F5 | MEDIUM | norma:tool/bash.go:20-25, 61-72 | The "safety floor" is four regexes. | Trivially bypassed. I tested the regex: `rm -rf /` matches, but `rm -rf /*`, `rm -rf ~`, `rm -rf --no-preserve-root /`, `rm -rf "/"` and `rm -rf /home` do not. In bypass mode this is the only check left. | Confirmed |
| F6 | MEDIUM | norma:permission/permission.go:97-99 | `case ModeBypass: return Allowed()`. | Bypass skips allow rules, the tool's Ask verdict and the `CanUseTool` callback. Only `DisallowedTools` and a tool's own hard Deny (the F5 regexes) survive. The CLI flag `-yes` selects it (norma:cmd/agentcore/main.go:73-74); norma:examples/custom-llm/main.go:70 hard-codes it. | Confirmed |
| F7 | MEDIUM | norma:tool/files.go:28-30, 46-54; norma:tool/helpers.go:117-122; norma:tool/search.go:31-33, 162-164; norma:tool/ls.go | `Read`, `LS`, `Glob`, `Grep` are auto-allowed. `resolvePath` returns absolute paths unchanged; relative paths are joined with no `..` check. | No working-directory confinement. The model can read any file the process can (SSH keys, cloud credentials, shell history) with no prompt, and the content goes to the configured LLM endpoint. `Write`, `Edit`, `MultiEdit` are also unconfined but do prompt in default mode. | Confirmed |
| F8 | MEDIUM | norma:permission/permission.go:71, 111 | `acceptEdits` auto-allows `Write` and `Edit` to any path. Coordinator workers default to this mode (norma:coordinator/coordinator.go:59-64). | Combined with F7, unprompted writes to shell rc files or `authorized_keys` are possible if the model is steered by target content. The code itself never writes there. | Confirmed |
| F9 | MEDIUM | norma:subagent/subagent.go:133-147 | The child `QueryInput` omits `Allowed`, `Disallowed`, `Tasks` and `BashEnv`. | Parent deny rules do not apply inside subagents. Subagent Bash falls to `runBashSync` without the host's env overrides. The `Agent` tool itself is auto-allowed (line 79-81). | Confirmed |
| F10 | MEDIUM | norma:tool/websearch.go:97-105; norma:permission/permission.go:114 | `web_search` declares `ReadOnly: true` and also `AskUser`. Read-only is evaluated first. | Searches are never prompted, despite the comment "require approval". Query text chosen by the model leaves the host for DuckDuckGo, Brave, Tavily, Keenable or DeepSeek. | Confirmed |
| F11 | MEDIUM | norma:tool/webfetch.go:143-148, 237-249 | When a proxy is configured and the proxied fetch fails with a proxy-like error, the request is retried directly. | Traffic the operator intended to force through a proxy can leave directly from the host IP unless `DisableDirectRetry` is set. | Confirmed |
| F12 | LOW | norma:tool/webfetch.go:226-232 | Only an `http://` or `https://` prefix check. | No block on loopback, RFC1918 or metadata addresses. Target content could steer the agent to host-local services. It does prompt in default mode. | Confirmed |
| F13 | LOW | norma:tool/webfetch.go:122-123 | `InsecureSkipVerify: true` when `InsecureTLS` is set. | Opt-in by host; applies to web search too. A bad `CACert` path or proxy URL is silently ignored (lines 117-135). | Confirmed |
| F14 | LOW | norma:mcp/stdio.go:33-39 | `exec.Command(command, args...)` with the full parent environment. | The MCP server process inherits every secret in the environment (API keys). Command and args come only from the embedding application; nothing in this module reads MCP definitions from disk. | Confirmed |
| F15 | LOW | norma:tool/task.go:178, 333; norma:tool/bash.go:163 | Children get `os.Environ()` plus pager overrides. | Every model-issued command sees `ANTHROPIC_API_KEY` / `OPENAI_API_KEY` if they are in the environment. | Confirmed |
| F16 | LOW | norma:tool/task.go:223, 232, 257-272, 634 | Task output goes to `<tmp>/norma/<session>/tasks` (dir 0755, files 0600). `cleanStaleSessions` runs `os.RemoveAll` on sibling directories older than 24 h. | Deletion is confined to `<tmp>/norma`. The directory name is predictable and shared, so another local user could pre-create it. | Confirmed |
| F17 | LOW | norma:transcript/transcript.go:77-80; norma:memory/memory.go:48, 111; norma:noaadapter/state_store.go:171; norma:noaadapter/archive.go:51 | Transcripts, memory and archives are written 0644 in 0755 directories. | Full conversations, including tool output with secrets, are world-readable on a shared host. `MainPath(sessionID)` joins the ID unsanitised (host-supplied). | Confirmed |
| F18 | LOW | norma:tool/taskstop.go:22; norma:memory/tools.go:68-70 | `TaskStop` and the memory-save tool are auto-allowed. | Kills only the agent's own tasks; memory writes are slugged to `[a-z0-9-]` inside the host-chosen directory. | Confirmed |
| F19 | INFO | norma:go.mod:1 | The module declares itself `github.com/Autumn-27/norma` but is served from `BaaRai/Norma`. | Provenance: the fork's content is what executes. I could not diff it against Autumn-27's upstream here. | Confirmed |
| F20 | INFO | norma:tool/task.go:685-690; norma:tool/ripgrep.go:51, 148 | `bash`, `rg`, `npm` (and on Windows `powershell`, `taskkill`) are resolved through PATH. | Nothing is executed from the working directory by the code itself. A poisoned PATH would be honoured. | Confirmed |

Answers to the scope questions:

- **What runs, per tool.**
  - `Bash`: `bash -c <cmd>` in `WorkingDir`, env = process env + pager defaults + `BashEnv`; through `Manager.Spawn` with its own process group, or `runBashSync` when no task manager.
  - `Monitor`: the same `Spawn`, without `BashEnv`.
  - `shell_open`: `bash -c <cmd>` on a creack/pty PTY, with `BashEnv`.
  - `Grep`: `rg` if resolved, otherwise a pure-Go walk.
  - MCP stdio: a direct exec of the host-given command.
  - `Read`/`Write`/`Edit`/`MultiEdit`/`LS`/`Glob`: in-process `os` calls.
  - There are no notebook tools.
- **Redirect hooks.** The only levers are a `PreToolUse` hook (can rewrite or block input), `CanUseTool`, `BashEnv`, replacing a tool by name in `Options.Tools`, `DisallowedTools`, and `DisableBackgroundTasks`. No tool has a real sandbox redirect. `Monitor`, `TaskOutput`, `TaskStop` and `TaskList` cannot be replaced by name (F2).
- **Hooks, skills, settings.** Hooks are in-process Go functions (norma:hook/hook.go:82), not shell commands from disk. Skills load only from the directory the host passes to `LoadDir` (norma:skill/skill.go:214); skill text goes into the conversation as privileged instructions. No code reads `.claude`, `.agents`, settings files or dotfiles from the working directory or home.
- **Hidden behaviour.** None found. No magic strings, time or hostname conditions. The environment variables read are `NORMA_DISABLE_RIPGREP`, `NORMA_RIPGREP_NO_INSTALL`, `AGENT_CORE_DISABLE_BACKGROUND_TASKS`, `AGENT_CORE_DISABLE_INTERACTIVE_SHELL`, `ANTHROPIC_API_KEY`, `OPENAI_API_KEY`, `ANTHROPIC_BASE_URL`, `OPENAI_BASE_URL`, and in the CLI and examples `AGENT_PROVIDER`, `AGENT_MODEL`, `HTTP_PROXY`. The two `AGENT_CORE_*` switches are not in the README as far as I searched.
- **Persistence.** None.
- **Deletion outside temp.** None. Deletes touch only `<tmp>/norma/*`, the tool's own temp files, and noa archive files under the host-set `ArchiveBaseDir`.
- **Text addressed to AI agents or reviewers.** None found in comments or strings. The matches for "auditor" and "reviewer" are the example agent's own system prompt (norma:examples/security-audit/main.go:51).

## 3. External network destinations

| Destination | Location | Purpose | Integrity |
|---|---|---|---|
| `api.anthropic.com` (or `ANTHROPIC_BASE_URL` / `Config.BaseURL`) | norma:llm/provider.go:232 | LLM calls; sends `x-api-key` | TLS only |
| `api.openai.com/v1` (or `OPENAI_BASE_URL`) | norma:llm/provider.go:234 | LLM calls; sends bearer key | TLS only |
| `html.duckduckgo.com/html/` | norma:tool/websearch.go:232 | Default search backend, spoofed Firefox user agent | TLS only |
| `api.search.brave.com/res/v1/web/search` | norma:tool/websearch.go:342 | Opt-in search | TLS only |
| `api.tavily.com/search` | norma:tool/websearch.go:401 | Opt-in search | TLS only |
| `api.keenable.ai/v1/search` and `/public` | norma:tool/websearch.go:462-463 | Opt-in search; sends `X-Keenable-Title: Norma` | TLS only |
| Host-set DeepSeek base URL + `/v1/messages` | norma:tool/websearch.go:565-577 | Opt-in search through a model call | TLS only |
| Any model-chosen URL | norma:tool/webfetch.go:232 | `WebFetch`, user agent `norma/0.4` | TLS, can be disabled (F13) |
| npm registry, then whatever the package's install script fetches | norma:tool/ripgrep.go:64 | Auto-install of ripgrep (F1) | None: no pin, no checksum |
| `api.deepseek.com/v1` | norma:examples/custom-llm/main.go:28, README | Example only | n/a |

The env-var base URLs mean a hostile environment can redirect the API key and the whole conversation; this is by design. No IP literals exist in non-test code.

## 4. Coverage

- **Denominator.** 239 files, 234 `.go` (123 `_test.go`, 111 non-test, 21,558 non-test lines), 0 symlinks. Counted with `/usr/bin/find <root> -type f | wc -l` and `-name '*.go'`. `file` reports all as text; a byte scan found no NUL bytes; the longest line is 782 characters.
- **Read in full with comments:** tool/ripgrep.go, bash.go, task.go, task_unix.go, pty_unix.go, pty_other.go, monitor.go, helpers.go, tool.go, registry.go, taskoutput.go, taskstop.go, tasklist.go, shell_session.go; mcp/stdio.go; permission/permission.go; harness/tools.go (except lines 86-96, lost to output truncation).
- **Read in full with comment-only lines stripped:** tool/shell_tools.go, files.go, multiedit.go, ls.go, deferred.go; mcp/mcp.go; hook/hook.go; skill/skill.go; agentcore/agentcore.go; cmd/agentcore/main.go.
- **Read in part:** llm/provider.go (180-282), tool/webfetch.go (24-150, 205-300), tool/websearch.go (about 300 of 755 lines), subagent/subagent.go (25-188), coordinator/coordinator.go (30-140), plan/plan.go (75-144), memory/memory.go (30-130), memory/tools.go (55-91), transcript/transcript.go (40-100), tool/search.go (218-232 plus grep).
- **Searched only, not opened:** all of noa/ (52), noaadapter/ (31), compaction/ (11), the rest of llm/, harness/query.go, streaming.go, untrusted.go, event.go, tool/task_windows.go, ask.go, todo.go, sleep.go, schema.go, the five examples, README, and all 123 test files.

Absence claims, each from `rg --no-ignore --hidden -a` over the module root (non-test unless noted):

| Claim | Search | Positive control (same run) |
|---|---|---|
| No process spawning beyond those listed | `exec\.(Command\|CommandContext\|LookPath)\|os\.StartProcess\|syscall\.\|pty\.` | Found bash.go:160, task.go:331, ripgrep.go:64 |
| No `unsafe`, `plugin`, cgo, `go:embed`, `go:generate`, `go:linkname` | Quoted-import regex plus `^//go:(embed\|generate\|linkname)\|import "C"` | Import regex found `os/exec`, `syscall`; the directive regex has no control (zero hits everywhere) |
| No other network destinations | `https?://…` on all files; IPv4 regex; `http\.(Get\|Post\|NewRequest…)\|net\.(Dial\|Listen)` | Found the provider and search URLs. The IPv4 regex had zero non-test hits, so it has no control |
| No listener or server | `net\.Listen\|ListenAndServe` | Same regex set found `http.NewRequestWithContext` lines |
| No persistence or dotfile access | `\.bashrc\|\.zshrc\|crontab\|systemd\|\.ssh\|authorized_keys\|sudo\|docker\.sock\|UserHomeDir\|HOME\|\.config\|\.claude…` | Found `.claude/` in .gitignore:10 and `chmod` in noaadapter/archive.go:53 |
| No encoded payloads | `base64\|hex\.Decode\|[A-Za-z0-9+/]{80,}\|gzip\|zlib\|xor` (all files) | Found the base64 fixture in llm/anthropic_redacted_thinking_test.go:14 |
| No invisible or bidi characters | Regex over U+200B-200F, 202A-202E, 2066-2069, FEFF, E0000-E007F, plus a Python character-category census | Census found 291 CJK and 574 em-dash characters; two variation selectors (category Mn), not located |
| No time or host triggers | `time\.(Date\|Parse)\(\|Weekday\|Hostname\|os/user\|machine-id` | Same run found `runtime.GOOS` at task.go:686 |
| No injected instructions or telemetry | Case-insensitive list including `ignore previous`, `auditor`, `telemetry`, `beacon`, `curl `, `webhook`, `exfil` | Found "auditor" in the example and "telemetry" in a comment at harness/event.go:52 |

## 5. Not determined

- **Dependencies.** `creack/pty`, `hinshun/vt10x`, `golang.org/x/net`, `gopkg.in/yaml.v3` were not audited. Settle by checking their `go.sum` hashes against sum.golang.org and reviewing the sources.
- **Fork versus upstream.** Whether BaaRai/Norma differs from Autumn-27/norma at the same tag. Settle with a file-hash diff of both module zips.
- **How ARTEX wires this.** Whether it registers `ShellSessionTools()`, uses `DeferredTools`, which permission mode and `CanUseTool` it sets, whether it sets `NORMA_RIPGREP_NO_INSTALL`, and where the MCP command and skills directory come from. Settle by reading the ARTEX call sites of `agentcore.NewSession`, `mcp.NewStdioClient` and `skill.LoadDir`.
- **Whether F1 triggers here.** `command -v` showed `npm` at /usr/bin/npm, but `rg` resolved to a shell function, so a real `rg` binary on PATH is unconfirmed. Settle with `type -a rg` in the runtime environment (the ARTEX container, if any).
- **What `@vscode/ripgrep` downloads.** Its install script was not available offline.
- **Model-facing prompt text in noa/ and compaction/.** Keyword-searched only, not read for subtle steering. Settle with a full read of noa/prompts_rules.go, prompts_system.go and nudgetext.go.
- **Tests.** Searched, not read. No test contains `exec.Command`, but tests that call `Grep` without `NORMA_DISABLE_RIPGREP` could trigger F1 under `go test`. Settle by reading tool/builtins_test.go and the harness tests.
