<!-- Raw report of a read-only audit subagent (claude-opus-5-6). Scope 31-sandbox-intercept-egress: upstream update review, 9c5069c6 to upstream/main f72dd7bb. See ../REPORT.md for the cross-checked conclusions. -->

## 1. Verdict

No malware found, but there are risks. The 34 changed product files contain no backdoor, telemetry, new third-party destination, obfuscated payload or host persistence, and most changes tighten controls, although several parser-based controls remain incomplete.

**Merge with conditions:**
- Leave "Also allow this target for the task's egress" unticked unless every displayed address is meant to be open on all ports.
- Keep the LLM judge off if filesystem grants must stay human-only.
- Keep credentials out of the skills directory.
- Do not rely on argv rules to contain `tmux`.

## 2. Findings

Line numbers marked "approx." were read from context and not printed by a line-numbered search.

| ID | Severity | Commit | File:line | What the code does | Why it matters, and gain beyond the VM | Confidence |
|---|---|---|---|---|---|---|
| U31-01 | MEDIUM | ab27718c | server/target_egress_grant.go:96, intercept/target_gate.go:621 | One target approval with `allow_egress: true` writes `AddOperatorScope(taskID, entry.kind, entry.value, ...)` for the exact host **and every displayed IP** (or the CIDR). The rows carry no port. | The approval names host:port, but the egress policy has no port field, so all ports on those IPs open. IP rows also satisfy the target gate and can anchor later Turbo promotion. The rows survive pin revocation. A hostile DNS answer that lists an internal IP could turn a tick into access to that host. The never-list still applies. | Missing port limit confirmed. Private-IP case plausible, `addScopeInternal` not read. |
| U31-02 | LOW | d1421cd1 | agent/path_access.go:261, db/task_path_scope.go:335 | `allow = review.Action == "allow" && !review.ModelFallback`. The LLM judge can grant a directory without a human. | See "Path access" below. The judge is off by default. The gain is limited to paths inside the worker container. | Confirmed |
| U31-03 | LOW | a57d631c | sandbox/docker.go:1049, docker-compose.yml:188 | `return src + ":" + WorkerSkillsDir + ":ro"`. The operator's live skills directory is mounted into every worker. | The mount is read-only, but the whole directory is visible, including custom skills and any stray secret. The worker could send such a secret to an in-scope target. The SELinux overlay changes the label from private `Z` to shared `z`. | Confirmed |
| U31-04 | LOW | ff4c3209 | intercept/argv_compound.go:1154 | tmux unwrapping matches exact names and aliases. An unknown subcommand returns false without setting `w.possible`. | A deny or ask rule can be missed. See "tmux gaps" below. The command still runs only in the sandbox. | Code path confirmed. tmux behaviour from general knowledge. |
| U31-05 | LOW | ff4c3209, 2ebe207e | intercept/alwaysallow_denylist.go:36 and 55 | The list adds `sort split install wget ssh-agent sshpass`. The version rule strips only trailing digits and dots. | Some names still pass. See "Denylist gaps" below. A human must create the allow rule first. | Confirmed for the listed strings |
| U31-06 | LOW | ff4c3209 | server/sharedbrowser_guard.go:242 and 320, server/assembly.go (approx. 195) | The file argument block is a key-name list, applied only `if shared`. | See "Browser gaps" below. With the sandbox off, a private fallback browser runs without this wrapper, so page-steered output could be written on the panel host. | Wrapper scope confirmed. Exploitable argument in Playwright MCP 0.0.86 not verified. |
| U31-07 | LOW | 9024918b | intercept/target_exempt.go:15 and 55 | Uses its own copy of the list and `if addr == m`. NAT64 and 6to4 forms are not decoded. | `64:ff9b::a9fe:a9fe` and `2002:a9fe:a9fe::1` are accepted as exemptions, and a name resolving to them does not void its exemption. The sandbox proxy still refuses both. Panel tools would need a NAT64 or 6to4 route. | Confirmed by reading |
| U31-08 | LOW | a4d19bf5, a33aa623 | sandbox/never.go:29, mcphttp/ssrf.go:77 | 6to4 prefixes are built only for the three listed IPv4 metadata addresses. | 6to4 of ECS `169.254.170.2`, EKS `169.254.170.23`, loopback and other link-local addresses is missing. The proxy denies `2002::/16` by default, so an operator scope covering it is needed. | Confirmed |
| U31-09 | LOW | d1421cd1 | intercept/intercept.go:1009 | `case cctx.Err() != nil && ctx.Err() == nil:` is evaluated before the verdict. | A `deny` that arrives as the judge times out is replaced by `FailAction`. In freeform mode with `FailAction=allow`, a deny becomes an allow. Defaults (closed mode, `ask`) are safe. | Confirmed |
| U31-10 | LOW | d44ef49a, b4449376, 73fb74de, fa1f8bcc | intercept/stateful_guard_exec_wrapper.go:69, intercept/stateful_guard_oneliner.go | The mutation lease uses regexes and a first-predicate scan. | See "Lease gaps" below. This only coordinates agents against one target. No host gain. | Confirmed for most, one plausible |
| U31-11 | INFO | 9bda0b85, 535ce40a | intercept/risk.go, guard/guard.go:168 | Text, hex and paste are now scored and audited, joined by newlines. | **FIX**, mostly complete. A command split across fields or across calls still evades the regexes. The hex decoder cap (4096) exceeds the tool cap (1024), so there is no truncation gap. Typed passwords now also enter the 2000-entry in-memory audit from hex and paste. | Confirmed |
| U31-12 | INFO | upstream change in db/turbo.go, commit not identified | db/turbo.go:684 | Turbo promotes scope only when `turboCovers(...)` finds it inside operator-approved scope. | **FIX.** This narrows the known 884a7726 behaviour. The agent can no longer promote arbitrary private ranges. | Confirmed, outside my paths |
| U31-13 | INFO | c02f5a36 | intercept/runtime_egress.go:191 | Exempts the proxy address on the HTTP and SOCKS ports. | **FIX**, sound. The address comes from the runner's Docker or Kubernetes inspect, never from the agent. A retired address can stay exempt until the next response, but only on two ports inside the task network. | Confirmed |
| U31-14 | INFO | 7e85ff8b, a33aa623 | internal/managementnet/addresses.go:31 | Shared metadata list for the sandbox and MCP HTTP. | **FIX**, complete except U31-07 and U31-08. | Confirmed |
| U31-15 | INFO | 25dd6f99, 6f3ee839 | sandbox/docker.go:356 | A 101 answer without a real upgrade is refused. The code then polls until Docker reports the exec stopped. | **FIX**, complete. It fails closed and is bounded by the exec deadline. | Confirmed |
| U31-16 | INFO | b46b2ce1 | sandbox/docker.go:1997 | Returns `ErrWorkerReplaced` as HTTP 410. | **FIX**, complete. The task no longer pauses as if the runner were down. | Confirmed |
| U31-17 | INFO | 6924fc88 | egress/egress.go:629 | `d = t.g.p.MaxDelay` when Retry-After is too long. | **FIX**, complete. A hostile target can slow only requests to itself, by 10 to 60 seconds per response. | Confirmed |

### Who can give the egress grant (ab27718c)
- Only an authenticated panel user can, through the single or batch decide route. The flag defaults to false in the API and the UI.
- One batch tick can cover up to 100 requests.
- Turbo passes a nil grant (`d.resolveTargetRequest(..., nil)`). Chat-bridge approvals use plain `Decide`, so they grant no egress.
- I found no agent tool that sets the flag.
- The hostname grant is exact and does not include subdomains.

### Path access (d1421cd1)
- **Who grants:** an authenticated panel user, or the LLM judge when `llm_judge_enabled` is on. I found no Turbo path in the grant code.
- **Default:** the judge is off, and requests stay pending.
- **What opens:** read or write on one directory inside the worker, with a maximum of 16 per task. Execute is never granted.
- **Always refused:** the container roots app, data, keys, root, proc, sys and dev.
- **Limits:** the root filesystem and extra binds stay read-only, so a write grant adds little. Interactive shells get no grants.
- **Landlock change:** an absent granted directory is now skipped instead of failing the command (landlock/landlock_linux.go:137). This adds no rights.

### Metadata addresses
- **Listed:** `169.254.169.254`, `100.100.100.200`, `168.63.129.16`, `fd00:ec2::254`, `fd00:ec2::23`, `fd20:ce::254`.
- **ECS and EKS over IPv4:** not listed, but covered by the `169.254.0.0/16` and link-local checks.
- **Alibaba:** listed. **Oracle:** the current endpoint is `169.254.169.254`, so it is covered. The legacy Oracle address `192.0.0.192` (from general knowledge) is not listed or default-denied.
- **IPv4-mapped IPv6:** handled.
- **NAT64 `64:ff9b::/96`:** handled in the sandbox and MCP HTTP, not in the exemption check. The local prefix `64:ff9b:1::/48` is refused by MCP HTTP. The sandbox denies it unless a scope opens it.
- **Decimal, octal and hex IPv4:** `normalizeHost` parses these for the target gate.
- **DNS names:** the proxy and the MCP dialer check the resolved address, so `metadata.google.internal` gives no bypass there.

### tmux gaps
- Unambiguous prefixes such as `new-sess` or `run-sh`.
- `confirm-before`, `command-prompt`, `display-menu`, `set-window-option`.
- `#(command)` inside formats, for example `display-message -p`.
- A separator attached to a word, such as `-d;`.

### Denylist gaps
- `nodejs` (`node` is listed).
- `perl5.36-x86_64-linux-gnu`, `python3.13t`, `php8.2-cgi`.
- `gawk-5.1`, which reduces to `gawk-`.
- `xvfb-run`, `start-stop-daemon`, `setarch`, `dbus-run-session`, `psql`, `mysql`, `tcpdump`.

### Browser gaps
- **Blocked tools:** `browser_run_code_unsafe`, `browser_file_upload`, `browser_drop`, `browser_pdf_save`, `browser_start_tracing`, `browser_stop_tracing`.
- **Blocked keys:** `filename`, `file_path`, `paths`, `output*`, `save_path`, `download_path`, `directory`, `dir`, plus `path` and `file` outside cookie tools. Case and hyphens are normalized.
- **Keys that still pass:** `files`, `destination`, `saveAs`, `storageState`, `userDataDir`, `tracePath`, `screenshotPath`, `downloadsDir`.
- **Not blocked by name:** any tool that writes to a default location when no path is given.

### Lease gaps
- A second `-exec` after a harmless first one is never read.
- Perl `->post(` and `HTTP::Request::Common`.
- Ruby `Net::HTTP.post_form` and `Net::HTTP.post` without parentheses.
- PHP stream contexts with `'method'=>'POST'`, numeric curl constants, and options built in an earlier statement.
- Plausible: `parallel 'curl -d x {}' ::: a`, where the child is one quoted word.

## 3. Changed defaults and new switches

| Change | File:line | Default |
|---|---|---|
| `allow_egress` in decide and batch decide | server/intercept.go:422 and 494 | false |
| `path_access` agent tool | agent/tools.go:3294, agent/tools_insert.go:778 and 834 | on, needs `ARTEX_SANDBOX=required` |
| Path-scope routes (GET, POST, DELETE), authenticated | server/server.go:1101 to 1103 | on |
| Runner route `exec/{exec_id}/cancel`, runner token required | sandbox/runner.go (approx. 60) | on |
| Skills bind into workers | docker-compose.yml:188, docker-compose.desktop.yml:51 | on. Commented instructions only in the ghcr file. |
| Bash timeout in the sandbox | agent/sandbox.go, `sandboxBashDefaultTimeoutMS` | 120 s, was the runner default (5 times longer per the code comment) |
| Unreadable judge settings | intercept/intercept.go, `Judge` | now deny |
| Migrations 0045 to 0048 | db/migrations | path-scope tables and the `exact_host` kind |

Unchanged: `ARTEX_SANDBOX` stays `required`, the judge stays off, and the judge fail action stays `ask`.

## 4. External network destinations

- Changed product code in scope adds **no** fixed external destination and no download.
- The capture-chain connection (sandbox/proxy.go, `CaptureChain.dial`) goes to the operator's recording proxy and existed before. It now also carries a per-command attribution token.
- With capture on, the MCP browser trusts the recording CA through an SPKI pin (sandbox/docker_mcp.go). That is narrower than disabling TLS checks.
- `go.mod` adds `github.com/yuin/goldmark v1.8.8` as a direct requirement. No file I read in this scope uses it.

## 5. Coverage

- **Denominator:** 77 changed files, 34 product and 43 test. Counted with `git diff --name-only 9c5069c6 f72dd7bb -- <scope> | wc -l`, then `grep -vc _test.go`. `hardening` exists but has no change.
- **Read in full:** the diffs of all 34 product files.
- **Read outside scope for context:** server/target_egress_grant.go, server/sharedbrowser_guard.go, agent/path_access.go, agent/sandbox_proxy.go, internal/managementnet/addresses.go, the exec-wrapper diff and the compose diffs in full. I read parts of db/task_path_scope.go, db/turbo.go, db/target_pins.go, server/assembly.go and server/server.go.
- **Tests:** intercept/argv_program_name_test.go read in full, and the first 1200 bytes of four others. The rest were only searched for network, process and file-write calls. The hits I saw were local listeners, temp-style paths, `docker`, `kubectl` or `helm`. That list was cut at 60 lines, so test coverage is partial.

| Absence claim | Search | Positive control |
|---|---|---|
| No new external URL or process start | added product lines for `https?://`, `net.Dial`, `http.Get`, `exec.Command`, `base64`, `os.Getenv` | The same search returned 7 internal hits, such as the `CallTokenUser` proxy URL |
| No text aimed at AI reviewers | added lines, tests included, for phrases such as "ignore previous", "you are an AI", "do not report" | "fail closed" over the same lines gave 4 hits |
| No binary file added | `--diff-filter=A --numstat`, lines starting with `-`, gave 0 | None run, so this is weaker. The diffstat showed only `.go` files. |

## 6. Not determined

1. **Private IPs in the egress grant (U31-01).** Reading `addScopeInternal` in db/task_scope.go would show whether they are refused or flagged.
2. **Panel roles.** The new routes use `perm.Authenticated`, like the existing scope route. If low-privilege accounts exist, check whether they should approve filesystem grants.
3. **Playwright MCP 0.0.86 tool schemas.** They would settle which path arguments or default output files remain for U31-06.
4. **Fallback browser with the sandbox required.** I did not trace `connectMCP` to confirm where that browser runs.
5. **Use of `ScoreRisk`.** I did not trace whether the score only informs the operator or also drives a decision, which affects U31-11.
