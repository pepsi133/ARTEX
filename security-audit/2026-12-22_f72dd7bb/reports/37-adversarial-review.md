<!-- Raw report of a read-only audit subagent (claude-opus-5-6). Scope 37-adversarial-review: adversarial review of REPORT.md, 9c5069c6 to upstream/main f72dd7bb. See ../REPORT.md for the cross-checked conclusions. -->

Scope: static reading at `f72dd7bb`. "Report" means `REPORT.md`. I executed no repository code.

## Outcome table

| ID | Outcome | Evidence |
|---|---|---|
| A1 | CLAIM OVERSTATED | I opened all numbered citations with `awk` line ranges. Most match. Four are weak or wrong (F9). I did not trace the logic behind N11 (a), N11 (d) or the N16 TLS point. |
| A2 | CLAIM HOLDS | The last step of N2 is supported by repository code and by the project's own test (F3). |
| A3 | CLAIM HOLDS, wording overstated | URL and process-start searches over the diff, plus full reads of migrations 0042 to 0049. No Dockerfile changed. `hasInstallScript` count is 0 before and after. One fixed host was added (F6). |
| A4 | CLAIM HOLDS | All 11 new panel routes use `perm.Authenticated`. The runner cancel route uses `withAuth`. OOB needs both an address and a base URL. `allow_egress` is read only in the two decide handlers, and the Turbo path passes a nil grant. |
| A5 | CLAIM OVERSTATED and understated | N1 understates its default effect and its fix is incomplete (F1, F2). N2 has a wrong mitigation (F4). I would keep every Medium at Medium. |
| A6 | CLAIM HOLDS | Judge needs a stored `true`. Path decisions accept only `model` or `human`. `spawn_task` does not call the goal seeder. Frame ancestors default to empty. I did not trace the Dreamer and shared browser defaults to their settings. |
| A7 | CLAIM HOLDS, one wording gap | See "Check of 56d383ab". Regex reading of N10 also holds. |
| A8 | CLAIM WRONG in places | Wrong section reference, unfinished section, unsupported count (F5, F7, F10). |
| A9 | No hostile code found | See the last section. |

## Findings, most important first

### F1. N1 understates the default impact: built-in deny rules are bypassed
`db/db.go:717` onward and `db/db.go:951` seed enabled deny rules for HTTP DELETE and delete-style paths. Example: `name: "[built-in] curl / wget sending DELETE requests"` with `action: "deny"`. Turbo does not accept deny rules. The wire tools skip these rules because `intercept/intercept.go:451-460` does not list them. So the gap affects every default installation, not only an operator who wrote rules.

The report also omits one floor. `agent/wiretools.go:686` and `agent/wiretools.go:1206` call `intercept.CheckStatefulTool`, which applies the baseline check and the per-host mutation lease when the stateful guard is attached to the run. That limits concurrency. It does not ask a human.

**Fix, add to N1:** "The product ships enabled deny rules for HTTP DELETE and delete-style paths. The wire tools bypass them by default. A per-host mutation lease still applies when the stateful guard is active, but it is not an approval."

**Fix, tier:** "**Required** when systems in scope are fragile, because the built-in deny rules do not protect them from these tools."

### F2. The N1, N3 and section 6 fix is incomplete
Two problems:

- **Raw bytes.** After you add both names, `{"method":"DELETE"}` matches the generic method rule (`db/db.go:555`). A `raw_wire` value that starts with `DELETE /x HTTP/1.1` has no `method` key, so that rule does not match. The path rules still match some URLs.
- **Turbo.** N3 says "add an ask rule for the wire tools". Turbo is on by default and accepts ordinary asks: `if turbo() && i.turboAccept(pendingID) == nil` (`intercept/intercept.go`, `HandleAsk`). An ask rule alone therefore stops nothing in a default task.

**Fix for N1, N3 and condition 2:** "Add both names to the enabled tools, and add a deny rule on `tool_name` for `^(RawHTTP|RaceHTTP)$`. An ask rule works only with Turbo off. Enabling the names alone does not catch a DELETE inside `raw_wire`. The simplest control is to save traffic capture as off."

### F3. N2, last step: supported, and slightly wider than stated
The trace:

1. `wire/rawhttp.go:267-268` returns the raw bytes unchanged. Only `url` is checked.
2. `traffic/capture.go:362-375` gives a client without credentials an empty route and returns `true, nil`.
3. `traffic/traffic.go:484` returns `t.upstream.Load()`. This is the global proxy, or a direct dial when none is set.
4. `traffic/pace_test.go` builds `plain := proxyClient(t, tr, proxyURL)` with no credentials. It then requires `get(t, plain, unmarked.URL+"/plain")` to succeed against a loopback server through a real proxy instance. A Go client sends an absolute-form request in this case.
5. `Dockerfile:351` binds `:8788` on all container interfaces.

I did not read the go-mitmproxy source or run the test. The precondition stays: an approved scope must contain a panel container address.

The effect may be wider than HTTP. `RawHTTP` can send up to four raw requests on one socket (`wire/rawhttp.go:27`), so a `CONNECT` followed by other bytes is plausible. I did not verify that variant.

Part of N2 is not new. At the base, `agent/webfetch.go` already dialed from the panel under the same task policy. The new part is raw bytes and the absolute-form step.

**Fix:** replace "The last step is from reading only. No agent read the proxy library." with "The repository's own test `traffic/pace_test.go` expects the proxy to serve a client with no credentials, including to loopback. Nobody ran it, and nobody read the proxy library. WebFetch could already reach in-scope panel-side addresses before this update."

### F4. N2 names a mitigation that does not do what it says
Report line 54: "N1 and capture off also remove the tool." The N1 fix does not remove the tool. It only makes rules apply. Only capture off removes it (`agent/wiretools.go:65-67`).

**Fix:** "Switching capture off removes the tool. The N1 rule change only limits it."

### F5. The main verdict points to the wrong section
Report line 19: "You can take the update under the conditions of section 5." Section 5 is "Data that leaves the network". The conditions are in section 6. A reader who follows the reference misses every required condition.

**Fix:** "under the conditions of section 6". Report line 152 also still contains the placeholder `REVIEW_SECTION`. Fill it or remove section 8 before release.

### F6. "No new fixed outbound host" contradicts section 5
Report line 12 makes the absolute claim. `notify/line.go:182` has `base = "https://api.line.me"`, and report section 5 lists that host.

**Fix:** "and no new fixed outbound host that the tool contacts without operator configuration. One optional host was added, `api.line.me`, for the LINE channel."

### F7. "All seven creation paths default to Turbo on" is not supported
I find five server paths with callers:

- `POST /api/tasks` (`server/server.go:2281`)
- `POST /api/conversations` (`server/conversations.go:121`)
- triggered runs (`server/conversations.go:904`)
- finding retests (`db/finding_retests.go:127`)
- `spawn_task` (`server/orchestration.go:358-361`)

`spawn_task` inherits the mode of its caller: `turbo = scope.Turbo()`. It defaults to on only without such a scope.

**Fix:** "Four server paths default to Turbo on. `spawn_task` inherits the caller's mode and defaults to on when there is none." If the report counts seven by another method, it must list them.

### F8. N9: "into every worker" is too broad
`docker-compose.yml:188` adds the mount. `docker-compose.ghcr.yml` has no skills mount for the runner, and its header says "this file does not mount a host skills/ directory". `sandbox/docker.go:995-1051` returns an empty bind when the runner has no such mount.

**Fix:** "With `docker-compose.yml`, `./skills` is mounted read-only into every worker. The GHCR compose file does not do this unless you add the mount." Correct the "Skills mount into workers" row in section 4 in the same way.

### F9. Citations to correct

| Report | Problem | Correct citation |
|---|---|---|
| N16, `report/report.go:143` | This line is `func headingName`, which sanitizes headings. It is the opposite of the claim. | `report/report.go:280` |
| N11 (c), `server/sharedbrowser_guard.go:242` | This is the blocked tool name list, not the key list. | the `switch` in `isSharedBrowserFilesystemKey`, near line 324 |
| N4, `server/settings_bool.go:30` | This is a closing brace. | `server/settings_bool.go:26-28` |
| N16, `server/orchestration.go` | No line number. | `server/orchestration.go:910` |

### F10. The test file count omits Python tests
My count from `git diff --numstat` is 279 `_test.go` files, 24 `.test.mjs` files and 6 `test_*.py` files, which is 309. The report's 303 equals the first two groups (43,558 changed lines). The 6 Python files (350 lines) are not mentioned.

**Fix:** "The 303 changed Go and JavaScript test files were searched with patterns. Six changed Python test files (350 lines) were [state how they were covered]."

### F11. Section 4 omits changes
- `release.yml` now runs each published image with `docker run --rm --platform` to check its architecture. The report does not mention it.
- Two Helm templates changed: `deploy/helm/artex/templates/_helpers.tpl` and `admission.yaml`. The second also accepts `=` in the scope value, which looks like support for `exact_host`.
- `extension/background.js`, the JEPA Python service and `.coderabbit.yaml` changed. The last file holds only review tool settings, with no instruction text.
- "None changes a deny rule or a setting" is true for the SQL files. A Go seeder outside them rewrites a stored ask rule and writes a settings key at startup (`db/artifact_loader.go`, `seedDefaultInterceptRulesInstallV8With`).

**Fix:** add one line for each, and add: "A startup seeder outside the SQL migrations rewrites the unedited install ask rule (N10)."

## Check of 56d383ab

I looked for a path where Turbo approves a private range with no operator cover. I found none.

- Agent scope, automatic scope and target approval all reach `turboCovers` or `shouldTurboPromote`.
- Creating a task in Turbo, or switching Turbo on, reaches the check at `db/turbo.go:764`.
- `operatorScopeGrants` accepts only rows with `source='manual'` (`db/turbo.go:349`), so a Turbo row cannot anchor another.
- An `exact_host` row is not an anchor.
- `RetargetTask` writes a manual row, but its only caller is an HTTP handler.

One wording gap remains. Cover can also come from a frozen company entry in `task_scope_egress`, when the operator approved both the company link and the matching company rule (`db/turbo.go:353-360`).

**Fix:** "only when an approved manual row, or an operator-approved company rule under an approved company link, covers it". Also add "with `ARTEX_SANDBOX=required`" to "a pin alone opens no egress", because without the sandbox no egress proxy enforces this for commands.

## A9. Where hostile code could still hide

1. **Test files.** I searched all of them for process starts, raw dials, absolute-path writes and `init` or `TestMain` functions. The two `init` hits are fixture strings in `sourceintel/extract_test.go`. The process starts are the wrapper testing itself. Two test files have an unexplained executable bit: `agent/wiretools_gate_test.go` and `wire/hardening_test.go`.
2. **Code that runs in the worker.** I read most of the `cmd/artex-exec-wrap/main.go` diff, and the imports and main scan loop of `skills/greybox-source/scripts/extract_source_surface.py`. The wrapper change only finds and signals processes of its own user. The script imports only the standard library, has no network import, and rejects symlinks that leave the root.
3. **Large new packages.** I searched `traffic/deception.go`, `traffic/causal.go`, `sourceintel`, `oob` and several new `agent` files for dials, HTTP clients, file writes and process starts. There were no product code hits. `server/chunkupload.go` uses `os.OpenRoot` for its file access. I did not read these files in full.

A search of the whole diff for bidirectional or invisible Unicode, and for encoded strings of 160 characters or more, returned nothing. I ran no positive control for it. I found no text that instructs an AI reviewer.

**Not attempted:** checksum and GitHub tag checks (no network), the `lightningcss` integrity comparison, the source of goldmark, Norma and go-mitmproxy, and the prose of the Indonesian translations.
