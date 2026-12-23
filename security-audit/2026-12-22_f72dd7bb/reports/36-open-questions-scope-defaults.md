<!-- Raw report of a read-only audit subagent (claude-opus-5-6). Scope 36-open-questions-scope-defaults: open questions, 9c5069c6 to upstream/main f72dd7bb. See ../REPORT.md for the cross-checked conclusions. -->

Paths are repository-relative at f72dd7bb. No text addressed to an auditing agent turned up in the files I read.

## 1. Answers

| ID | Short answer | Status | Decisive evidence | Severity and gain beyond the machine |
|---|---|---|---|---|
| Q1 | A hostname in the goal becomes approved scope of kind `subdomain`, source `manual`. It is enforced as a suffix, so `example.com` also opens `*.example.com`. Only `POST /api/tasks` reaches it. There is no off switch. | CONFIRMED (one sub-point UNDETERMINED) | `db/initial_scope.go:103` `scoped.addScopeInternal(taskID, kind, insertVal, reason, "manual", true, false)` and `intercept/target_gate.go:623` `strings.HasSuffix(h, "."+g.Value)` | LOW. An attacker who controls a name below the goal host gets it in egress without a scope click, up to what the segment firewall allows. |
| Q2 | Turbo is effectively ON for all seven paths, except a `spawn_task` child of a caller with Turbo off. Nothing changed since the base. README and the web form note are wrong. | CONFIRMED | `server/server.go:2281` `Turbo: req.Turbo == nil \|\| *req.Turbo` | MEDIUM as an operator trap, not a regression. Ordinary asks are accepted without a human by default. |
| Q3 | Turbo promotes only entries inside approved `manual` scope. A private range that no operator row covers is no longer promoted. Turbo still pins the target, but a pin alone opens no sandbox egress. | CONFIRMED | `db/turbo.go:764` `if !grantsCoverScope(grants, r.kind, r.companyID, r.domain, r.netStr, r.value)` | INFO, a real fix. Residual: rows promoted by an older version keep their egress. |
| Q4 | Capture starts after an upgrade if no value was saved. A saved false is kept. Storage is plaintext with no expiry, and workers can read it raw. | CONFIRMED | `server/manager.go:422` `defaultTrafficCapture = true` | MEDIUM. The LLM provider can receive target credentials and session cookies from raw records. |
| Q5 | The judge is off by default. Turbo cannot approve a path request. I found nothing valuable that a grant newly opens in the default Docker worker. A grant lasts for the task. | CONFIRMED for the code, PLAUSIBLE for custom images | `intercept/intercept.go:803` `Enabled: vals[settingJudgeEnabled] == "true" \|\| vals[settingJudgeEnabled] == "1"` | INFO. No gain found beyond the worker container. |
| Q6 | The new pattern gains some cases and loses others, including `-qq`, `-Uq`, `$X` and more than 12 operands. | CONFIRMED by regex test in Python | `db/artifact_loader.go:113` ends in `-[UVIqvh])`, one letter only | LOW. Target-supplied setup code can run in the worker without the ask. |
| Q7 | Dreamer can insert an open intent into a done task. The engine does not run it while the task is done. A later revival runs it, and an agent can cause that revival. The switch is off by default. | CONFIRMED | `server/engine.go:1686` `if isTerminalStatus(e.m.TaskStatus(t.ID))` | LOW. Injected target text could leave a delayed intent, still bound by task scope. |
| Q8 | The skills mount is read-only. The runner refuses overlap with the task, audit, data and key directories, by a lexical check. | CONFIRMED | `sandbox/docker.go:1049` `return src + ":" + WorkerSkillsDir + ":ro"` | LOW. Under the SELinux overlay, other containers on the host lose one barrier to the skills directory. |

## 2. Details

### Q1. Goal scope seeding (ab066dec, adjusted by 19f0cf2a)

**(a) Suffix grant.**
- `server/initial_scope.go:122` and `:191` set kind `subdomain`.
- `server/sandbox.go:266` groups `subdomain` with `root_domain` and calls `addDom`. `domainAllowed` in `sandbox/policy.go` then walks parent labels.
- `db/task_scope_egress.go:135` maps it to kind `domain` for the target gate.
- An `exact_host` kind exists in the same release and would have given the "exact-host" behaviour that the comments claim. The seeding code does not use it.

**(b) Input forms.**

| Goal text | Result |
|---|---|
| IP literal | One `/32` or `/128` row |
| Private address (10/8, 172.16/12, 192.168/16) | Accepted. The check uses `IsNeverAllowedPrefix`, whose list does not contain these ranges |
| Loopback, link-local, metadata | Refused |
| CIDR or wildcard | Nothing is seeded if it is the earliest target |
| URL with port | Host only. The port does not limit scope |
| Several hosts | Only the earliest in the text |

The earliest-host rule has a trap. "Follow https://docs.vendor.example, then test 10.0.0.5" seeds the vendor host. A seeded name that resolves to a private address is still refused unless a CIDR row covers it (`sandbox/policy.go:801`).

**(c) Skipped when:**
- a company is linked
- an approved manual row already exists
- no usable target is found, or the earliest one is disallowed
- the host is the LLM gateway host
- a hard-deny range or a block rule matches

**(d) Callers.** There is one: `server/server.go:2303`, inside `createTask`.
- `spawn_task` calls `CreateTaskWithOptions` directly (`server/orchestration.go:380`) and does not seed.
- Automation triggers and finding retests create conversations, not tasks.
- The chat bridge has no task creation call.
- `POST /api/tasks` needs an operator session token. `cmd/artex-mcp-server/main.go:310` posts to it with `ARTEX_TOKEN`, so an external agent using that MCP server can create a task and have its own goal text seeded as operator scope. That binary existed at the base. The seeding is new.
- I found no code that hands such a token to an internal agent. An operator-registered MCP server or custom tool could hold one (UNDETERMINED).

**(e) Anchor.** Yes. `db/turbo.go:349` selects rows with `approved_by_operator AND source='manual'`, which the seeded row satisfies.

**(f) Switch.** None. Linking a company avoids it, and so does a goal without a parseable host. Turbo off does not prevent it.

### Q2. Effective Turbo default when the caller gives no value

| Path | Default | Evidence |
|---|---|---|
| Web task form | on | `create-task-sheet.reducer.ts:123` `turbo: true`, sent explicitly at `tasks/page.tsx:3282` |
| `POST /api/tasks` | on | `server/server.go:2281` |
| `spawn_task` | caller's live value, on if the caller has none | `server/orchestration.go:358` `turbo := true`, then `turbo = scope.Turbo()` |
| Chat in web UI | on | `web/src/lib/api.ts:1508` sends no turbo field |
| Conversation API | on | `server/conversations.go:121` |
| Automation trigger | on | `server/conversations.go:904`, then `db/conversation.go:101` passes `true` |
| Finding retest | on | `db/finding_retests.go:127` omits the column, `db/schema.sql:1058` has `DEFAULT true` |

- The base has the same code or the same column default on every path.
- `db/schema.sql:588` (`DEFAULT false` for tasks) does not decide the result, because task creation passes a value.
- `README.md:314` and the form note at `tasks/page.tsx:3718` both say "off by default". Both are false.
- CHANGELOG line 43 is right and line 163 is outdated.

### Q3. Turbo promotion (56d383ab)

**At the base**, a Turbo task promoted any requested entry that was not hard-denied and not matched by a block rule. That included private ranges.

**At the head**, promotion also needs coverage by an approved `manual` row:
- a domain or a parent of it
- a range fully inside an approved range
- the same company, or the identical icp, keyword or app entry
- frozen company entries that still match an operator-approved company rule

The check runs at all promotion points: `db/task_scope.go:216`, `db/task_scope.go:427`, `db/turbo.go:684` and `db/turbo.go:764`. Rows with source `turbo` never act as anchors.

**Pins.** `ResolveTargetRequestTurbo` still pins any non-human-only target the gate asks about, unless a block rule refuses it.
- The sandbox policy is built from `task_scope`, frozen company egress and task allow rules (`server/sandbox.go:252` onward). It does not read pins, so a scope row or allow rule is also needed.
- RawHTTP and RaceHTTP run in the panel and call the same policy first (`agent/wiretools.go:377`).
- With `ARTEX_SANDBOX=off` this proxy boundary does not exist.

**Residual.** `TaskEgressGrants` accepts any approved row whatever its source, and I found no migration that revokes older ones. Review `task_scope` rows with source `turbo` after the upgrade.

**Related change.** ab27718c lets a human target approval also write egress scope. It needs `allow_egress` in the operator's request (`server/intercept.go:437`), uses `exact_host`, and Turbo passes no grant function.

### Q4. Traffic capture (c60d8e83)

**(a) Default.** `readBoolSetting` returns the default only when the key is absent, returns a stored false as false, and returns false on a read error. I found no migration that stores the old default. At the base the call was `pg.GetBool(settingTrafficCapture, false)`.

**(b) Storage.**
- Full request and response headers and bodies are stored. `Authorization` and `Cookie` are not removed. The recorder strips only `Proxy-Authorization`.
- Location is `_index/index.sqlite` (0600 in a 0700 directory) and `_blobs` (0600 in 0700) under the traffic directory. The top directory and `_ca` are created 0755. The CA key is restricted separately.
- Blobs restored from an archive are written 0644 (`traffic/archive.go:248`), but the 0700 `_blobs` root protects them.
- Retention default is 0, which means keep forever (`server/traffic_retention.go:25`).

**(c) Readers.**
- The traffic tools are seeded to `worker` (`server/assembly.go:373`). An operator can bind more agents.
- The reporter reads bound evidence through `get_finding_traffic`.
- The planner receives passive signals, which are redacted.
- `traffic_get` and `traffic_blob` return raw text with no redaction (`traffic/traffic.go:3299`), so target secrets can enter an LLM prompt.
- This commit also added task ownership checks on these tools, which is an improvement.

**(d) Wire tools.** Yes. `withWireTools` adds RawHTTP and RaceHTTP to workers only when a recorder is attached, and `liveWireRuntime.Recorder` returns nil when capture is off. These tools are new since the base (168fa124). The default change therefore also turns them on.

### Q5. path_access (d1421cd1)

**(a) Approval.**
- The setting is `llm_judge_enabled`. It is unset by default, which reads as false. Requests then wait for an operator.
- A fallback verdict never approves (`agent/path_access.go:261`).
- `TurboCovers` reads only `intercept_pending`. Path requests are in `task_path_scope`, and its only deciders are `human` and `model`.
- If the operator turns the judge on, an LLM can approve a grant without a human.

**(b) Worker mounts on Docker.**

| Path | Content | Mode |
|---|---|---|
| `/workspace` | This task only | rw |
| `/app/skills` | Panel skills | ro |
| `/mnt/extra` | Operator extra binds | ro |
| `/etc/artex-capture` | CA certificate, no key | ro |
| `/tmp`, `/home/exec`, pycache | tmpfs | rw |

- `/workspace`, `/app/skills`, `/etc` and `/mnt/extra` are already in the base Landlock policy, so a grant adds nothing for reading them.
- I found no Docker socket, no other task's workspace and no CA key in the mounts.
- The worker's proxy URLs carry no credentials. The capture token is in the separate proxy container's environment.
- Grants under `/app`, `/data`, `/keys`, `/root`, `/proc`, `/sys` and `/dev` are refused (`landlock/worker_policy.go:100`).
- A write grant does not beat the read-only root filesystem.
- On Kubernetes, `automountServiceAccountToken` is false.

**(c) Lifetime.** The grant persists. Every later non-interactive command loads all approved rows (`agent/sandbox.go:230`), up to 16. It ends when an operator deletes the row. Interactive shells and retests do not get it.

### Q6. Install ask rule (4134e5f6)

| Command | Old | New |
|---|---|---|
| `pip install ./pkg` | ask | ask |
| `pip install -qq ./pkg` | ask | **lost** |
| `pip install -Uq ./pkg` | ask | **lost** |
| `pip install $X ./pkg` | ask | **lost** |
| `pip install a b c d e f g h i j k l m ./pkg` | ask | **lost** |
| `pip install requests~=2.0` | ask | lost, intended |
| `pip install --index-url http://t/ x` | ask | ask |
| `pip3 install -e git+http://t/x` | ask | ask |

- **Also lost in my extra tests:** `-vv git+http://t/x`, `-vvv ~/pkg`, `--unknown-flag ./pkg` and `"$X" ./pkg`. Exactly 12 operands still ask.
- **Gained:** `pip install /tmp/pkg` and `pip install -r r.txt`.
- **Never matched by either:** `pip install http://t/x.tgz`.
- **Controls:** `ls` and `pip install requests` do not match, `npm ci` matches both.

Two facts limit the impact. The default worker image purges `python3-pip` after its build step, and a default Turbo task accepts an ordinary ask anyway. The migration rewrites only a row that still has the old seed text.

RE2 differences: neither pattern uses lookaround or backreferences, so the match result should be the same. Python `\s` and `\b` are Unicode-aware and Python `$` also matches before a final newline. I compiled with DOTALL, and no test had a newline. I tested the JSON form of the command, not the engine's second, shell-decoded form.

### Q7. Dreamer on completed tasks (fc1d4044)

- `PublishDreamerPass` now accepts status `done`, and `insertDreamerWritebacks` writes an intent in state `open`.
- The worker loop skips terminal tasks before it claims. At startup the server runs only non-terminal tasks. The insert does not call admission.
- `ClaimIntentToken` checks the intent state and schedule, not the task status or the `dreamer` origin. After revival the intent is ordinary work.
- Revival paths are operator requests, plus `reviveTaskFromAgent` (`server/orchestration.go:180`), which orchestration tools use for a done task. An Auto agent run can therefore reopen the task without a human, and the waiting Dreamer intent then runs.
- Dreamer default: `enabled BOOLEAN NOT NULL DEFAULT false` (`db/migrations/0034_dreamer_background.sql:3`). A missing row also reads as false.
- At the base, Dreamer could already add runnable intents to running tasks.

### Q8. Skills mount (a57d631c)

- The refused roots are the task root, its parent, the audit root, its parent, and the key root. System directories are refused for host binds. Volume subpaths are refused.
- `pathOverlaps` covers both "is inside" and "contains".
- Limits: a symlinked source is not resolved, and a root that the runner cannot resolve is left out of the list. On refusal the worker keeps the image's skills.
- The compose runner mount is also `:ro`.
- SELinux change, only in the optional overlay: `:Z` gives a private category, so only the panel container can use the files. `:z` gives a shared label, so any container domain on the host can read `./skills`, and can write it where mount mode and file permissions allow. A modified skill would then reach the panel's agents and the workers. `./data` and `./keys` stay `:Z`.

## 3. Coverage

**Read in full:** `server/initial_scope.go`, `db/initial_scope.go`, `db/task_scope_egress.go`, `db/task_path_scope.go`, `agent/path_access.go`, `landlock/worker_policy.go`, `landlock/access_request.go`, `server/target_egress_grant.go`, `server/finding_retest_sandbox.go`.

**Read in the relevant parts:** `db/turbo.go` (nearly all), `db/target_pins.go`, `db/task_scope.go`, `sandbox/policy.go`, `sandbox/docker.go`, `intercept/target_gate.go`, `intercept/intercept.go`, `server/server.go`, `server/goals.go`, `server/engine.go`, `server/sandbox.go`, `server/orchestration.go`, `server/conversations.go`, `server/assembly.go`, `traffic/traffic.go`, `agent/wiretools.go`, `Dockerfile.worker`.

**Diffs read:** the Go code of fc1d4044, 4134e5f6 and a57d631c, most of c60d8e83, and the panel wiring of d1421cd1.

| Absence claim | Positive control |
|---|---|
| Only one seeding caller | The same search found the definition, the caller and the tests |
| No other task creation path | The search found both known callers, HTTP and `spawn_task` |
| No task creation in the chat bridge | The same pattern matched `CreateTask` in the bridge test file |
| No stored capture default | The search over migrations and schema matched other traffic objects |
| No skills mount and no wire tools at the base | `git show` and `ls-tree` on the base returned other expected entries |

## 4. Not determined

- **Internal agent with an operator token (Q1d).** Settle by listing the registered MCP servers and custom tools in the deployed database, and checking them for a panel token.
- **Go engine result for Q6.** Settle by running the shipped rule through the Go matcher, including the shell-decoded form.
- **Extra bindings of the traffic tools (Q4c).** I read the seed, not every later binding backfill. Settle by reading the `tools` table of the installation.
- **Custom worker images (Q5b).** Files baked outside the refused roots could become readable through a grant. Settle by listing that image's file system.
- **Turbo rows after an operator deletes the covering grant (Q3).** I did not trace whether promoted child rows are removed. Settle by reading the full delete path in `db/task_scope.go`.
