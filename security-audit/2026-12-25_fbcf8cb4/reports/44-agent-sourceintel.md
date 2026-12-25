<!-- Raw report of a read-only audit subagent (claude-opus-5-6). Scope 44-agent-sourceintel: update review, f72dd7bb to upstream/main fbcf8cb4. See ../REPORT.md for the cross-checked conclusions. -->

# Scope 44-agent-sourceintel, `f72dd7bb..fbcf8cb4`

## 1. Verdict

No malware found, but there are risks. The main one is that finding N1 got worse: five new request-sending tools run outside the ask/deny rules and the judge, and the model itself sets the flag that permits state-changing requests.

## 2. Findings

| ID | Severity | File:line | What the code does | Why it matters | Confidence |
|---|---|---|---|---|---|
| F1 | MEDIUM | `agent/wiretools.go:73-74`, `agent/auth_matrix.go:148`, `agent/probe_tools.go:89`, `intercept/intercept.go:490` | Adds `AuthMatrix`, `verify_sqli`, `verify_timing`, `batch_probe` and `probe_body_contract` to every run with traffic capture on. The permission hook is `return permission.Allowed()`. None of the names is in `defaultEnabledTools`. | See "F1 detail". | Confirmed by reading code |
| F2 | LOW | `agent/cve_lookup.go:33` | `cveLookupBaseURL = "https://raw.githubusercontent.com/cisagov/vulnrichment/develop"`. New tool for planner and worker, sent from the panel process. | See "F2 detail". | Destination: confirmed. Default binding: plausible |
| F3 | LOW | `agent/capability_chain.go:17, 40-41, 85-90` | `maxCapabilityPathHops = 8` (was 4). New steps `reach_scoped_service` and `access_scoped_service` lead the planner to try a found credential on other services "declared in the task scope". | "Once per service" and "stop at the first sign of a lockout" are prompt text only. The network policy enforces scope. A wide scope CIDR gives more lateral movement and more risk of account lockout. | Confirmed |
| F4 | INFO | `agent/wiretools.go:62`, `agent/auth_matrix.go:37` | Prompt rules steer agents from Bash loops to the wire and probe tools (`b4d68861`, `ea151840`, `40936f8f`). | Bash is checked by the rules and these tools are not. This makes F1 more frequent. | Confirmed |
| F5 | INFO | `agent/wiretools.go:366, 498` | An absolute-form raw request is recorded under the connected host, not under the host named in the request line. | The traffic log can show a wrong destination. The raw request head is still stored. | Confirmed |
| F6 | INFO | `go.mod:101` | The `replace` target moves from `github.com/BaaRai/Norma` v0.4.14 to v0.4.15 (`c5534eb7`). | The agent loop, Bash tool and hooks run on this module. Its source is outside the tree and was not read. | Version change confirmed, content not determined |
| F7 | INFO | `agent/dreamer.go:100`, `agent/host_budget.go:381` | `dreamerMaxAttempts = 3` completions per pass (was 1). Hosts that refuse the client go into cooldown. | More model cost when Dreamer is on. A target can delay the tests against itself. | Confirmed |

**F1 detail**
- **Skipped checks:** `guard/guard.go:227` evaluates rules only when `IsToolEnabled` is true for the tool name. User ask/deny rules, the built-in DELETE rules and the judge therefore do not see these calls.
- **Model-set flag:** `allow_mutations` is a normal input field (`agent/auth_matrix.go:57`, `agent/probe_tools.go:52`). The model can set it without a human.
- **Volume:**
  - `batch_probe` sends up to 25 values per call, and DELETE is possible.
  - `probe_body_contract` sends up to 60 requests per call and refuses DELETE.
  - `AuthMatrix` sends at most 4 mutations per call.
- **Attacker gain beyond the machine:** a hostile target that steers an agent by prompt injection can cause unapproved state changes on in-scope systems. I found no path from these tools to hosts outside the scope, or to the panel host.
- **Controls that work:**
  - Each request passes the target gate and the sandbox egress policy (`validateWireRequests`, `agent/wiretools.go:334`).
  - `AuthMatrix` sends recorded credentials only to their own origin.
  - The tools follow no redirects and refuse logout routes.
- **Rule limits:** `AuthMatrix` input holds only exchange IDs, with no URL or method. Only a rule on the tool name can match it.

**F2 detail**
- **Leak:** GitHub sees the operator's IP address and the CVE IDs of interest, which hint at the target software. The request carries no target host or asset data.
- **Integrity:** TLS is verified and redirects are not followed. The branch is mutable and there is no checksum. The answer is data for the model, framed as untrusted, and is never executed.
- **Scope side effect:** in required sandbox mode, the lookup works only if `raw.githubusercontent.com` is in scope. If the operator adds that host, workers can also fetch any other content from it.
- **Without sandbox and gate:** the request goes out without a question.

No text that addresses an auditor or reviewer was found. The injection strings in test files are fixtures for the framing code.

## Status of base findings

| Base finding | Status | Evidence |
|---|---|---|
| N1 wire tools outside the rules | **Worse** | `RawHTTP` and `RaceHTTP` are still absent from `intercept/intercept.go:490`. Five more tools join them (`ea151840`, `40936f8f`, `ffa8a89a`). |
| N2 egress to host and Docker networks | **Partly reduced** | `8be0e9b6`: `sandbox/policy.go:652` refuses metadata addresses for panel tools. `sandbox/policy.go:736` (`needsScopeCIDR`) refuses names that resolve to the ARTEX host unless a scope CIDR covers them. A scope CIDR that overlaps a Docker network still opens it. In `traffic/capture.go:422`, `admit` refuses a bad capture marker, but I saw no refusal for a client with no marker. |
| N3 Host and `raw_wire` freedom | **Left** | `RawHTTP` `raw_wire` still goes out unchanged. The new tools do not widen it: `traffic/access_replay.go:235` refuses a foreign Host header and method-override headers. |
| N4 capture on, raw traffic readable | **Left** | `server/manager.go:505-506`: `defaultTrafficCapture = true`, `defaultAgentTrafficBinding = true`. Workers keep `traffic_get` and `traffic_blob`. `AuthMatrix` hides credentials in its own output. |
| N5 Turbo default on | **Left** | `server/server.go:2293, 2408`: `req.Turbo == nil \|\| *req.Turbo`. |
| N8 path access | **Left** | `agent/path_access.go` is not in the changed files. |
| N14, N15 cost and target-driven delay | **Slightly changed** | See F7. The planner now has a run budget (`04fc27cd`, `d9e5ea58`), which helps. |
| N16 target text that shapes the plan | **Partly improved** | `fdd4b1a2` stops handing over capabilities from rejected findings. `f89da043` frames lease summaries. `open_hypotheses` (`agent/tools.go:849`) is not in the framed field list at `agent/data_envelope.go:105`, so it appears to stay outside the frame. |
| N6, N7, N9–N13 | No code in this scope | – |

**Section 6 conditions**
- Condition 2 must change. The tool-name list must now hold `RawHTTP`, `RaceHTTP`, `AuthMatrix`, `verify_sqli`, `verify_timing`, `batch_probe` and `probe_body_contract`, each with an ask or deny rule on the tool name.
- `PUT /api/intercept/tool-config` replaces the whole list, so the request must also contain the existing names.
- The alternative still works: capture off removes all seven tools.
- Conditions 1, 3, 4 and 5 stay as they are.

## Commits that change a security boundary

**Weaker operator control or new reach**
- `ea151840`: `AuthMatrix`, replay of recorded requests under several identities.
- `40936f8f`: `verify_sqli`, `verify_timing`, `batch_probe`.
- `ffa8a89a` (label fix in `e3af7784`): `probe_body_contract`.
- `b4d68861`: steers Bash loops to `RawHTTP` and `RaceHTTP`.
- `94552d4b`, `adf8a8fb`: `cve_lookup`, new outbound host.
- `aad7e64a`: route variant sweeps and a background source measurement. It also touches `agent/capability_chain.go`.
- `e16723c0`: `ARTEX_BUDGET_CACHE_FACTOR`. A lower value loosens the token budget.
- `c5534eb7`: Norma dependency.

**Stronger control**
- `8be0e9b6`: host, metadata and credential gaps in the proxies.
- `c3f4b554`: hook that holds the planner to its role. It allows 3 probes per round (`agent/planner_role.go:17`) and no file writes.
- `b750e3f2`: login reservation, so that client accounts do not lock.
- `68bb4260`, `0aa8e972`: wider secret redaction (`sourceintel/types.go:298`), also used for notifications.
- `f89da043`, `de1c334b`: framed and cleaned untrusted text.
- `fc9d8feb`, `fdd4b1a2`, `5f504c42`: stricter proof gates.
- `9fcfc19e`: clean-room retest with a tool allowlist (`server/clean_room.go`). The five new tools are not in it.
- `04fc27cd`, `d9e5ea58`: planner run budget that respects a stored pause.
- `4d807de0`: parse bounds for bbot output.

**Neutral, but near a boundary**
- `9b6ab874`, `8615a612`, `c74069a3`, `f5595d67`: worker `Grep` runs in the panel process. It uses `os.Root` confinement, skips links and has work budgets. I found no escape.
- `c177567a`: approval decisions wake the planner.
- `299b21ed`: resume without repeated mutations.
- `3c7e4722`, `ffca91cc`, `9657aabb`: backoff, and stop on hosts that ban the client.
- `bfd91f13`: keep-alive for wire requests.
- `bde6ff25`: the planner ends on proof.
- `a721b641`: the LLM record keeps non-UTF-8 bodies.

## New defaults

| Default | Effect |
|---|---|
| Five new request tools on when capture is on | Weakens operator control (F1). I found no separate switch for them. |
| `cve_lookup` in the planner and worker tool sets | New outbound host (F2). |
| Capability path of 8 hops | Longer attack chains (F3). |
| Dreamer: up to 3 attempts | More cost, only when Dreamer is on. |
| `ARTEX_BUDGET_CACHE_FACTOR` = 1.0, `ARTEX_LLM_REQUEST_TIMEOUT` unset | Same behavior as before. |

## 3. External network destinations

| File:line | Destination and purpose | Integrity |
|---|---|---|
| `agent/cve_lookup.go:33` | `raw.githubusercontent.com/cisagov/vulnrichment/develop`, one CVE JSON record per call | TLS verified, CVE ID compared with the request, 1 MiB limit. No checksum or signature, mutable branch. |
| `agent/auth_matrix.go:480`, `agent/probe_tools.go`, `agent/probe_contract.go` | Configured targets only | Target gate and egress policy on each request |

`enrich`, `llmrec`, `sidequestion`, `knowledge` and `sourceintel` add no new destination.

## 4. Coverage

**Denominator:** 161 changed files, 87 non-test and 74 `_test.go`. Count command: `git diff --numstat f72dd7bb fbcf8cb4 -- agent sourceintel sidequestion llmrec knowledge enrich`. 48 of the 188 commits touch these paths.

- **Diffs read in full:** all 87 non-test files. New files were therefore read in full. For older files, I read the changed parts and the surrounding code where it was security relevant.
- **Only searched:** all 74 test files, on added lines. I read the hits for process starts, file writes, encoded data, credentials and AI-directed text. For the 255 network hits, I reviewed the host names, not each line.
- **Not opened:** none in scope.
- **Read in part outside the scope:** `intercept`, `guard`, `sandbox/policy.go`, `traffic`, `wire`, `internal/managementnet`, `server`.

**Absence claims**

| Claim | Search on added lines | Positive control |
|---|---|---|
| No process start in non-test code | `exec\.Command\|syscall\.Exec\|StartProcess\|os/exec`: 0 hits | The network search on the same data finds the `cve_lookup` client |
| No file write in non-test code | `os\.(WriteFile\|Create\|Remove\|Rename\|Chmod\|...)`: only `os.ReadFile(caCert)` | That `ReadFile` hit |
| Only one new fixed external URL | `https?://` plus a host name: 2 hits, the CVE URL and the placeholder `host.invalid` | The CVE URL hit |
| No hidden characters or long encoded blobs in non-test code | Bidi, tag and zero-width characters, and base64 runs of 100 or more characters: 0 hits in 8,724 lines | Synthetic strings with a bidi character and a 120-character run both match |
| No process start in test files | `"os/exec"\|"syscall"\|"unsafe"\|exec\.Command`: 0 hits in 12,344 lines | The credential search on the same data finds dummy values |
| No real credentials in test files | Key prefixes, `password=` and similar: only dummy values | Those dummy values |

Test file writes are fixtures. Network hosts in tests are loopback, documentation addresses or test names. No file in scope changed its executable bit. `agent/wiretools_gate_test.go` has mode 100755, and it had that mode before this range.

## 5. Not determined

1. **Norma v0.4.15 content (F6).** A diff of the module source between v0.4.14 and v0.4.15 settles it.
2. **Whether `cve_lookup` is bound by default on an upgraded database.** The catalog is built from the planner and worker tool sets (`agent/toolcatalog.go:52-53`), so a fresh database probably has it. A look at the tool page of a running instance settles it.
3. **Recording proxy without a marker (N2).** I read `admit` as a diff and did not test it. A request from a second container on the sandbox network, without proxy credentials, settles it.
4. **`open_hypotheses` outside the data frame (N16).** I read the field list, but not every branch of the function that builds the prompt. One recorded planner prompt settles it.
5. **Runtime behavior.** All results come from static reading. I executed nothing from the repository and changed no file.
