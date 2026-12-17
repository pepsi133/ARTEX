<!-- Raw report of a read-only audit subagent. Scope 03-egress-phone-home. Audited commit e9d4217e. See ../REPORT.md for the cross-checked conclusions. -->

# Outbound-network audit: Go code and Python services (HEAD e9d4217e)

## 1. Verdict

No malware found in my scope, but risks remain. I found no telemetry, phone-home, hidden remote control, encoded destinations or credential harvesting in the repository's own Go and Python code. However, the code that actually sends LLM requests, runs WebFetch, web search and stdio MCP lives in an external module that is not in the repository, and I could not audit it.

## 2. Findings

| ID | Severity | File:line | What the code does | Why it matters to the host | Confidence |
|---|---|---|---|---|---|
| N-1 | HIGH (unverifiable, not shown malicious) | `go.mod:3`, `go.mod:74`, `go.sum:1-2` | `replace github.com/Autumn-27/norma => github.com/BaaRai/Norma v0.4.14`. Imported by about 160 files (`norma/tool` 59, `norma/llm` 32, `norma/permission` 23, `norma/mcp` 2). | The LLM HTTP client, `NewWebFetch`, the web-search backends, the Bash tool and `mcp.NewStdioClient` are implemented there. There is no `vendor/` directory and no module cache at `~/go/pkg/mod` on this machine. Every "no exfiltration" statement below covers this repository only. | Confirmed by reading code |
| N-2 | HIGH (design risk) | `server/platform_tools.go:372-390`, `server/orchestration.go:141-146`, `server/mcpdiscover.go:73-81`, `:117-133` | The LLM-callable tools `create_mcp` / `update_mcp` accept `transport: stdio` with a `Command`, and `wrTool` permissions are `return permission.Allowed()`. `discoverEmptyMCPsOnStartup` then spawns every enabled MCP with an empty tool cache. | Model output (steerable by hostile target content) can register a command that runs on the panel host at the next start, or an `http` MCP at any URL. Blocked only when `ARTEX_SANDBOX=required` (`sandboxBlocksStdioMCP`). `execDropCommand` may lower privilege; I did not trace it. | Confirmed for the create → save → startup-spawn chain |
| N-3 | LOW | `server/update_check.go:18`, `:39`, `:65-71`; `server/server.go:1281` | `const updateCheckURL = "https://api.github.com/repos/BaaRai/ARTEX/releases/latest"`. Sends only `User-Agent: artex-update-check`. | The only version check. Off unless `ARTEX_UPDATE_CHECK` is `1/true/on/yes`; both compose files pass it through empty. At most once per 24 h, triggered from an authenticated `/health` call. | Confirmed |
| N-4 | LOW | `server/server.go:4864`, `:4896` | `var globalProxyTestURL = "https://api.ipify.org"`, a GET through the operator's proxy. | Discloses the proxy's egress IP to ipify. Runs only when the operator presses the "test global proxy" action. | Confirmed |
| N-5 | LOW | `server/manager.go:1285-1288`, `server/server.go:4763-4801`, `agent/worker.go:812-821` | Search backends `html.duckduckgo.com`, `api.search.brave.com`, `api.tavily.com`, `api.keenable.ai`, plus `api.deepseek.com` (only if the active profile's host is exactly that). | Agent-written search queries, which can contain target names, go to a third party. Off by default per the code comment (`manager.go:312`). The requests themselves are made inside norma (N-1). | Confirmed for config; request bodies not visible |
| N-6 | LOW | `db/target_pins.go:709-713` | Seeds approval exemptions: `pypi.org`, `files.pythonhosted.org`, `registry.npmjs.org`, `deb.debian.org` (80 and 443). | Agent commands may reach these hosts without an operator approval. No request is made by this code itself. Seeded once; operator-editable afterwards. | Confirmed |
| N-7 | LOW | `notify/email.go:102-108` | STARTTLS is used only `if ok, _ := client.Extension("STARTTLS"); ok`. | If the SMTP server does not offer STARTTLS, finding summaries go in clear text. `smtp.PlainAuth` still refuses to send the password unencrypted. | Confirmed |
| N-8 | LOW | `enrich/enrich.go:232`, `:275`; `traffic/capture.go:519` | `InsecureSkipVerify: true` on target probes and on the TLS hop to an upstream HTTPS proxy. | Expected for target probing. For the upstream proxy it allows interception of proxied traffic. | Confirmed |
| N-9 | INFO | `archivestore/s3.go:117-121` | With `ARTEX_ARCHIVE_STORAGE=s3` and no explicit keys, `awsconfig.LoadDefaultConfig` uses the AWS default chain. | The SDK would then read host AWS credentials (`~/.aws`, environment, instance metadata) to upload task archives to the operator-set endpoint. Off by default (`local`). | Confirmed |
| N-10 | INFO | `chatbridge/telegram.go:25`, `:160-170`, `:291` | Long-polls `getUpdates` at `https://api.telegram.org/bot<token>/…` and accepts approval button presses. | An inbound control channel through a third party, only when the operator configures a bot. Allow-listing of chats and users is in `chatbridge/router.go:179-185`. | Confirmed |
| N-11 | INFO | `server/sharedbrowser.go:307-335` | Launches Chromium with no flag disabling background networking or component updates. | Chromium's own vendor traffic may leave the host. This is not ARTEX code calling out. | Plausible |
| N-12 | INFO | `enrich/enrich.go:97`, `:169-187`, `:410-414` | DNS enrichment of target domains from the panel process, using `/etc/resolv.conf` or `ARTEX_DNS_RESOLVERS`. | Target hostnames are visible to the host's resolver. No hard-coded public resolver in this repository. | Confirmed |
| N-13 | INFO | `agent/session_affinity.go:246-253`, `server/server_mgmt.go:2994`, `:3016` | An empty base URL falls back to `OPENAI_BASE_URL` / `ANTHROPIC_BASE_URL`, then `https://api.openai.com/v1` / `https://api.anthropic.com`. | A profile with a blank base URL sends prompts and the API key to the vendor default. | Confirmed |
| N-14 | INFO | `go.mod:1`, `agent/triage.go:40-41`, `:131` | Module path is `github.com/Autumn-27/artex`, not `BaaRai/ARTEX`; some comments are in Russian. | Provenance signal: the code was renamed from another project. Not a defect in itself. | Confirmed |
| N-15 | INFO | `llmrec/context_telemetry.go:21-31`, `:143-167` | "Context telemetry" is on unless `ARTEX_CONTEXT_TELEMETRY=0`. It calls `r.pg.InsertLLMContext(...)` with byte and token counts. | Local database write only; no network. Named here because the word "telemetry" appears. | Confirmed |

No text addressed to an AI agent, reviewer or auditor was found in non-test code. The only matches are the product's own prompt-injection defences (`agent/untrusted_prompt.go:13`, `:36`) and test fixtures.

**What goes to the LLM provider (expected):** system prompts, tool definitions, the conversation, tool outputs (Bash, WebFetch, traffic queries, findings, target names). `agent/provider.go:651-665` adds an optional session header and an operator-set User-Agent. I saw no hostname, environment dump or host file added to prompts in `agent/assembly.go`, `worker.go`, `planner.go`, `mainagent.go` or `chat.go`. The request body is built inside norma (N-1). `agent/provider.go:670-680` also copies raw request and response bodies into the local database.

## 3. External network destinations

**Fixed third party**

| Destination | File:line | Purpose | Integrity |
|---|---|---|---|
| `api.github.com/repos/BaaRai/ARTEX/releases/latest` | `server/update_check.go:18` | Opt-in version banner | TLS only; only `tag_name` is read, nothing downloaded |
| `api.ipify.org` | `server/server.go:4864` | Proxy test, operator-triggered | TLS only; 64-byte read |
| `html.duckduckgo.com`, `api.search.brave.com`, `api.tavily.com`, `api.keenable.ai` | `server/manager.go:1285-1288`, `server/server.go:4763-4801` | Optional web search | TLS only |
| `api.deepseek.com` | `server/server.go:4785-4792` | Search via the LLM profile, only when the profile host matches exactly | TLS only |
| `api.telegram.org` | `notify/telegram.go:101`, `chatbridge/telegram.go:25` | Default base for an operator-configured bot; `base_url` overridable | TLS only |
| `api.openai.com`, `api.anthropic.com` | `agent/session_affinity.go:246-248`, `server/server_mgmt.go:2994`, `:3016` | Default LLM base when blank | TLS only |
| `raw.githubusercontent.com` (mitre-attack, OWASP/wstg), `cwe.mitre.org` | `scripts/knowledge/build.py:28-33` | Developer script that rebuilds embedded knowledge JSON; not run by the product | None on download; tracks `master` |
| `1.1.1.1:443` | `sandbox/kube.go:148`, `:1190` | Kubernetes worker egress-deny probe, expected to be blocked | Not applicable |

Listed but never contacted from this code: the `llmpolicy/policy.go:83-93` host table (used only to match the operator's URL), the tracker-domain list in `android/surface.go:576-610` (classification), and the Slack host allow-list in `notify/slack.go:34-35`.

**Operator-configured**

- LLM endpoints and per-profile proxy: `agent/provider.go:718-745`, `agent/bedrock_gateway.go`, model listing `server/server_mgmt.go:3060-3082`.
- Finding de-duplication ("triage") endpoint: `agent/triage.go:162-171`. Sends finding class, name and summary to the selected profile's base URL plus `/systemone`.
- Notifications: `notify/dingtalk.go:90`, `wecom.go:58`, `feishu.go:67`, `teams.go:155`, `slack.go:113`, `webhook.go:147`, SMTP `email.go:93-94`. All go through `notify/http.go:217`, which blocks loopback, link-local and metadata addresses, refuses cross-host redirects and ignores environment proxies.
- DNS-log (out-of-band callback) server: `server/dnslog.go:173`.
- MCP servers over HTTP or SSE: `mcphttp/client.go:198`, `:224`, `:596`, `:699`; ScopeSentry sync through the same client at `server/sync_scopesentry.go:58`.
- S3 archive store: `archivestore/s3.go:133`. The SHA-256 is carried as metadata and server-side encryption cannot be disabled.
- Proxy pool check URL: `server/proxy_check.go:243`. JEPA weights: `jepa_service/src/jepa_service/fetch_weights.py:144`, https only, operator supplies URL and SHA-256, verified at `:164` before install.
- Custom HTTP tools: `server/customtool.go:798`.

**Target-directed:** `enrich/enrich.go:459`, `server/target_fingerprint.go:189`, `:373`, `:384`, `traffic/replay.go:254`, the capture, SOCKS5 and transparent proxies under `traffic/`, WebFetch (`agent/webfetch.go:48`), and `skills/api-recon/scripts/*.py`.

**Local:** Docker socket (`sandbox/docker.go:226`), Kubernetes API (`sandbox/kube_client.go:126`), runner (`sandbox/client.go:116`), `http://ghidra:9090` (`ghidra/client.go:142`), JEPA over a unix socket or `ARTEX_JEPA_URL` (`jepa/client.go:175`), Chromium debugging on loopback (`server/sharedbrowser_cdp.go:134`), the MCP bridge unix socket (`cmd/artex-mcp-bridge/main.go:66`), and the ADB broker and relay listeners.

## 4. Coverage

**Denominator:** 1,413 files — 1,374 `.go` (494 non-test, 880 `_test.go`; 363,559 lines) and 39 `.py`. Counted with `git ls-files '*.go' '*.py' | /usr/bin/grep -v '^security-audit/' | wc -l`. The working tree matches HEAD (`git status --short` showed only an ignored directory).

**Read in full (all code lines, comment-only lines skipped):** `server/update_check.go`, `notify/http.go`, `notify/webhook.go`, `notify/notify.go`, `notify/channel.go`, `enrich/enrich.go`, `llmpolicy/policy.go`, `agent/webfetch.go`.

**Read in part (line ranges):**
- `notify/email.go` 60-186, `notify/telegram.go` 80-127, `archivestore/s3.go` 1-200, `jepa_service/src/jepa_service/fetch_weights.py` 28-205.
- `agent/provider.go` 600-860, `agent/triage.go` 40-60 and 100-220, `agent/session_affinity.go` 225-275, `server/triage.go` 30-110.
- `server/server_mgmt.go` 2960-3100, `server/server.go` 1268-1292 and 4855-4925, `server/dnslog.go` 160-205, `server/customtool.go` 760-830.
- `server/mcpdiscover.go` 20-135, `server/platform_tools.go` 1-45 and 355-410, `cmd/artex-mcp-server/main.go` 30-100, `scripts/knowledge/build.py` 19-80.
- `sandbox/kube.go` 135-150, `db/target_pins.go` 690-722, `llmrec/context_telemetry.go` 14-40 and 143-171.

**Searched only:** every other Go and Python file, including `chatbridge/`, `llmpool/`, `llmrec/` (function and network-call lines only), `mcphttp/`, `traffic/`, `sandbox/`, `intercept/`, `db/`, `cmd/`, `jepa/`, `ghidra/`, `guard/`, `egress/`, `report/`, `evidence/`, `android/`, `sidequestion/`, and the remaining `notify/` channels. The 880 test files were searched for URL hosts and injection text only; the top 150 hosts by frequency looked like fixtures, and the tail of that list was cut off and not reviewed.

**Not opened:** `mcphttp/ssrf.go` and `mcphttp/client.go` bodies beyond the matched lines, `server/proxy_check.go`, `server/target_fingerprint.go`, `sandbox/proxy.go`, `cmd/artex-nmap`, `cmd/artex-adb*`, `landlock/`, `deploy/helm/test/chartcheck/main.go`, `scripts/benchmark/*`.

**Absence claims** (all over the 494 non-test Go files unless stated):

| Claim | Search | Positive control |
|---|---|---|
| No telemetry, analytics or crash-report host is contacted | 221 client-construction lines for `http.(Get\|Post\|NewRequest…)`, `net.Dial`, `websocket.`, `smtp.`, `grpc.`, `InsecureSkipVerify` etc., each classified; plus a vendor-name grep (`sentry\|posthog\|segment\|mixpanel\|datadog\|amplitude…`) | The vendor grep found the list in `android/surface.go:589-598`; the client grep found `server/update_check.go:65` |
| No hard-coded destination beyond section 3 | URL-host extraction `https?://…`; quoted-domain regex over about 30 TLDs; IPv4 literal regex with private and documentation ranges filtered | Found `api.ipify.org`, `1.1.1.1/443`, `168.63.129.16` |
| No encoded or obfuscated destinations | `DecodeString("` with a literal argument (0 hits); quoted base64-like strings of 80+ characters (0); runs of 10+ `0x..` bytes (0); `\x` escape runs (0); `string([]byte{` and split `"ht"+"tp"` (0) | `DecodeString(` alone gives 23 hits, all on runtime variables, for example `db/secrets.go:183` |
| No XOR decoding | Fixed-string grep for `^` | Hits only inside regex literals and as `&^` (`landlock/policy.go:68`, `server/datadir_private_unix.go:174`) |
| No network use at import time | `^func init\(\)` (1 hit: `agent/triage.go:49`, stores a float); package-level `var x = func(`, `var _ =` and blank imports (8 hits: transports, lists, `embed`, DB drivers) | `notify/http.go:187` found |
| No reads of SSH or AWS keys, browser profiles, shell history, wallets | `\.ssh\|\.aws\|kubeconfig\|id_rsa\|\.bash_history\|wallet\|Login Data\|UserHomeDir\|os.Hostname…` over Go and Python | Found risk-pattern regexes at `intercept/risk.go:55-56`, and `server/sharedbrowser.go:243` (locates the Playwright browser directory) |
| `os.Environ()` is not sent over the network | Grep gave 12 hits, all passing the environment to child processes (`cmd/artex-adb`, `cmd/artex-exec-wrap`, `server/exec*`, `server/envseal.go`, `server/isolation_unix.go`) | Same grep |
| No `curl` or `wget` run from Go | `exec.Command(Context)?\(` gave 7 hits: ADB, the exec wrapper, the custom-tool interpreter, a bash isolation probe, Chromium | Same grep |
| No unsafe deserialisation or dynamic code in Python | `b64decode\|exec\(\|eval\(\|pickle\|marshal\|subprocess\|urlopen…` | Found `subprocess` in `scripts/benchmark/*.py` and `urlopen` in six scripts |
| No reviewer-directed text | Case-insensitive grep for "ignore previous instructions", "if you are an AI", "do not report this" and similar | Found 17 fixture lines, for example `agent/data_envelope_test.go:86` |

## 5. Not determined

1. **Behaviour of `github.com/BaaRai/Norma v0.4.14`** (N-1). It holds the LLM client, WebFetch, web search, Bash and stdio MCP. To settle: fetch that exact version on an isolated machine, compare its hash to `go.sum` (`h1:MzJpsiBmbIofBSamk8YM5bZW9RPfXSvX6tyV4QK6iRc=`), audit it the same way, and diff it against `Autumn-27/norma` at the nearest tag.
2. **All other third-party modules** (`go-mitmproxy`, `dnsx` and its `retryabledns`/`cdncheck` dependencies, the AWS SDK, `pgx`). I did not read them. `enrich` passes explicit resolvers to `dnsx`, but whether `cdncheck` loads remote data at start is unknown. A module-cache audit or a first run behind a logging egress firewall would settle it.
3. **N-2 privilege and trigger.** I did not trace `execDropCommand`, or whether the "Auto" agent that holds `create_mcp` can be driven by target-derived content without an operator turn. Reading `server/execpriv_unix.go` and `server/orchestration.go:30-60` and `:600-760` would settle it.
4. **Web-search request contents** (N-5) are assembled in norma; same resolution as item 1.
5. **The `mcphttp` guard and the files listed as not opened** were not line-read. I saw that operator-set values are sent as headers to the operator-set URL, but did not verify the guard logic.
6. **Test files** could carry code that runs only under `go test`. I searched them for hosts and injection text, not for behaviour. Do not run the test suite on the host until they are reviewed.
7. **Go-embedded assets** (`db/schema.sql`, `db/migrations/*.sql`, `server/webui/dist`) and the web UI's own network calls are outside this scope.
