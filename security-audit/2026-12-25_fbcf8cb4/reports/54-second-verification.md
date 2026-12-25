<!-- Raw report of a read-only audit subagent (claude-opus-5-6). Scope 54-second-verification: second verification of changed passages, f72dd7bb to upstream/main fbcf8cb4. See ../REPORT.md for the cross-checked conclusions. -->

I checked all six passages by reading the code at `fbcf8cb4` and, where cited, at `f72dd7bb`. I executed nothing from the repository. Five passages hold. In P2, one of the two sentences is overstated.

| Passage | Decisive code | Verdict | Corrected text |
|---|---|---|---|
| **P1a** IP literal as Host | `sandbox/proxy.go:419-433`: `if r, hit := pol.deniedDomain(host); hit`. `sandbox/policy.go:507` loops only over `p.denyDomains`, and `:517-518` is `case "fuzzy_domain": if strings.Contains(h, r.Pattern)` | HOLDS | None (note 1) |
| **P1b** Egress log | `sandbox/proxy.go:328` takes `host` from `r.URL.Host`, and every `logDecision` in `handlePlainHTTP` uses it. A refusal logs the chosen Host: `pol.logDecision(host, port, "", p.proto("http"), "deny", 0)` in `checkHostOverride` | HOLDS | None |
| **P1c** SOCKS5 and CONNECT at the base | `f72dd7bb:sandbox/docker.go:1796`: `"ALL_PROXY=" + socksURL`. `f72dd7bb:sandbox/proxy.go:430`: `pol.DialPinned(ctx, host, port, p.proto("socks5"))`, with no `p.Capture` in that handler | Text HOLDS; **CITATION OFF** for the SOCKS5 half | Cite `sandbox/proxy.go:356, 430` for SOCKS5. Cite `:207-246` for CONNECT |
| **P2a** Capture off removes all seven tools | `server/task_llm.go:836-837`: `!r.s.m.TrafficEnabled()` then `return nil`. `:874-875`: `if s.m.TrafficEnabled() { wk.SetWireRuntime(...) }`. `agent/wiretools.go:70-71`: `if WireRecorderFrom(ctx) == nil { return tools }` | HOLDS | None |
| **P2b** The Tools page cannot disable any of the seven | `server/assembly.go:422-437`: `if !known { ... out = append(out, t); continue }`, then `if !row.Enabled \|\| !contains(row.Agents, agentKey) { continue }` | **OVERSTATED** | See the P2b section below |
| **P3** Health probe | `server/target_health_probe.go:286-287`: `InsecureSkipVerify: true`. `:308-309`: `"HEAD / HTTP/1.0\r\nHost: "`. The dial closure in `targetProbeDial` runs the gate, `pol.Check` and the block rules before `gateDial` | HOLDS | None (note 2) |
| **P4 (b)** Proxy pool function | `db/proxy_pool.go:441-443`: `return d.SaveSettings(context.Background(), nil, &value)` | HOLDS | None (note 3) |
| **P4 (k)** Extra hosts | `docker-compose.ghcr.yml:217`: `ARTEX_TASK_EXTRA_HOSTS: ${ARTEX_TASK_EXTRA_HOSTS:-}`. The base version of this file does not have the variable | HOLDS | None |
| **P5 N3** Wire tools and Host | `wire/rawhttp.go:93-96` is the `AllowArbitraryHost` field. The check at `:297-298`, `if !r.AllowArbitraryHost { validateHostHeaderValue(...) }`, is unchanged from base `:292` | HOLDS | None (note 4) |
| **P5 N12** Retests in the browser proxy | `server/browser_proxy.go:69`: `Dial: s.m.browserTaskPinDial(taskID)`. `:180-183`: `if agent.SandboxRequired() { ... taskSandboxRunInfoChecked(m.pg, m.dir, scopeTaskID)`. `:192`: `pol.Check(...)` | HOLDS | None (note 5) |
| **P6** Routes | `sandbox/runner.go:62`: `"DELETE /v1/tasks/{id}/idle", rs.withAuth(rs.handleDeleteIdle)` is the only added route line | HOLDS | None (see the P6 section below) |

## P2b: details

The seven tools have no row by default, because no seed call creates one. `PUT /api/tools/{key}` also answers 404 for a key without a row (`server/server_mgmt.go:957-959`). So there is no switch for them on the page.

However, the operator can create a row for four of the seven:

- **The key is accepted.** Custom tool keys must match `^[a-z][a-z0-9_]*$` (`server/server_mgmt.go:76`; the page uses the same pattern at `web/src/app/(main)/system/tools/page.tsx:654`). `verify_sqli`, `verify_timing`, `batch_probe` and `probe_body_contract` match it. `RawHTTP`, `RaceHTTP` and `AuthMatrix` do not, because they contain capital letters.
- **Nothing reserves the names.** `pgCreateCustomTool` (`server/customtool.go:58`) refuses a key only if a row already exists.
- **The row removes the built-in tool.** The resolver looks up rows by name only (`byKey[t.Name()]`). A row that is disabled, or not bound to `worker`, drops the built-in tool of the same name.

Corrected sentence:

> The Tools page shows no switch for any of the seven tools, because none has a row in the tools table by default (`server/assembly.go:422-431`). From the code, an operator can still remove four of them (`verify_sqli`, `verify_timing`, `batch_probe`, `probe_body_contract`): create a disabled custom tool with the same key (`server/customtool.go:58`, `server/assembly.go:432-434`). This does not work for `RawHTTP`, `RaceHTTP` and `AuthMatrix`, because custom keys allow no capital letters. Nobody tried this on a live system.

This is a side effect of the lookup by name, not a designed control. If the tools table cannot be read, the resolver passes these tools through. Capture off, or the rule list, remains the better recommendation.

## P1c: citation

- `f72dd7bb:sandbox/proxy.go:208` is the first line of the body of `handleConnect`. It supports the CONNECT sentence only.
- With capture off, that handler dials directly at line 246 (`pol.dialPinnedAddr`). `Check` rejects only invalid port numbers, so "any port" is right. ADB endpoints are the one exception, and CONNECT refuses them.
- The SOCKS5 handler starts at line 356 and dials at line 430, more than 200 lines from the citation.
- `docker.go:1795` is one line off. `ALL_PROXY` is at 1796.

## P6: how I compared the routes

- The panel registers routes with `s.handle(mux, ...)`, not with `HandleFunc`. A search for `HandleFunc` alone would miss them.
- I compared all `s.handle(` lines in the non-test files under `server/` at both commits, and they are identical. `server/server.go` has 320 at each commit.
- The diff also changes no line with `perm.`, so the recorded permissions are the same.
- As a positive control, the same kind of search found the new runner route.
- `withAuth` compares the bearer token in constant time.

## Notes on passages that hold

These are optional precision points.

1. **IP literals.** `exact_domain` and `domain_suffix` rules cannot name an IP address, because `ValidInterceptDomain` refuses IP literals and names with an all-digit last label (`db/asset_intercept_match.go`). So "only a fuzzy domain rule" is correct. For an IPv6 literal, `checkHostOverride` cuts the value at the first colon, so a fuzzy rule sees only the first group.
2. **Blocked probe.** The policy check resolves the host name before it decides. A blocked probe opens no connection to the target, but a DNS query can still leave.
3. **Proxy pool.** Old and new code use the same transaction and table lock, clear the active entry, and seal and upsert the same setting. At the head, `SetManualGlobalProxy` has no caller outside tests, because `server/manager.go:970` calls `SaveSettings` directly.
4. **Login guard.** The range adds `carrierNorm.AllowArbitraryHost = true` at `agent/wiretools.go:1023`. It applies to a copy that only the login guard counts. The request that is sent still uses the original `carrier`.
5. **Findings without a task.** For such a finding, the retest gets a run info with only an ID and no scope (`server/browser_proxy.go:187-188`), so there is no task scope to bind to. "Required" is the default in `sandbox/types.go:338-342` and in the main compose files.

I saw no text addressed to an AI reviewer or auditor in the code I read for these passages. I did not search the whole repository for it. No question is open.
