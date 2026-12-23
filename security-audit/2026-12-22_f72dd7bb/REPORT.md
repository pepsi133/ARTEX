# Review of the 195 upstream commits after `9c5069c6`

| | |
|---|---|
| Reviewed range | `9c5069c6..f72dd7bb` (`upstream/main` of `BaaRai/ARTEX` on 2026-12-22), 195 commits, 766 files, 94,301 added and 5,238 removed lines |
| Head commit | `f72dd7bb2da015b933315dc880eba9eb3837389f` |
| Base | `../2026-12-17_9c5069c6/REPORT.md` (review of 42 commits), on top of the full audit `../2026-12-17_e9d4217e/REPORT.md` |
| Review date | 2026-12-22 |
| Method | Static reading of the diffs. No file of the repository was executed, built, installed or tested. |

> **This review does not guarantee that the tool is safe.** AI agents made it by static reading. No human checked it.
>
> **What this review means.** AI agents read the changes that the 195 commits make on top of commit `9c5069c6`. In the parts that they read, they saw no malware: no backdoor, no phone-home, no hidden download, and no new fixed outbound host that the tool contacts without operator configuration. One optional host was added, `api.line.me`, for the LINE notification channel. They found changes that widen what the agent does without a human. Section 2 lists them.
>
> **What it does not mean.** This is not a full audit of commit `f72dd7bb`. It relies on the two earlier reports for all code that the 195 commits do not change, and it inherits their limits. The agents searched the 303 changed test files with patterns and did not read them line by line. It says nothing about commits after `f72dd7bb`.

Finding IDs such as H6 refer to the full audit. IDs such as U30-1 refer to the raw reports in `reports/`. IDs N1 to N16 are the findings of this review.

## 1. Result

**The agents saw no malware by static reading. You can take the update under the conditions of section 6. They lower the known risks. They do not remove all risk. With the default settings, the update gives the agent two request tools that skip your ask and deny rules and the built-in deny rules, and it starts to record all agent traffic in plain text.**

The remaining risk under the conditions of use (a dedicated, disposable virtual machine, and a scope firewall on the network segment):

- A hostile target can steer the agent. After this update, the steered agent can send raw HTTP requests with any method and body to hosts in scope, and with the default settings no ask or deny rule sees them, the built-in deny rules for DELETE requests included (N1).
- A raw request can carry a Host header for another site behind the same CDN or reverse proxy. A network firewall cannot see this (N3).
- The panel stores full requests and responses, with credentials and cookies, with no expiry. Workers can read them raw and send them to your LLM provider (N4).
- Turbo is still on by default for every new task and chat. The upstream README says the opposite (N5).

One base finding became smaller. A Turbo task can no longer approve a private range for egress unless you approved a scope that covers it (commit `56d383ab`, section 3).

## Terms

| Term | Meaning |
|---|---|
| Panel | The ARTEX server process. It holds the LLM keys, the database password and the runner token. |
| Worker | The container in which agent commands run. |
| Turbo | A per-task and per-chat mode that accepts "ask" decisions and target-gate requests without a human. |
| Scope | The hosts and ranges that a task may reach. The egress proxy enforces it for workers. |
| Target gate | A check that asks before the agent contacts a new host. On by default only for tasks with a company or intercept rules (`db/tasks.go:326`). |
| Wire tools | `RawHTTP` and `RaceHTTP`, new agent tools that send raw HTTP bytes from the panel process. |
| Capture | The recording proxy of the panel. It stores agent HTTP traffic. |
| LLM judge | An optional model that decides approval requests. Off by default. |
| Never list | Addresses that the worker egress proxy always refuses: loopback, link-local, cloud metadata, Docker networks. |
| Baseline | The conditions of use: a disposable virtual machine, and a firewall on the segment that lets it reach only the engagement scope and the LLM endpoint. |
| Ask rule, deny rule | Rules of the panel for agent tool calls. An ask rule waits for a human. A deny rule blocks the call. A human-only ask rule is one that Turbo cannot accept. |
| `raw_wire` | A field of the wire tools. The agent writes the request as raw text, and the tool sends it unchanged. |
| Mutation lease | An optional guard that lets one task at a time change data on a host. It does not ask for approval. |
| Intent | One unit of planned work in a task. |
| Dreamer | An optional background pass in which an LLM reviews a task and proposes new intents. |
| JEPA | An optional sidecar model that scores recorded exchanges. |
| OOB listener | An optional HTTP listener that receives callbacks from a target (out-of-band). |
| Norma | The agent-core Go module that ARTEX builds on. The full audit covers it. |
| GHCR | The GitHub container registry, from which the project publishes prebuilt images. |

## 2. Findings

Each "What to do" cell starts with a tier. **Required**: without it, an attacker leaves the virtual machine or the engagement scope, damages a system in scope, or engagement data reaches a party that the engagement does not allow. The Docker networks inside the virtual machine are not part of the engagement scope. **Recommended**: it protects a named asset inside the virtual machine. **Optional**: a second control, or no action under the stated defaults.

### Medium

| ID | Finding | Evidence | What to do |
|---|---|---|---|
| N1 | **The wire tools skip the ask and deny rules.** `RawHTTP` and `RaceHTTP` (commit `168fa124`) are not in the default list of tools that the rule engine checks. Ask rules, deny rules, human-only rules and the LLM judge do not see their calls. This includes the enabled deny rules that the product ships for HTTP DELETE and delete-style paths (`db/db.go:717`), so the gap affects every default installation. Workers get both tools when capture is on, and capture is now on by default (N4). The task egress policy still applies, with the domain, IP and CIDR block rules. URL and fuzzy-IP block rules apply only with the target gate on (`server/sandbox.go:237-241`, `intercept/target_rendered.go:35-36`). URL rules then match the `url` field and any absolute URL written elsewhere in the input (`intercept/target_extract.go:121-122`, `intercept/target_gate.go:315`), but not an origin-form path inside `raw_wire`. Fuzzy-IP rules match the address of each declared target (`intercept/target_gate.go:332`). A per-host mutation lease applies when the stateful guard is active (`agent/wiretools.go:686`). It limits concurrency and is not an approval. One call can send up to 256 requests. The web UI has no checkbox for these tools. Gain over the baseline: a steered agent sends destructive requests, for example DELETE, to hosts in scope with no approval. It does not leave the scope by this alone. | `intercept/intercept.go:451-460`, `guard/guard.go:237`, `agent/wiretools.go:528`, `agent/wiretools.go:65`, `server/manager.go:422`. Reports 30 (U30-1), 32 (U32-01), 35 (Q1). Report 32 rated it High. Report 35 settled it as Medium, and High if you rely on the rules. Reports 37 (F1, F2) and 38 (F3, F4) added the built-in rules and the limits of the fix. | **Required** when systems in scope are fragile, because the built-in deny rules do not protect them from these tools. Otherwise **Recommended**. The simplest control is to save traffic capture as off, which removes both tools. To keep the tools: add both names to the rule engine with `PUT /api/intercept/tool-config` and `{"enabled_tools":[...]}`. The call replaces the list, so send the existing names too (`server/server.go:1376`). With the names saved, the built-in rules deny a structured `method: DELETE` and a bulk-clear path. A DELETE request line inside `raw_wire` on an ordinary path stays unmatched, and argv rules parse only Bash (`intercept/intercept.go:1123`). So also add a deny rule with match target `tool_name` (`intercept/intercept.go:1346`) for `RawHTTP` and `RaceHTTP`, with a priority above your allow rules. An ask rule works only with Turbo off, because Turbo accepts an ordinary ask. |
| N2 | **A broad private scope range can open the panel side.** The wire tools dial from the panel, not from the worker. The panel-side policy has no never list. It hard-refuses only `100.64.0.0/10` and related forms. A scope range that covers the Docker networks of the host, for example `172.16.0.0/12`, lets `RawHTTP` reach the Docker gateway, the runner API, PostgreSQL and the egress proxy. These services still need their token or password. The same range also covers the recording proxy of the panel on port 8788. That proxy accepts a client with no credentials. An absolute-form request in `raw_wire` then leaves the panel with no task policy. ARTEX code admits the client with an empty route and dials directly or through the global proxy. A comment in `traffic/pace.go:84-90` says that the proxy library dials the host of a plain-HTTP request, and the test `traffic/pace_test.go` expects the proxy to serve a client with no credentials. Nobody ran that test and nobody read the library source. The same path opens for `127.0.0.1:8788` when a loopback scope row exists (N7). CONNECT is admitted too (`traffic/pace.go:45`). Such exchanges carry no task id, so task-scoped traffic views do not show them. WebFetch could already reach in-scope panel-side addresses before this update. New are the raw bytes and the absolute-form step. Gain over the baseline: HTTP from the panel to loopback, metadata and every host that the segment firewall allows, outside the task scope. | `sandbox/policy.go:606`, `sandbox/policy.go:634-636`, `agent/sandbox.go:527`, `cmd/artex-egress-proxy/main.go:52`, `Dockerfile:351`, `traffic/capture.go:362-375`, `traffic/traffic.go:481-484`, `wire/rawhttp.go:263-268`. Reports 32 (U32-02), 35 (Q2), 37 (F3), 38 (F5). | **Required**: keep the scope firewall on the segment, outside the virtual machine. **Required**: compare the output of `docker network inspect` with each planned scope range. Do not approve a range that overlaps a Docker network, or add block rules for those networks. Switching capture off removes both tools. The rule change of N1 does not remove them. |
| N3 | **A raw request can name another virtual host.** `raw_wire` and the desync fields may carry any Host header. Only the connection URL is checked, and the socket stays pinned to the approved address. For HTTPS the TLS server name stays the approved host (`wire/rawhttp.go:380`), so the case needs a front that does not compare the server name with the Host header. Target responses supply candidate host names, and the planner prompt tells the agent to test them. Gain over the baseline: on a shared CDN or reverse proxy, a hostile target steers requests to another tenant. The firewall sees only the approved address. | `agent/wiretools.go:209`, `wire/rawhttp.go:263-268`, `wire/attack_v2.go:273-274`, `agent/passive_signals.go:389-402`, `agent/planner.go:674`. Reports 30 (U30-2), 32 (U32-04). | **Required** when a target sits behind a shared CDN or ingress: switch capture off, or apply N1 with a deny rule for the wire tools. An ask rule works only with Turbo off. Otherwise **Optional**. |
| N4 | **Capture and agent traffic binding are on by default.** Commit `c60d8e83` changes both defaults from off to on. An installation that never saved these settings starts to record after the upgrade. A saved "off" stays off. The store holds full requests and responses in plain text, with `Authorization` headers, cookies and passwords. Retention is unlimited when unset. Workers read records raw through `traffic_get` and `traffic_blob`, so the content can enter an LLM prompt. Gain over the baseline: your LLM provider can receive target credentials and session cookies. A copy of the data directory holds live target sessions. | `server/manager.go:422-423`, `server/settings_bool.go:26-29`, `traffic/traffic.go:4`, `traffic/traffic.go:3299`, `server/traffic_retention.go:25`, `server/assembly.go:373`. Reports 29 (U29-02), 32 (U32-03), 36 (Q4). | **Required** when the engagement does not allow target credentials to reach the LLM provider: save both settings as off before the first task. Otherwise **Recommended**: set a retention period, and destroy the virtual machine disk after the engagement. |
| N5 | **Turbo is still on by default, and the README says off.** The HTTP paths that create tasks and chats, automation triggers and finding retests default to Turbo on. A task that an agent creates inherits the Turbo setting of its caller, and defaults to on when there is no caller. Nothing changed since `9c5069c6`. `README.md:314` and the note in the task form say "off by default". Both are wrong. This is H6 of the full audit, not a regression. In Turbo, `ask_operator` no longer pauses the intent (commit `bb405ed1`). | `server/server.go:2281`, `server/conversations.go:121`, `server/orchestration.go:358`, `db/finding_retests.go:127`, `db/schema.sql:1058`, `server/ask_operator.go:75`. Reports 28 (U28-06), 34 (U34-7), 36 (Q2). | **Recommended**: switch Turbo off on each task and chat that you create. The fork branch `feat/turbo-default-off` was made for `9c5069c6`. It needs a rebase and a new review before use on this head. |

### Low

| ID | Finding | Evidence | What to do |
|---|---|---|---|
| N6 | **A host name in the goal becomes approved wildcard scope.** Commit `ab066dec` reads the first host in the goal text of a new task and stores it as approved operator scope. The comments say "exact host". The code stores kind `subdomain`, which matches as a suffix. A goal that names `example.com` approves `*.example.com` for egress and for the target gate, and Turbo can promote scope below it. Only the first host counts, so a documentation link before the real target gets the grant. No switch turns this off. It is skipped when a company is linked or a manual scope row exists, when the first host is the LLM gateway host (`server/initial_scope.go:234`), and when the first candidate is not allowed (`server/initial_scope.go:195`). An IP goal on the never list is refused, and block rules are checked (`db/initial_scope.go:95`). A host name that resolves to a never-list address is still seeded. The egress policy then decides on the address. Only `POST /api/tasks` reaches it. Agent-created tasks do not. Gain over the baseline: the agent reaches every name under the goal host, as far as the segment firewall allows. Reports 29 and 33 rated it Medium. Reports 36 and 38 rated it Low behind a scope firewall. This review rates it Low under the baseline, and Medium when no scope firewall enforces the engagement scope. | `server/initial_scope.go:122`, `server/initial_scope.go:191`, `db/initial_scope.go:103`, `server/server.go:2303`, `server/sandbox.go:266`, `intercept/target_gate.go:623`, `db/turbo.go:349`. Reports 29 (U29-01), 33 (U33-01), 36 (Q1), 38 (F7). | **Required** when the scope firewall does not enforce the engagement scope by itself: link a company or add a manual scope row before you create the task, and write the real target first in the goal. Otherwise **Recommended**: check the scope rows of each new task. |
| N7 | **The egress tick on a target approval grants more than it shows.** Commit `ab27718c` adds a checkbox "Also allow this target for the task's egress". Only a request with a valid panel session can set it. Turbo, the LLM judge and the chat bridge cannot. It is off by default. It writes the exact host and every displayed address as scope. The rows have no port, so an approval for port 443 opens every port. Private, loopback and metadata addresses are written, not refused. The worker proxy still refuses the never list. The panel-side policy does not (N2). An approved range becomes an anchor for Turbo promotion. In a batch, one tick covers up to 100 requests. | `server/target_egress_grant.go:58-60`, `server/target_egress_grant.go:96`, `db/task_scope.go:382-406`, `sandbox/policy.go:603-616`, `sandbox/policy.go:875`, `server/intercept.go:440`, `server/intercept.go:531`. Reports 31 (U31-01), 35 (Q3). | **Recommended**: leave the box clear unless you want every displayed address open on all ports. Read the address list before you tick. |
| N8 | **The LLM judge can approve a filesystem grant.** Commit `d1421cd1` adds the agent tool `path_access`. A worker asks for read or write on a directory. With the LLM judge on, the judge can approve with no human. The agent writes the reason that the judge reads. The judge is off by default, and Turbo cannot approve. Grants are refused for `/app`, `/data`, `/keys`, `/root`, `/proc`, `/sys` and `/dev`. In the default worker, the agents saw no sensitive file that a grant newly opens. They read the mount list and did not run the image. | `agent/path_access.go:261`, `db/task_path_scope.go:364`, `landlock/worker_policy.go:100`, `intercept/intercept.go:803`. Reports 29, 30, 31, 33, 36 (Q5). | **Recommended**: keep the LLM judge off. **Optional**: with a custom worker image, list its files before you allow grants. |
| N9 | **The skills directory is mounted into every worker.** With `docker-compose.yml`, commit `a57d631c` binds `./skills` read-only into the runner and each worker. The GHCR compose file does not, unless you add the mount. A steered agent can read every skill and any stray secret in that directory. The optional SELinux overlay changes the label from private to shared, so other containers on the host can read the directory. | `sandbox/docker.go:1049`, `docker-compose.yml:188`, `docker-compose.selinux.yml:13`. Reports 28, 31, 36 (Q8). | **Recommended**: keep credentials out of `./skills`. |
| N10 | **The ask rule for package installs lost cases.** Commit `4134e5f6` rewrites the rule "Install from a target path or index". Tested on a copy of the pattern in Python, these no longer ask: `pip install -qq ./pkg`, `pip install -Uq ./pkg`, `pip install $X ./pkg`, and a path after more than 12 names. The default worker image removes pip, and Turbo accepts an ask anyway. No agent ran the Go matcher. | `db/artifact_loader.go:113-121`, `db/db.go:393`. Reports 33 (U33-04), 36 (Q6). | **Optional**: add your own ask rule for `pip install` when you use a custom worker image with pip. |
| N11 | **Parser-based controls have gaps.** (a) The tmux unwrapper misses abbreviated subcommands and `#(command)` formats. (b) The always-allow denylist misses names such as `nodejs`, `python3.13t` and `xvfb-run`. (c) The browser file-path block applies only to the opt-in shared browser, and its key list misses `files`, `saveAs` and `storageState`. (d) The mutation lease misses several Perl, Ruby and PHP forms. (e) The target exemption check accepts the NAT64 and 6to4 forms of the metadata address. The worker proxy still refuses them. (f) The 6to4 list covers three metadata addresses only. All of these act inside the worker or need an operator entry first. | `intercept/argv_compound.go:1154`, `intercept/alwaysallow_denylist.go:36`, `server/sharedbrowser_guard.go:320-333`, `server/assembly.go:193-195`, `intercept/stateful_guard_oneliner.go`, `intercept/target_exempt.go:55-56`, `sandbox/never.go:29`. Reports 31 (U31-04 to U31-10), 35 (Q4, Q6). | **Optional**: do not rely on argv rules as the only control for tmux or interpreters. Keep `ARTEX_SANDBOX=required`. |
| N12 | **Each per-task browser proxy accepts clients with no credentials.** Commit `a313d6eb` sets `AllowUnauthenticated: true` on a loopback listener with a random port. A local process in the panel container can use the scope of that task and record traffic under it. Egress checks still apply. On the private headless browser path the proxy starts only when `ARTEX_SANDBOX` is not `required` (`server/assembly.go:139`). The opt-in shared browser starts the same proxy in every sandbox mode (`server/server.go:346`, `server/sharedbrowser.go:438`). | `server/browser_proxy.go:72`, `traffic/browser_proxy.go:77`. Reports 29, 32, 35 (Q5), 38 (F8), 39 (P10). | **Optional**: no action with `ARTEX_SANDBOX=required` and the shared browser off, which are the defaults. |
| N13 | **A judge timeout can replace a deny.** In `intercept/intercept.go:1009` the timeout case runs before the verdict. With the judge on, freeform mode and fail action "allow", a late deny becomes an allow. With the default settings, this case does not occur. | `intercept/intercept.go:1009`. Report 31 (U31-09). | **Optional**: keep the judge fail action at "ask". |
| N14 | **Dreamer can now write into a finished task.** Commit `fc1d4044` lets a Dreamer pass insert an open intent into a done task. The engine does not run it while the task is done. An agent can revive the task, and the intent then runs inside the task scope. Dreamer is off by default per task. LLM calls can continue after a task ends. | `server/engine.go:1686`, `server/orchestration.go:180`, `agent/dreamer.go:104`. Reports 30, 36 (Q7). | **Optional**: leave Dreamer off, or archive finished tasks. |
| N15 | **A target can stop or slow the test.** After 80 identical responses the recording proxy cancels the Bash command (`11bb7cac`). Repeated transport failures pause the task (`95c5cea7`). The JEPA archive limit grew to about 2.5 TB per day when recording is on (`e097dbbc`). A cost cap has no effect for an LLM profile without prices (`6ce86fa8`). The wire tools ignore the noise profile and stay usable in wrap-up. | `traffic/bash_preempt.go:25`, `server/stagnation.go:477`, `jepa/sink.go:21-22`, `server/engine_budget.go:317-326`, `agent/worker.go:841`. Reports 28, 29, 30, 32. | **Optional**: set prices on each LLM profile when you use a cost cap. Watch disk use with JEPA recording on. |
| N16 | **Smaller items.** The opt-in OOB listener binds all interfaces when you give only a port, and a 128-bit path token is its only check (`oob/listener.go:34`). The TLS fix for an HTTPS global proxy may not cover captured connections (`traffic/traffic.go:442`, from reading only). A callback receipt on a path outside a fixed word list can still support a "verified" finding (`db/finding_traffic.go:104`, `db/finding_traffic.go:113-116`). Hypothesis text stays outside the untrusted-data frame in the planner overview (`agent/tools.go:842-845`). Capabilities declared with a finding count as verified for chain planning (`agent/tools.go:2026`). Checkpoint redaction is pattern-based (`agent/checkpoint_redaction.go:155`). Report bodies stay raw agent-written Markdown (`report/report.go:280`). A new default prompt version replaces a customized planner or worker prompt as current (`server/orchestration.go:930-934`). | Reports 29, 30, 32, 33. | **Optional**: after the upgrade, check customized prompts. Open exported reports in a viewer that does not load remote images. |

## 3. Changes that reduce risk

| Change | Commit | Effect |
|---|---|---|
| Turbo promotes scope only inside operator scope | `56d383ab` | Changes the base finding on commit `884a7726`. A Turbo task can promote a requested entry only when an approved manual row covers it, or an operator-approved company rule under an approved company link (`db/turbo.go:764`, `db/turbo.go:349`, `db/turbo.go:353-360`). A private range with no such cover is refused. Two reviewers looked for another path and found none (reports 37 and 38). Turbo still pins targets. With `ARTEX_SANDBOX=required`, a pin alone opens no egress. Rows that an older version promoted keep their egress. No migration removes them. The goal-seeded row of N6 is such an anchor. |
| One shared list of metadata addresses | `7e85ff8b`, `a33aa623`, `9024918b`, `a4d19bf5`, `167a7889` | The sandbox, MCP HTTP, notify and DNSLog dialers refuse the same list, with `fd00:ec2::23` and three 6to4 forms added. Gaps: N11 (e) and (f). |
| Agent traffic tools read only their own task | `c60d8e83` | `traffic/task_scope.go:46-55`. Fails closed without a task. |
| Browser traffic passes the gate | `a313d6eb` | Loopback, link-local, metadata and LLM gateway addresses are refused, and DNS is pinned (`server/browser_proxy.go:86-174`). This proxy serves the shared browser, and the private browser when `ARTEX_SANDBOX` is not `required` (N12). |
| Argv and shell input hardening | `ff4c3209`, `9bda0b85`, `535ce40a` | More names on the denylist. Hex and paste input of `shell_send` is scored and audited. |
| Other fixes | `4b5b9c3f`, `36788740`, `593ea261`, `5104e78b`, `25dd6f99`, `6519b6ed`, `2745ef19`, `3d906abe`, `b9ab6a62`, `f9e6920c`, `d928e449` | Finding PATCH validation, archive restore limits, startup permission walk, exec stream handling, one transaction for tasks and credentials, and credential masking in URLs. Reports 28 to 33 say which are partial. |

## 4. Supply chain, CI and new defaults

- **Go modules.** One new module: `github.com/yuin/goldmark v1.8.8`, a Markdown parser, imported by `report/quality.go`. The lead compared both `go.sum` lines with `sum.golang.org`. They match. No agent read the module source.
- **npm.** `next-themes` is removed. `lightningcss` 1.32.0 becomes a direct development dependency. It was already in the lock file with the same integrity value. All 667 `resolved` URLs point to `registry.npmjs.org`. No install script was added.
- **Images.** No `Dockerfile` changed.
- **Workflows.** `ci.yml` now uses the PostgreSQL of the runner and adds a migration overlap check that calls the GitHub API with a read-only token. `release.yml` moves `softprops/action-gh-release` to commit `76df9a0d`. The lead checked through the GitHub API that tag `v3.0.6` points to this commit. On a tag push, `release.yml` also runs the published runner, worker and egress-proxy images once per platform with `docker run --rm --platform` to check the binary architecture (`.github/workflows/release.yml:223-239`). It does not run the JEPA image or the panel image. Triggers and secrets did not change. GitHub Actions stay off on this fork.
- **Install scripts.** `install.sh` and `update.sh` accept the Docker named pipe on Windows shells and write `COMPOSE_FILE` to `.env`. They add no download. `install.sh:151` still pipes `get.docker.com` into a shell, as before.
- **Translations.** `README.id.md` and `INSTALL.id.md` are new. A script comparison found no command or URL that the English files lack. The agents did not read the prose.
- **Migrations 0042 to 0049.** They add columns and tables for stagnation, request timeouts, Dreamer leases, path grants and the `exact_host` scope kind, and drop unused indexes. No SQL migration changes a deny rule or a setting. Go seeders that run at startup do change stored state: the install ask rule (N10) and the default prompts (N16).
- **Other changed files.** Two Helm templates changed: the never list gained the new metadata forms, and the scope pattern accepts `=` for an exact host. The browser extension now captures redirect hops and sends them to the same configured server, with no new permission or host. The JEPA Python service still loads checkpoints through `safetensors`. `.coderabbit.yaml` holds settings of a review tool and no instruction text.
- **New routes and listeners.** The new panel routes all require a session. The runner gained `POST /v1/tasks/{id}/exec/{exec_id}/cancel` behind its token check. New listeners are the opt-in OOB listener and a loopback browser proxy (N12).
- **Text for AI readers.** The agents found no text that addresses a reviewer or auditor. The hits were injection test fixtures.

New or changed defaults:

| Item | Default at `f72dd7bb` | Before |
|---|---|---|
| Traffic capture, agent traffic binding | on | off |
| `RawHTTP`, `RaceHTTP` for workers | on when capture is on | did not exist |
| Goal scope seeding | on, no switch | did not exist |
| Skill `greybox-source` for the pentest and worker agents | visible | did not exist |
| `path_access` tool | registered, a human decides unless the judge is on | did not exist |
| Skills mount into workers | on and read-only with `docker-compose.yml`, off with the GHCR compose file | off |
| Sandboxed Bash timeout | 120 s | runner default, longer |
| TLS check for an HTTPS global egress proxy | verify | skip |
| `ARTEX_JEPA_RECORD` in the JEPA compose overlay | false | true |
| `ARTEX_FRAME_ANCESTORS`, OOB listener, LINE channel, cost caps, Dreamer on finished tasks | off until set | did not exist |

## 5. Data that leaves the network

The base reports list the destinations of the unchanged code. As the full audit states, the agent sends what it reads to your LLM provider, target responses and command output included. This holds with capture off too. Do not use a provider that the engagement does not allow. The 195 commits add no fixed third-party host that the tool contacts by itself. They change this:

| Data | Goes to | When |
|---|---|---|
| Recorded target traffic, with credentials and cookies | Your configured LLM provider | By default after the upgrade, when a worker or the reporter reads a record (N4) |
| Source code snippets of up to 160 characters, redacted by pattern | Your configured LLM provider | When an agent uses the `greybox-source` skill on source in the workspace |
| Activity and facts of finished tasks | The LLM profile of the task | Only with Dreamer on for that task |
| Finding title, severity, assets, summary and panel link | `api.line.me`, or the base URL that you set | Only after you create a LINE channel. The baseline firewall blocks this host unless you open it. |
| Raw HTTP requests | Hosts in scope, and other virtual hosts on the same address (N3) | When a worker uses the wire tools |
| Callback hits | Nobody. The OOB listener only receives. A target needs an inbound path to it. | Only with the OOB listener configured |

## 6. Conditions for the update

The conditions of the two earlier reports stay valid. The High findings H1 to H6 of the full audit stay open, except where section 3 says that a change reduced one. Nobody tried the rule changes and settings below on a live system. Test them against a lab host first, and take a snapshot of the virtual machine before the update. Add these:

1. **Required.** Keep the scope firewall on the network segment, outside the virtual machine (N2, N3, N6). Keep `ARTEX_SANDBOX=required`, which is the default (N11, N12).
2. **Required when systems in scope are fragile.** Before the first task, save traffic capture as off. Or add `RawHTTP` and `RaceHTTP` to the enabled tools of the rule engine and add a deny rule on the tool name. An ask rule works only with Turbo off (N1).
3. **Required when target credentials must not reach the LLM provider.** Save traffic capture and agent traffic binding as off in the panel settings before the first task. A value that was never saved counts as on (N4).
4. **Required.** Do not approve a scope range that overlaps a Docker network of the virtual machine (N2).
5. **Recommended.** Switch Turbo off on each new task and chat. The README is wrong on this point. Turbo is on (N5).
6. **Recommended.** Link a company or add a manual scope row before you create a task, or check the seeded scope row after creation (N6).
7. **Recommended.** After the upgrade, review `task_scope` rows with source `turbo` from older versions, and your customized prompts.
8. **Recommended.** Keep the LLM judge off, keep secrets out of `./skills`, and leave the egress box on target approvals clear (N7 to N9).
9. **Recommended.** Rebuild the panel, runner, worker and egress-proxy images together, as before.

## 7. Coverage and limits

- AI agents did all the reading. No human checked the code or the findings.
- Seven agents read the diffs by scope (reports 28 to 34). Two more answered the open questions (reports 35 and 36). The agents reported that they read the diff of every changed product file in the server, sandbox, intercept, traffic, wire and oob scopes. In the agent, database and web scopes they read some files in part or only searched them. Each raw report lists them in its coverage section.
- The 303 changed Go and JavaScript test files (about 43,500 changed lines) were searched with patterns for network calls, process starts and file writes. No agent read them line by line. Six changed Python test files (350 lines) lie in the scopes of reports 28 and 34, which searched their test files in the same way. Two Go test files carry an executable bit with no visible reason: `agent/wiretools_gate_test.go` and `wire/hardening_test.go`.
- The agents did not read unchanged code again, except where they needed it to judge a change.
- Not read: the source of `goldmark`, the Norma module (so the request body support of WebFetch at the base is open), the go-mitmproxy library (so the last step of N2 and the TLS point of N16 rest on ARTEX code, its comments and its tests), and the Playwright MCP package.
- Regex claims (N10) were tested on copied pattern text in Python, not in the Go matcher.
- Nothing was run. Each claim about run-time behavior comes from reading. Nobody tested the migrations, an upgrade or a downgrade.
- Nobody tested prompt injection by a hostile target against the changed prompts and tools.
- No agent ran a vulnerability scan on the Go, npm, Python or image packages.
- Nobody checked that the published images match this source. Build from source.
- The baseline covers outbound traffic. This review did not look at who can reach the panel. Restrict that yourself.
- This review says nothing about commits after `f72dd7bb`.
- The seven scope agents ran at the same time. The audit skill of this fork asks for at most three. This did not change what they read.

## 8. Review

Five fresh agents reviewed this report after its first version. None of them wrote a scope report. Their raw reports are in `reports/`.

| Step | Report | Model | Result |
|---|---|---|---|
| Adversarial review | `reports/37-adversarial-review.md` | Claude Opus 5.6 | No finding overturned. No malware claim falsified. Eleven corrections. |
| Second adversarial review | `reports/38-adversarial-review-second.md` | Claude Mythos 5.2 | No finding overturned. No malware claim falsified. Eleven corrections, partly the same. |
| Verification of the changed passages | `reports/39-verification-of-changes.md` | Claude Mythos 5.2 | 13 passages. 10 hold, 1 wrong, 2 overstated. |
| Second verification | `reports/40-second-verification.md` | Claude Mythos 5.2 | 7 passages. 6 hold, 1 overstated in one half-sentence. |
| Reader review | `reports/41-reader-review.md` | Claude Sonnet 5.6 | The no-guarantee statement was present but came late. Missing terms and unstated gaps. No new claim about the code. |

What changed because of the adversarial reviews:

- N1 now says that the wire tools also skip the built-in deny rules for DELETE requests, so the gap affects every default installation. The first version named only operator rules.
- The fix for N1 changed. Adding the tool names is not enough. The report now asks for a deny rule on the tool name, or capture off, and says that an ask rule works only with Turbo off.
- N2 no longer says that the last step is from reading only. It cites the code, a code comment and a test of the repository, and says that nobody ran the test or read the proxy library. It adds the loopback case and CONNECT.
- N6 moved from Medium to Low under the baseline, with Medium when no scope firewall enforces the scope. Its floors are listed. The first adversarial reviewer wanted to keep it at Medium. The second applied the tier rule of this report, and the lead followed the second.
- N5 no longer says "all seven creation paths". An agent-created task inherits the setting of its caller.
- N3 gained the TLS server name floor. N7, N9 and N12 gained limits. Five citations were corrected.
- The result paragraph pointed to section 5 for the conditions. It now points to section 6.
- The sentence "no new fixed outbound host" now names the optional LINE host.
- Section 4 gained the startup seeders, the image check in `release.yml`, the Helm, extension and JEPA service changes, and the new runner route.

What changed because of the verification rounds:

- N12 was wrong after the first correction. It said that the browser proxy starts only with the sandbox not required. The opt-in shared browser starts it in every sandbox mode. The row and its action now say so.
- The `release.yml` sentence now names the three images that the workflow runs.
- The sentence on URL and fuzzy-IP block rules in N1 was narrowed twice. Its last form is the text that the second verifier proposed. No further agent checked that one sentence.

Both adversarial reviewers looked for a path by which a Turbo task still gets a private range approved with no covering operator row. They found none. Both spot-checked the places where hostile code could most plausibly hide: the test files, the code that runs in the worker, and the large new packages. They found nothing hostile, by search and partial reading only.

Not attempted by the reviewers: the source of `goldmark`, Norma and go-mitmproxy, the prose of the Indonesian translations, the Dreamer per-task default, and the other hardening commits of section 3 one by one.

What changed because of the reader review:

- The no-guarantee sentence now opens the box at the top. The result paragraph says that the conditions lower known risks and do not remove all risk.
- The terms table gained ten entries. The tier definition now includes damage to a system in scope, because N1 is Required for that reason.
- Section 5 now says that the agent sends what it reads to the LLM provider with capture off too.
- Section 6 now names the open High findings of the full audit, asks for `ARTEX_SANDBOX=required`, and says that nobody tried the proposed settings.
- Section 7 gained six stated gaps.

Rejected points of the reader review:

- To shorten each finding row to three lines and move the evidence below the table. The evidence stays next to its claim, as in the earlier reports of this fork.
- To move this section to the README. The audit skill of this fork asks for a review section in the report.
- To soften every absence sentence. The box, section 7 and the main result now carry the limit. The single rows keep the short form.
