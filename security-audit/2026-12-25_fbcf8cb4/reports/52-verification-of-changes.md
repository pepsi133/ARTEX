<!-- Raw report of a read-only audit subagent (claude-opus-5-6). Scope 52-verification-of-changes: verification of changed passages, f72dd7bb to upstream/main fbcf8cb4. See ../REPORT.md for the cross-checked conclusions. -->

I read every cited file:line in code, not comments. Nothing from the repository was executed. The only regex-like claims were plain string matching, so I ran no pattern tests. I saw no text in the repository output that tried to instruct an agent.

## Verdicts

| Passage | Verdict | Decisive evidence or corrected text |
|---|---|---|
| P1 V2: Host override on the default path | HOLDS | `sandbox/proxy.go:350-355`, `:371` (capture on) and `:383` `outReq.Host = override` (capture off). `git log -S` attributes `checkHostOverride` to `fbcf8cb4`. |
| P1 V2: block check, domain rules only, case and trailing dot | HOLDS, two small exceptions (details) | `sandbox/proxy.go:427-428` `strings.Cut(override, ":")`, then `pol.deniedDomain(host)`. `sandbox/policy.go:458,466` lowercases and trims the final dot. `deniedAddr` is never called for the override. |
| P1 V2: "The egress log records the URL host and not the Host header" | OVERSTATED (minor) | True for forwarded requests. A Host refused by a block rule is logged: `sandbox/proxy.go:429` `pol.logDecision(host, …, "deny", 0)`, where `host` is the override. |
| P1 V2: stored request keeps the chosen Host | HOLDS | `traffic/traffic.go:1535-1537` `host = rawHost`; `traffic/capture.go:259-275`. |
| P1 V2: base had `ALL_PROXY` with SOCKS5 | HOLDS | At `f72dd7bb`, `sandbox/docker.go:1795` is `"ALL_PROXY=" + socksURL`. The cited line 1796 is `NO_PROXY`, one line off. |
| P1 V2: base CONNECT to any port, both carry any Host | HOLDS for SOCKS5; CONNECT with capture on not fully provable (details) | Base `sandbox/proxy.go:208` only parses the port. `Check` tests the host and address. SOCKS5 used `pol.DialPinned` and a raw byte relay. |
| P2 V3 | HOLDS | Base `:545` refuses a reused network. Base `:570-582` creates it and ends in `return nil` with no inspection. Head `:621` has `!b.isPodman(ctx) &&`, and `:646` omits the options. |
| P3 V1: seven tools with capture on; capture off removes them | HOLDS | Trace below. |
| P3 V1: Tools page cannot disable any of the seven | HOLDS as shipped, workaround exists (details) | `server/assembly.go:431-437` `if !known { … out = append(out, t)`. No `SeedTool` call covers the seven names. |
| P3 V1: `tool_name` target; PUT stores any names and replaces the list | HOLDS | `server/intercept.go:840`, `intercept/intercept.go:1385`. `server/intercept.go:744-760` has no name validation. `intercept/intercept.go:653-663` overwrites the setting. |
| P4 V7 | HOLDS | Details below. |
| P5 V14 (b): "The server side of the pool is base code and did not change in this range" | WRONG as worded, conclusion stands | Corrected text below. |
| P5 V14 (d) | HOLDS | `server/sandbox_release.go:136` `return 30 * time.Minute`; the variable is read at `:132`. |
| P5 V14 (e), the switch | HOLDS | `server/clean_room.go:60` reads `ARTEX_CLEAN_ROOM_RETEST`; the default is `return false`. |
| P5 V14 (k) | HOLDS | `docker-compose.ghcr.yml:217`, added in this range, default empty. The row does not cite this line. |
| P5 V14 (l) | HOLDS | `admission.yaml:23` lists six ranges. All six are covered (details). |
| P6 Two fixed hosts, preset disabled | HOLDS | `agent/cve_lookup.go:33`, `db/aimlapi_mcp.go:11`. The insert at `:41` ends in `false`. |
| P7 N3: "The wire tools are unchanged" | WRONG as worded | Corrected text below. |
| P7 N11 | HOLDS for the citation; sub-items not checkable | `intercept/target_exempt.go:61` `managementnet.IsMetadata(addr)`, added by `8be0e9b6`. |
| P7 N12 | HOLDS, with a condition | `server/browser_proxy.go:69` sets the dial (cited line 73 is 4 lines off). Retest scope is resolved at `:166-167` and `:183`. |
| P8 Condition 2 | HOLDS | Follows from P3. |
| P8 Condition 11 | HOLDS | Follows from P1. |

## Details

### P1, V2
- **IP literal.** `exact_domain` and `domain_suffix` rules do not normally match an IP. A `fuzzy_domain` rule is a plain `strings.Contains(h, r.Pattern)` (`sandbox/policy.go:517-518`), so a numeric fuzzy pattern can match an IP literal. Suggested text: "An IP literal as Host normally passes, because IP and CIDR block rules are not consulted."
- **Log sentence, corrected:** "For a forwarded request, the egress log records the URL host and not the Host header. A Host that a block rule refuses is logged (`sandbox/proxy.go:429`)."
- **CONNECT at the base.**
  - With capture on (the default), an allowed CONNECT went to the recording proxy (base `sandbox/proxy.go:230-233`), not straight to the target.
  - Whether a different Host inside a cleartext tunnel passed unchanged there depends on go-mitmproxy v1.9.5. I did not find its source.
  - SOCKS5 did not use the recorder at the base, so "This ability is not new" stands on SOCKS5 alone.
  - Safer text: "SOCKS5 carries plain HTTP with any Host header. A CONNECT tunnel does so with capture off; with capture on, this depends on the go-mitmproxy library, which was not read."
- "Any port" is correct, but the destination host must still pass the scope policy.

### P3, V1: the trace
1. The default is `defaultTrafficCapture = true` (`server/manager.go:505`), loaded at `:734`.
2. `server/task_llm.go:874-875` attaches `liveWireRuntime` when capture is on.
3. `liveWireRuntime.Recorder()` returns nil when `!TrafficEnabled()` (`server/task_llm.go:836-839`).
4. `agent/worker.go:759-760` puts the runtime in the context, and `:797` calls `withWireTools`, its only non-test caller.
5. `agent/wiretools.go:70-74` returns the list without the seven tools when the recorder is nil.

The recorder is read live, so capture off also affects a worker bundle that already exists.

**Tools page.** The seven tools have no row, so the page offers no switch. However, `POST /api/tools/custom` accepts any lowercase key without an existing row (`server/customtool.go:69-84`). From reading only, a disabled custom row named `verify_sqli`, `verify_timing`, `batch_probe` or `probe_body_contract` would make `server/assembly.go:439` drop the built-in tool. `RawHTTP`, `RaceHTTP` and `AuthMatrix` fail the lowercase rule. This is an untested side effect, and the report's advice remains better.

### P4, V7
- `server/target_ban.go:509` writes `GET / HTTP/1.1` with `User-Agent: artex-health-check`. It arrived in `3c7e4722`.
- `server/target_health_probe.go:286` sets `InsecureSkipVerify: true` (cited as `:287`).
- `:308` writes `HEAD / HTTP/1.0` (cited as `:309`). The same probe exists at the base (`:298`).
- The dial closure runs the gate (`:130`), the egress policy (`:133`) and the block rules (`:137`) before `gateDial` at `:146`. All three refusals return `errTargetProbeBlocked` before any connection opens.
- The gate applies only when it is on for the task (`:165-167`). "Sends nothing" means nothing to the target; the policy check can still do a DNS lookup.

### P5, V14
- **(b)** The diff stat lists `db/proxy_pool.go | 7 +-`. Commit `0fa71e53` replaced the body of `SetManualGlobalProxy` with `return d.SaveSettings(context.Background(), nil, &value)` (`db/proxy_pool.go:441-443`). `SaveSettings` still deactivates the pool and writes the proxy in one transaction (`db/settings.go:66-78`). `server/proxy_pool.go` has no diff.
  - **Corrected:** "The server side of the pool is base code. One database function was refactored in this range without a change in effect (`db/proxy_pool.go:441-443`, commit `0fa71e53`)."
- **(l)** Containment in the helper lists (`_helpers.tpl:160-161`):

| Dropped range | Wider range that stays |
|---|---|
| `100.100.100.200/32` | `100.64.0.0/10` |
| `169.254.169.254/32` | `169.254.0.0/16` |
| `2002:6464:64c8::/48` | `2002:6440::/26` |
| `fd00:ec2::254/128`, `fd00:ec2::23/128` | `fd00:ec2::/32` |
| `64:ff9b::6464:64c8/128` | `64:ff9b::6440:0/106` |

### P6
A search of added lines in non-test Go files for literal `http(s)://` hosts found only these two real endpoints. The rest are example hosts and one documentation link in a comment. A URL built from parts would not appear in this search.

### P7
- **N3.** `agent/wiretools.go` changed by 256 lines and `wire/rawhttp.go` by 240. Among other things, `RawHTTP` gained a login guard (`reserveWireLogins`). No added or removed line in `wire/rawhttp.go` or `wire/race.go` mentions the host or SNI, and `AllowArbitraryHost` is still there (`wire/rawhttp.go:93`).
  - **Corrected:** "The wire tools changed in this range (for example, a login guard), but the diff shows no change to how they accept a Host header."
- **N11.** The meaning of (a) to (f) is in the base report, which this prompt does not allow me to read. I confirmed only the cited line and its commit. **Open question:** someone with access to the base report should confirm the "(e) fixed, (f) reduced, (d) not shown as fixed" mapping.
- **N12.** The dial is bound to the scope of the finding's task only when the sandbox is required (`server/browser_proxy.go:180-194`). Otherwise the hard-deny list and the conversation's target gate apply (`:205-221`). A finding without a task gets a policy with an empty scope (`:188`). Suggested addition: "when the sandbox is required, which is the default". "Unchanged" for the rest of N12 also depends on the base report, so I did not check it.
