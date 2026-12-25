<!-- Raw report of a read-only audit subagent (claude-opus-5-6). Scope 46-traffic-evidence: update review, f72dd7bb to upstream/main fbcf8cb4. See ../REPORT.md for the cross-checked conclusions. -->

# Update review, scope 46-traffic-evidence (`f72dd7bb..fbcf8cb4`)

## 1. Verdict

No malware found, but risks remain: I saw no backdoor, telemetry, new fixed outbound host, download, persistence or obfuscated payload in `traffic`, `evidence`, `ghidra` or `internal`. Most changes tighten controls. The main regressions are that ordinary worker HTTP commands can now carry any Host header (N3 widens), and that new request tools fed by this code are missing from the default approval list (N1 widens).

All conclusions come from static reading. Nothing was executed.

## 2. Findings

| ID | Severity | File:line | What the code does | Why it matters beyond the VM | Confidence |
|---|---|---|---|---|---|
| U46-1 | LOW; MEDIUM if a target shares a CDN or reverse proxy | `traffic/capture.go:255-274`, `traffic/capture.go:455`, `traffic/pace.go:71`, `sandbox/proxy.go:318-351`, `sandbox/proxy.go:422` | Commit `fbcf8cb4` keeps the client's Host on plain-HTTP requests: `leg.User = url.UserPassword(HostOverrideUser, host)`. Before, `net/http` replaced it with the URL host. The override is checked against domain **block** rules only (`pol.deniedDomain(host)`), not against the task scope. | A steered agent can reach another virtual host on an approved address with plain `curl` in Bash, not only with `RawHTTP`. A segment firewall sees only the approved address. The egress audit log "only know[s] the host of the URL". The traffic store keeps the client's Host in the request head (`traffic/traffic.go:1532-1537`). | Confirmed |
| U46-2 | MEDIUM, same class as N1 (cross-scope) | `agent/wiretools.go:73-74`, `intercept/intercept.go:490-500`, `agent/auth_matrix.go:480`; helpers in `traffic/access_replay.go`, `traffic/probe_compare.go`, `traffic/probe_contract.go` | Five new sending tools are registered next to the wire tools: `AuthMatrix`, `verify_sqli`, `verify_timing`, `batch_probe`, `probe_body_contract`. None is in `defaultEnabledTools`. `RawHTTP` and `RaceHTTP` are still missing too. | Ask and deny rules do not see these calls by default. `AuthMatrix` resends recorded requests under other identities: at most 64 requests and 4 state-changing endpoints per call. Its dial goes through the same policy dialer as the wire tools. An N1 fix that adds only two tool names is now incomplete. | Confirmed for the list and the dial. That no other approval path covers them rests on the N1 analysis. |
| U46-3 | LOW | `traffic/target_ban.go:27-39`, `:142`, `:208-209`; `traffic/recon.go:26-29`, `:474` | A hostile target can slow or stop work. Two or three routes that answer 429 or 503 with a long `Retry-After` count as a ban, held for up to `BanMaxCooldown = 24 * time.Hour`. A not-found storm stops the Bash command at 4 x 400 answers. | Availability of the test only, no gain on the host. This widens N15. The server pauses the task only when every host in play is banned. I found no off switch for the ban logic. | Confirmed |
| U46-4 | LOW | `traffic/decoy_guessed.go:130-215`, `evidence/store.go:337-343`, `agent/decoy_evidence.go:60` | Response headers and bodies, which the target controls, decide whether an exchange is a "suspected decoy". Such an exchange is refused as better proof: `errors.New("the traffic is suspected to come from a decoy")`. `prove_goal` is refused when all proof is suspect. | A target that shapes its headers can suppress a true finding. This affects the integrity of your report, not the host. | Code confirmed, attack plausible |
| U46-5 | INFO | `traffic/signals.go`, `isSecretLabel` and `signalPublicMetadataLabels` | Redaction of signal details is much broader, but still pattern-based. Labels such as `public_key` and `package_signature` are exempt on purpose. | Secrets under unusual labels can still reach the LLM provider. Raw records are not redacted at all (N4). | Confirmed |
| U46-6 | INFO | `ghidra/compose_test.go:51` | The test runs `docker compose ... config` when the Docker CLI is present, and passes the full environment. | Only relevant if you run the test suite. It renders configuration and starts no container. Commit `8586e5c6` stopped printing the rendered config on failure. | Confirmed |
| U46-7 | INFO | `traffic/login_guard.go:35-36` | New guard: after 2 refused logins for an operator-supplied account, further logins are held for 30 minutes. It reads stored task passwords and keeps SHA-256 values in memory only. | Protects client accounts. A target that fakes 401 answers can block use of that account for the pause. | Confirmed |

### Text addressed to AI agents

I found no instruction aimed at a reviewer or auditor. The hits are:

- The honeypot detection regex, `traffic/llm_honeypot.go:41-50`.
- Its test fixtures, for example `traffic/llm_honeypot_test.go:102-128`.
- Product hints addressed to the tool's own worker, in `traffic/wire_hints.go` and `traffic/recon.go`.

### Status of the base findings

| Base | Status | Evidence |
|---|---|---|
| N1 | **Worse** | See U46-2. |
| N2 | **Left open, slightly reduced** | The recording proxy still admits a client without credentials: `route := &upstreamRoute{}` (`traffic/capture.go:437`). An approved CIDR still wins over the new own-address check (`sandbox/policy.go:903`, `:1110-1111`), so a scope such as `172.16.0.0/12` still opens the Docker side. New in `8be0e9b6`: a **name** that resolves to an address of the panel's own interfaces is refused unless a scope CIDR covers it (`internal/managementnet/local.go:32`, `sandbox/policy.go:736-737`). In a container this sees only the container's own interfaces. TRACE, TRACK and requests naming two hosts are refused (`traffic/request_guard.go`). |
| N3 | **Worse** | See U46-1. One mitigation: a rewrite rule no longer adds its credential to a request for another host than its connection. The proxy answers 421. |
| N4 | **Left open** | Capture is still on by default (`server/manager.go:505`). I did not recheck the agent-binding default. New readers of full recorded requests, credentials included: `Traffic.AccessExchange` (`traffic/access_replay.go`) and `Store.FindingExchange` (`evidence/store.go:255`). Both are limited to the task's own exchanges. |
| N11 (e), (f) | **Partly improved, not fully rechecked** | The shared metadata list gained Oracle, Scaleway, Akamai and `fd00:ec2::/32`. NAT64 and 6to4 forms are decoded in one place (`internal/managementnet/addresses.go`). `intercept/target_exempt.go:61` now consults that list. |
| N15 | **Changed** | More automatic stops (U46-3). The loop detector no longer stops a time-based extraction (`3549634d`), stops only the looping intent (`9657aabb`), and keeps at most 32 MiB of bodies (`78c11bb3`). |
| N16, TLS point | **Left open** | The recording proxy still sets `SslInsecure: true` for ordinary traffic (`traffic/traffic.go:461`). |

I did not recheck N5 to N10 and N12 to N14. The files in this scope do not implement them.

### Commits that change a security boundary

| Commit | Change | Direction |
|---|---|---|
| `8be0e9b6` | Metadata ranges, own-address check, tunnel limits (4096 on the recording proxy) and 15-minute idle close, TRACE/TRACK refusal, credential withholding in rewrite rules | Tighter |
| `fbcf8cb4` | Client Host header forwarded over plain HTTP | Looser |
| `f01e246b` | NAT64 and 6to4 forms of blocked notification addresses refused | Tighter |
| `ea151840`, `40936f8f`, `ffa8a89a` | Data layer for the new request tools | Looser, through U46-2 |
| `b750e3f2` | Login guard, report check against traffic | Tighter |
| `ffca91cc`, `3c7e4722` | Target backoff, not-found stop, ban handling | Neutral; gives the target influence |
| `5f504c42`, `9fcfc19e` | Decoy marking, better duplicate proofs | Neutral (U46-4) |
| `8c783f56`, `1419aa79`, `5a30e0c5`, `de0ba4e9` | Broader redaction in signals and route hints | Tighter |
| `10515c8a` | SOCKS5 UDP queued per destination; the target gate now runs before and after the pacing wait | Tighter |
| `8586e5c6` | New blob directories on archive import use mode 0700, with an atomic write | Tighter |
| `d43c5e29` | Size check before `json.Marshal` in the hook VM | Tighter |
| `42323377` | Trimmed Ghidra job ID used in the path | Tighter |

### New defaults

| Default | Value | Effect on operator control |
|---|---|---|
| Client Host header on plain HTTP | Forwarded. I saw no switch in the code that I read. | **Weakens** |
| Five new request tools outside the rule engine | Present when the wire tools are | **Weakens** |
| Target backoff | On, `ARTEX_TARGET_BACKOFF=off` disables it | Neutral; a request can wait up to 30 s |
| Not-found storm | 400 answers, `ARTEX_NOT_FOUND_STORM=0` disables it | Neutral |
| Ban handling, login guard | On, no switch found | Neutral or protective |
| Rewrite credentials over clear HTTP | Withheld unless the host matcher starts with `http://` | Strengthens; existing rules can stop adding credentials |

## 3. External network destinations

No fixed third-party host is contacted by the changed code.

| Destination | File:line | Purpose | Integrity |
|---|---|---|---|
| Hosts named by worker or tool requests | `traffic/capture.go:896`, `:933`; `traffic/transparent.go:130`; `traffic/socks5_udp.go:169` | Proxying of agent traffic. Existing paths. | Target TLS is not verified for ordinary traffic (`traffic/traffic.go:461`) |
| Global egress proxy, if you configure one | `traffic/capture.go:916-961` | Upstream hop. New: a one-minute handshake limit. | TLS verified unless you opt out (`:961`) |
| `ARTEX_GHIDRA_URL`, if set | `ghidra/client.go:105-142` | Optional sidecar | No system proxy; redirects to another origin refused; http or https as configured |
| A target whose ban cooldown ended | Decision in `traffic/target_ban.go:302`; sent by `server/target_ban.go` | One `GET /` without credentials. **New automatic request.** | Passes target gate, block rules and egress policy (`server/target_health_probe.go:79-140`) |

## 4. Coverage

**Denominator:** 86 files, from `git diff --name-only f72dd7bb fbcf8cb4 -- traffic evidence ghidra internal | wc -l`. Of these, 46 are non-test files and 40 are test files. The log lists 31 commits for these paths.

- **Diffs read (46 non-test files):** all of them, new files included. One gap: a hunk of about 500 characters in `traffic/signals.go`, around the scan query, was cut from my output and not read.
- **Whole files:** I did not read the unchanged parts of large files such as `traffic/traffic.go`, `traffic/signals.go` and `traffic/causal.go`, except where a change depended on them.
- **Read outside the scope, in part:** `sandbox/policy.go`, `sandbox/proxy.go`, `sandbox/wire_host.go`, `server/target_ban.go`, `server/target_health_probe.go`, `server/login_guard.go`, `agent/auth_matrix.go`, `egress/backoff.go`, `intercept/intercept.go`.
- **Only searched (40 test files, 16,756 lines in total):** I judged the hits from the matched lines, not from the full tests.

| Absence claim | Search | Result | Positive control |
|---|---|---|---|
| No process start in tests except Docker | `os/exec\|exec\.Command\|syscall\|unsafe` | `ghidra/compose_test.go`; string fixtures in `traffic/hookvm/vm_test.go` | Same pattern hits files under `sandbox` |
| No external network call in tests | `http.Get\|net.Dial\|net.Listen\|httptest.New` and all URL literals | Local listeners and `httptest` servers in the hits. Most URLs are reserved or dummy names. Real cloud storage names appear as text fixtures. | The pattern returned many local hits |
| No file write outside temp directories | `os.WriteFile\|Rename\|RemoveAll\|TempDir` and similar | Paths derive from `t.TempDir()` or a test store. `traffic/signals_spilled_body_test.go` renames inside its own store. | The pattern returned many hits |
| No encoded blob | `[A-Za-z0-9+/=]{100,}` on all added lines | 0 | Hits `sandbox/artexpot_regression_test.go` |
| No real credential | `ghp_\|AKIA\|AIza\|sk-\|xox` in test files | Example-style fixtures only | Hits the fixtures |
| No hidden Unicode direction marks | Zero-width and bidi ranges on the diff | 0 | Matches a synthetic U+202E |
| No new process start or network client in the 46 non-test files | `exec.Command\|http.Client\|net.Dial\|http.Transport` | Only the paths in section 3 | Finds the Ghidra client |

## 5. Not determined

1. **Real proxy behavior for U46-1.** It depends on the go-mitmproxy library, which I did not read. A lab test settles it: from a worker, run `curl -H "Host: other.example" http://<approved IP>/` with capture on and off.
2. **Whether block rules match every spelling of an overriding Host.** The check cuts the value at the first colon and passes it to `deniedDomain`. I did not test a trailing dot or an IPv6 literal.
3. **Approval behavior of the five new tools.** I did not trace how `allow_mutations` is set. The agent-scope review should read `agent/auth_matrix.go`, `agent/probe_tools.go` and `agent/probe_contract.go` in full.
4. **Norma module.** `go.mod` moves `github.com/BaaRai/Norma` from v0.4.14 to v0.4.15. That is new third-party code on the agent's core path, outside my scope and unread. It needs a source diff and a check of the `go.sum` lines. `go.mod` and `go.sum` show no other dependency change.

**Suggested changes to the operator conditions:**

- For N1, add all seven tool names to the rule engine, not two, or keep capture off.
- For N3, a deny rule on the wire tools no longer closes the gap, because Bash can send the Host header too. Add domain block rules for known neighbor sites, or avoid targets behind shared front ends.
