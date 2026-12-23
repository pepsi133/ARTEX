<!-- Raw report of a read-only audit subagent (claude-mythos-5-2). Scope 39-verification-of-changes: verification of the passages changed after the adversarial reviews, 9c5069c6 to upstream/main f72dd7bb. See ../REPORT.md for the cross-checked conclusions. -->

Verified read-only against head `f72dd7bb`. Nothing from the repository was executed. Of the 13 passages, P10 is wrong, P13 (a) is overstated, P1 (b) is slightly imprecise, and the rest hold.

## Verdicts

| Passage | Verdict | Decisive line or corrected text |
|---|---|---|
| P1 (a) | HOLDS | `db/db.go:717-750` seeds four rules with action `deny` (curl/wget DELETE, Python DELETE, JS method DELETE, bulk-clear paths). `db/db.go:756` inserts them with `VALUES ($1, true, ...`. `intercept/intercept.go:451-460` lists neither wire tool, and `guard/guard.go:227` sets `rules := ... IsToolEnabled(ev.ToolName)`. |
| P1 (b) | OVERSTATED (minor) | See details. The gate-off return and the egress exclusion are as cited. "Only the `url` field" is too narrow. |
| P1 (c) | HOLDS | `agent/wiretools.go:686` calls `intercept.CheckStatefulTool(ctx, "RawHTTP", input, "", "")`. It returns nil when the guard is off or absent (`intercept/stateful_guard.go:2402-2408`). |
| P1 (d) | HOLDS | `intercept/intercept.go:1123`: `if m.toolName == "Bash" {`. |
| P1 (e) | HOLDS | The method rule is `jsDeleteMethodPattern` (`db/db.go:555`). In a Python copy it does not match a `raw_wire` DELETE and does match `"method":"DELETE"`. See details. |
| P1 (f) | HOLDS | A deny blocks at `guard/guard.go:278-281` with no pending request. `intercept/intercept.go:1558`: "Turbo never denies and never creates a rule". An ask that outranks a deny rule is `HumanOnly` (`intercept/intercept.go:1187`). |
| P1 (g) | HOLDS | The match target is named `tool_name`. See details. |
| P2 (a) | HOLDS | `traffic/capture.go:362`: `route := &upstreamRoute{}`, then `return true, nil` at line 375 when no pin, marker or task attribution applies. |
| P2 (b) | HOLDS | `traffic/traffic.go:481-484`: a route with no leg returns `t.upstream.Load()`, which is the global proxy or nil (direct). |
| P2 (c) | HOLDS | `traffic/pace.go:84-85`: "go-mitmproxy (v1.9.2) dials that connection for the host of the first plain-HTTP request". |
| P2 (d) | HOLDS | `traffic/pace_test.go:171`: `plain := proxyClient(t, tr, proxyURL)` has no userinfo. Line 184 fetches through it and `get` fails the test on any status but 200. |
| P2 (e) | HOLDS | `admit` has no method check (`traffic/capture.go:353-375`). `traffic/pace.go:45` returns early for CONNECT, so no later hook applies. |
| P2 (f) | HOLDS | The empty route has no `taskID`. `traffic/capture.go:422` stores an attribution only when a task id or call token exists. |
| P2 (g) | HOLDS | `agent/sandbox.go:529` passes `nil` as the last argument of `NewEgressPolicy`, so `Never` is empty. `sandbox/policy.go:606` refuses only `managementnet` (`100.64.0.0/10` and its embedded forms). A literal IP inside a scope CIDR passes (`sandbox/policy.go:762`, `972`). |
| P2 (h) | HOLDS | At `9c5069c6`, `agent/webfetch.go:40-42` used `SandboxEgressPolicy`, built at `agent/sandbox.go:308` with the same `nil`. `inNever` was identical at `sandbox/policy.go:579-587`. |
| P3 | HOLDS | `wire/rawhttp.go:380`: `if !strings.EqualFold(strings.TrimSuffix(serverName, "."), strings.TrimSuffix(ti.host, "."))`. The default is `ServerName: ti.host` (`wire/rawhttp.go:429`). `wire/race.go:500` applies the same check. |
| P4 | HOLDS | `server/settings_bool.go:26-29`: `if !ok { return def, nil }`, then `return v == "true" \|\| v == "1", nil`. `server/manager.go:421-422` sets both defaults to `true`. |
| P5 | HOLDS | `server/server.go:2281`: `Turbo: req.Turbo == nil \|\| *req.Turbo`. `server/conversations.go:121` has the same form. `server/orchestration.go:358-361`: `turbo := true`, replaced by `scope.Turbo()` when the caller has a scope. `db/finding_retests.go:127` inserts no `turbo` column, so `db/schema.sql:1058` (`DEFAULT true`) applies. Triggers use `CreateConversationGated` (`server/conversations.go:904`), which passes `true` (`db/conversation.go:101`). |
| P6 | HOLDS | `server/initial_scope.go:234` refuses the LLM gateway host. Line 195: `if best == nil \|\| best.disallowed`. `db/initial_scope.go:95` calls `taskScopeAllowedForTurbo`. Kind `"subdomain"` is at lines 122 and 191. Suffix match is at `intercept/target_gate.go:623` and `server/sandbox.go:266-268`. One nuance is in the details. |
| P7 | HOLDS | `allow_egress` is read only in `server/intercept.go:421` and `494`, on routes registered with `perm.Authenticated` (`server/server.go:1367-1368`). Turbo passes a nil grant (`intercept/intercept.go:1570`). The chat bridge calls `Decide`, also nil (`server/chatbridge_approvals.go:174`, `intercept/intercept.go:1539`). `sandbox/policy.go:874`: `p.ResolveAndCheck(ctx, host)` takes no port. `server/target_egress_grant.go:58-60` and `db/task_scope.go:382-406` have no never-list check. |
| P8 | HOLDS | `docker-compose.yml:188`: `- ./skills:/app/skills:ro`. `sandbox/docker.go:1049`: `return src + ":" + WorkerSkillsDir + ":ro"`. `docker-compose.ghcr.yml:15`: "this file does not mount a host skills/ directory". |
| P9 | HOLDS | `server/sharedbrowser_guard.go:324-327` and `329` hold the list. `files`, `saveas` and `storagestate` are absent after normalization. `server/assembly.go:193-195` wraps only when `shared` is true. |
| P10 | WRONG | See details. The shared browser starts the same proxy with no sandbox-mode check. |
| P11 (a) | HOLDS | `CallbackReceipt` is at `db/finding_traffic.go:113-116`. The words are at line 104: `"callback", "callbacks", "beacon", "telemetry"`. |
| P11 (b) | HOLDS | `report/report.go:280` passes `f.Q.Report` through `reportBody` and `detailedReportShaped`. They only fix UTF-8, cap the size, close an open fence and reindent headings (`report/quality.go:178-238`). |
| P11 (c) | HOLDS | `server/orchestration.go:930-934`: when the current prompt differs from the built-in, `ResetPromptToDefault` runs. It appends a version and sets `current_prompt_id` (`db/config.go:890-913`). It runs once per flag. |
| P12 | HOLDS | `db/turbo.go:764`: `if !grantsCoverScope(grants, ...) { continue }`. Grants come from line 349 (`approved_by_operator AND source='manual'`) and lines 353-360 (company egress joined to approved `company_scope`). The sandbox scope reads `task_scope`, company egress and task allow rules, never pins (`server/sandbox.go:252-324`). `server/intercept.go:472` says the same. |
| P13 (a) | OVERSTATED | See details. Three of the images are run, twice each. |
| P13 (b) | HOLDS | Migrations 0042 to 0049 touch no `intercept_rules` or `settings` row. `db/db.go:393` calls the seeder, and `db/artifact_loader.go:214` runs `UPDATE intercept_rules SET pattern=$1 WHERE name=$2 AND pattern=$3`. |
| P13 (c) | HOLDS | `sandbox/runner.go:59`: `rs.mux.HandleFunc("POST /v1/tasks/{id}/exec/{exec_id}/cancel", rs.withAuth(rs.handleCancelExec))`. `withAuth` compares the bearer token in constant time (lines 68-82). The route is absent at `9c5069c6`. |
| P13 (d) | HOLDS | `git ls-tree f72dd7bb` gives mode `100755` for both files. Both are absent at `9c5069c6`. |

## Details

### P1 (b) OVERSTATED (minor)

- **What holds.** `server/sandbox.go:237-241` drops `exact_url`, `fuzzy_url` and `fuzzy_ip` from the egress deny list. `intercept/target_rendered.go:35-36` returns at once with the gate off. An origin-form path in `raw_wire` is not a URL, so no URL rule can match it.
- **What is too narrow.** With the gate on, the pre-tool hook also runs `CheckTargets` on the whole input (`guard/guard.go:286`). The wire tools fall into the default branch, `out.scanStrings(input)` (`intercept/target_extract.go:121-122`), which reads every JSON string. The URL rules then match every URL found (`intercept/target_gate.go:315`).
- **Corrected sentence.** "URL and fuzzy-IP block rules apply only with the target gate on. They then match the `url` field (`intercept/target_rendered.go:38`) and any absolute URL written elsewhere in the input (`intercept/target_extract.go:121-122`, `intercept/target_gate.go:315`), but not an origin-form path inside `raw_wire`."

### P1 (e) regex test

I copied the four DELETE and path patterns from `db/db.go:522`, `539`, `555` and `747` into Python `re`.

| Input | Result |
|---|---|
| `raw_wire` with `DELETE /api/users/1 HTTP/1.1` | no rule matches |
| `{"url":...,"method":"DELETE"}` | the JS method rule matches |
| `raw_wire` or `url` with path `/api/wipe` | the bulk-clear path rule matches |
| `{"method":"GET"}` (negative control) | no rule matches |
| `curl -X DELETE` in a Bash command (positive control) | the curl rule matches |

The patterns use only syntax that Go RE2 and Python `re` share, including the scoped flag `(?-i:...)`. I did not run the Go matcher.

Consequence for the fix text: once both names are in the enabled list, the built-in rules already deny a structured `method: DELETE` and a bulk-clear path. Only a `raw_wire` DELETE on an ordinary path stays unmatched, so the `tool_name` rule is still needed.

### P1 (g) the fix works as written

- The match target exists under that exact name: `case "tool_name":` at `intercept/intercept.go:1346`.
- The API accepts it: `case "tool_name", "tool_input":` at `server/intercept.go:858`.
- Match types `string` and `regex` are allowed on it. Only `argv` is refused there (`server/intercept.go:865`).
- A `string` rule is a substring test: `strings.Contains(subject, r.Pattern)` (`intercept/intercept.go:1378`). Patterns `RawHTTP` and `RaceHTTP` therefore match, as does one regex `^(RawHTTP|RaceHTTP)$`.
- Once the names are saved, `IsToolEnabled` is true and the hook calls `g.interceptor.Match(ev.ToolName, ev.Input)` (`guard/guard.go:266`). A deny then blocks at lines 278-281.
- The PUT replaces the list (`server/intercept.go:773`, `intercept/intercept.go:542-545`), as the report says.
- Rules are evaluated by priority and the first match decides (`intercept/intercept.go:1172-1190`). A higher-priority allow rule that also matches would win, so the deny rule needs a high priority.

### P6 nuance

`db/initial_scope.go:95` applies the never list only to an IP goal (`db/turbo.go:258`, `IsNeverAllowedPrefix`). For a host name it checks block rules on the name only (`db/turbo.go:242`), because no addresses are passed in. A name that resolves to a never-list address is still seeded. The egress policy decides on the address later.

### P10 WRONG

- `server/assembly.go:139` gates only the private headless path: `if !shared && !agent.SandboxRequired() && isSharedBrowserMCP(m) &&`.
- The same factory is given to the shared browser at `server/server.go:346`: `TaskProxy: s.browserProxyForTask,`.
- The shared browser calls it at `server/sharedbrowser.go:438`: `tp, err := b.cfg.TaskProxy(taskID)`.
- `browserProxyForTask` has no sandbox-mode check (`server/browser_proxy.go:57-73`). It needs only traffic capture on and a task id.
- There are two callers of `EnsureTask`:
  - Agent runs, at `server/sharedbrowser_guard.go:436`. With `ARTEX_SANDBOX=required` this path is allowed when the target gate is on or a proxy is configured (`server/assembly.go:123`, `554-569`).
  - `POST /api/browser/start` with a `task_id`, at `server/sharedbrowser_api.go:79`. It has no sandbox check.
- The shared browser uses the bare URL, `tp.URL()` (`server/sharedbrowser.go:445`), so this path does rely on the unauthenticated admission.
- With the sandbox required, the proxy's dial still applies the task egress policy (`server/browser_proxy.go:115-122`).

Corrected sentence: "On the private headless browser path the proxy starts only when `ARTEX_SANDBOX` is not `required` (`server/assembly.go:139`). The opt-in shared browser starts the same proxy in every sandbox mode (`server/server.go:346`, `server/sharedbrowser.go:438`). With `required`, that happens for an agent run when the target gate is on or a browser proxy is configured (`server/assembly.go:123`), and for `POST /api/browser/start` with a task id (`server/sharedbrowser_api.go:79`)."

The action "no action with `ARTEX_SANDBOX=required`" is then correct only while the shared browser stays off.

### P13 (a) OVERSTATED

- The only `docker run` in the workflow is at `.github/workflows/release.yml:232`.
- It sits in a loop over two platforms (line 229: `for spec in linux/amd64:3e00 linux/arm64:b700`).
- The step runs only on a tag push and only when `matrix.verify_bin != ''` (line 224).
- The matrix sets `verify_bin` for runner, worker and egress-proxy, and leaves it empty for jepa (lines 168-171).
- The main panel image is built in a separate `docker` job (from line 245) that has no such step.

Corrected sentence: "On a tag push, `release.yml` runs the published runner, worker and egress-proxy images once per platform (amd64 and arm64) with `docker run --rm --platform` to check the binary architecture (`.github/workflows/release.yml:223-239`). The jepa image and the main panel image are not run."

## Other notes

- I found no text in the files I read that addresses an AI agent, a reviewer or an auditor.
- No open question remains for these passages.
