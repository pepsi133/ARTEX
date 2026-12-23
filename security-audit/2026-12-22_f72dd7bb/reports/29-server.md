<!-- Raw report of a read-only audit subagent (claude-opus-5-6). Scope 29-server: upstream update review, 9c5069c6 to upstream/main f72dd7bb. See ../REPORT.md for the cross-checked conclusions. -->

## 1. Verdict

I found no malware in the `server` changes: no backdoor, telemetry, phone-home, hidden remote control, unverified download or persistence. There are risks, mainly a goal-to-scope feature that approves more than its name says, and target traffic recording that is now on by default.

**Merge with conditions:** fix or accept U29-01, and decide on U29-02 before you upgrade.

## 2. Findings

| ID | Severity | Commit | File:line | What the code does | Why it matters, and gain beyond the VM | Confidence |
|---|---|---|---|---|---|---|
| U29-01 | MEDIUM | ab066dec | server/initial_scope.go:122, 191; server/server.go:2303 | Described as "exact-host" scope, but it stores `kind: "subdomain"`. server/sandbox.go:266 sends that kind to `addDom`, and sandbox/policy.go:528 matches it as a suffix. intercept/target_gate.go:623 does the same (`strings.HasSuffix(h, "."+g.Value)`). A goal naming `example.com` therefore approves `*.example.com` for egress and also satisfies the target gate. The row has source `manual` and is approved, so Turbo treats it as operator scope. Commit ab27718c added a real `exact_host` kind one day later, but the seed was not moved to it. | No human sees an approval for this scope. A steered agent can reach every public host under the name. Only the first target in the goal counts, so a documentation link placed first becomes the approved scope. Limits: domain grants do not open private addresses, loopback and metadata are refused, block rules apply, and tasks with a linked company are skipped. | confirmed |
| U29-02 | MEDIUM | c60d8e83 | server/manager.go:422-423, 655 | `defaultTrafficCapture = true` and `defaultAgentTrafficBinding = true`. Both were `false` when unset at the base. | An existing install that never saved these settings starts recording after the upgrade. Recorded traffic can contain target credentials and session tokens. Retention is off when unset (server/traffic_retention.go:25 returns 0), so data is kept without limit. Agents get traffic tools, so excerpts can reach your LLM provider. An explicit saved `false` is respected, and a failed read gives `false`. | confirmed |
| U29-03 | LOW | ff4c3209 | server/assembly.go:193; server/sharedbrowser_guard.go:265 | The new block on browser file paths runs only inside `sharedBrowserTool`, which wraps tools `if shared`. The private headless Playwright MCP is not wrapped. | With `ARTEX_SANDBOX` not `required`, that MCP runs on the panel host. A steered agent can still pass `filename` and write files with the executor's rights. In the compose default (`required`), the private MCP goes to the runner instead. No direct gain beyond the VM. | confirmed for the missing wrapper, plausible for the write |
| U29-04 | LOW | a313d6eb | server/browser_proxy.go:72 | Every per-task browser proxy listener is started with `AllowUnauthenticated: true`. traffic/browser_proxy.go says Playwright clients should leave this false, and the private MCP already uses the authenticated URL. | It binds to 127.0.0.1 on a random port. Without the sandbox, another local process can use task A's listener. Its requests then use task A's scope and are recorded under task A. It gains only task A's already allowed reach. | confirmed |
| U29-05 | LOW | d1421cd1 | server/engine.go:266; agent/path_access.go:261 | A worker can request extra filesystem paths. If the LLM fallback judge is enabled, its `allow` approves the grant without a human (`decided_by='model'`). | The judge is off unless enabled. Grants are capped at 16, cannot include execute, and refuse `/app`, `/data`, `/keys`, `/root`, `/proc`, `/sys` and `/dev`. They apply inside the worker, not on the host. The request reason is agent text, so it can try to persuade the judge. | confirmed |
| U29-06 | LOW | 6ce86fa8 | server/engine_budget.go:317-326 | `if !priced { e.warnUnpricedOnce(...); return 0 }` | A cost cap has no effect for a profile without prices. There is only one log warning per task and profile. Extra LLM spend is possible. Failure to load prices blocks new rounds correctly. | confirmed |
| U29-07 | LOW | 4ae64e6d | server/finding_verification.go:280; db/finding_traffic.go:97 | The receipt check needs a path segment `callback`, `callbacks`, `beacon` or `telemetry`. The project's own OOB path is `/oob/<token>`, which is not in the list. | The fix is partial. A receipt on another path can still support a "verified" finding. This affects report quality, not the host. | confirmed for the list, plausible for exploitation |
| U29-08 | LOW | 95c5cea7 | server/stagnation.go, `pauseTaskForTargetHealth` | Repeated transport failures plus a failed liveness probe pause the task automatically. | A target can stop your task by dropping connections. Bounded route text from the target also enters planner hints. No host gain. | confirmed |
| U29-09 | INFO | bb405ed1 | server/ask_operator.go:75 | In Turbo, `ask_operator` returns fixed text and no longer pauses the intent. | One human checkpoint is gone in the default mode. The reply tells the agent to record the block and not to work around it. It grants nothing. | confirmed |
| U29-10 | INFO | ab27718c | server/intercept.go:422, 494; server/target_egress_grant.go:62 | A target approval can also grant egress if the request sends `allow_egress`. | It needs a human request, takes the host from the stored row, uses `exact_host`, and commits with the decision. Turbo passes no grant callback. | confirmed |
| U29-11 | INFO | bd4c3f9a | server/oob.go, `initOOB` | New unauthenticated callback listener. | Off unless both address and public URL are set. It is not in the compose files. Unknown tokens are ignored, paths are redacted and remote IPs are hashed. | confirmed |
| U29-12 | INFO | fc1d4044 | server/dreamer_background.go:86 | Dreamer passes now also run for `done` tasks. | LLM calls can continue after a task ends. They need the per-task enabled flag and have a daily limit. | confirmed |

**Security fixes**

| ID | Severity | Commit | File:line | Assessment |
|---|---|---|---|---|
| U29-20 | INFO FIX | 56d383ab | db/turbo.go, `turboCoversLocked` | Changes a known base fact. Turbo now promotes agent scope only inside operator-approved scope. This function did not exist at the base. The logic is complete, but U29-01 widens the scope it relies on. |
| U29-21 | INFO FIX | 167a7889 | server/dnslog.go:736 | Adds `fd00:ec2::23/128`. The IPv6 and special IPv4 metadata entries now match `internal/managementnet`. Complete against that list. |
| U29-22 | INFO FIX | 593ea261 | server/execpriv_unix.go:671 | Hard-linked files are left unchanged instead of stopping startup. Complete. A hard link can no longer block startup, and no outside file is re-permissioned. |
| U29-23 | INFO FIX | 5104e78b | server/execpriv_unix.go:694 | Sockets, FIFOs and devices are skipped without being opened. Complete. |
| U29-24 | INFO FIX | 36788740 | server/task_archive_package.go:674 | Packing and extraction share one size and entry budget. Complete. |
| U29-25 | INFO FIX | 4b5b9c3f | server/server.go:3421 | All PATCH fields are checked first, then written in one transaction. Complete. |
| U29-26 | INFO FIX | a313d6eb | server/browser_proxy.go, `browserTaskPinDial` | Browser connections now pass the target gate, pinned DNS, and loopback, metadata and LLM gateway denial. With the sandbox required, task egress also applies. Without it, other private hosts depend on the target gate alone. |
| U29-27 | INFO FIX | not traced | server/finding_workflow.go, `agentFindingTrafficAccess` | Traffic evidence access now needs a task context. Before, a call without one was allowed. Complete. |

**Requested items with no security finding**

- **Chunked upload (7d3b5aa1):**
  - All six routes require login, and I found no path traversal. File names are reduced to a base name and all file access goes through `os.Root`.
  - Symlinks, hard links and denied workspace paths are refused. Staging is `.upload-tmp`, mode 0700, and hidden from the workspace view.
  - Limits: 32 MiB per chunk, 4096 chunks, 256 sessions, 2 GiB staged. Assembly can briefly double disk use.
  - Final files are created with mode 0644, or keep the mode of the file they replace.
- **Frame ancestors (619fa8ab):** the default is still `'self'` plus `SAMEORIGIN`. Only exact `https` origins are accepted, and an invalid value is rejected. When set, `X-Frame-Options` is omitted and the listed sites can frame the console.
- **steer_work (fee84d10):** steering no longer cancels five write-back tools. The message stays queued for the next other tool call.
- **Skill permissions (b01bf28a):** directories 0755, files 0644. No setuid or execute bits are kept.
- **Other items:** I found no security effect in model limits (bfbbfeec), custom tool numbers (bfc15f96), log catch-up (5b31bb06, which still checks the session per line), MCP sync reporting (1f3744f5), or verified scopes (1f3d0d58).
- **Goal seeding from agent text:** `seedInitialOperatorScope` has one caller, the authenticated `POST /api/tasks`. `spawn_task` does not call it. Agent text becomes scope only if you paste it into a goal.

## 3. Changed defaults and new switches

| Setting | Where | Default |
|---|---|---|
| `traffic_capture` | server/manager.go:422 | **on**, was off |
| `agent_traffic_binding` | server/manager.go:423 | **on**, was off |
| Goal scope seeding | server/server.go:2303 | **always on**, no switch found in the code I read |
| Target health pause and stagnation warnings | server/stagnation.go, `startStagnation` | on when the traffic store exists |
| `ARTEX_FRAME_ANCESTORS` | cmd/artex/main.go:229 | empty, self only |
| `ARTEX_OOB_MODE`, `ARTEX_OOB_HTTP_ADDR`, `ARTEX_OOB_PUBLIC_BASE_URL` | oob/oob.go:29-31 | unset, no listener |
| `ARTEX_TASK_BUDGET_COST`, `ARTEX_INTENT_BUDGET_COST` (`_USD` aliases) | agent/budget.go:255, 260 | unset, no cap |
| `request_timeout_seconds` per LLM profile | server/server.go, `configFromProfile` | 0, inherits. -1 disables the timeout |
| Planner and worker prompts | server/orchestration.go, `reseedPromptDefault` | A new default version becomes active once. Customized prompts stay in history but are **replaced as current** |
| Shared browser Chromium flags | server/sharedbrowser.go:340 | background networking, sync and component updates now disabled |

## 4. External network destinations

| Destination | Where | Purpose | Integrity |
|---|---|---|---|
| Task target host | server/target_health_probe.go, `probeTargetLivenessDefault` | HEAD liveness probe before a pause. It checks the target gate, scope and block rules, and uses the global proxy if set | TLS is not verified. Only the status code is used |
| Task target host | server/target_fingerprint.go, `probeHeadThenGet` | Existing probe, now reads more of the body | not applicable |
| Browser targets | server/browser_proxy.go, `browserTaskPinDial` | Browser traffic through the recording proxy | Pinned addresses |
| Configured LLM endpoints | server/server.go, `prepareProfileProvider` | Existing destination with reworked caching. The URL guard is kept | TLS as before |

I found no new fixed third-party destination and no download in this scope. The only new listeners are the loopback browser proxy and the opt-in OOB listener.

## 5. Coverage

- **Denominator:** 128 changed files (41 added, 87 modified), from `git diff --name-only 9c5069c6 f72dd7bb -- server | wc -l`.
- **Diffs read in full:** all 55 product files.
- **Searched only:** all 73 `_test.go` files. I did not read them line by line. The files not opened individually are these 73.
- **Also read outside the scope, in part:** `db`, `sandbox`, `intercept`, `landlock`, `agent/path_access.go`, `traffic/browser_proxy.go` and `oob`.

| Absence claim | Search | Positive control |
|---|---|---|
| No new command execution, HTTP client or fixed URL in product code | Added lines matching `exec.Command`, `http.Client`, `net.Listen`, `net.Dial`, `https?://`, `base64`, `telemetry`. The only dialer hit was the health probe | `exec.Command`, `http.Client{` and `net.Listen` give 14 hits in the whole `server` tree |
| No new unauthenticated route | Added lines matching `s.handle(mux`, `HandleFunc(`, `perm.Public`. Ten new product routes, all `perm.Authenticated`. Bare `HandleFunc` calls are in tests only | 320 `s.handle(mux` lines in server/server.go |
| No text aimed at an AI reviewer | Added lines matching `ignore previous`, `AI reviewer`, `claude`, `auditor` and similar: 0 hits | `untrusted` hits the OOB tool text |
| No hidden Unicode direction or zero-width characters | Byte search over the diff: 0 hits | No control was run, so treat this as weaker |
| No hostile test code | Added test lines matching `exec.Command`, `net.Dial`, `os.WriteFile`, `os.RemoveAll`, `base64`, `http.Get`, `init()`. Hits were file writes and dialers. I did not trace each path to a temp directory | The same search returned 19 hits |

## 6. Not determined

1. **Is suffix matching in U29-01 intended?** The function comments say "exact hostname", but tests expect kind `subdomain`. The maintainers can settle this. Changing the kind also needs `exact_host` support in `taskScopeAllowedForTurbo`, which currently refuses it.
2. **Does your install have a saved `traffic_capture` value?** Check the settings table before the upgrade.
3. **Can the private Playwright MCP write outside its own directory (U29-03)?** This depends on the pinned Playwright version and its file access rules. Reading that package would settle it.
4. **Do database migrations change other defaults?** They are outside `server`, so the reviewer of `db` should confirm.
