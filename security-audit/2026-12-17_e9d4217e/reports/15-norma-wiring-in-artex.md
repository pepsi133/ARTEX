<!-- Raw report of a read-only audit subagent. Scope 15-norma-wiring-in-artex: reachability of Norma v0.4.14 weaknesses in ARTEX at e9d4217e. See ../REPORT.md for the cross-checked conclusions. -->

# Norma weakness reachability in ARTEX (HEAD e9d4217e)

No Norma weakness reaches the panel host unconfined in the default (required) mode, but two policy gaps remain. Any authenticated user can delete or disable the deny and persistence-approval rules, and the planner and main agent skip all ask rules. With `ARTEX_SANDBOX=off`, W2, W3, W8 and W10 become reachable on the panel host. Everything below is from reading code; nothing was executed.

Only `cmd/artex` imports the `agent` and `server` packages, so the panel is the only binary that builds sessions. The runner, MCP server, bridge and worker image do not.

## Verdict table

| # | Default (required) | `ARTEX_SANDBOX=off` | Deciding code |
|---|---|---|---|
| W1 ripgrep npm install | NOT REACHABLE | NOT REACHABLE | `server/manager.go:463` `disableNormaRipgrepInstall()` is the first statement of `NewManager`; `server/datadir_private.go:18` `_ = os.Setenv("NORMA_RIPGREP_NO_INSTALL", "1")` |
| W2 Monitor / Task* tools | NOT REACHABLE | REACHABLE for sessions with Bash or `shell_*` | `agent/session.go:26` `if SandboxRequired() \|\| !hasShellTool(opts.Tools) { opts.DisableBackgroundTasks = true }` |
| W3 Norma `shell_*` | NOT REACHABLE (ARTEX replacements, opt-in) | REACHABLE (Norma versions, planner and worker on by default) | `server/assembly.go:422-428` `if agent.SandboxRequired() { … agent.SandboxShellSessionTools() } else { out = append(out, actool.ShellSessionTools()...) }` |
| W4 ExecuteExtraTool | PARTLY | PARTLY | `guard/guard.go:212` `innerTool, innerInput, wrapped := intercept.UnwrapExtraTool(ev.ToolName, ev.Input)` |
| W5 unconfined file tools | NOT REACHABLE | NOT REACHABLE | `agent/filetools.go:51-52` `if run, ok := confinedFileToolNames[t.Name()]; ok { t = &confinedFileTool{…} }`; `agent/session.go:23` `if opts.Tools == nil { opts.Tools = []actool.CoreTool{} }` |
| W6 subagents | NOT REACHABLE | NOT REACHABLE | No ARTEX file imports `norma/subagent` or `norma/coordinator`; norma:agentcore/agentcore.go imports neither and never adds an `Agent` tool |
| W7 WebFetch / web_search | NOT REACHABLE (direct retry forced off); web search off by default | PARTLY (direct retry stays on unless the target gate is on) | `agent/webfetch.go:46` `disableDirect = true` inside `if SandboxRequired()`; `agent/webfetch.go:34` `disableDirect := gated`; `server/manager.go:639` `m.webSearchOn = pg.GetBool(settingWebSearchOn, false)` |
| W8 environment inheritance | NOT REACHABLE for Bash; PARTLY for the shared-browser MCP | PARTLY (allowlist only while the uid drop is active) | `agent/sandbox.go:254` `resp, err := ExecInSandbox(ctx, []string{"bash", "-c", in.Command}, workDir, in.TimeoutMS, env)`; `server/execenv_unix.go:105-106` `if !p.Enabled { return os.Environ() }` |
| W9 guard coverage | PARTLY | PARTLY | `agent/goals.go:186-197` builds a session with no `Hooks`; `guard/guard.go:220-221` `if !rules && !innerRules && !gated && !persist && !innerPersist { return hook.Result{} }` |
| W10 stdio MCP persistence | NOT REACHABLE (refused at creation and at spawn) | REACHABLE after one operator approval, while the rule is enabled | `server/platform_tools.go:382` `if sandboxBlocksStdioMCP(a.toDB()) { return actool.Errorf("stdio MCP runtime profiles must be configured by an administrator…") }` |

## Notes

**W1.**
- **Ordering:** `cmd/artex/main.go:291` calls `NewManager` before `server.New` at line 331, which builds the agents.
- **Images:** `rg` is in the panel image (`Dockerfile:170` `ca-certificates ripgrep curl wget vim git jq unzip xz-utils`).
- **Own Grep:** ARTEX uses its own Grep (`runConfinedGrep`), which never starts ripgrep. The worker drops Grep entirely (`agent/worker.go:694`).
- **Bridge:** `cmd/artex-mcp-bridge` imports Norma `tool` only for MCP tool types.

**W2.** `agentcore.NewSession` is called in one place, `agent/session.go:29`. An in-repo test (`agent/session_background_tools_test.go:305`) scans for direct calls. Callers of the wrapper:
- `agent/worker.go:885`
- `agent/chat.go:290`
- `agent/mainagent.go:199`
- `agent/goals.go:186`, which also sets `DisableBackgroundTasks: true` itself
- `agent/capture.go:30`, used by the planner at `agent/planner.go:819`

The dreamer imports only Norma's `llm` package and triage imports nothing from Norma, so neither can build a session. With the sandbox off, worker, planner and non-orchestration chat sessions get Monitor, TaskOutput, TaskStop and TaskList on the panel host. `Monitor` is in the guard's default tool set (`intercept/intercept.go:452`).

**W3.** `shell_*` is attached only when the agent's `interactive_shell` flag is set, and never for `auto`, `mainagent` or `reporter`.
- **Flag default:** on for planner and worker (`db/db.go:334`).
- **Required mode:** also needs `ARTEX_SANDBOX_INTERACTIVE_SHELL=1`, a task sandbox, and a non-planner agent; the tools are then the tmux-in-runner replacements.
- **Sandbox off:** Norma's host PTY versions are used.

**W4.** ARTEX uses `DeferredTools` in worker, planner, chat and main-agent sessions.
- **What can be unlocked:** MCP tools and custom tools flagged deferred. The unlock set is always non-nil (`server/assembly.go:167` `unlock := actool.NewUnlockSet(globalNames...)`), so Bash or Write cannot be reached through the wrapper.
- **What the hook sees:** the wrapper name, which the guard unwraps to evaluate rules, persistence approval and the target gate on the inner name and input; the stricter decision wins.
- **Residual:** the inner tool's own Norma permission check is still skipped (ModeBypass). For task MCP tools that check is `permission.AskUser` (`server/mcp_sandbox.go:166`) and never prompts. With no matching rule and the judge off, the call is allowed.

**W5.** `actool.DefaultTools()` is called for execution in one place, `agent/filetools.go:48`, and every file tool is wrapped there. The other call, `agent/toolrag.go:163`, only reads names.
- **Planner, worker, chat:** confined tools.
- **Main agent and `auto` chat:** no file tools.
- **Goals:** three domain tools only.
- **Nil list:** nil is replaced by an empty list in the wrapper and on the tools-table error path (`server/assembly.go:324-325`).

**W7.** ARTEX uses Norma's WebFetch, built only in `agent/webfetch.go:48` with the recording proxy, its CA, a redirect check, a pinned dialer and `DisableDirectRetry`.
- **Wrappers:** `governedFetch` (pacing) and, in required mode, `sandboxScopeWebFetchTool` plus a scope dialer.
- **Private addresses:** ARTEX adds no generic private-address block of its own; confinement comes from the egress policy (required) or the target gate (when on).
- **Web search:** the default backend is `ddgs` (`server/manager.go:396`), and it is off by default.

**W8.** Secrets in the panel environment (`docker-compose.yml:66-113`):
- `ARTEX_PG_PASSWORD`
- `ANTHROPIC_API_KEY`
- `OPENAI_API_KEY`
- `ARTEX_LLM_BASE_URL`
- `ARTEX_LLM_PROXY`
- `ARTEX_SECRET_KEY`
- `ARTEX_RUNNER_TOKEN`

Scrubbing works in two layers. `SealProcessEnv` (`cmd/artex/main.go:96`) and `ScrubSecretEnv` (`server/server.go:377`, before MCP discovery at line 381) remove the `secretEnv` deny list. Children that cross to the executor uid also get an allowlist environment (`sealExecutorEnv`).

Two gaps:
- **Runner token:** `ARTEX_RUNNER_TOKEN` is not in `secretEnv` (`server/env_scrub.go:22-31`), so it stays in the Go environment. It is the bearer for the runner, which holds the Docker socket.
- **No uid drop:** if the drop is disabled (`-exec-uid=-1`, or the server is not root), children inherit the scrubbed environment including that token: `agentProcessEnv` returns `os.Environ()`, and norma:tool/task.go:178 and norma:mcp/stdio.go:35 read `os.Environ()`.

In required mode the only panel child is the prepared Playwright MCP (`server/mcpdiscover.go:62-67`).

**W9.** Guard installation per session type:
- **Worker:** full guard (`server/engine.go:1579`).
- **Chat:** full guard (`server/server.go:668`, `838`).
- **Planner and main agent:** target-only guard (`server/engine.go:1239`, `server/server.go:5118`). It applies built-in deny rules, persistence approval and the target gate only. User rules, the judge, and every ask rule (including "Pipe into a shell" and the v7 rules) are skipped, although the planner has Bash and WebFetch.
- **Goals:** no hook at all (`set_goals`, `set_constraints`, `add_task_scope` only).

Allow with no rule match:
- Any tool outside the enabled set returns allow before rule matching.
- An enabled tool with no match is allowed when the judge is off, which is the default (`intercept/intercept.go:694` `Enabled: i.db.GetBool(settingJudgeEnabled, false)`).
- The enabled set is Bash, WebFetch, web_search, shell_open, shell_send, Write, Edit, MultiEdit, ExecuteExtraTool and Monitor.
- Read, LS, Glob, Grep, shell_read/close/list, Task*, Skill and all domain tools are never rule-checked.

Seeded rules:
- **Deny, enabled (`db/db.go:551-720`):** rm -rf, critical directories, mkfs, dd, fork bomb, shutdown, kill all, shred, firewall flush (priority 100); SQL DROP/TRUNCATE, Mongo drop, Redis FLUSH (90); curl/Python/JS HTTP DELETE and bulk-clear paths (80).
- **Deny, enabled (later seeds):** "Destructive system commands" (v2) and "Delete-style endpoint paths" (v3).
- **Deny, disabled:** "[built-in] Data exfiltration pipe" (`db/db.go:886-890`, `enabled: false`).
- **Ask, enabled:** "Pipe into a shell" (v5); four v7 rules (unsafe deserialization, Python import path, install from target path, workspace command helper); three persistence rules (priority 95).
- **Not seeded:** `hardening/intercept-rules.sql` is opt-in (four ask rules, one deny on `/app/keys`, `/proc/*/environ` and the DSN names).

Deletion: every rule can be deleted, edited or disabled by any logged-in user. `server/server.go:1175` reads `s.handle(mux, "DELETE /api/intercept/rules/{id}", perm.Authenticated, s.interceptDeleteRule)`, and the handler has no built-in check. There are only two permission levels (`server/perm/perm.go`). `PUT /api/intercept/tool-config` can also empty the enabled-tool set. I found no agent-callable tool that edits these rules.

**W10.** Chain in required mode:
- **Creation:** `create_mcp` and `update_mcp` refuse stdio.
- **Startup:** discovery skips stdio (`server/mcpdiscover.go:124`).
- **In a task:** `connectMCP` routes stdio to the runner, which runs only an administrator profile looked up by name (`sandbox/docker_mcp.go:21` `profile, ok := b.cfg.MCPProfiles[req.Server]`). A stored command is never executed.

With the sandbox off, the command is stored and started by `discoverEmptyMCPsOnStartup` or at the next agent run, as uid 10001 if the drop is active.

Approval: human-only approval is enforced in code for every guard type and for wrapped calls (`intercept/persistence.go:58` `d.HumanOnly = true`). Turbo skips it (`intercept/intercept.go:1281` `if scope, ok := TargetScopeFromContext(ctx); ok && !dec.HumanOnly`). It can be removed: `MatchPersistence` reads only enabled rules, so disabling or deleting the three "[built-in] Persistent change" rules through the console or API ends the approval with no code floor. The goals session has no guard but none of these tools.

**Injection text.** I found no text addressed to an AI reviewer or auditor. Matches for "ignore previous instructions" are test fixtures and the product's own defensive prompt (`agent/untrusted_prompt.go:13`, `36`).

## Coverage

**Read in full:**
- `agent/session.go`, `agent/webfetch.go`, `agent/deferred.go`
- `guard/guard.go`, `intercept/persistence.go`
- `server/mcpdiscover.go`, `server/envseal.go`, `server/envseal_linux.go`, `server/execpriv.go`, `server/datadir_private.go`, `db/intercept_persistence_seed.go`
- `hardening/intercept-rules.sql` (long regex lines cut at 400 characters)

**Read in part:**
- **agent:** `worker.go`, `chat.go`, `goals.go`, `mainagent.go`, `planner.go` (option lines), `filetools.go` (1-130), `sandbox.go`
- **server:** `assembly.go` (100-450), `mcp_sandbox.go`, `env_scrub.go` (1-50), `execenv_unix.go`, `execpriv_unix.go` (690-780), `platform_tools.go`, `intercept.go`, `server.go` (routes), `manager.go`
- **other:** `intercept/intercept.go`, `db/db.go` (seeds by name, action and flag; patterns not read), `db/artifact_loader.go`, `cmd/artex/main.go`, `docker-compose.yml` (matching lines), Dockerfiles (matching lines)
- **norma:** `agentcore/agentcore.go`, `tool/deferred.go`, `tool/ripgrep.go`, `mcp/stdio.go`, `harness/tools.go`

## Not determined

- Whether the confined file tools hold against symlink and hard-link tricks (`agent/filetools.go` after line 130 not read).
- `server/customtool.go` execution paths beyond the grep hits (lines 564-688); the script path at line 685 runs in the panel when the sandbox is off.
- `agent/sandbox_shell.go` body, and the runner-side enforcement of egress and MCP profiles.
- Whether the HTTP API for MCP servers refuses stdio in required mode (only the agent tools and the spawn paths were traced).
- Whether the compose entrypoint (`/app/start.sh`) passes an `-exec-uid` that keeps the drop active.
- Whether the regex deny rules can be evaded (patterns not reviewed).
- Other compose overlays (`docker-compose.*.yml`) and the Helm chart.
