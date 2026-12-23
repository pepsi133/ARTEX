<!-- Raw report of a read-only audit subagent (claude-mythos-5-2). Scope 38-adversarial-review-second: second adversarial review of REPORT.md, 9c5069c6 to upstream/main f72dd7bb. See ../REPORT.md for the cross-checked conclusions. -->

# Adversarial review of `security-audit/2026-12-22_f72dd7bb/REPORT.md`

No finding is overturned and no malware claim was falsified. The report needs eleven corrections: two wrong sentences in the operator instructions, three overstated claims, one severity mismatch, and five citations that do not show their claim. Everything is from static reading with `git diff`, `rg`, `awk` and `grep`. Nothing from the repository was executed.

| # | Attempt | Outcome |
|---|---|---|
| A1 | Opened every line citation in N1 to N16 and the three in section 3 | CLAIM HOLDS for the findings. Five citations do not show their claim (F11). The 23 hardening commits in section 3 other than `56d383ab` were NOT ATTEMPTED one by one. |
| A2 | Traced the last step of N2 | CLAIM HOLDS, and further than the report says (F5). |
| A3 | Absence claims | CLAIM HOLDS for hosts, downloads, Dockerfiles, install scripts and npm. CLAIM OVERSTATED for migrations (F9). |
| A4 | Authentication claims | CLAIM HOLDS, with a wording fix (F10). |
| A5 | Medium findings | N1 to N4 stay Medium. N6 is Low by the report's own tier rule (F7). N5 is overstated (F6). None is High under the baseline. |
| A6 | "Off by default" claims | CLAIM HOLDS for judge, OOB, frame ancestors, shared browser, Turbo on path requests and agent-created tasks. The Dreamer per-task default and the absence of a default LINE channel were NOT ATTEMPTED. N12 is not reachable under the baseline (F8). |
| A7 | Commit statements, N10 regex, `56d383ab` | CLAIM HOLDS. |
| A8 | Contradictions and numbers | Two wrong sentences (F1, F2). Numbers check out. |
| A9 | Three hiding places | Spot-checked clean, by search and partial reading only. |

## Findings

**F1. Wrong cross-reference in the result paragraph (A8).** Section 1 says "under the conditions of section 5". Section 5 is "Data that leaves the network". The conditions are in section 6.
Fix: "You can take the update under the conditions of section 6."

**F2. N2 tells the operator that N1 removes the tool (A8).** N2 says "N1 and capture off also remove the tool." The N1 measure only adds names to the rule engine. Only a missing recorder removes the tools, `agent/wiretools.go:65`: `if WireRecorderFrom(ctx) == nil {`.
Fix: "Switching capture off removes both tools. The N1 measure does not remove them."

**F3. N1 overstates "block rules still apply" (A5).** URL and fuzzy-IP block rules never reach the egress policy, `server/sandbox.go:237-238`: `case "exact_url", "fuzzy_url", "fuzzy_ip":` with the comment "URL and fuzzy-IP rules remain enforced by the target gate". With the gate off the wire tool check returns at once, `intercept/target_rendered.go:35-36`: `if !on {`. Global rules do not switch the gate on, `db/tasks.go:320`: `hasScope := len(opts.CompanyIDs) > 0 || len(opts.InterceptRules) > 0`. With the gate on, only `url` is matched (`agent/wiretools.go:330`), and `raw_wire` carries its own request line.
Fix: "Domain, IP and CIDR block rules still apply. URL and fuzzy-IP block rules apply only with the target gate on, and then only to the `url` field, not to the path inside `raw_wire`."

**F4. The N1 measure alone has no effect on argv rules (A5).** Argv rules parse Bash only, `intercept/intercept.go:1123`: `if m.toolName == "Bash" {`. After enabling the two names, only text and regex rules see wire calls, and they match the raw JSON input. The judge is off by default. N3 says to add an ask rule. N1 and section 6 item 2 do not.
Fix for N1 and section 6 item 2: "Add both names to the enabled tools and add an ask rule with match target `tool_name` for `RawHTTP` and `RaceHTTP`. Existing argv rules never match these tools."

**F5. N2 last step holds as far as the repository allows (A2).**
- The proxy accepts a client with no credentials, `traffic/pace.go:21`: "The recording proxy takes no credentials".
- `traffic/capture.go:362` starts with `route := &upstreamRoute{}` and line 375 returns `true, nil`.
- The upstream for such a route is the global proxy or a direct dial, `traffic/traffic.go:484`: `return t.upstream.Load(), nil`.
- The repository documents the library behaviour, `traffic/pace.go:84-85`: "go-mitmproxy (v1.9.2) dials that connection for the host of the first plain-HTTP request".
- The listener binds all interfaces, `Dockerfile:351`.
- `rg` over `agent/wiretools.go` and `wire/` finds no refusal of the proxy address.
- The panel-side floor is only `managementnet` (`sandbox/policy.go:606`). Tests run panel tools with `ScopeCIDRs: []string{"127.0.0.1/32"}`.

The report misses three points. A loopback row written by the N7 tick opens `127.0.0.1:8788` the same way. CONNECT is admitted too (`traffic/pace.go:45`). The route carries no task id, so the exchange is missing from task-scoped traffic views.
Fix: replace "The last step is from reading only. No agent read the proxy library." with "ARTEX code admits the client with an empty route and dials directly or through the global proxy. `traffic/pace.go:84-90` documents that the library dials the host of a plain-HTTP request. The library source was not read. The same holds for `127.0.0.1:8788` when a loopback scope row exists (N7). Such exchanges are recorded with no task."

**F6. N5 "All seven creation paths" is stronger than its evidence (A5, A8).** The evidence lists five code lines and one schema line. The agent path inherits the caller's setting, `server/orchestration.go:358-361`: `turbo := true` then `turbo = scope.Turbo()`.
Fix: "The HTTP paths for tasks and chats default to Turbo on. A task that an agent creates inherits the Turbo setting of its caller, and defaults to on only when no caller scope is present."

**F7. N6 severity does not match the report's own tier rule (A5).** The cell says Required "when the scope firewall does not enforce the engagement scope by itself". The baseline says it does. The report notes that report 36 rated it Low behind a scope firewall. It also omits three floors: never-list and block rules (`db/initial_scope.go:95`), the LLM gateway host (`server/initial_scope.go:234`), and no seed when the earliest candidate is disallowed (`server/initial_scope.go:195`).
Fix: move N6 to Low with "Medium when no scope firewall enforces the engagement scope", and list the three floors.

**F8. N12 is not reachable under the baseline (A6).** The per-task browser proxy starts only when the sandbox is not required, `server/assembly.go:139`: `if !shared && !agent.SandboxRequired() && isSharedBrowserMCP(m) &&`. N11 tells the operator to keep `ARTEX_SANDBOX=required`.
Fix: add to N12 and to the `a313d6eb` row in section 3: "Applies only when `ARTEX_SANDBOX` is not `required`."

**F9. "None changes a deny rule or a setting" is true only for SQL files (A3).** `grep` over migrations 0042 to 0049 confirms the SQL claim. A Go seeder in the range rewrites a stored ask rule at start-up, `db/db.go:393`: `if err := d.seedDefaultInterceptRulesInstallV8(); err != nil {`, with `UPDATE intercept_rules SET pattern=$1 WHERE name=$2 AND pattern=$3`. The prompt reseed writes settings flags.
Fix: "No SQL migration changes a deny rule or a setting. Go start-up seeders do change stored state: the install ask rule (N10) and the default prompts (N16)."

**F10. Authentication wording (A4).**
- All ten new panel routes use `perm.Authenticated`. Listeners are the OOB one and a loopback one.
- The report does not list `POST /v1/tasks/{id}/exec/{exec_id}/cancel` in `sandbox/runner.go`. It sits behind `rs.withAuth`.
- `allow_egress` is read only in the two decide handlers. Turbo passes no grant, `intercept/intercept.go:1570`: `return i.decide(pendingID, true, true, "", "", nil)`. The check is a bearer session, not a human.
- OOB starts when both variables are set, even with the mode unset (`oob/oob.go:69`, `oob/oob.go:75`).

Fix for N7: "Only a request with a valid session can set it. Turbo cannot."

**F11. Citations that do not show their claim (A1).**
- N4 `server/settings_bool.go:30` is a closing brace. Cite line 29.
- N7 `sandbox/policy.go:875` is the `ResolveAndCheck` call. Cite `sandbox/policy.go:603-616`.
- N11 (c) `server/sharedbrowser_guard.go:242` is the blocked tool list. The key list is at lines 320-333.
- N16 `server/finding_verification.go:280` says the opposite direction at line 283: "a callback acknowledgement is receipt, not execution". The word list is `db/finding_traffic.go:113-116`.
- N16 `report/report.go:143` is `headingName`, which cleans a heading. It does not show raw bodies.

**F12. N3 misses a floor (A5).** The TLS server name is pinned to the URL host, `wire/rawhttp.go:380`. Over HTTPS, the cross-tenant case needs a front that does not compare SNI with Host.
Fix: add "For HTTPS the SNI stays the approved host (`wire/rawhttp.go:380`)."

**F13. `56d383ab` (A7): CLAIM HOLDS.**
- All three promotion paths require a covering grant (`db/turbo.go:587-588`, `db/turbo.go:556-559`, `db/turbo.go:764`).
- Anchors are `source='manual'` rows only (`db/turbo.go:349`). `exact_host` anchors nothing.
- A range is covered only inside one granted CIDR (`db/turbo.go:440`).
- Never-list prefixes are refused first (`db/turbo.go:258`).

I found no Turbo path to a private range with no covering row. Two operator-only writers were not traced further: `db/retarget.go:238-241` writes a manual suffix row, and `db/task_archives_restore.go:781` inserts scope rows from an archive.

**F14. Other checks that hold.**
- Range totals: 195 commits, 766 files, 94,301 added and 5,238 removed lines.
- Test files: 303 is 279 `_test.go` plus 24 `.test.*`. Six `test_*.py` files under `skills/` and `scripts/` are outside that count.
- npm: 667 `resolved` URLs, none outside `registry.npmjs.org`.
- N10: `-qq`, `-Uq` and `$X` match no branch of the walk at `db/artifact_loader.go:121`, and `{0,12}` caps the names.
- N13 holds at `intercept/intercept.go:1009-1014`.
- No text addressed to a reviewer in the diff or in the commit messages. The hits are test fixtures.

## A9 spot-checks

All three were searched and partly read, not read line by line.

1. `skills/greybox-source/scripts/extract_source_surface.py` (1,455 new lines, runs in workers). Imports are standard library only, with no network or process module. It has one read `open` and one write to the `-o` path.
2. `server/chunkupload.go` (1,161 new lines, new upload routes). File access goes through `os.OpenRoot`, and the name through `filepath.Base` (line 176).
3. `agent/source_ingest_tool.go` (panel-side file reads). It refuses absolute paths and `..`, and opens through `os.OpenRoot` (lines 459-511).

Also checked: `db/migrations/0049_drop_unused_indexes.sql` uses dynamic SQL on fixed literals only. A pattern scan of the added test lines found no process start, fixed outbound host or write outside a temp directory, apart from the wrapper self-test in `cmd/artex-exec-wrap/main_linux_test.go`.
