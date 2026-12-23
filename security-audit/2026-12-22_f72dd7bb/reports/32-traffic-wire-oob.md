<!-- Raw report of a read-only audit subagent (claude-opus-5-6). Scope 32-traffic-wire-oob: upstream update review, 9c5069c6 to upstream/main f72dd7bb. See ../REPORT.md for the cross-checked conclusions. -->

# U32: capture proxy, raw wire tools, callbacks

## 1. Verdict

No malware found, but risks: I found no backdoor, phone-home, hidden listener, download or obfuscated payload in this scope. The main risks are new raw HTTP tools that run in the panel process outside the approval rules, and plaintext traffic capture that is now on by default.

**Merge with conditions.** Conditions:
- Put `RawHTTP` and `RaceHTTP` under the approval rules.
- Give the panel-side egress policy the runner's never-reach list.
- Set a traffic retention period, or turn capture off.

## 2. Findings

### Risks

| ID | Severity | Commit | Location | What the code does | Why it matters and attacker gain | Confidence |
|---|---|---|---|---|---|---|
| U32-01 | HIGH | 168fa124 | `agent/wiretools.go:528-530`, `agent/wiretools.go:1131-1133`, `intercept/intercept.go:451-461` | Both wire tools return `permission.Allowed()`. `defaultEnabledTools` lists `"Bash", "WebFetch", "web_search"` and others, but not `RawHTTP` or `RaceHTTP`. `guard/guard.go` runs rules and the fallback judge only for enabled tools. | User ask rules, deny rules and the LLM judge never see these calls. The agent can send any method and body to an in-scope target with no human, although a matching `curl` would be checked. The web UI has no entry for either tool, so only a `PUT` of `enabled_tools` can add them. Gain beyond the VM: destructive requests to in-scope systems outside the approval model. The target gate (when on), egress scope and domain/IP block rules still apply. | Confirmed |
| U32-02 | MEDIUM | 168fa124 | `agent/wiretools.go:348-383`, `agent/sandbox.go:527-557`, `sandbox/policy.go:603-640` | The dial leaves from the panel process. The panel policy never fills `Never`. Only `cmd/artex-egress-proxy/main.go:52` does. The panel policy itself refuses only 100.64.0.0/10 and its IPv6 forms. | For worker traffic, the runner also blocks loopback, metadata, the egress and capture networks, and Docker bridge gateways. For `RawHTTP`, a broad scope CIDR opens them. A scope of `172.16.0.0/12` or `192.168.0.0/16` can overlap the Compose networks. Raw bytes could then reach the runner API, PostgreSQL and the Docker host gateway. These services still require their token or password. Turbo refuses loopback, link-local and metadata, but not Docker subnets. WebFetch already had this path. New here are arbitrary methods, bodies and raw bytes. Gain: mostly inside the VM. | Missing list confirmed. Exploit path plausible |
| U32-03 | MEDIUM | c60d8e83 | `server/manager.go:422-423`, `traffic/traffic.go:4`, `server/traffic_retention.go:25-32` | `defaultTrafficCapture = true` and `defaultAgentTrafficBinding = true`. The store is `Full capture, plaintext (no redaction)`. Retention returns `0` (keep forever) when unset. | See "Data recorded by default" below. Gain: a copy of the data directory or a backup exposes live target sessions. | Confirmed |
| U32-04 | MEDIUM | 2da648a8, 10cd3e4d, f7f350f6 | `wire/rawhttp.go:263-268`, `wire/attack_v2.go:273-274`, `agent/passive_signals.go:389-402` | `raw_wire` is sent unchanged. Desync parts set `AllowArbitraryHost = true`. Only the connection URL is checked. | The socket stays pinned to the approved address, so a Host header cannot redirect the dial to loopback or metadata. The Host header and request path can still name an out-of-scope virtual host on a shared ingress or CDN. URL block rules see the declared URL and any full URL in the input, not the raw request path. Target responses supply `candidate_vhosts`, and the prompt tells the agent to test them. Gain: a hostile target can steer requests at third parties behind the same ingress. | Confirmed |
| U32-05 | LOW | f9e6920c | `traffic/capture.go:833-841`, `traffic/traffic.go:442`, `traffic/traffic.go:476-485` | The fix covers `dialHTTPUpstreamProxyWithTLS`. Captured connections without a pin hand the proxy URL to go-mitmproxy, which runs with `SslInsecure: true`. | An on-path attacker between the VM and an HTTPS global proxy may still read proxy credentials on that path. | Plausible. Library source is absent |
| U32-06 | LOW | 11bb7cac, 95c5cea7 | `traffic/bash_preempt.go:25`, `traffic/bash_preempt.go:484-493`, `server/stagnation.go:477` | After 80 identical responses on one endpoint, the proxy cancels the Bash command and answers with its own 429. Sustained transport failure can pause the task. | Target content can trigger both. A target can stop a scan early and hide results. The kill is limited to one command. Gain: test evasion only. | Confirmed |
| U32-07 | LOW | bd4c3f9a | `oob/listener.go:34`, `oob/listener.go:96-105`, `oob/oob.go:252` | Opt-in plain HTTP listener on the configured address. A 128-bit token in the path is the only check. | `:port` binds all interfaces. Probes are never freed, so the 1024 limit lasts until restart. A token holder can add up to 256 bytes of filtered path text to a high-priority LLM signal. Gain: weak prompt injection. | Confirmed |
| U32-08 | LOW | a313d6eb | `server/browser_proxy.go:72` | `AllowUnauthenticated: true` for every caller, although the config comment says Playwright clients should leave it false. | A local process in the panel container can use the task's loopback proxy and plant false evidence. Browser egress checks still apply. No gain beyond the VM. | Confirmed |
| U32-09 | LOW | 168fa124 | `agent/wiretools.go:589`, `agent/wiretools.go:1214` | Wire tools do not call the noise governor that WebFetch uses (`agent/webfetch.go:89`). | A `quiet` noise profile does not limit a 256-request race. Gain: possible overload of a fragile target. | Confirmed |

**Data recorded by default (U32-03)**
- Content: full request and response heads and bodies, including `Authorization` headers, cookies and submitted passwords.
- Location: `<data>/traffic/_index/index.sqlite` (mode 0600) and `<data>/traffic/_blobs/sha256` (directories 0700, files 0600).
- Existing installations that never saved the setting change on upgrade.
- Evidence copies survive retention until the finding is deleted, according to the changelog.
- With binding on, the report agent reads recorded traffic, so it can go to the configured LLM provider.

### Fixes and neutral changes

| ID | Severity | Commit | Location | Result |
|---|---|---|---|---|
| U32-10 | INFO FIX | b9ab6a62 | `traffic/har.go:453-496` | Partly complete. `https://user:12/x@host` still keeps the credential, and the test records this as a known limit. It covers URL userinfo only, not headers. |
| U32-11 | INFO FIX | 935d30f4 | `traffic/traffic.go:2122` | Complete for wildcards. Before, deleting host `%` matched every host. Deletion is still by substring, so `a.com` also deletes `aa.com`. This is not a masking fix. |
| U32-12 | INFO FIX | 3993208a | `traffic/ai_surface.go:118`, `traffic/producer_consumer.go:262` | Complete. It corrects port filtering and is not a credential fix. |
| U32-13 | INFO FIX | c60d8e83 | `traffic/task_scope.go:46-55` | Agent traffic tools now read only their own task's traffic and fail closed without a task. |
| U32-14 | INFO FIX | a313d6eb | `server/browser_proxy.go:86-174` | Improves control. Browser egress refuses loopback, link-local, metadata and LLM gateways, and pins DNS. Outside `ARTEX_SANDBOX=required` with the target gate off, private addresses stay reachable. |
| U32-15 | INFO | 62872747 | `extension/background.js:172-185` | No new permission, host or destination. Redirect hops, including their headers, now go to the same configured server. Login redirects can carry session cookies and codes. |
| U32-16 | INFO | b6eb1359, 7777eef7, 3bd159f7 | `traffic/causal.go`, `traffic/stagnation.go`, `traffic/deception.go` | In-memory or read-only analysis. None of it blocks or alters traffic. "Quarantine" only labels and down-ranks routes, so a target can influence ranking. |

**Dial path for all raw tools**
- `RawHTTP`, `RaceHTTP`, `h2_single_packet`, desync and WAF probes all use `wirePolicyDial`.
- It checks the egress policy, pins one resolved address, then applies the target gate if it is on.
- No wire tool follows redirects.
- An IP literal must be inside a scope CIDR.
- `h2_single_packet` and structured requests reject a Host header that differs from the URL.
- Target TLS is verified.
- Without `ARTEX_SANDBOX=required` there is no task policy, so these tools refuse every target.

No text in this scope addresses an auditor or a reviewing agent.

## 3. Changed defaults and new switches

| Switch | Location | Default |
|---|---|---|
| `traffic_capture` | `server/manager.go:422` | **On** (was off). A settings read error gives off. |
| `agent_traffic_binding` | `server/manager.go:423` | **On** (was off) |
| `RawHTTP`, `RaceHTTP` for workers | `agent/wiretools.go:64-69` | Present whenever capture is on, so now on by default |
| `ARTEX_GLOBAL_EGRESS_PROXY_INSECURE_TLS` | `traffic/capture.go:838` | Unset means verify (was always skip). `1` skips. A self-signed HTTPS proxy fails after the upgrade. |
| `ARTEX_BASH_PREEMPT_REPEAT` | `traffic/bash_preempt.go:24-25` | 80. `0` or `off` disables it. |
| `ARTEX_STAGNATION_REPEAT` | `traffic/stagnation.go:20-21` | 25 |
| `ARTEX_OOB_MODE`, `ARTEX_OOB_HTTP_ADDR`, `ARTEX_OOB_PUBLIC_BASE_URL` | `oob/oob.go:29-31` | Off until both address and base URL are set |
| SQLite columns `incomplete`, `wire_error` | `traffic/traffic.go:710` | Added at startup, no data removed |

## 4. External network destinations

No fixed external host was added.

| Destination | Location | Purpose | Integrity |
|---|---|---|---|
| In-scope target | `agent/wiretools.go:348` | Raw HTTP tools | TLS verified |
| In-scope target | `server/target_health_probe.go:278` | Automatic `HEAD` probe before a pause, gated | TLS not verified, only the status is used |
| Operator's global proxy | `traffic/capture.go:825` | Egress route | TLS verified, except as in U32-05 |
| Operator's ARTEX URL | `extension/background.js` (`flush`) | Traffic upload with a bearer token | Depends on the URL scheme |

- The OOB feature contacts no external service. Its tool text tells the agent not to use public callback services.
- The shared browser now starts with `--disable-background-networking`, and its task proxy drops several Google background hosts.
- New listeners are the per-task browser proxy on `127.0.0.1` with a random port, and the opt-in OOB listener.
- The runner gained one authenticated route, `POST /v1/tasks/{id}/exec/{exec_id}/cancel`.

## 5. Coverage

**Denominator:** 67 files, from `git diff --name-only 9c5069c6 f72dd7bb -- traffic wire oob evidence extension | wc -l`. Of these, 34 are product files and 33 are tests.

- **Read in full (34 of 34 product files):** all 4 `wire/` and both `oob/` files, both `evidence/` files, `extension/background.js`, and 25 `traffic/` files. New files were read whole and changed files as diffs.
- **Tests (33):** pattern search only, except the `traffic/har_test.go` diff, which I read. I searched for URLs, `exec.Command`, `os.WriteFile`, `os.RemoveAll`, `net.Dial` and `base64`. URL hits were mostly reserved test names, loopback and private addresses. A few real public names, such as `github.com` and `clients2.google.com`, also appear. I did not trace whether any test contacts them.
- **Read outside the scope to judge callers:** all of `agent/wiretools.go`, `server/oob.go`, `server/browser_proxy.go`, `server/stagnation.go` and `server/target_health_probe.go`. I read parts of `guard/`, `intercept/`, `sandbox/`, `docker-compose.yml` and the 11bb7cac changes.
- **Not opened:** `extension/popup.js` and `extension/popup.html`, both unchanged.

| Absence claim | Search | Positive control |
|---|---|---|
| No process execution in new packages | `os/exec`, `exec.Command`, `syscall`, `unsafe` in `wire`, `oob` and the new `traffic` files: 0 | `os.Getenv` in the same command: 6 hits |
| No hard-coded external host | `https?://` in product files: only localhost, documentation and placeholder hosts | Same pattern hit `traffic/traffic.go:763` |
| No external OOB service | `interact.sh`, `ceye`, `burpcollab`, `oast.`: 0 | `dnslog` in the same command: 2 text hits |
| No long encoded blob | `[A-Za-z0-9+/=]{120,}`: 0 | No separate control was run |
| Wire tools missing from the UI | `RawHTTP` or `RaceHTTP` in `web/src`: 0 | `WebFetch` in `web/src`: 39 hits |
| No text aimed at reviewers | `ignore previous`, `as an ai`, `auditor`, `reviewer` | Hit an unrelated test string |

## 6. Not determined

1. **go-mitmproxy v1.9.5 and HTTPS upstream proxies (U32-05).** The module source is not on this machine. Reading its upstream dial code would settle it.
2. **Overlap of Docker subnets with your scope (U32-02).** Compare `docker network inspect` output with the planned scope CIDRs.
3. **Memory use on deeply nested HTML.** The response comparison in `traffic/stagnation.go:454` builds long paths per node. I expect the pinned `golang.org/x/net` v0.64.0 to cap nesting, but I could not read it here.
4. **How much recorded traffic reaches the LLM provider.** This depends on the report agent's behaviour. A test run with LLM recording on would show it.
