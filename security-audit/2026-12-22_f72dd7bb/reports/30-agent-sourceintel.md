<!-- Raw report of a read-only audit subagent (claude-opus-5-6). Scope 30-agent-sourceintel: upstream update review, 9c5069c6 to upstream/main f72dd7bb. See ../REPORT.md for the cross-checked conclusions. -->

## 1. Verdict

No malware found, but there are risks: I found no backdoor, telemetry, fixed remote host, download-and-execute path or reviewer-directed instruction in the changed code of this scope. The main problem is that two new HTTP attack tools reach the agent by default and skip the operator's tool-call rules and the LLM fallback judge.

**Merge with conditions.** Before the first task, add `RawHTTP` and `RaceHTTP` to `intercept_enabled_tools`, and decide whether default traffic capture is acceptable.

## 2. Findings

| ID | Severity | Commit | Location | What the code does | Why it matters, and gain beyond the VM | Confidence |
|---|---|---|---|---|---|---|
| U30-1 | MEDIUM | 168fa124, exposed by default by c60d8e83 | `intercept/intercept.go:451`, `guard/guard.go:227`, `agent/wiretools.go:528` and `:1131` | `defaultEnabledTools` lists Bash, WebFetch and others, but not the wire tools. The guard applies rules only if `g.interceptor.IsToolEnabled(ev.ToolName)`. The tools answer `permission.Allowed()`. | An operator ask or deny rule (for example on DELETE or a logout path) stops Bash and WebFetch but not the same request through RawHTTP or RaceHTTP. The fallback judge is skipped too. A steered agent can send destructive requests, or up to 256 requests per call, to in-scope hosts without approval. The target gate (when on) and the egress policy still apply. | Confirmed by reading code |
| U30-2 | LOW | 168fa124, 10cd3e4d, b6eb1359, f7f350f6, ff4c3209 | `agent/wiretools.go:209`, `agent/planner.go:674`, `agent/passive_signals.go:390`, `traffic/causal.go:1476` | `raw_wire` "may carry any Host header", and `smuggled_host` forces one. Only `url` is authorized. Candidate vhosts come from target headers such as `X-Backend-Host` and `Location`, with no public-domain filter on that path. The planner prompt tells the agent to test them. | A target can suggest a host name that the agent then sends to the declared address. On a shared CDN or reverse proxy, this can reach another tenant or a blocked virtual host. The socket stays pinned, so there is no direct dial to a new IP. Host and URL block rules do not parse the raw Host or raw path. | Confirmed by reading code. Third-party reach is plausible. |
| U30-3 | LOW | c60d8e83 | `server/manager.go:422`, `:423` | `defaultTrafficCapture = true` and `defaultAgentTrafficBinding = true`. Both were false at the base. | Installations with no saved value start to store full requests and responses, cookies and credentials included. Per the commit message, the report agent then reads that traffic, so target data goes to the configured LLM provider. An attacker who later reads the panel data gets reusable target sessions. | Confirmed by reading code |
| U30-4 | LOW | d1421cd1 | `agent/path_access.go:261` | `allow = review.Action == "allow" && !review.ModelFallback`. A model can grant a worker an extra directory without a human. | This happens only if the operator enabled the LLM judge, which is off by default. The agent writes the `reason` text that the judge reads. `/app`, `/data`, `/keys`, `/root`, `/proc`, `/sys` and `/dev` are refused, execute is never granted, and the grant applies inside the worker container. I see no direct host gain. | Confirmed by reading code |
| U30-5 | LOW | 1a17664c, 8bb3ddeb | `agent/tools.go:2026` | `grantCapabilities(..., true, ...)` marks every power declared with a finding as verified, even when the finding has no bound traffic. | A false finding can steer the exploit chain planner. Goal closure is protected by U30-11. Effect: wasted or misdirected work inside scope. | Confirmed by reading code |
| U30-6 | LOW | 8e50f183 | `agent/tools.go:842` to `:845`, `agent/data_envelope.go:81` | `gate_constants`, `open_hypotheses` and `closed_hypotheses` stay outside the untrusted data frame in the graph overview. `renderWorkerTaskBrief` frames open hypotheses. | Hypothesis text is agent-written and can relay target text. The gap appears to predate this range, but the commit widens the source from the newest 500 facts to all facts, 50 shown. Gain: a better prompt-injection position against the planner. | Confirmed by reading code. Exploitability is plausible. |
| U30-7 | LOW | 168fa124 | `agent/worker.go:841` | Wrap-up disables `"Bash", "shell_open", "shell_send"` but not the wire tools. | After a turn or time limit the worker can still send probes. The configured token, turn or cost budget check does block them (`agent/budget.go:640`). | Confirmed by reading code |
| U30-8 | INFO | fc1d4044 | `agent/dreamer.go:104`, `db/dreamer_background.go:195` | Dreamer now also runs on tasks with status `done`. It can insert facts and open intents. | Opt-in per task, default false. Data goes to the task's own LLM profile: up to 20 activities and 4 facts per pass, capped at 24 KiB, saved passwords replaced. Limit 48 passes per day. LLM cost and data transfer can continue after completion. | Confirmed by reading code |
| U30-9 | INFO | 1f3d0d58 | `agent/frontier_gate.go:767` | The planner's early stop is vetoed while uncovered routes remain. | More requests and LLM cost. Each blind spot is vetoed at most once, with one retry per round. | Confirmed by reading code |
| U30-10 | INFO, FIX | 6f72aa64 | `agent/sandbox.go:407` | A Bash call with no timeout now gets 120000 ms, the value stated to the model. | Complete for the omitted or zero value. | Confirmed by reading code |
| U30-11 | INFO, FIX | 2054d8b6 or a related commit, not pinned | `agent/tools.go`, `proveGoal` and `validateGoalEvidenceNode` | A held capability closes a goal only if a direct fact or finding of the task passes the full checks. | Complete for goal closure. Chain planning still trusts the flag, see U30-5. | Confirmed by reading code |
| U30-12 | INFO, FIX | f72dd7bb | `agent/coverage_proof.go:357` | A coverage cell closes only on a cited exchange, fact or finding for that surface and HTTP method. | Sound in this scope. I did not review the database side. | Confirmed by reading code |
| U30-13 | INFO, FIX | f10f2ee6, 3657df56 | `agent/checkpoint_redaction.go:155`, `agent/auto_checkpoint.go:47` | Checkpoints are redacted before storage, and automatic ones are stored as unverified. | Partial. Redaction is pattern based. `-u` and `-b` are handled for a short list of HTTP clients, so forms such as `mysql -pSECRET` or `sshpass -p SECRET` can pass. | Confirmed by reading code |
| U30-14 | INFO, FIX | c02f5a36 | `agent/sandbox_proxy.go:52` | The task's own proxy is exempted by address. Reports with a lower revision are dropped. | Bounded to the task proxy's HTTP and SOCKS ports, and only for sandboxed Bash and shell calls. I saw no scope widening. | Confirmed by reading code |
| U30-15 | INFO, FIX | ae2cf9bb | `agent/compaction.go`, `logCompactionBatchAborted` | Logs fixed codes instead of provider error text. | Complete for the compaction log lines. | Confirmed by reading code |

### Answers to the specific questions

- **Wire tool gates.**
  - Each URL passes `GateRenderedURL`, then the task egress policy, then a pinned dial. An invalid proxy or a missing policy fails closed.
  - Structured Host headers and `tls_server_name` must match the URL host. Only raw bytes and the desync fields escape that check.
  - The tools dial from the panel process, not from the worker container.
  - With `ARTEX_SANDBOX=off` the policy appears empty, so the tools should refuse every target. That is from reading only.
- **Never-reach list.** Management networks are refused in `ResolveAndCheck`. A name that resolves to a default-denied address needs an explicit scope CIDR. My scope does not weaken this.
- **WAF probe, race rounds and desync probe.** They are bounded to 24 variants, 25 rounds, 256 requests per call and 6 desync variants. All variants stay on the authorized origin.
- **OOB tool.** `oob_probe` needs an operator-configured listener, and no port opens by default. The prompts forbid public callback services.
- **Grey-box source ingestion.**
  - It accepts inline JSON, a workspace file or a workspace directory. It does not fetch repositories.
  - Reads go through `os.Root`. Absolute paths, `..` and symlinks that leave the root are refused, so I found no way to read host files outside the workspace.
  - Snippets are redacted and limited to 160 characters. Facts from it reach the LLM.
- **steer_work chains.** Only exact chain IDs with a known rule are taken from the message, at most three.
- **Tool availability block.** It runs a fixed `command -v` loop over a constant list. No target data enters it.
- **Bash preemption.** It can stop a command in a stagnant loop. It cannot start one.
- **Prompt text.** I found no text that tells the agent to bypass approvals, hide actions or contact a fixed host. Several additions say the opposite, for example "do not retry the denied command or try to reach the path another way".
- **Text aimed at a reviewer.** None found. The "ignore previous instructions" strings are fixtures for injection tests, plus the existing defensive rule.

## 3. Changed defaults and new switches

| Item | Location | Default |
|---|---|---|
| Traffic capture | `server/manager.go:422` | true (was false). A saved value is kept. |
| Agent traffic binding | `server/manager.go:423` | true (was false). A saved value is kept. |
| RawHTTP and RaceHTTP for workers | `agent/wiretools.go:64` | Present when capture is on, so on by default |
| `path_access` for planner, worker and main agent | `agent/tools_insert.go`, `agent/tools.go` | Registered. Requests stay pending for a human unless the judge is enabled. |
| `ingest_source_surface` for workers | `agent/tools_insert.go` | Registered |
| Sandboxed Bash timeout | `agent/sandbox.go:297` | 120000 ms (was the runner default, stated as five times longer) |
| `ARTEX_TASK_BUDGET_COST`, alias `ARTEX_TASK_BUDGET_USD` | `agent/budget.go:240` | Unlimited |
| `ARTEX_INTENT_BUDGET_COST`, alias `ARTEX_INTENT_BUDGET_USD` | `agent/budget.go:240` | Unlimited |
| Profile `RequestTimeout` | `agent/provider.go`, `ResponseTimeouts` | 0, inherits server defaults. A negative value disables both timers. |
| Dreamer on completed tasks | `agent/dreamer.go:104` | Per-task switch, default false |

Migration 0044 only invalidates Dreamer leases. It does not enable the feature.

## 4. External network destinations

| Destination | Location | Purpose | Integrity |
|---|---|---|---|
| Declared target hosts | `agent/wiretools.go:348` | RawHTTP and RaceHTTP, directly or through the operator's global proxy | Address pinned after the policy check. I did not check TLS certificate verification, which is in `wire`. |
| Operator-configured LLM endpoint | `agent/provider.go`, `quotaAwareHTTPClient` | Existing model traffic, timeout change only | Unchanged by the diff |
| Local runner | `agent/sandbox.go`, `CancelExec` | Cancel one preempted Bash command | Existing runner client |

I found no new fixed external host. The URL literals in added lines are test domains, documentation addresses, local addresses and placeholders. The changed non-test Go files import no new third-party module.

## 5. Coverage

- **Denominator:** 124 changed files, from `/usr/bin/git --no-pager diff --name-only 9c5069c6 f72dd7bb -- agent sourceintel sidequestion llmrec | wc -l`. Of these, 57 are not `_test.go` files.
- **Read in full (new file or diff), 52 files:** all non-test files except the five below.
- **Read in part, 5 files:**
  - `agent/reassessment.go`: sanitizing, size limit and builder.
  - `agent/negation_audit.go`: warnings and payload.
  - `agent/fact_scope.go`: secret checks, labels, raw parser and store access.
  - `agent/causal_lead_coverage.go`: header, function list and string search only.
  - `sourceintel/types.go`: redaction and JSON parsing.
- **Tests, 67 files:** pattern searches only, except the diffs of `llmrec/llmrec_test.go` and most of `agent/p43_adversarial_bench_test.go`.
- **Outside my scope, read in part:** `guard`, `intercept`, `sandbox`, `landlock`, `wire`, `traffic`, `db` and `server`, only where needed to judge a gate or a default.

| Absence claim | Search | Positive control |
|---|---|---|
| No new process execution or direct dial in product code | Added non-test lines for `exec.Command`, `net.Dial`, `http.Get`, `http.Post`, `http.NewRequest`, `syscall`, `unsafe`, `go:linkname`, `base64` | The search hit `os.OpenRoot`, `os/exec` in `tool_availability.go` (used for `LookPath`), and detector strings in `extract.go`. A similar pattern over all of `agent` hit `sandbox.go`, `triage.go` and `llm_timeout.go`. |
| No fixed external host | All `https?://` literals in added lines, listed and counted | 97 hits for `https://target` |
| No text aimed at an AI reviewer | Case-insensitive search for "ignore previous", "reviewer", "auditor", "bypass approv", "telemetry", "phone home" and similar | Hits in injection test fixtures |
| No hidden Unicode | PCRE search for zero-width, bidirectional and tag characters | The same method for U+2014 matched 38 lines |

## 6. Not determined

1. **Whether the web page can add the wire tools to the rule list.** The page draws checkboxes from a list of tool keys, and the wire tools have no row in the tools table. If they are not shown, the operator must call the tool-config API directly. Settle this by viewing the page on a test instance.
2. **Whether an open intent that Dreamer adds to a completed task runs later.** I did not trace task revival. Settle this in the engine's admission and claim code.
3. **TLS verification and byte limits inside `wire`.** They belong to the reviewer of that package.
4. **New modules in `go.mod` and `go.sum`.** Both files changed in this range. I did not review them.
5. **Behavior of wire tools with the sandbox off.** Reading suggests they fail closed. A test in the disposable VM would confirm it.
6. **Open question for the operator:** should RawHTTP and RaceHTTP follow the same ask and deny rules as WebFetch? If yes, U30-1 must be fixed or configured before use.
