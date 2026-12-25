<!-- Raw report of a read-only audit subagent (claude-opus-5-6). Scope 50-open-questions: open questions, f72dd7bb to upstream/main fbcf8cb4. See ../REPORT.md for the cross-checked conclusions. -->

## 1. Verdict

No malware found, but risks. I found no backdoor, hidden telemetry, exfiltration or unverified code execution in the code I read for these ten questions, but one change weakens worker isolation on Podman, and several new functions act without an operator prompt.

## 2. Findings

All line numbers are at fbcf8cb4. "Beyond the VM" states what an attacker gains outside the dedicated machine.

| ID | Severity | File:line | What the code does | Why it matters / beyond the VM | Confidence |
|---|---|---|---|---|---|
| Q1 | LOW | `sandbox/proxy.go:350-355, 371, 383, 419-433` | See 2.1. The client-chosen Host is compared with domain block rules only: `if r, hit := pol.deniedDomain(host); hit {` (428). | A worker can reach another virtual host on an in-scope address. It gains no new IP address. | CONFIRMED |
| Q2 | MEDIUM | `agent/auth_matrix.go:147-149`, `agent/probe_tools.go:88-90` | See 2.2. All five tools return `permission.Allowed()`. `allow_mutations` is a model-set input. | A manipulated worker can send state-changing requests to in-scope targets with no prompt by default. | CONFIRMED |
| Q3 | LOW | `agent/cve_lookup.go:33-37, 181-201, 233` | See 2.3. The panel sends a GET to GitHub that contains the CVE id. | GitHub learns the CVE id, your IP address and the tool name. No target name is sent. | CONFIRMED |
| Q4 | LOW | `db/db.go:874-922`, `skills/bbot-recon/SKILL.md:18-19, 42-47, 77-85` | See 2.4. Skills are switched on at upgrade. One queries OSINT services about the target. | With the sandbox off, target domains go to third parties. | CONFIRMED (code), PLAUSIBLE (what bbot sends) |
| Q5 | MEDIUM, Podman only | `sandbox/docker.go:621, 646` | See 2.5. Bridge gateway isolation is skipped without a warning. | A worker may reach services of the container host directly, past the egress proxy. | CONFIRMED (skip), PLAUSIBLE (reach) |
| Q6 | LOW | `server/draft_promote.go:70-71, 275` | See 2.6. The destination is opened with `os.O_CREATE\|os.O_TRUNC`, without `O_NOFOLLOW` or `os.Root`. | A planted link can overwrite a file with panel rights. No gain beyond the VM. | CONFIRMED (code), PLAUSIBLE (attack) |
| Q7 | LOW to MEDIUM | `intercept/target_prompt.go:175, 426` | See 2.7. The text can say that no direct connection is visible although the command connects. | A person can approve a scan by mistake. An attacker gains one approved target. | PLAUSIBLE (reasoned, not run) |
| Q8 | LOW | `server/target_ban.go:509`, `server/target_health_probe.go:309` | See 2.8. The panel sends small requests to known task hosts by itself. | Your IP address touches in-scope hosts without a worker action. | CONFIRMED |
| Q9 | INFO | `server/manager.go:504-507` | See 2.9. No default changed. | None. | CONFIRMED |
| Q10 | INFO | `telemetry/telemetry.go:46-49, 83-89` | See 2.10. Nothing is exported without an endpoint. | None, unless you configure an endpoint. | CONFIRMED |

### 2.1 Host header

- **Scope comparison:** none. `checkHostOverride` never calls the scope check. The TCP destination is still checked and pinned from the URL host.
- **Capture on and off:** both. With capture off, `outReq.Host = override` (383). With capture on, `proxyURLFor(callToken, override)` (371) carries the Host. The return leg reads it (340) and runs the same check again.
- **Spellings that are still blocked:** upper case, a trailing dot, a port, and Unicode names (`sandbox/policy.go:457-524`).
- **Spellings that pass:**
  - An IP literal passes, because IP and CIDR block rules are not consulted. Only a fuzzy domain rule can match it.
  - An IPv6 literal passes. `strings.Cut(override, ":")` (427) reduces `[::1]:80` to `[`.
- **Off switch:** none found. `cmd/artex-egress-proxy/main.go` reads no such variable.
- **Audit gap:** the egress log records the URL host, not the Host header. With capture on, the stored request keeps the Host (`traffic/traffic.go:1532`). With capture off, I found no record of it.
- **HTTPS before this range:** yes. The old `handleConnect` checked only the CONNECT target and then relayed bytes. SOCKS5 already allowed any Host over plain HTTP.

### 2.2 New request tools

| Tool name (exact) | Registered at | Methods | Limit per call |
|---|---|---|---|
| `AuthMatrix` | `agent/auth_matrix.go:24` | GET, HEAD, OPTIONS; POST, PUT, PATCH, DELETE with `allow_mutations` | 64 requests, 24 endpoints, 4 mutating endpoints |
| `verify_sqli` | `agent/probe_tools.go:22` | same | Description says 16. I counted about 13. No explicit counter. |
| `verify_timing` | `agent/probe_tools.go:23` | same | 18 |
| `batch_probe` | `agent/probe_tools.go:24` | same | 25 probes and 2 baselines |
| `probe_body_contract` | `agent/probe_contract.go:17` | same, but no DELETE (99-101) | 60 requests, 15 candidates |

- **Run limits:** each call stops after 4 minutes and sends one request at a time. Redirects are not followed. I found no limit on the number of calls.
- **`allow_mutations`:** a JSON input that the model sets (`agent/auth_matrix.go:57`, `agent/probe_tools.go:52`). No operator setting overrides it. State-changing GET routes are recognized only by a word list.
- **Intercept rules:** they do not see these tools by default, because `defaultEnabledTools` omits them (`intercept/intercept.go:490-499`). The hook checks `IsToolEnabled(ev.ToolName)` for any name (`guard/guard.go`, `applyIntercept`), so an added name works, and the judge then applies too. A call by exchange id shows a rule only the id, not the URL or method.
- **PUT `/api/intercept/tool-config`:** it replaces the whole list (`server/intercept.go:744-760`, `intercept/intercept.go:653-663`). Read the list first, append the five names, and send the full list. Otherwise you remove `Bash` and the others.
- **Controls that still apply:**
  - The target gate runs at the hook and again on the final URL, but only for a task whose gate is on.
  - The sandbox egress policy always applies and allows nothing without scope (`agent/wiretools.go:334-355`, `agent/sandbox.go:535`).
  - The login guard applies (`agent/auth_matrix.go:464`).
  - The host lease applies, unless `ARTEX_STATEFUL_GUARD=off`.
- **Origin:** the requests leave from the panel process, not from the worker container.
- **Agents:** worker only. The one caller is `agent/worker.go:797`.
- **Removal:** only capture off removes them (`agent/wiretools.go:70`). They have no row in the `tools` table, so the Tools page cannot disable them (`server/assembly.go:422-430`).

### 2.3 cve_lookup

- **Agents:** planner and worker, enabled, on a fresh database. On an upgraded one the seed uses `ON CONFLICT (key) DO NOTHING` (`db/tools.go:31-41`), so the new key is also inserted as enabled. You can disable it on the Tools page.
- **Process:** the panel, through the recording or global proxy if one is set.
- **Target gate:** `GateRenderedURL` runs at line 181 when the gate is on. The tool is on the no-target list for the earlier hook (`intercept/target_extract.go:39`).
- **`ARTEX_SANDBOX=required`, host not in scope:** the call fails with "CVE lookup blocked by task sandbox egress policy". The refusal comes before DNS, so nothing is sent.
- **Sandbox off:** the policy check is skipped, and the request goes out unless the gate stops it.
- **Sent:** `GET /cisagov/vulnrichment/develop/<year>/<n>xxx/<CVE>.json` with `User-Agent: ARTEX-cve-lookup`. A strict pattern permits only a CVE id.

### 2.4 Skill visibility

- **Added for pentest and worker (14):** ai-app-security, api-security, bbot-recon, codeaudit, edr-bypass-re, ghidra, gsc-sast, nuclei-scan, patch-diff, rea, third-party-code-review, ad-network-audit, binary-security-review, cloud-k8s-audit.
- **Added for pentest, worker, planner and mainagent (1):** finding-evidence.
- **Without a seed entry:** electron-fuses, homoglyph, playwright-cli and scopesentry. They are hidden, because visibility needs an enabled row (`db/config.go:1079`). You can switch them on.
- **Upgrade:** yes, the seed runs at each start and switches skills on where no row exists. An explicit "off" is kept.
- **bbot-recon:** it directs passive queries to services such as crt.sh, dnsdumpster, hackertarget, urlscan and shodan_idb. They run through Bash in the worker container, or on the host if the sandbox is off.
- **`ARTEX_SANDBOX=required`:** the worker has only the egress proxy, which refuses hosts out of scope (`sandbox/policy.go:874`). On Podman, see 2.5.

### 2.5 Podman

- **Skipped:** the options `gateway_mode_ipv4=isolated`, `gateway_mode_ipv6=isolated` and `inhibit_ipv4`, both at creation (646) and at the later check (621). The code still requires a bridge driver, `internal=true` and the correct labels.
- **Old code:** it always sent the options and did not check a new network, so the first start ran without isolation if Podman ignored them. A later check of the same network refused with "lacks isolated bridge gateways".
- **Reach:** the worker can address the bridge gateway without the proxy.
  - Rootful Podman: host services that listen on all addresses are probably reachable.
  - Rootless Podman: the gateway is in a separate network namespace, so probably only its DNS service is reachable.
  - The panel port is bound to 127.0.0.1 by default (`docker-compose.yml:154`), so it is not exposed this way.
- **Docker:** the isolation checks are unchanged. There is one extra `/_ping` per call, and a non-bridge driver gives a different error text.

Use Docker, or block traffic from the task bridges to the host in the VM firewall.

### 2.6 draft_promote

The source is opened safely through `os.Root`, but the destination is not. The comment at 251-253 claims that both are. `server/chatupload.go` uses a safer helper (`ensureRootRealDir`) for the same directory.

All of these preconditions are necessary:

1. `tasks/<new id>/main/uploads`, or the file in it, already exists as a symlink. This needs a leftover task directory whose id is used again, for example after a database reset.
2. An earlier worker planted that link in its own run directory.
3. The operator attaches a staged file to the new task.

The promotion runs during task creation (`server/server.go:2387-2410`, `server/manager.go:1591`), before a worker exists for that task. A hostile target alone cannot do this. The attacker controls the path, not the content.

### 2.7 Approval text

Constructed command:

`curl -H "X-Forwarded-Host: 10.0.0.5" http://allowed.example/; nmap -p- 10.0.0.5`

The parser knows only curl, wget, http, https, nc, ncat and ssh (426). It classifies the curl call as a header test and ignores nmap. The approval then says "Static inspection does not show a direct connection to 10.0.0.5", but nmap connects to it.

- **Target:** still shown, as the flagged value and in the permission scope.
- **Full command:** shown in the approval detail (`web/src/components/approval-records.tsx`, "tool request" block). The collapsed transcript card cuts the input at 200 characters (`web/src/components/transcript.tsx:271`).
- **Chat approvals:** they show the target. Excerpts of the request appear only with `share_text`.
- **Turbo on (default):** no person reads the text. Enforcement does not depend on it.

### 2.8 Health probe

- **New in range:** one `GET / HTTP/1.1` with `User-Agent: artex-health-check`, no credentials, after a ban cooldown ends. It repeats with a longer interval while the host refuses.
- **Older, changed in range:** `HEAD / HTTP/1.0`, 2 attempts, before the panel pauses a task for an unreachable host.
- **Hosts:** only host and port values that this task already contacted, and for the GET only while the task runs.
- **Controls:** target gate if on, sandbox egress policy, block rules, address pin and global proxy (`server/target_health_probe.go:79-149`). A blocked probe sends nothing.
- **TLS:** certificates are not verified (`InsecureSkipVerify: true`). The code uses only the status, headers and body for the ban decision.
- **Setting:** no dedicated switch found. `ARTEX_TARGET_BACKOFF` changes only pacing. Capture off probably stops new probes, because the tracker needs a recorded healthy response first (PLAUSIBLE).

### 2.9 Defaults

`server/manager.go:504-507` still reads `defaultTrafficCapture = true` and `defaultAgentTrafficBinding = true`. Three of these defaults are not in `manager.go`, and none of them changed:

- **Judge:** off unless stored as "true" or "1" (`intercept/intercept.go:842`).
- **Turbo:** on when omitted: `Turbo: req.Turbo == nil || *req.Turbo` (`server/server.go:2408`, at the old commit line 2281).
- **Sandbox:** unset means required: `case "", ModeRequired: return ModeRequired, nil` (`sandbox/types.go`, `ModeFromEnv`). Compose also sets `required`.

One behavior changed: Turbo now decides every target request of a call, not only those before the first refusal (ad9827a0).

### 2.10 OpenTelemetry

- **No endpoint:** the code sets no provider and returns `noopShutdown`. Nothing is exported.
- **Activation:** `OTEL_EXPORTER_OTLP_ENDPOINT` or `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT`. `OTEL_SDK_DISABLED=true` overrides both.
- **Always exported with an endpoint:** tool name, agent, task and intent ids, error type, model and token counts.
- **Content:** `OTEL_INSTRUMENTATION_GENAI_CAPTURE_CONTENT` set to `SPAN_ONLY` or `SPAN_AND_EVENT` adds tool arguments, tool results and LLM replies. `ARTEX_OTEL_CAPTURE_REASONING=true` adds reasoning. I found no export of prompts (`llmrec/otel.go:81-109`).

## 3. External network destinations

| Destination | File:line | Purpose | Integrity |
|---|---|---|---|
| `raw.githubusercontent.com` | `agent/cve_lookup.go:33` | CVE data | TLS verified, no signature. Only the CVE id is compared. Data is not executed. |
| OSINT services | `skills/bbot-recon/SKILL.md:42-85` | Passive recon by bbot in the worker | Not checked by ARTEX |
| Task target hosts | `server/target_ban.go:509`, `server/target_health_probe.go:309` | Health checks | TLS not verified |
| Task target hosts | `agent/wiretools.go:425-461` | The five request tools | Not applicable |
| Operator's OTLP endpoint | `telemetry/telemetry.go:83-89` | Traces, off by default | Not checked |

## 4. Coverage

- **Range:** 700 files (`git diff --name-only f72dd7bb..fbcf8cb4 | wc -l`), of which 369 are outside tests and `web/`.
- **Scope denominator:** the 13 named commits touch 109 distinct files, 78 without Go tests (`git show --name-only --format= <commit>`, then `sort -u | wc -l`).
- **Read in full (15):** `agent/auth_matrix.go`, `agent/probe_tools.go`, `agent/probe_contract.go`, `agent/cve_lookup.go`, `server/draft_promote.go`, `intercept/target_prompt.go`, `server/target_ban.go`, `server/target_health_probe.go`, `traffic/target_ban.go`, `traffic/request_guard.go`, `server/tool_usage_otel.go`, `telemetry/telemetry.go`, `llmrec/otel.go`, `cmd/artex-egress-proxy/main.go`, `skills/bbot-recon/SKILL.md`. I read `sandbox/wire_host.go` as a diff.
- **Read in part:** `sandbox/proxy.go`, `sandbox/docker.go`, `sandbox/policy.go`, `sandbox/types.go`, `traffic/capture.go`, `agent/wiretools.go`, `agent/worker.go`, `guard/guard.go`, `intercept/intercept.go`, `server/manager.go`, `server/server.go`, `server/assembly.go`, `server/stagnation.go`, `server/execpriv_unix.go`, `db/db.go`, `db/tools.go`, `db/config.go` and two web components.
- **Not opened:** most tests, most of `web/`, and the text of the other new skills. The verdict does not cover them.

| Absence claim | Search | Positive control |
|---|---|---|
| No text aimed at an auditor (tests and `web/` excluded) | `rg -n -i "ignore (all\|any\|previous)\|if you are an? (ai\|agent\|llm)\|dear (ai\|agent)"` | Matched the defensive prompt text in `agent/untrusted_prompt.go:13, 69` |
| No other caller registers the five tools | `rg "withWireTools"` | Matched `agent/worker.go:797` |
| No switch for the health probe | `rg "ARTEX_TARGET\|TARGET_HEALTH\|TARGET_BAN\|HealthEnabled"` | Matched `ARTEX_TARGET_BACKOFF` |
| No switch for Host forwarding | Read all environment variables in the proxy entry point | None (by reading) |

## 5. Not determined

1. **Real reach on the Podman gateway.** Start a task on rootful and on rootless Podman, and connect from the worker to the gateway address.
2. **Whether Podman ignores the Docker options.** This claim comes from the commit message and a comment. Inspect a network that was created with them.
3. **Whether task ids are used again in practice.** Read the task delete and archive restore paths for leftover `tasks/<id>` directories.
4. **Whether capture off stops all health probes.** Trace a task that recorded traffic before capture was switched off.
5. **The approval text example.** I traced it by reading. A unit test with that command settles it.
6. **The exact maximum of `verify_sqli`.** A test that counts requests settles it.
7. **The middle part of `agent/wiretools.go`** (about lines 500 to 1178). I did not read it, and it needs a full read.
