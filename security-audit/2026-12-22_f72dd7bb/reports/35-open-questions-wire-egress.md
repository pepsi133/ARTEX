<!-- Raw report of a read-only audit subagent (claude-opus-5-6). Scope 35-open-questions-wire-egress: open questions, 9c5069c6 to upstream/main f72dd7bb. See ../REPORT.md for the cross-checked conclusions. -->

Nothing in this scope looks like malware or phone-home code. One finding is new and in none of the reports: in required mode, `raw_wire` can turn the panel's own recording proxy into an unpoliced dialer (Q2b).

## 1. Answers

| ID | Short answer | Status | Decisive evidence | Severity and attacker gain beyond the VM |
|---|---|---|---|---|
| Q1 | Registered for workers only, and only with capture on. Capture became on by default in this range. Ask, deny and human-only rules, built-in deny rules and the LLM judge do not apply by default. Egress policy, block rules and the target gate do. With the sandbox off, every call is refused. | CONFIRMED (WebFetch body support: UNDETERMINED) | `intercept/intercept.go:451-460`, list has no wire tool. `guard/guard.go:237` `if !rules && !innerRules && !gated ... return hook.Result{}` | MEDIUM. A steered agent sends destructive requests to in-scope hosts with no rule check. |
| Q2a | Panel `Never` is empty. The panel hard-refuses only the management overlay (100.64.0.0/10 and related forms). Both reports are partly right. | CONFIRMED | `sandbox/policy.go:606` `if managementnet.Contains(addr)`. Only non-policy fill: `cmd/artex-egress-proxy/main.go:52` | See Q2b |
| Q2b | Loopback and 169.254.169.254 are stopped directly. An in-scope Docker gateway, runner, PostgreSQL or egress proxy address is not. The panel's own `:8788` address then removes even the first two limits. | CONFIRMED by code for policy and routing. End to end: PLAUSIBLE | `sandbox/policy.go:634-636`, `traffic/capture.go:362` `route := &upstreamRoute{}`, `traffic/traffic.go:484` | MEDIUM behind the scope firewall, HIGH without it. Reaches out-of-scope hosts from the panel. |
| Q2c | Yes, same policy at the base. New are raw bytes, arbitrary framing, and no default rules. | CONFIRMED | `agent/webfetch.go:44`, file unchanged in range | INFO |
| Q3 | Private, loopback, link-local and metadata addresses are written, not refused. No port. Only a session-authenticated request can set the flag. IP and CIDR rows become Turbo anchors, exact hosts do not. | CONFIRMED | `server/target_egress_grant.go:58-60` `add("ip", ip.String())`, `db/turbo.go:349` | LOW. One click opens all ports of the displayed addresses. |
| Q4 | Required: in a runner-managed container, not wrapped by the path guard. Off: on the panel host, not wrapped. Same at the base. | CONFIRMED for placement and wrapping. File write: PLAUSIBLE | `server/assembly.go:193-195` `if shared { ... tool = &sharedBrowserTool` | LOW. No gain beyond the VM. |
| Q5 | Binds 127.0.0.1 on a random port. New in the range. Policy checks still apply to each upstream dial. | CONFIRMED | `traffic/browser_proxy.go:77` `net.Listen("tcp", "127.0.0.1:0")` | LOW. A local process borrows one task's scope. |
| Q6 | Both forms pass the exemption check. | CONFIRMED | `intercept/target_exempt.go:55-56` `if addr == m` | LOW. Needs an operator entry or a hostile AAAA answer, plus a NAT64 or 6to4 route. |

## 2. Details

### Q1

**(a) Registration.**
- `withWireTools` has one caller, `agent/worker.go:735`. The planner, main agent and chat do not get these tools.
- It returns early when the recorder is nil (`agent/wiretools.go:65`). `liveWireRuntime.Recorder` returns nil when `!r.s.m.TrafficEnabled()` (`server/task_llm.go:837`).
- `server/manager.go:422` has `defaultTrafficCapture = true`. At the base it was `pg.GetBool(settingTrafficCapture, false)`. Commit c60d8e83 changed it. An installation with a saved value keeps that value.

**(b) Rules and judge.**
- `IsToolEnabled` is false for both tools. `Match` and `Judge` sit inside `if rules` (`guard/guard.go:265-275`), so neither runs.
- Built-in deny rules are ordinary database rules read by the same `Match`. `MatchBuiltin` also returns early on `!i.IsToolEnabled(toolName)` (`intercept/intercept.go:1266`), and it serves only the planner and main agent guard.
- The judge is also off by default for every tool (`intercept/intercept.go:803`).
- If the rule store cannot be read, `IsToolEnabled` answers true and the call is denied.

**(c) Enabling them.**
- Only by API: `PUT /api/intercept/tool-config` with `{"enabled_tools":[...]}` (`server/server.go:1376`). The call replaces the whole list, so send the existing names too.
- The dialog lists hard-coded SDK tools plus database tools (`groupTools` in `web/src/app/(main)/system/intercept/page.tsx`). Neither name occurs in `web/src`.
- A later save in the dialog keeps names added by API, because it starts from the loaded set.

**(d) Gates that apply.**

| Gate | Applies | Note |
|---|---|---|
| Target gate | When on | Default is `t.TargetGate = hasScope` (`db/tasks.go:326`), so on only for tasks with companies or intercept rules. A target inside an approved CIDR passes without a new question (`intercept/target_gate.go:388`). Turbo also approves. |
| Task egress policy | Always | Before the call (`agent/wiretools.go:341`) and at the dial (`agent/wiretools.go:377`). |
| Block rules | Yes | Global and task host, IP and CIDR rules reach the egress policy (`server/sandbox.go:325-336`). URL and fuzzy-IP rules need the target gate. |
| Never list | Overlay only | See Q2. |
| Stateful guard | When attached to the run | Leases and baselines, not an approval. |

In `desync_probe` mode only the carrier URL is validated (`agent/wiretools.go:939`). The socket is described as pinned to the carrier. I did not read `wire.DesyncProbe` to confirm it.

**(e) Sandbox mode.**
- Unset or empty means required (`sandbox/types.go:311`). Any value other than `required` or `off` is an error.
- With `off`, `withTaskSandbox` returns before it attaches run information (`server/engine.go:257`). `SandboxEgressPolicy` then builds an empty policy, which allows nothing. RawHTTP and RaceHTTP fail closed.

**(f) WebFetch at the base.**
- It was in the default rule list at the base, so its calls were matched against rules.
- Base code reads a `method` field from its input and classes mutating methods (base `intercept/stateful_guard.go:1755-1768`). It was therefore probably not GET only (PLAUSIBLE).
- Body support is UNDETERMINED. The implementation is in the external Norma module, which is not in the worktree. Its version did not change in the range.

**Rating: MEDIUM.** The bypass of operator rules is real and on by default, which argues for HIGH. Task scope still binds the destination, and sandboxed Bash could already send arbitrary requests to in-scope hosts, although under the rules. What is lost is the operator's ask and deny control, for example on DELETE requests. If the operator relies on those rules to protect fragile in-scope systems, treat it as HIGH.

### Q2

**(a) Never list.** `SandboxEgressPolicy` (`agent/sandbox.go:527`) never sets `Never`. The proxy gets loopback, link-local, metadata, the Docker subnets it uses and every bridge gateway (`sandbox/docker.go:593-647`). The panel gets none of these as a hard refusal. "Management networks" in `ResolveAndCheck` means the overlay ranges in `internal/managementnet/addresses.go:10-15`, not Docker or LAN management networks.

**(b) Destinations, with scope 172.16.0.0/12, 192.168.0.0/16 or 10.0.0.0/8.**

| Destination | What stops a direct RawHTTP dial |
|---|---|
| 127.0.0.1, literal | `if !p.ipInScopeCIDR(addr)` (`sandbox/policy.go:762`), only because no such scope contains it |
| 169.254.169.254, literal | Same line |
| An in-scope name that resolves to either | `isDefaultDeniedAddr` (`sandbox/policy.go:801`, `sandbox/policy.go:999`) |
| Docker gateway, runner API, PostgreSQL, egress proxy | None, if the address is inside the scope CIDR and the panel has a route |

- A scope of 0.0.0.0/0 would also open loopback and link-local on the panel side.
- The panel is on `default`, `runner-net` and `capture-net` in `docker-compose.yml`, so it has routes to PostgreSQL and the runner.
- The runner still needs its token and PostgreSQL its password. I found no path that gives the agent either one.

**New finding: `raw_wire` through the recording proxy.**
1. The image starts the panel with `-proxy :8788` (`Dockerfile:351`), so the recording proxy listens on all panel container interfaces.
2. The compose networks have no fixed subnet. Docker usually assigns them from 172.16.0.0/12 or 192.168.0.0/16. A scope CIDR that covers them also covers the panel's own address.
3. `raw_wire` is sent unchanged (`wire/rawhttp.go:263-268`), and only `url` is checked. The agent can set `url` to `http://<panel address>:8788/` and put `GET http://<any host>/ HTTP/1.1` in `raw_wire`.
4. `admit` accepts a client with no pin and no credentials and gives it an empty route (`traffic/capture.go:362-375`).
5. With `route.leg` nil, the upstream callback returns `t.upstream.Load()` (`traffic/traffic.go:481-484`). With no global proxy that is a direct dial with no task policy.

The result is HTTP access from the panel to loopback, metadata, other LAN hosts or the internet, outside task scope. The target gate does not help, because the approved CIDR covers the proxy address. The open proxy route existed at the base. The tool that can send it an absolute-form request from the panel is new.

**Mitigation:** use narrow target CIDRs that do not overlap Docker networks, or add block rules for the Docker subnets. Keep the scope firewall outside the VM.

**(c) WebFetch.** It used the same `EgressPolicy` with the same empty `Never` at the base. With capture on, WebFetch goes through the recording proxy with a pinned dial. The wire tools dial directly, or through the global proxy to the already checked IP.

### Q3

- **(a) Addresses.** `egressScopeFromTarget` has no address class check. `addScopeInternal` checks only syntax for `ip` and `cidr` (`db/task_scope.go:382-406`). The container proxy still refuses loopback, link-local and metadata through `Never`. The panel policy does not, so a 127.0.0.1/32 row opens panel loopback to RawHTTP and WebFetch on any port. If the request was raised by name only, the addresses are resolved after the click (`intercept/intercept.go:1592`). I did not trace whether those reach the `PinnedIPs` passed to the grant.
- **(b) Ports.** Rows hold kind, domain, net and value. `Check` validates the port range but passes only the host to `ResolveAndCheck` (`sandbox/policy.go:875`). An approval for port 443 therefore grants every port.
- **(c) Who can set it.** `grantPinnedTarget` has two callers, `server/intercept.go:440` and `server/intercept.go:531`, both behind `perm.Authenticated`. Turbo passes a nil grant (`intercept/intercept.go:1570`). The chat bridge uses `Decide`, also a nil grant (`intercept/intercept.go:1539`). The judge returns a decision and never calls this path. I found no agent tool that calls it. The flag is off by default in the UI.
- **(d) Anchors.** Rows are written as `manual` and approved. `operatorScopeGrants` reads `ip` and `cidr` rows but not `exact_host`. A single-IP row covers only itself. An approved CIDR target becomes a wide anchor, and Turbo can then promote anything inside it. Turbo still refuses hard-deny prefixes (`db/turbo.go:258`).

### Q4

- **Required.** `connectMCP` sends stdio servers to `connectTaskMCP` (`server/mcpdiscover.go:26-27`), which uses a per-task MCP container created by the runner. The path guard is absent there, but a write lands in that container or its mounts.
- **Exception.** The opt-in shared browser (`ARTEX_SHARED_BROWSER`, default false) runs on the panel. It is the only path with the guard.
- **Off.** `connectLocalStdioMCP` starts Playwright MCP on the panel host under the configured executor identity. The guard and the blocked-tool filter are both skipped, so a filename argument reaches Playwright. In this mode Bash also runs on the panel host, so this adds little.
- **Base.** The wrapping condition was the same. Commit ff4c3209 adds a guard for the shared browser only and opens nothing.

### Q5

- `AllowUnauthenticated` does not occur at the base. Commit a313d6eb added it.
- The shared browser uses the bare URL (`server/sharedbrowser.go`, `EnsureTask`). The private browser uses the authenticated URL, but its listener accepts bare clients too, because the flag is set for every listener.
- A local client can send HTTP and CONNECT requests that are recorded under that task.
- `browserTaskPinDial` still refuses loopback, link-local, metadata and LLM gateway addresses. It applies the task egress policy in required mode and the target gate when on.
- With the sandbox off and the gate off, private addresses such as the Docker gateway are allowed. A local process could already dial those itself.
- Sandbox workers cannot reach panel loopback directly.

### Q6

- `64:ff9b::a9fe:a9fe` and `2002:a9fe:a9fe::1` are not loopback, link-local, multicast, private or in the equality list. A Python check with 169.254.169.254, ::1 and fe80::1 as positive controls agrees. Go `netip` uses the same ranges for these classes.
- An exemption removes the approval question for that exact host and port. Only `PUT /api/target-gate/exemptions` stores one. A stored name whose AAAA answer has one of these forms is also not voided.

| Later control | NAT64 form | 6to4 form |
|---|---|---|
| Panel policy, required mode | Always refused (`sandbox/policy.go:628-631`) | Refused unless an IPv6 scope CIDR covers it |
| Container proxy | Refused | Refused (`sandbox/never.go:29`) |
| Task browser proxy | Refused by `IsNeverAllowedIP` | Refused by `IsNeverAllowedIP` |
| WebFetch, sandbox off | No later refusal found | No later refusal found |

The list itself grew in this range, which is an improvement.

## 3. Coverage

**Read in full:** `guard/guard.go`, `agent/webfetch.go`, `server/target_egress_grant.go`, `sandbox/never.go`, `intercept/target_exempt.go`, `internal/managementnet/addresses.go`.

**Read in the relevant parts:** `agent/wiretools.go`, `agent/sandbox.go`, `sandbox/policy.go`, `sandbox/docker.go`, `server/browser_proxy.go`, `server/sharedbrowser_guard.go`, `server/assembly.go`, `server/mcpdiscover.go`, `server/mcp_sandbox.go`, `server/sandbox.go`, `server/intercept.go`, `traffic/browser_proxy.go`, `traffic/capture.go`, `traffic/traffic.go`, `wire/rawhttp.go`, `db/turbo.go`, `db/task_scope.go`, `db/target_pins.go`, `intercept/intercept.go`, `intercept/target_gate.go`, `intercept/target_dial.go`, `docker-compose.yml`.

| Absence claim | Positive control |
|---|---|
| No wire tool name in `web/src` | The same page file matched `WebFetch` and `shell_open` |
| No wire tools at the base | Base search for `WebFetch` returned matches |
| `Never` not set on the panel | The same search found the fill in the egress proxy |
| `AllowUnauthenticated` absent at the base | Head search found it in three files |
| No other grant caller | The same search found both callers and the chat bridge `Decide` |

I saw no text addressed to an AI reviewer in the code I read. I did not run a dedicated search for it.

## 4. Not determined

1. **WebFetch body support.** Settled by the `NewWebFetch` source in the Norma fork at v0.4.14.
2. **The recording proxy path end to end.** I did not read the go-mitmproxy library. Settled by its handling of an absolute-form request, or by a test in a disposable VM.
3. **Another task's egress proxy.** A comment says it accepts any client that reaches it. I did not read its client check. If true, RawHTTP could borrow another task's scope through `capture-net`.
4. **Playwright filename handling.** Whether an absolute or parent path is accepted depends on the installed `playwright-mcp` version.
5. **Actual Docker subnets.** They depend on the host. Settled by `docker network inspect` on the VM, compared with the planned scope CIDRs.
