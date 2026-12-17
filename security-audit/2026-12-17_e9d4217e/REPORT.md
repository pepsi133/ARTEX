# Security audit of this ARTEX fork before first use

| | |
|---|---|
| Audited tree | commit `e9d4217e677842ec3cf1fd36e8b981659cf98bfe` (tree `4d96ff2f94494a9339c907ae7cd160d360028017`), `v0.7.2` plus 50 commits |
| Upstream | `BaaRai/ARTEX`, which calls itself the community continuation of the deleted `Autumn-27/ARTEX` |
| Audit date | 2026-12-17 |
| Question | Does this code contain malware, or do hostile or unexpected things to the machine and data of the operator who runs it for authorized internal penetration tests? |
| Method | Static reading only. No file of the repository was executed, built, installed or tested. |

> **What this result means.** AI agents read the source of this one commit without running it. In the parts that they read and searched, they found no malware, backdoor or phone-home. They found serious risks to the operator, listed in section 3.
>
> **What it does not mean.** This audit does not guarantee that the tool is safe, now or after any update. The agents did not read every line, ran nothing, and did not inspect third-party code or prebuilt images. No human has yet checked the findings. Internal data goes to the LLM provider that you configure. Use the tool only under the Required conditions in section 4, and the Recommended ones that fit your setup. Treat the remaining risk as yours.

## 1. Result

**In the parts of the tree that the agents read or searched, they found no malware.** This does not show that none exists. The agents found none of these:

- a backdoor or hidden remote control
- phone-home or telemetry to a fixed host
- credential or data exfiltration
- an obfuscated or encoded payload
- persistence on the host
- a committed executable
- text that tries to steer an AI model, such as the AI agents of this audit.

The search covered four things: the files read line by line or searched with patterns (section 6), the full git history and all 304 remote branches (9 of them not merged), the agent-core module `github.com/BaaRai/Norma v0.4.14` that the build compiles in, and the two Python packages that the dependency audit flagged.

This result has limits. Read section 6 before you rely on it. The main limits are:

- The audit is static. Nothing was run. A large part of the Go code was searched with patterns and not read line by line.
- AI agents did all the analysis. No human has yet checked the code or the findings.
- Prebuilt images (`ghcr.io/baarai/*`), third-party code and build-time downloads are outside what this source audit cleared.
- No commit before 2026-10-25 carries a signature, and the early history was probably rewritten or re-imported. The link to the deleted original cannot be proven from this repository.
- The result applies to commit `e9d4217e` only. Each later update needs its own review.

The tool is still dangerous to its operator, because it runs LLM-chosen commands that hostile target content can steer. Section 3 lists these risks. Section 4 lists the conditions for use.

**Remaining risk when you follow every condition in section 4.**

- The runner has root-equivalent access to the host through the Docker socket (H2).
- Any session of the panel can remove the deny rules (H4).
- The approval rules fail open, and the agents run commands that target content can steer (H3).
- Internal host names, findings and tool output go to your LLM provider (section 3.4).
- After the update in section 5, a Turbo task can widen the egress scope of the tool. That includes tasks spawned from automation chats, which are always Turbo on. The segment firewall still holds the engagement scope.

## 2. Provenance facts

| Fact | Evidence |
|---|---|
| The fork adds no code of its own. | `main` of the fork has the same commit id and tree id as upstream at `e9d4217e`. GitHub reports the commit as signed and verified (web-flow key). `git rev-list --count upstream/main..HEAD` is 0. |
| The history starts with one bulk import. | Root commit `0ef85614` (2026-07-26, 287 files). Autumn-27's last commit is 2026-10-07. BaaRai's first is 2026-10-08. |
| One maintainer wrote most of it. | 1677 of 2984 commits are by BaaRai. 2382 commits landed in November and December 2026. |
| Old history is unsigned. | 2086 of 2984 commits have no signature. The first signed commit is `9e63a803` (2026-10-25). |
| The module path still names the original author. | `go.mod:1` is `module github.com/Autumn-27/artex`. |
| The agent core is a separate repository of the same maintainer. | `go.mod:79`: `replace github.com/Autumn-27/norma => github.com/BaaRai/Norma v0.4.14`. |
| The known trojan of this project family is absent. | The published backdoor was a prebuilt image (`tomicdd/artex`) with a `verifyCaptcha` function that passed a login field to `sh -c`. No flagged image namespace is in any `image:` or `FROM` line. The login handler reads only `username` and `password` and reaches no process execution. See `reports/08-published-indicators.md`. |
| Published campaign indicators are absent. | 0 hits for the published domains, IPs, workflow names and bot authors, with positive controls in the same pass. |

Background research with sources is in `reports/00-background-research.md`. It reports no confirmed malware in the BaaRai source. It reports several vulnerabilities that endanger the operator, fixed in 0.7.1 and 0.7.2. The audited tree is after 0.7.2.

## 3. Findings that matter to the operator

Severity is about risk to the operator's host and data. These findings are not malware. But each of H1 to H6 can give an attacker control of the host or of the engagement, or remove the human from approvals.

**Terms used below.**

| Term | Meaning |
|---|---|
| Panel | The ARTEX web server and its container. It holds the database password, the LLM keys and the runner token. |
| Runner | The container that starts worker containers through the Docker socket. |
| Worker | A container that runs agent commands, as user ID 10001. |
| Sandbox mode | The value of `ARTEX_SANDBOX`. The default `required` runs agent commands in a worker. If no worker can start, the command does not run ("fails closed"). `off` runs them in the panel. |
| Agents | LLM-driven roles. The planner and the main agent plan and steer a task. Worker agents carry out its steps. |
| Intercept rules | Approval rules stored in the database. "Deny" blocks a tool call. "Ask" waits for a human. Rules whose name starts with `[built-in]` come with the product. The panel writes them once, at first start (the seed). |
| Turbo | A per-task switch that approves "ask" decisions and target-gate requests without a human. |
| Target gate | A per-task check on the hosts that an agent contacts. A request for a new host waits for approval. |
| MCP server | A helper program that gives the agents more tools. A stdio MCP server is a local program that the tool starts and talks to over its standard input and output. |
| Shared browser | An optional Chromium instance that the agents share, driven through a stdio MCP server. |
| Norma | The agent library that ARTEX compiles in. The same maintainer keeps it in a separate repository. |

**How to read the actions.** Each action starts with its tier. The tiers assume the baseline in section 4, item 1. The baseline is a dedicated, disposable virtual machine on a network segment that you control, with a scope firewall on that segment. The scope firewall lets the virtual machine reach only the engagement scope and the LLM endpoint.

- **Required:** without it, one of three things happens. An attacker leaves the virtual machine or the engagement scope. Engagement data reaches a party that the engagement does not allow. Or this audit no longer applies.
- **Recommended:** it protects a named asset inside the virtual machine, such as LLM keys, findings or target credentials.
- **Optional:** it adds a second layer for an asset that another action already protects.

### 3.1 High

| ID | Finding | Evidence | What to do |
|---|---|---|---|
| H1 | **Sandbox off puts LLM-chosen commands in the panel process.** With `ARTEX_SANDBOX=off`, Bash, custom tools, Norma's `Monitor` and `shell_*` tools, and LLM-created stdio MCP servers run where the database password, LLM keys and the runner token live. The default is `required` and it fails closed. In required mode one exception remains: the shared browser, which is off by default. If you set `ARTEX_SHARED_BROWSER`, the panel starts the `browser` stdio MCP server (Playwright and Chromium) itself, as uid 10001. It does so in each run where the target gate is on, the row has a `--proxy-server` argument, or the panel has a proxy variable set. The guard checks the row name, the transport and a substring of the command line, not the command. A signed-in user can therefore edit that row and run any command in the panel container on the next agent run. | `sandbox/types.go:224-229`, `agent/sandbox.go:237-240,256-264`, `server/assembly.go:104-122,422-428,488-507`, `agent/session.go:26`, `server/mcpdiscover.go:57-81`, `server/sharedbrowser_guard.go:27-33,59-84`, `cmd/artex/main.go:122` | **Required** when the scope firewall runs inside the virtual machine. **Recommended** otherwise, to protect the LLM keys, findings and target credentials: keep `ARTEX_SANDBOX` at `required`, and leave `ARTEX_ALLOW_UNISOLATED`, `-dev-insecure-no-isolation` and `-exec-uid=-1` unset. With the sandbox off and the privilege drop on (the default), commands run as uid 10001 outside the sandbox egress policy. A start-up self-test checks that uid 10001 cannot read the key files, the config, the server environment or the database. If a check fails, the panel does not start (`server/isolation_unix.go:65-86,402-451`). The drop is off when the panel does not run as root, as with `dev.sh`, or with `-exec-uid=-1`. The panel then starts only with `ARTEX_ALLOW_UNISOLATED=1` or `-dev-insecure-no-isolation`. Commands then read the keys and any runner token in its environment. The token gives root in the virtual machine (H2). **Recommended:** leave `ARTEX_SHARED_BROWSER` unset. The row edit needs a signed-in session, which already has full rights (H4). The command runs as uid 10001 when the privilege drop is on. |
| H2 | **The runner holds the Docker socket.** `artex-runner` mounts `/var/run/docker.sock`. Whoever controls the runner, or holds `ARTEX_RUNNER_TOKEN` and reaches port 8789 on the runner network, has root on the host. The token is not in the list of secrets that the panel removes from its environment. | `docker-compose.yml:151`, `cmd/artex-runner/main.go:158`, `server/env_scrub.go:22-31` | **Required:** run the whole stack in a dedicated virtual machine, not on a workstation. This is the baseline. It assumes that the virtual machine is root-exposed. **Required:** keep nothing in that machine that you cannot lose, such as SSH keys or credentials for other systems. They would let an attacker leave the virtual machine. |
| H3 | **Command approval is fail-open.** A tool call that matches no intercept rule is allowed. The LLM judge is off by default. The planner and main agent use a reduced guard. It applies only the built-in deny rules, the persistence approvals and the target gate, and skips all user rules, "ask" and "deny" alike. These agents have Bash and WebFetch. | `guard/guard.go:42,196-205,216-244`, `intercept/intercept.go:694`, `server/engine.go:1239` | **Required** when the scope firewall runs inside the virtual machine, **Recommended** otherwise: keep the sandbox in `required` mode. It is the control that holds commands in a worker. **Optional:** the LLM judge and extra deny rules. They catch some mistakes but do not stop a steered agent. |
| H4 | **Any signed-in session can delete, disable or edit the deny rules.** The built-in deny rules and the human-approval rules for persistent changes (`create_skill`, `create_custom_tool`, `create_mcp`) are database rows. The delete, toggle and update routes of `/api/intercept/rules/{id}` need only an authenticated session. There are no roles: the only permission levels are public and authenticated. There is no floor in code. The planner and main agent apply only rules with the `[built-in]` name prefix. The persistence approval also takes only `[built-in]` "ask" rules. So a renamed persistence rule acts like a deleted one: a direct call of `create_skill`, `create_custom_tool` or `create_mcp` meets no rule in any agent and runs with no approval, with Turbo on or off. This holds for the default list of intercept-enabled tools. If the operator adds these tools to that list, worker agents meet the renamed rule as a plain "ask", which Turbo can accept. The seed runs once, so a restart does not restore a deleted, disabled or renamed rule. The "data exfiltration pipe" deny rule ships disabled. | `server/server.go:1174-1176`, `server/perm/perm.go:12-17`, `intercept/persistence.go:45-58`, `intercept/intercept.go:450-458,1092`, `guard/guard.go:213-222`, `db/db.go:886-890,904` | **Recommended:** keep the panel on loopback, reach it through an SSH tunnel, and protect its session. A session can delete every intercept rule and approve on behalf of the operator. It cannot turn off the sandbox or the segment firewall. **Recommended:** check the rule list before each engagement. **Optional:** the opt-in rule file `hardening/intercept-rules.sql` of the repository (four "ask" rules and one deny rule). This audit read it only in part. |
| H5 | **Target scope is not a network control unless the sandbox enforces it.** The task scope written by the agent is labeled "coverage scope, not enforced". Enforcement is the per-task egress policy from operator-approved rows, in required mode only. The target gate is on by default only for a task with linked companies or task-level intercept rules (block or allow). Under the default Turbo (H6), its requests are accepted without a human. | `agent/tools_insert.go:507`, `server/sandbox.go:222-288`, `guard/guard.go:172-177`, `db/tasks.go:313-320` | **Required:** enforce the engagement scope with a firewall on the network segment, outside the virtual machine. This is part of the baseline. A firewall inside the virtual machine fails once an attacker has root there (H1, H2). The scope controls of the tool are a second layer. |
| H6 | **Turbo is on by default for every new task, and the web form says the opposite.** Turbo approves "ask" decisions and target-gate requests without a human. It never overrides deny rules or the human-only persistence approvals. At this commit it does not widen the sandbox egress policy. The API treats an omitted field as on. The web form starts with Turbo on, but its help text says "Off by default". Every task that an agent creates with `spawn_task` has Turbo on, whatever the setting of the parent task. The schema default `false` never applies, because the insert always passes a value. | `server/server.go:2095`, `web/src/app/(main)/function/tasks/_state/create-task-sheet.reducer.ts:123`, `web/src/app/(main)/function/tasks/page.tsx:3282,3718`, `server/orchestration.go:373-384`, `db/tasks.go:322-327`, `intercept/intercept.go:1230-1282`, `intercept/target_request.go:217-232`, `server/sandbox.go:222-288` | **Recommended** at this commit: switch Turbo off in the form for every task, or send `"turbo": false` to the API. Check each task that an agent creates. Gain over the baseline: "ask" decisions and target-gate requests pass without a human. Egress stays within the sandbox policy and the segment firewall. **Required** after the update in section 5 when no segment firewall holds the scope, because there a Turbo task can widen its own egress scope. |

### 3.2 Medium

| ID | Finding | Evidence | What to do |
|---|---|---|---|
| M1 | **`install.sh` can run `curl -fsSL https://get.docker.com \| sh`** with root rights and adds the user to the `docker` group. On Kali it uses `apt-get install docker.io` instead. This happens only when Docker is missing. | `install.sh:120,151,170-188` | **Optional:** install Docker yourself first. The script runs a remote installer as root, but only inside the virtual machine of the baseline. |
| M2 | **`docker-compose.ghcr.yml` pulls prebuilt images by tag**, not digest, and the default tag is 0.7.1, which is before the 0.7.2 fixes. These images are not the audited source. | `docker-compose.ghcr.yml:44,119,192,196` | **Required** if you rely on this audit: build locally with `docker-compose.yml`. The GHCR images are not the audited source. Inside the baseline, an unaudited image has full reach: the keys, the findings, root in the virtual machine and the network segment. |
| M3 | **Some build steps download without integrity checks:** `bbot -y --install-all-deps`, a global `npm install` of Playwright packages with lifecycle scripts, the Chromium download, and one `pip install` without hashes. All other downloads are pinned by digest or SHA-256. | `Dockerfile:177-185,276,307-310` | **Recommended:** build inside the dedicated virtual machine. **Optional:** log the network during the build. Build-time downloads are unaudited code with the same reach as an image (M2), but from well-known sources. |
| M4 | **Landlock is documented but not applied at this commit.** The Docker runner never passes `--landlock=` to the exec wrapper, and no non-test code reads `ARTEX_LANDLOCK`. Worker confinement rests on the container settings only (uid 10001, read-only root, all capabilities dropped, `no-new-privileges`). | `sandbox/docker.go:1697-1703`, `cmd/artex-exec-wrap/main.go:346` | **Optional** at this commit: worker confinement rests on the container settings. After the update, set `ARTEX_LANDLOCK=required`, which `ee276d07` adds (section 5). |
| M5 | Moved to High as H6. | | |
| M6 | **The browser extension records everything in the recorded tab**, with request headers (Authorization included), response headers, and request and response bodies, and sends it to the server URL that the operator types. `http://` is accepted. No fixed destination exists. | `extension/manifest.json:6-7`, `extension/background.js:56,101-136,149-153,177-183` | **Required:** install the extension only in a separate browser profile, and record only target sites. The extension is repository code that runs in your browser, outside the virtual machine. It records Authorization headers and bodies of every request in the recorded tab. **Recommended:** set the server URL only to the SSH tunnel address (`http://localhost:8787`) or to an `https://` address. The panel serves no TLS itself. |
| M7 | **Optional third-party artifacts from personal accounts:** the `rea-agents` npm package, a `jadx-headless-mcp` jar, the `biniamfd/ghidra-headless-rest` image, and the `ghcr.io/poliakarmai/gsc-scanner` image that a skill tells the operator to run with seccomp and AppArmor unconfined. All are hash-pinned. Their content was not audited. | `sandbox/rea/package.json:5`, `Dockerfile.mcp-rea:66,86-87`, `docker-compose.ghidra.yml:24`, `skills/gsc-sast/SKILL.md:20-59` | **Recommended:** leave these optional parts off until a separate review. Inside the baseline, each has the reach of unaudited code (M2). The `gsc-scanner` instructions also weaken the container confinement. |
| M8 | **`npm install` in `web/` on the host installs a git hook.** The `prepare` script points git hooks at `web/.husky`. Each later `git commit` in this checkout then runs repository code. It is not active now. | `web/package.json:14`, `web/.husky/pre-commit` | **Required** outside the disposable virtual machine: run no `npm install`, no `npm ci` without `--ignore-scripts`, and no `scripts/verify.sh`. The hook then runs repository code at each later commit in that checkout. Inside the disposable virtual machine it is acceptable. |
| M9 | **`go test ./...` can run destructive SQL against a live ARTEX database, and tests run repository scripts.** Tests isolate their database only when `ARTEX_PG_DSN` is set. The connection string also resolves from `ARTEX_PG_HOST`, `ARTEX_PG_USER`, `ARTEX_PG_PASSWORD`, `ARTEX_PG_DBNAME`, or from a configuration file (the path in `ARTEX_CONFIG`, or `config.json` in the package directory). Tests then run, for example, `DELETE FROM rsi_lessons` on that database. With only the component variables set, this database is the live one, with no test suffix. Other tests run `bash scripts/rotate-secrets.sh`, `bash egress-guard/export-scope.sh` and a repository Python script on the host. | `db/db.go:121-133`, `config/config.go:197-215`, `server/lessons_test.go:31,135`, `server/manager.go:493`, `cmd/artex/rotate_secrets_test.go:37`, `cmd/artex/egress_guard_export_test.go:54,194`, `server/sandbox_test.go:377` (report 18, T-1 and T-4) | **Required:** run no test suite outside the disposable virtual machine, and none that can reach an ARTEX database outside it. The tests run repository code and destructive SQL. **Recommended:** inside the virtual machine, set `ARTEX_PG_DSN` to a test database. |

### 3.3 Low and informational

- **Outbound destinations.** No code contacts a fixed host at start or on a timer unless the operator turns it on. The update check to `api.github.com/repos/BaaRai/ARTEX/releases/latest` is off unless `ARTEX_UPDATE_CHECK=1`, sends only a generic user agent, and downloads nothing. Other fixed hosts are reached only after the operator configures or triggers them: the default LLM endpoints `api.openai.com` and `api.anthropic.com` (`agent/session_affinity.go:246-248`), the web search backends DuckDuckGo, Brave, Tavily and Keenable (`server/manager.go:1285-1288`, off by default), `api.deepseek.com` (`server/server.go:4792`), `api.ipify.org` for the proxy test (`server/server.go:4864`), and Telegram and Slack for notifications (`notify/telegram.go:101`, `notify/slack.go:34-35`). In the Kubernetes backend only, a worker pod dials `1.1.1.1:443` to prove that its egress is blocked (`sandbox/kube.go:148`). All other destinations are operator-configured (LLM endpoint, notifications, MCP, S3) or are the target. The full lists are in `reports/03-egress-phone-home.md` and `reports/01-install-build-ci.md`.
- **Data that leaves by design.** System prompts, tool output, target names, traffic excerpts and findings go to the LLM provider that the operator configures. A profile with an empty base URL falls back to `api.openai.com` or `api.anthropic.com`. For an internal test, this means internal host names and findings leave the organization unless the LLM endpoint is internal.
- **"Context telemetry"** is on by default, but it writes byte and token counts to the local PostgreSQL only. It has no network path (`llmrec/context_telemetry.go`).
- **Self-update is gone.** Commit `2d5f9677` removed the updater that fetched from the deleted original account. `update.sh` is manual, asks first, and pulls from the configured remote of the branch, which is this fork.
- **GitHub workflows in the fork.** If Actions run on the fork and a `DEEPSEEK_API_KEY` secret exists, the triage bot sends issue and pull request text to `api.deepseek.com`. A `v*` tag push tries to publish a release and images. Disable Actions on the fork, or leave the secrets unset.
- **`.gitattributes`** excludes `skills/edr-bypass-re/` from `git archive` output. A source tarball and a clone differ.
- **Server authentication** has no default password. A random setup token is printed once to stderr. 7 of 333 API routes are public (auth status, init, login, change-password, logout, health, ready). None of their handlers starts a process. The embedded web UI at `/` is also served without authentication. The panel binds `127.0.0.1:8787` by default. `dev.sh` binds all interfaces.
- **MCP servers over the HTTP API.** Any signed-in session can store an MCP server with a command, arguments and environment (`POST /api/mcp`, `server/server_mgmt.go:1065-1097`), and discovery runs at once. In the default mode, discovery refuses a stdio server before it starts anything (`server/mcpdiscover.go:86-89`). The runner starts only the MCP profiles of its own profile file, and the request to it carries no command (`server/mcp_sandbox.go:100-121`, `sandbox/mcp.go:73-84`). So the stored command does not run in the default mode. The refresh route and startup discovery pass the same check. With the sandbox off, the check does not apply (H1). The shared-browser exception is in H1. See `reports/19-open-questions.md`.
- **Chat bridge.** The Telegram bridge and its share-text option are off on a fresh install (`db/migrations/0015_chat_bridges.sql:19`, `db/migrations/0018_chat_bridge_share_text.sql:9`). No bridge row and no notification channel row is seeded.
- **Privilege drop.** In the default compose deployment the panel runs as root and starts every agent process as uid 10001 (`cmd/artex/main.go:118`, `server/execpriv.go:51-66`). If the drop is off, startup stops unless `ARTEX_ALLOW_UNISOLATED=1` or `-dev-insecure-no-isolation` is set (`server/isolation.go:85-86`). The runner runs as root with the Docker socket (H2).
- **The web UI** has no analytics, no external script, and no HTML sink for agent or target content. The session token is in `localStorage`.
- **Norma v0.4.14.** The downloaded module zip has the content hash `h1:MzJpsiBmbIofBSamk8YM5bZW9RPfXSvX6tyV4QK6iRc=`, equal to `go.sum:1`. Its own weaknesses (an unprompted `npm install -g @vscode/ripgrep`, host-side `Monitor` and `shell_*` tools, unconfined file tools, a permission wrapper bypass) are **not reachable in the default mode**, because ARTEX sets `NORMA_RIPGREP_NO_INSTALL=1` before any session, disables background tools, and replaces the file and shell tools with confined ones. With the sandbox off, several become reachable (H1). See `reports/15-norma-wiring-in-artex.md`.
- **`meteorjson` and `meteorjson-orjson`.** The lock file installs a `.pth` start-up hook that replaces `orjson` in the bbot environment. PyPI lists both packages under the organization `trailofbits`, and the published files match the lock hashes. The hook is one line that inserts an import finder for the name `orjson`. It has no network, file or process use. The compiled `.so` files import no network or process symbols, but they were checked with strings and import tables only. See `reports/11-meteorjson-wheels.md`.

### 3.4 Data that leaves your network

| Data | Recipient | When |
|---|---|---|
| System prompts, tool output, target names, internal host names, traffic excerpts and findings. Tool output can include credentials that the agents find on targets. | The LLM provider that you configure. An empty base URL falls back to `api.openai.com` or `api.anthropic.com`. | At every agent step |
| Search queries | DuckDuckGo, Brave, Tavily or Keenable | Only if you turn web search on |
| Notification text | Telegram, Slack, DingTalk, Feishu, WeCom, a webhook or email | Only if you create a notification channel |
| Chat text and approvals | Telegram | Only if you turn the chat bridge on. Task text goes out only with share-text on. |
| Your public address | `api.ipify.org`, `api.github.com` | When you press the proxy test, or with `ARTEX_UPDATE_CHECK=1` |
| Traces | An OpenTelemetry endpoint | After the update in section 5, if an `OTEL_*` variable is set |
| Full HTTP traffic of the recorded tab, with headers and bodies | The server URL that you type into the browser extension | While the extension records (M6) |
| Issue and pull request text | `api.deepseek.com` | Only if GitHub Actions run on the fork with a `DEEPSEEK_API_KEY` secret |

This audit did not assess the retention or training terms of any recipient.

## 4. Conditions for use

Each condition starts with its tier, as defined in section 3.

1. **Required:** run the tool only in a dedicated, disposable virtual machine on a network segment that you control. Keep nothing in it that you cannot lose. This is the baseline for all tiers.
2. **Required** if you rely on this audit: build locally from the audited commit with `docker-compose.yml`. Do not use `docker-compose.ghcr.yml` (M2). **Optional:** install Docker yourself first (M1).
3. **Required** when the scope firewall runs inside the virtual machine, **Recommended** otherwise: keep `ARTEX_SANDBOX` at `required`. Leave the isolation-off switches of H1 unset. Do not use the local install mode or `dev.sh`.
4. **Recommended:** keep the panel on loopback. Reach it through an SSH tunnel. Protect the panel session, because any session has full rights (H4).
5. **Recommended:** leave `ARTEX_UPDATE_CHECK`, the shared browser (`ARTEX_SHARED_BROWSER`) and the optional sidecars (Ghidra, REA, JEPA, gsc-sast) off until you need and review them. **Required:** turn web search, notifications and chat bridges on only where the engagement allows the data they send.
6. **Required:** use an LLM endpoint that your organization accepts for internal host names, findings and target credentials. They leave the virtual machine at every agent step (section 3.4).
7. **Recommended:** switch Turbo off for each task, although the form says that it is off by default (H6). Check each task that an agent creates, because it starts with Turbo on. Review the intercept rules before each engagement. After the update in section 5, this becomes **Required** when no segment firewall holds the scope.
8. **Required:** enforce the engagement scope with a firewall on the network segment, outside the virtual machine (H5). The firewall lets the virtual machine reach only the engagement scope and the LLM endpoint.
9. **Recommended:** keep GitHub Actions off on the fork, or keep its secrets empty.
10. **Required:** install the browser extension only in a separate browser profile, and record only target sites (M6).
11. **Required** outside the disposable virtual machine: run no `npm`, `go test`, `scripts/verify.sh` or other repository tooling (M8, M9). Inside it, this is acceptable.

## 5. The 42 newer upstream commits

The review of `e9d4217e..9c5069c6` is a separate document: `../2026-12-17_9c5069c6/REPORT.md`. Its raw reports 12 to 14 moved with it. In short, the agents found no malware in the 42 commits. But commit `884a7726` turns Turbo on for every chat, lets a Turbo task approve its own network scope, private ranges included, and narrows an `rm` deny rule. Commit `ee276d07` partly fixes M4. Take the update only with the conditions in that document.

## 6. Coverage and limits

**How the work was done.** The lead session read no repository file directly. Read-only subagents read the tree under fixed rules: no execution of repository content, no network, no writes. Each report states its denominator, the files it read in full, the files it only searched, and a positive control for each absence claim. The shell wrappers for `grep` and `find` on the audit machine skip files, so the agents used `/usr/bin/grep` and `/usr/bin/find`.

| Scope | Files | Report |
|---|---|---|
| Install, build, deployment, CI | 127 (48 read in full) | `reports/01-install-build-ci.md` |
| Dependencies, binary and opaque content | 2072 byte-scanned, all lock files parsed | `reports/02-dependencies.md` |
| Outbound network, Go and Python | 1413 (pattern-classified, key files read) | `reports/03-egress-phone-home.md` |
| Host execution and privilege, Go backend | 694 (about 40 percent of non-test lines read) | `reports/04-host-exec-privilege.md` |
| Agent prompts, tools, skills, scripts | 406 | `reports/05-agent-prompts-skills.md` |
| Web UI, extension, ML sidecar, peripherals | 463 | `reports/06-web-extension-ml.md` |
| Git history and all remote branches | 2984 commits on main, 304 branches | `reports/07-git-history-provenance.md` |
| Published indicators | 2072 | `reports/08-published-indicators.md` |
| Norma v0.4.14, network and execution | 239 | `reports/09-norma-network.md`, `reports/10-norma-exec.md` |
| `meteorjson` wheels | 3 wheels | `reports/11-meteorjson-wheels.md` |
| Upstream update | 279 changed files | `../2026-12-17_9c5069c6/reports/12` to `14` |
| Norma weaknesses reachable in ARTEX | call sites | `reports/15-norma-wiring-in-artex.md` |
| Adversarial review of this report | attempts A1 to A9, section 8 | `reports/16-adversarial-review.md` |
| Second pass, backend (server, sandbox, cmd, notify, db) | 163 files (79 non-test Go files, about 40 percent of their lines read) | `reports/17-second-pass-backend.md` |
| Second pass, Go tests, scripts, web UI logic, prompt text | 880 test files (about 20 read in full or in part), 64 scripts, 120 web files, 27 prompt files | `reports/18-second-pass-tests-web-prompts.md` |
| Open questions: stdio MCP over HTTP, Turbo default, chat bridge, uid drop | 4 questions, call chains read | `reports/19-open-questions.md` |
| Verification of the passages changed after reports 16 to 19 | 14 passages, then 6 in a second check, then 3 in a third check | `reports/20-verification-of-changes.md`, `reports/21-second-verification.md`, `reports/22-third-verification.md` |
| Reader review: the report read as an outside security specialist | `README.md` and `REPORT.md` | `reports/23-reader-review.md` |

**What this audit does not prove.**

1. **Not every line was read.** The first pass read about 40 percent of the non-test Go lines in the backend scope. A second pass (reports 17 and 18) read more of the backend, about 20 test files with database, process or network access, the scripts, the web UI library and the prompt text, and found no malware. It too read only part of its scope line by line. About 860 Go test files, most of the web UI components, large parts of `sandbox/docker.go`, `server/orchestration.go` and `server/engine.go`, and the Norma packages `noa/` and `compaction/` were covered by pattern searches only. A pattern search finds known shapes of hostile code. It can miss plainly written logic.
2. **Nothing was run.** Build-time and run-time behavior (what `bbot --install-all-deps`, Playwright and Chromium fetch, what the containers do on the network) is unobserved.
3. **Third-party code was not audited**, except Norma and the Python layer of `meteorjson-orjson`. This covers 94 Go modules, 3 npm lock files (883 entries), the Python locks, base images, the pinned tool binaries (nuclei, httpx, subfinder, katana, ffuf, dalfox, sqlmap, frida, jadx).
4. **Pinned hashes were not compared with their publishers**, except Norma against `go.sum` and the `meteorjson` files against PyPI.
5. **Norma was not compared with the original `Autumn-27/norma`.** It was audited as it is.
6. **The prebuilt images were not inspected.**
7. **Unsigned history.** Nothing here can show that the pre-October history equals the deleted original.
8. **Test files can run code under `go test`.** Report 18 read about 20 test files in full or in part and searched the rest with patterns. Between about 380 and 480 of the 880 test files, depending on the search pattern, refer to the database, start processes or use the network. Tests can also reach these through shared helpers, so this is a lower bound. `go test ./...` can change a live ARTEX database (M9). Do not run the test suite on the host.

9. **AI auditors.** AI agents did all the analysis. No human has yet reviewed the code or checked the findings. AI agents can miss code, misread logic and cite wrong lines. The adversarial review found six wrong or weak citations and three wrong claims in the first version of this report (section 8).
10. **Tools of the audit machine.** On the audit machine, the shell wrappers for `grep`, `find` and `git log` gave incomplete output. The agents switched to the binaries in `/usr/bin`. A search made through a wrapper can be incomplete.
11. **Model behavior.** Nobody tested how the LLM behaves when target content holds a prompt injection. The audit found only that such content can steer the agent. It did not measure how easily.
12. **Harm to targets.** This audit covers risk to the operator. It does not cover damage that the agent can do to systems in or out of scope.
13. **Not a vulnerability assessment of the panel.** The audit looked for hostile code and operator risks. It did not test the panel for web vulnerabilities such as cross-site request forgery or injection.
14. **Other deployment modes.** This audit focused on the Docker Compose deployment. The Kubernetes backend (`sandbox/kube.go`) and the Helm chart templates were searched with patterns, not read line by line.
15. **Container isolation.** Worker isolation relies on Docker and the host kernel. A kernel or Docker vulnerability defeats it.
16. **Secrets in logs and findings.** The audit checked how the key for stored secrets is kept. It did not check whether logs, traces or findings contain secrets.
17. **LLM provider.** The audit did not assess any LLM provider, its retention or its training terms.
18. **One commit only.** The result applies to commit `e9d4217e`. A single maintainer writes most of the code and can publish at any time. Each update needs its own review.

**To raise assurance further:** build in an isolated machine with full network logging, run the first sessions behind a logging egress firewall, and compare a v0.3.15 mirror of the original with this tree by content.

## 7. Other material in this directory

- `reports/` holds the raw reports of the audit agents. They are the evidence for this document. Where a raw report and this document disagree, this document records the cross-checked position or names the disagreement.
- `../2026-12-17_9c5069c6/` holds the review of the 42 newer upstream commits.
- A separate study of what was probably removed or withheld before publication first lived in `removed-features/`. A new, reviewed study replaced it in `../2026-12-17_9c5069c6/removed-features/`.
- `README.md` describes how the audit was produced.
- Section 8 below records the adversarial review and the checks of the changes it caused.

## 8. Adversarial review

**Who reviewed.** An independent read-only agent on Claude Opus 5.5 (no file edit tools, no network) tried to break this report. Its task was to refute claims, not to confirm them. It could read only this report and the repository. It could not read the raw reports, the README or the removed-features study. Its report is `reports/16-adversarial-review.md`. A second read-only agent answered four questions that the first version left open (`reports/19-open-questions.md`). Then three more fresh agents checked every passage that the lead changed (`reports/20` to `reports/22`). No agent checked a change that it raised itself.

**Verdict.** The review did not break the main result. It found no malware, no hidden destination and no text aimed at an AI reader in the places it checked. It corrected three claims (the Turbo default in M5, the fixed-host sentence and the route count in section 3.3), six citations and three incomplete findings. It also found several sentences stronger than their evidence. This shows that the first version of this report had errors.

| Attempt | Outcome | Change to this report |
|---|---|---|
| A1. Open every citation in sections 3 and 5 | Mostly holds. Six citations were weak or wrong. | Corrected in H1, H4, M5 (now H6), M6, M7 and M8. |
| A2. Settle the Turbo default | Settled: Turbo is on by default for every new task. | M5 raised to High as H6. The sentence "two reports disagree" removed. Condition 7 of section 4 rewritten. Report 19 confirmed this and added the `spawn_task` path. |
| A3. Find another fixed host | Claim wrong as worded, holds in substance. No host is contacted at start or on a timer without the operator. | The outbound bullet of section 3.3 now lists every fixed host and what turns it on. |
| A4. Find a public route that runs a process | No public handler starts a process. The route count was wrong: 333, not 317. | Count corrected. The public web UI at `/` added. Report 20 recounted the routes and got 333. |
| A5. Find a code floor under the deny rules | Holds: there is no floor. The finding was incomplete. | H4 now names the toggle and update routes, says that there are no roles and that the seed runs once, and describes a renamed rule. "Keep one account" removed, because the code has no roles and no user management route. |
| A6. Find a Norma tool in the panel process in required mode | Holds for Norma tools. One exception was missing: the shared browser. | The shared browser added to H1. Its variable added to condition 5. Report 19 showed that a signed-in user can turn its stdio row into any command. |
| A7. Check the section 5 statements on `884a7726` | Holds, with three gaps. | The refused address list corrected, `AddAutoScope` promotion added, and the `rm` row rewritten. Reports 20 and 21 later showed that most `rm -rf` forms stay denied by other rules, so the row now names the forms that escape. |
| A8. Find contradictions and overstatements | The counts hold (2984, 1677, 2382, 2086, `9e63a803`). Section 1 read as complete coverage. | The first paragraph of section 1 now says that the result covers what was read and what was searched. |
| A9. Spot-check three likely hiding places | Nothing hostile: code that runs at process start, the web UI runtime, code that runs on the host and text aimed at an AI reader. | None. |

**Other changes from reports 17 to 22.**

- Report 17 (second pass over the backend) found no malware. Its finding F4 led to question Q-a. Its other findings were already covered or are informational.
- Report 18 (second pass over tests, scripts, web UI logic and prompts) found no malware. Its findings T-1 and T-4 are now M9 and support condition 10.
- Report 19 answered Q-a: in the default mode, the HTTP API stores a stdio MCP server but does not start it. This is not a High finding. The new bullet in section 3.3 states the evidence. It also confirmed that the chat bridge is off on a fresh install and that the uid drop is active in the default compose deployment.
- Report 20 corrected M9: the cited `DROP TABLE` runs on a temporary SQLite store, not on PostgreSQL. It also corrected the conditions of the shared-browser exception in H1 and the target-gate default in H5.
- Report 21 strengthened H4 (a renamed persistence rule acts like a deleted one), narrowed the `rm` row of section 5 and raised the count of test files with database, process or network access.
- Report 23, an outside-reader review: a fresh agent read only `README.md` and this report as a security specialist who wants to use the tool. It found that the report gave no clear statement that it is not a guarantee, used internal terms without definitions, and scattered the facts about data that leaves the network. The box at the top, the remaining-risk list in section 1, the terms table in section 3, section 3.4 and limits 9 to 18 in section 6 come from that review.
- Report 22: all three passages it checked hold (H4, the `rm` row and the test-file count). Its optional qualifier on H4 was added.

**Recalibration of the actions.** The operator found the first actions too strict for a dedicated virtual machine. Each action in sections 3 and 4, and each condition of the update review, now starts with a tier against that baseline. Two fresh agents checked the result (`reports/26-recalibration-check.md`, `reports/27-recalibration-second-check.md`). The first found 16 fixes, among them that the privilege drop still holds with the sandbox off. The second found three, and the operator's baseline settled the open tier of condition 3.

**Left open.**

- The transitive module `cdncheck` was not read, because its source is not on the audit machine (A3). ARTEX code does not call it directly.
- Whether the runner refuses an MCP profile name that is not in its profile file (report 19).
- Whether the PostgreSQL image drops root at run time (report 19).
- Whether Chrome puts `Set-Cookie` into the response headers that the extension records (M6).
- Whether the label "Off by default" in the task form is stale or the Turbo default is unintended. Only the upstream maintainers can answer this. Until then, treat Turbo as on.
