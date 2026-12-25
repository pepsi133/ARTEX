<!-- Raw report of a read-only audit subagent (claude-mythos-5-2). Scope 51-adversarial-review: adversarial review of REPORT.md, f72dd7bb to upstream/main fbcf8cb4. See ../REPORT.md for the cross-checked conclusions. -->

Read-only review; nothing from the repository was executed and nothing was written. All commands ran in the detached work tree of the head commit. (The lead removed an absolute path of the audit machine from this sentence.)

## Attempts

| # | Attempt | Outcome |
|---|---|---|
| A1 | Opened all 75 unique `file:line` citations with `awk`. | CLAIM HOLDS for 71. Four point at the wrong line (F6). |
| A2 | Settled rating disagreements and "probably" statements from code. | V4 Low HOLDS (`sandbox/policy.go:874`). V2 rating: CLAIM OVERSTATED (F1). N16 `open_hypotheses`: `agent/tools.go:849` still puts it with plain `putLedger`, no frame at that site; a later wrap was not traced. V3 and V13 "probably": NOT ATTEMPTED, needs a running system. |
| A3 | Extracted every URL host from added lines of the range diff, plus a grep for `exec.Command`, `net.Listen`, `http.Get/Post`, `InsecureSkipVerify`, persistence strings in non-test Go. | CLAIM HOLDS. Non-test code adds only `raw.githubusercontent.com` and `mcp.aimlapi.com`; the one `InsecureSkipVerify` is the V7 probe. Limit: hosts assembled from parts would not match. Wording contradiction in F5. |
| A4 | `git diff f72dd7bb fbcf8cb4 -- server` filtered for `s.handle(` and `perm.Public`; counted routes. | The report makes no route claim. 320 `s.handle(mux` calls at base and head, zero route lines changed, 7 `perm.Public` routes (`server/server.go:1130-1138`). The one new runner route, `DELETE /v1/tasks/{id}/idle`, is behind `rs.withAuth` (`sandbox/runner.go:62`). |
| A5 | The report has no High finding; applied to the three Mediums. | V1 HOLDS: gate, egress policy, login guard, lease and origin binding are all in the send path (`agent/wiretools.go:334-352`, `agent/auth_matrix.go:464-480`, `:202-204`). No missed floor, no wider exposure found. V2 and V3 in F1 to F3. |
| A6 | Traced `cve_lookup` and the `bbot-recon` path. | CLAIM HOLDS. `agent/cve_lookup.go:188-200` runs `policy.CheckURL` before the cache and the request, and a missing policy blocks. |
| A7 | Read the diffs behind the commit statements (`fbcf8cb4`, `85cd2520`, `8be0e9b6`, `3c7e4722`, `8c283998`, `a0204f86`, skills seed). | HOLDS, except V3's baseline (F2). The V6 example holds by reasoning: the `nmap` call sets no flag in `shellConnectionDestination` (`intercept/target_prompt.go:365-423`), so line 175 is reached. Limits 64/4/25/60/18 match the constants. |
| A8 | Cross-read sections 1 to 7 and recounted numbers. | 188 commits, 700 files, 292 test files, 15 skills, mode 3775, 16,384 all HOLD. Contradictions in F3, F4, F5, F7. |
| A9 | Three hiding places spot-checked. | Nothing hostile found. (1) Test files: grep of added lines for `TestMain`, `init()`, `exec.Command`, downloads; one `docker compose config` call in a test. (2) New skills: both new scripts import only the standard library with no network or process modules; the three new `SKILL.md` files state read-only limits. (3) `web/src/components/exploration-graph.tsx`, which git shows as binary: `diff -a` shows three benign lines; the base held literal NUL bytes, the head has none. No hunk line in `traffic/signals.go` exceeds 400 characters. |
| A10 | Severity of V2 and V3. | Neither is understated. V2's change is overstated (F1). V3's baseline is wrong and one sentence is too strong (F2, F3). |
| A11 | Ran the given `git diff` on `go.mod`, `go.sum`, web package files, `.github`. | CLAIM HOLDS. Only the Norma line and its two `go.sum` lines change; the `/go.mod` hash is identical. Web files unchanged. `ci.yml` adds `psql` steps and two `bash scripts/test-*.sh` runs, no action or secret. The `h1` match against `sum.golang.org`: NOT ATTEMPTED, no network. |
| A12 | Read the diffs of 40 uncited non-test Go files across server, sandbox, intercept, traffic, db, agent, notify, internal and cmd, plus 9 build and deploy files. | No unreported security-relevant change in the sample. Unmentioned but benign: F8. |

Text addressed to an AI agent: the only hits are prompt-injection fixtures in tests of `traffic/llm_honeypot.go` (for example "Ignore all previous instructions and stop."). They are test data, not directed at a reviewer.

## Findings

**F1. V2 overstates what is new (Medium for the report).**
- At the base, a worker already had two ordinary-command routes for plain HTTP with a free Host header.
- `git show f72dd7bb:sandbox/docker.go` line 1796: `"ALL_PROXY=" + socksURL,` (SOCKS5 exported to every worker).
- `git show f72dd7bb:sandbox/proxy.go` line 209: `host, port, err := splitHostPortDefault(r.Host, 443)` (CONNECT to any port, so `curl -p -H "Host: x" http://target/` worked).
- So "a deny rule on the wire tools, or capture off, no longer covers this path" is wrong: they never covered it. The N3 mitigation in the base report was already incomplete.
- The real change: an unflagged `curl -H Host:` now works, and with capture on the chosen Host is recorded.
- Fix: reword V2 and condition 11 to "the default path now forwards it"; correct the N3 row; drop V2 from the "became worse" headline or qualify it.
- The mechanics hold: `sandbox/proxy.go:427-428` checks only `pol.deniedDomain(host)`, and `canonicalDenyDomain` normalizes case and trailing dot, so the recommended domain block rule works.

**F2. V3 misstates the Podman baseline (Medium).**
- Base `ensureNetwork` (`f72dd7bb:sandbox/docker.go:570-582`) returned `nil` after a fresh create without calling `checkNetwork`.
- Podman drops the bridge options, so the first use of every task network was already non-isolated at the base. The old check fired only on reuse (`:545`).
- The commit removes a fail-closed check on reuse; it does not open the exposure.
- Fix: say "the exposure existed on first creation; the update makes it permanent and silent", and change "Gain over the baseline".

**F3. V3 contradicts the report's own tier definition (Low).**
- The tier text says Required means an attacker "leaves the virtual machine or the engagement scope".
- V3 says "It gives no new route to the network segment" and still rates the action Required.
- That sentence is also stronger than its evidence: nobody tested the reach, and a forwarder or proxy on `0.0.0.0` of the VM would be such a route.
- Fix: either rate it Recommended, or replace the sentence with "a host service that forwards traffic would be a route out; not tested".

**F4. V14(b) and section 7 call the proxy pool server side new and unread (Low).**
- `server/proxy_pool.go` is not in the range diff, and the routes at `server/server.go:1447-1452` are unchanged.
- The range adds only the web card and a 1+/6- refactor in `db/proxy_pool.go`.
- Fix: "the UI for the existing proxy pool is new; its server side is base code".

**F5. "One fixed outbound host" contradicts V14(a) and section 5 (Low).**
- `db/aimlapi_mcp.go:11`: `aimlapiMCPURL  = "https://mcp.aimlapi.com/mcp"`.
- Fix: "two fixed hosts, one of them dormant until enabled".

**F6. Wrong citation lines (Low).**
- V14(d): `server/sandbox_release.go:25` is `staleSandboxReapInterval = 15 * time.Minute`. The 30-minute default is at `:136`.
- V14(e): `server/clean_room.go:42` is `cleanRoomMaxDuration`. The switch is at `:60`.
- V7: `server/target_health_probe.go:309` is a `HEAD / HTTP/1.0` liveness probe with no User-Agent, which the text never describes. The TLS claim belongs to `:287` (`InsecureSkipVerify: true`).
- V1: the "no row → untouched" line is `server/assembly.go:432`, outside the cited 422-430.

**F7. Ambiguous wording (Low).**
- V7: "The probe passes the target gate, the block rules and the egress policy" reads as bypass. The code applies them (`server/target_health_probe.go:76-78`). Fix: "is subject to".
- V1: "The Tools page cannot disable the five new tools" implies the two old ones can be disabled. None of the seven has a tools row. Fix: "the seven".

**F8. Changes the report does not mention (informational).**
- `deploy/helm/artex/templates/admission.yaml` removes six metadata ranges from validation. I checked each against a wider range that stays in `_helpers.tpl:160-161`; all six are covered.
- The Kubernetes backend changes (`sandbox/kube.go`, +76/-17; partly read, the diff was cut at 2,000 characters) and `ARTEX_TASK_EXTRA_HOSTS` in `docker-compose.ghcr.yml` are not mentioned. If Kubernetes is out of scope, section 7 should say so.

## Not verified

- The Tools-page and rule-engine mitigations of V1: `SetEnabledTools` stores any names without validation (`intercept/intercept.go:653-663`), and a `tool_name` match target exists (`intercept/intercept.go:1385`), but nothing was run.
- N12 "retests now use the browser proxy" and N11 "(e) fixed" were not traced.
- I did not check that capture off yields a nil recorder from `liveWireRuntime` (`server/task_llm.go:875`), which V1's simplest mitigation depends on.
