<!-- Raw report of a read-only audit subagent (claude-mythos-5-2). Scope 40-second-verification: second verification, of the passages changed after report 39, 9c5069c6 to upstream/main f72dd7bb. See ../REPORT.md for the cross-checked conclusions. -->

Head commit checked: `f72dd7bb`. All checks were static reads of the code. Nothing from the repository was executed. I found no text addressed to an AI agent or reviewer in the files I opened.

| # | Verdict | Corrected text (only where not HOLDS) |
|---|---|---|
| P1 | OVERSTATED (fuzzy-IP half only) | URL and fuzzy-IP block rules apply only with the target gate on (`server/sandbox.go:237-241`, `intercept/target_gate.go:141`, `intercept/target_rendered.go:35-36`). URL rules then match the `url` field and any absolute URL written elsewhere in the input (`intercept/target_extract.go:121-122`, `intercept/target_gate.go:315`), but not an origin-form path inside `raw_wire`. Fuzzy-IP rules match the address of each declared target, not URL text (`intercept/target_gate.go:332`, `intercept/target_gate.go:706`, `db/asset_intercept_match.go:281`). |
| P2 | HOLDS | |
| P3 | HOLDS | |
| P4 | HOLDS | |
| P5 | HOLDS | |
| P6 | HOLDS | |
| P7 | HOLDS | |

## Decisive lines

**P1**
- `server/sandbox.go:237-241`: `case "exact_url", "fuzzy_url", "fuzzy_ip":` then `ignoredDenyKinds++` and `return`. The egress policy drops these three kinds.
- `intercept/target_rendered.go:35-36`: `if !on { return TargetResult{} }`. The hook-side gate has the same exit at `intercept/target_gate.go:141`: `if scope.Enabled == nil || !scope.Enabled() {`.
- `intercept/target_extract.go:121-122`: `default: out.scanStrings(input)`. The wire tools are not in `noTargetTools` (`intercept/target_extract.go:21-57`), so every string of their input is scanned.
- `intercept/target_extract.go:351`: `l.urls = append(l.urls, s[m[0]:m[1]])`. Only tokens that match the scheme regex `reURL` (line 234) become URLs, so an origin-form path never does.
- `intercept/target_gate.go:315`: `db.MatchAssetInterceptRules(rules, nil, nil, c.urls)`. The address list is `nil` here, so this line cannot match a fuzzy-IP rule.
- `agent/wiretools.go:330`: `intercept.GateRenderedURL(ctx, toolName, req.URL)`. This is the `url` field check.

**P2**
- `guard/guard.go:227`: `rules := ... g.interceptor.IsToolEnabled(ev.ToolName)`. Saved names bring the tools into `Match`.
- `intercept/intercept.go:1105`: `m.rawInput = string(m.input)`. Text rules see the raw JSON input.
- `db/db.go:555`: `jsDeleteMethodPattern` is `(?i)axios\.delete\s*\(|method\\?['"]?\s*[:=]\s*\\?['"]DELETE\\?['"]`. It matches `"method": "DELETE"` (read by hand, not run). A `DELETE /x HTTP/1.1` request line has no `method` key, so it does not match.
- `db/db.go:747`: the bulk-clear pattern `(?i)/(?:clear|wipe|flush|purge|...)(?:[/?#"'\s]|$)`, target `tool_input`, action `deny`.
- `intercept/intercept.go:1346-1347`: `case "tool_name": subject, lower, lowerOK = ms.toolSubject()`.
- `db/intercept.go:68`: `ORDER BY priority DESC, id`, and `intercept/intercept.go:1182-1189` returns the first matching rule. So the deny rule needs a priority above matching allow rules.
- `intercept/intercept.go:1471`: `if turbo() && i.turboAccept(pendingID) == nil {`. Only an ask marked `HumanOnly` (line 1187) is exempt.

**P3**
- `db/initial_scope.go:95`: `if !taskScopeAllowedForTurbo(blockRules, kind, domain, netStr, "", nil) {`.
- `db/turbo.go:258`: `if sandbox.IsNeverAllowedPrefix(pfx) { return false }` in the `ip` branch.
- The last argument at line 95 is `nil`, so the resolved-address check at `db/turbo.go:219-232` is skipped. A host name is only checked against domain rules (`db/turbo.go:242`), plus the localhost names at `db/initial_scope.go:71`.
- `db/initial_scope.go:99` also checks URL rules against the target URL.

**P4**
- `server/assembly.go:139`: `if !shared && !agent.SandboxRequired() && isSharedBrowserMCP(m) &&`.
- `server/server.go:346`: `TaskProxy: s.browserProxyForTask,` inside `if s.sharedBrowserOn {` (line 340).
- `server/sharedbrowser.go:438`: `tp, err := b.cfg.TaskProxy(taskID)`. No sandbox-mode test surrounds it.
- Shared browser default: `cmd/artex/main.go:124`: `flag.Bool("shared-browser", envBool("ARTEX_SHARED_BROWSER", false), ...`. The compose file passes it empty (`docker-compose.yml:113`).
- Sandbox default: `sandbox/types.go:311-312`: `case "", ModeRequired: return ModeRequired, nil`, and `docker-compose.yml:137`: `${ARTEX_SANDBOX:-required}`.
- One qualifier the report does not state: `server/browser_proxy.go:58` returns no proxy when traffic capture is off. This does not change the action cell.

**P5**
- `server/browser_proxy.go:107`: `if browserHardDeniedHostName(host) || gateways.matchesHost(host) {`.
- `server/browser_proxy.go:321-322`: `sandbox.IsNeverAllowedIP(addr) || addr.IsLoopback() || addr.IsUnspecified() || addr.IsLinkLocalUnicast() ...`.
- DNS pin: `server/browser_proxy.go:130` in required mode, and lines 136-144 (`browserResolveAllowedTarget`, checked per address at line 42) otherwise. The dial uses only `pinnedIPs` (line 161).
- Which browsers it serves follows from the P4 lines.

**P6**
- `db/finding_traffic.go:104`: `case "callback", "callbacks", "beacon", "telemetry":`.
- `db/finding_traffic.go:113-116`: `case 201, 202, 204: return CallbackPath(rawURL)`. It is used at `server/finding_verification.go:282`.
- `server/orchestration.go:930-934`: `if cur, err := pg.CurrentPrompt(a.ID); err == nil && cur == tmpl {` ... `pg.ResetPromptToDefault(a.ID, tmpl)`.
- `db/config.go:910`: `UPDATE agents SET current_prompt_id=$1 WHERE id=$2`. It runs once per flag for `planner` and `worker` (`server/orchestration.go:947`, `:957`). The customized version stays in the history.

**P7**
- `.github/workflows/release.yml:224`: `if: github.event_name == 'push' && matrix.verify_bin != ''`.
- `.github/workflows/release.yml:232`: `got="$(docker run --rm --platform "$platform" --entrypoint /bin/sh "$IMAGE" \`, inside the loop over `linux/amd64` and `linux/arm64` (line 229).
- `.github/workflows/release.yml:168-171`: runner, worker and egress-proxy carry a `verify_bin`, and JEPA has `verify_bin: ""`.
- The only push trigger is `tags: ["v*"]` (lines 3-4). Line 232 is the only `docker run` in the file, so the panel image is never run.

## Detail for P1

The gate condition and the URL half of the passage are correct. The fault is the word "They" in the second sentence, which covers fuzzy-IP rules too.

- Fuzzy-IP rules are not matched at `intercept/target_gate.go:315`, because that call passes `nil` for addresses.
- They are matched per declared target at `intercept/target_gate.go:332` (`if rule, hit := blockRule(rules, ct); hit {`), which calls `db.MatchAssetInterceptRules(rules, domains, ips, nil)` at line 706.
- For an IP-literal target the address is the literal itself (`intercept/target_gate.go:330`). The fuzzy-IP branch is a substring test on addresses (`db/asset_intercept_match.go:281-293`).
- The scanner also reads bare IP literals and `IP:port` forms from every input string (`intercept/target_extract.go:245-249`). So a fuzzy-IP rule can hit an address written outside any URL, which is wider than the passage says.

Not verified: whether fuzzy-IP rules are also applied to the resolved addresses of a host-name target. That happens after line 350 of `intercept/target_gate.go`, which I did not read.
