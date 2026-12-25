<!-- Raw report of a read-only audit subagent (claude-opus-5-6). Scope 45-sandbox-intercept-egress-wire: update review, f72dd7bb to upstream/main fbcf8cb4. See ../REPORT.md for the cross-checked conclusions. -->

# Update review 45: sandbox, intercept, egress, wire (`f72dd7bb..fbcf8cb4`)

## 1. Verdict

No malware found but risks: I saw no backdoor, phone-home, hidden download, persistence or obfuscated payload in the changed non-test code. The changes mostly tighten egress. The exceptions are a dropped isolation check on Podman, a Host header that workers now control through the egress proxy, softer approval wording in one case, and new agent tools that sit outside the default rule list.

## 2. Findings

No finding is CRITICAL or HIGH.

| ID | Severity | File:line | What the code does | Why it matters beyond the VM | Confidence |
|---|---|---|---|---|---|
| U45-1 | MEDIUM with rootful Podman; not applicable with Docker | `sandbox/docker.go:621`, `sandbox/docker.go:646` (commit `85cd2520`) | `if internal && !b.isPodman(ctx) && (existing.Options[bridgeIPv4Mode] != "isolated" ...`. On Podman, the isolated-gateway options are not sent and the check on reuse is skipped. The commit message says Podman "silently drops" these options, so the isolation never worked there. The old code refused to reuse such a network; the new code accepts it. | A worker may reach services on the bridge gateway address directly, without the egress proxy, its scope or its log. The gain is access to services of the machine that runs Podman. It gives no new route to the segment by itself. | Code change confirmed. Reachability plausible, not tested. |
| U45-2 | LOW | `sandbox/proxy.go:351`, `sandbox/proxy.go:383`, `sandbox/proxy.go:422`, `sandbox/wire_host.go:110` (commit `fbcf8cb4`) | The egress proxy now forwards a client-chosen Host on plain HTTP: `outReq.Host = override`. `checkHostOverride` refuses only names that a domain block rule matches. It does not compare the Host with the scope. | On a shared reverse proxy or CDN, a steered worker can address another tenant with plain `curl`. The connection still goes to the approved address. The egress audit entry names only the URL host (`sandbox/proxy.go:416`), so the log does not show the other tenant. Tunnels could already carry any Host. | Confirmed |
| U45-3 | LOW | `intercept/target_prompt.go:143`, `:157`, `:174-175` (commit `8c283998`) | The approval text is built from recognised clients (curl, wget, http, nc, ncat, ssh). If the flagged host is in a curl header and is also contacted by, for example, a Python part of the same command, the header branch wins. The text then says "this is request data, not an explicit connection destination" and "Static inspection does not show a direct connection". | A steered agent can make a request for a new host look harmless. Approval still pins the target. The text asks the operator to inspect the full arguments. | Confirmed by tracing the code; not run |
| U45-4 | MEDIUM (extends N1) | `intercept/intercept.go:490-499`, with `agent/wiretools.go:73-74` | The default rule list is unchanged and still lacks `RawHTTP` and `RaceHTTP`. `withWireTools` now also adds `authMatrixTool`, `verifySQLiTool`, `verifyTimingTool`, `batchProbeTool` and `probeBodyContractTool`. None is in the default list. | More request-sending tools that ask and deny rules do not see by default. The tools themselves are outside my scope; I did not read their handlers. | List and registration confirmed. Behaviour of the five tools not reviewed. |
| U45-5 | LOW | `egress/backoff.go:49`, `egress/backoff.go:22`, `traffic/pace.go:97` (commit `ffca91cc`) | A new per-host backoff is on unless `ARTEX_TARGET_BACKOFF` is off. A target that answers 429, or 503 with `Retry-After`, can hold each request for up to 30 seconds. | A target can slow the test. This adds to N15. No host impact. | Confirmed |
| U45-6 | LOW | `intercept/target_request.go:239-256` (commit `ad9827a0`) | In Turbo, a refused target no longer stops the loop: `refuse(blocked(...))`. The other targets of the same call are still decided. | A call that ends blocked can still leave approvals for its other hosts. Block rules still win. | Confirmed |
| U45-7 | INFO | `intercept/stateful_guard.go:1019` (commit `adb07aa9`) | `sqlmapDirectMode` treats `sqlmap -d <connection string>` as non-HTTP, so it needs no mutation lease. | The lease limits concurrency and is not an approval. sqlmap in this mode can still change a database. | Confirmed |
| U45-8 | INFO | `sandbox/runner.go:62`, `sandbox/runner.go:214`; caller `server/sandbox_release.go:253` (commit `21f40896`) | New route `DELETE /v1/tasks/{id}/idle`, behind `withAuth`. The panel removes sandboxes of paused tasks after 30 minutes idle. `docs/SANDBOX.md` says workspace files stay. | State in the container outside the workspace is lost. Default on. | Route confirmed. Retention of files taken from the docs. |

**Checked and not a finding**
- `reclaimTaskNetworks` (`sandbox/docker_network_reclaim.go:34`) deletes only networks that carry the runner label, match the task name, are tracked, and have no container attached. It checks this again under the task lock and deletes by ID.
- `ensureExecWorkdir` (`sandbox/docker.go:2276`) runs `mkdir` as the worker user through the Landlock wrapper. It rejects paths outside `/workspace`.
- `wire/chunked.go` parses response bytes only. It opens no connection and writes no file.
- `idna` mapping of scope names (`sandbox/policy.go`) adds only the ASCII form of the same name. It refuses results that are IP literals.

### Base findings that touch this scope

| Base | Status | Evidence |
|---|---|---|
| N1 | **Worse** | Default list unchanged (`intercept/intercept.go:490`). Five more tools are registered (U45-4). Login-lockout checks were added to the wire tools (`agent/wiretools.go`, commit `b750e3f2`), but these are not approvals. |
| N2 | **Partly reduced** | Commit `8be0e9b6`: the panel-side policy now refuses cloud metadata in every scope (`sandbox/policy.go:652`). A name that resolves to an address of the panel's own interfaces needs a covering CIDR (`sandbox/policy.go:736`). The panel still has no Docker-network never list: only `cmd/artex-egress-proxy/main.go:52` fills it. A broad approved CIDR such as `172.16.0.0/12` still opens those networks. The recording proxy still admits a client with no credentials (`admit` in `traffic/capture.go` falls through to an empty route), so the relay step stays open. |
| N3 | **Worse** | Unchanged for `raw_wire`. Workers now have the same ability through the proxy (U45-2). |
| N4 | Left, for my paths | No change in scope. I did not re-check the capture default. |
| N7 | **Slightly reduced** | `server/target_egress_grant.go` is unchanged. A metadata address granted by the tick is now refused on the panel side too. |
| N10 | Not in scope | Not checked. |
| N11 | **(e) fixed, (f) reduced, (d) not shown fixed, (a) and (b) left** | (e) `intercept/target_exempt.go:61`, commit `8be0e9b6`. (f) The 6to4 list now follows the shared list, which gained `192.0.0.192`. (a), (b) `intercept/argv_compound.go` and `intercept/alwaysallow_denylist.go` have no diff. (d) `intercept/stateful_guard_oneliner.go` has no diff; related flag parsing improved in `d6055a4e`. (c) is outside my scope. |
| N13 | **Left** | The timeout case still runs before the verdict (`intercept/intercept.go:1048`). |
| N15 | **Extended** | U45-5. |

N5, N6, N8, N9, N12, N14 and N16 have no change in the four directories that affects them. I did not check them elsewhere.

### Commits that change a security boundary

| Commit | Author | Change | Direction |
|---|---|---|---|
| `8be0e9b6` | BaaRai | Metadata list, own-interface check, tunnel limit of 1024, 15-minute idle close, TRACE and TRACK refused | Tighter |
| `fbcf8cb4` | BaaRai | Worker Host header kept on plain HTTP | Wider |
| `85cd2520` | dudu | Podman bridge check skipped | Wider on Podman |
| `465826cb` | Adrián Santamaría | Unicode scope names match their ASCII form | Neutral |
| `e6f60525` | MADHAV | A proxy failure is no longer reported as a policy refusal; the request still fails | Neutral |
| `ad9827a0` | zildjiean | Turbo decides every target of a call | Slightly wider |
| `8c283998` | Lenin Mookiah | New approval text | Mixed |
| `c177567a` | Jykroo | A human target decision wakes the planner; Turbo decisions do not | Neutral |
| `b7120f41`, `1bb7dd00`, `d6055a4e` | MADHAV | More commands read as mutating | Tighter |
| `adb07aa9` | Varshith | `-d` and `-F` count as a body only for clients that send one | Looser lease, fewer false positives |
| `0c0c1531` | Adrián Santamaría | curl header values no longer trigger a target request next to common flags | Fewer prompts |
| `94552d4b` | Ian Mattas | `cve_lookup` exempt from target extraction | New destination, see section 3 |
| `3bab04a7`, `abf2bb9a` | Sigma Devops, Varshith | Working directory created inside the worker, under Landlock | Neutral |
| `21f40896` | renaesop | Idle sandbox cleanup and new runner route | New default |
| `f039ebab` | zildjiean | Removal of unused task networks | Neutral |
| `f89da043` | Nicholas Turner | Intent summaries in lease messages, with spoofing markers neutralised | Neutral |
| `ffca91cc` | BaaRai | Target backoff | New default |

### New defaults that reduce operator control

- Target backoff is on (U45-5).
- Paused sandboxes are removed after 30 minutes idle (U45-8). `ARTEX_PAUSED_SANDBOX_IDLE_WAIT` changes the time.
- Five more request tools are present whenever a traffic recorder is attached (U45-4).

## 3. External network destinations

| Destination | File:line | Purpose | Integrity |
|---|---|---|---|
| Hosts in task scope | `sandbox/proxy.go`, `wire/rawhttp.go` | Pentest traffic | Not applicable |
| Recording proxy and its direct leg | `sandbox/proxy.go` (`CaptureChain`) | Internal chain | Capture token |
| Docker or Kubernetes API | `sandbox/docker.go`, `sandbox/kube.go` | Local control. New calls list networks, containers and network policies. | Not applicable |
| `raw.githubusercontent.com/cisagov/vulnrichment/develop` | `agent/cve_lookup.go` (`cveLookupBaseURL`), outside my directories; exempted at `intercept/target_extract.go:39` | New: fetches one public CVE record | TLS only. The branch is mutable and no hash is checked. The JSON must name the requested CVE. |

The changed non-test code of my four directories adds no fixed external host. `cve_lookup` sends only the CVE number, which tells GitHub which CVE you look at. It runs the target gate itself. With `ARTEX_SANDBOX=required` it also needs the host in scope, so it is blocked unless you approve that host.

No new Go module enters through these directories. `go.mod` moves Norma from v0.4.14 to v0.4.15 (`c5534eb7`). I did not read that module.

## 4. Coverage

- **Denominator:** 67 files, counted with `git diff --name-only f72dd7bb fbcf8cb4 -- sandbox intercept egress wire`. 30 are non-test and 37 are test files. 32 commits touch these paths.
- **Diff read in full:** all 30 non-test files. New files were therefore read whole. For modified files I read the full diff and selected surrounding code, not every unchanged line.
- **Read outside the scope for context:** `internal/managementnet`, `internal/proxyguard`, `cmd/artex-egress-proxy/main.go`, `traffic/pace.go`, `traffic/request_guard.go`, `agent/cve_lookup.go`, most of `traffic/capture.go`, the diffs of `agent/wiretools.go` and `agent/sandbox.go`, and part of `server/sandbox_release.go`.
- **Only searched:** all 37 test files, on added lines only. 304 lines matched. I printed the matches except lines that matched only because of a URL; for those I reviewed the list of distinct URL hosts, not each line.
- **Not opened in my scope:** none of the 67 files was left out of both reading and searching.

| Absence claim | Search | Result | Positive control |
|---|---|---|---|
| Added test lines start no process and write no file | `exec\.Command`, `os\.(WriteFile\|Create\|MkdirAll\|Remove...)` and similar | No added line | A similar search over the full test files at head finds 48 lines, for example `sandbox/sandbox_test.go:394` |
| Tests contact no real external service | Distinct URL hosts, plus `net.Dial` | Reserved, private, loopback or placeholder names, plus `example.com` and `www.w3.org`. The dials that I saw go to local listeners. | The same search finds the `net.Dial` lines in `sandbox/wire_host_test.go` |
| No real credential in added test lines | `password`, `secret`, `AKIA`, `ghp_`, `BEGIN ... KEY` | Only dummy values | Finds `POSTGRES_PASSWORD=test` in `sandbox/sandbox_test.go` |
| No process start, `InsecureSkipVerify` or direct dial in added non-test lines | Pattern search on the added lines | None; 7 harmless lines matched | The same search finds the new `os.Getenv` in `egress/backoff.go` |
| No encoded blob (120 or more base64 characters) | Regular expression on all added lines | None | No control run |
| No invisible or bidirectional characters | Unicode ranges on all added lines | None | No control run |
| No text that addresses an AI reviewer | `ignore previous`, `you are a`, `auditor`, `reviewer` and similar | None | No control run |

Every new file has mode 100644, so none is executable.

## 5. Not determined

| Open point | What would settle it |
|---|---|
| Whether a worker on Podman reaches host services through the bridge gateway (U45-1), and whether rootless Podman differs | On a lab host, connect from a worker to a listener on the gateway address, once rootful and once rootless |
| What the five new request tools do, and whether each checks scope and the mutation lease | Review of `agent/auth_matrix.go`, `agent/probe_tools.go` and `agent/probe_contract.go` in the agent scope |
| Whether the recording proxy relays to loopback for a client with no credentials (rest of N2) | Reading go-mitmproxy v1.9.2, or a lab test |
| How a specific server handles an unusual Host value that passes the block rule check (U45-2) | A lab test with the block rules that you plan to use |
| What Norma v0.4.15 changes | A diff of the module between v0.4.14 and v0.4.15 |

Nothing was run. All statements about run-time behaviour come from reading.
