<!-- Raw report of a read-only verification subagent (Claude Opus 5.5). Scope 20-verification-of-changes: checks the passages of ../REPORT.md that the lead changed after reports 16 to 19, commit e9d4217e. See ../REPORT.md section 8. -->

I checked all 14 passages against HEAD `e9d4217e` (and `upstream/main` `9c5069c6` for items 12 and 13). Eight hold and six need changes. The serious errors are in M9, where the cited `DROP TABLE` never touches PostgreSQL, and in the Section 5 `rm` row, where other built-in rules still deny every `rm -rf`. I ran nothing from the repository; the only thing run was a `python3 -I` one-liner of my own that tested the copied regex text.

| # | Passage | Verdict | Corrected text |
|---|---|---|---|
| 1 | H1, shared browser | UNDERSTATED (the enabling condition is incomplete; the rest holds) | "With `ARTEX_SHARED_BROWSER` true (default off), in a run where the target gate is on, the browser row has a `--proxy-server` argument, or the panel has `HTTP(S)_PROXY`/`http(s)_proxy`/`ARTEX_EGRESS_PROXY` set, the panel starts the `browser` stdio MCP server itself as the executor uid (10001 by default)…" Add citations `server/assembly.go:104-122,488-507`, `cmd/artex/main.go:122`, `server/server.go:318-324`. |
| 2 | H3, reduced guard | HOLDS | Add `guard/guard.go:196-205`, where the built-in deny check sits. The stateful-tool check (`:109`) also applies. |
| 3 | H4 | OVERSTATED ("a renamed rule stops working") | "A renamed rule loses its built-in role. The planner and main agent no longer apply it, and a renamed persistence 'ask' is no longer human-only, so Turbo accepts it. Workers still apply it as an ordinary rule." Cite `intercept/intercept.go:1092`, `intercept/persistence.go:48`. |
| 4 | H5, target gate default | WRONG (minor) | "…on by default only for a task with linked companies or task-level intercept rules (block or allow)" (`db/tasks.go:313-320`). |
| 5 | H6 | HOLDS | Add `intercept/target_request.go:217-232` for Turbo accepting target-gate requests; `intercept.go:1230-1282` covers "ask" decisions only. |
| 6 | M6, extension | HOLDS | Request bodies are also recorded. Header capture is at `extension/background.js:177-183`. |
| 7 | M7 / M8 citations | HOLDS | — |
| 8 | M9 | WRONG (the DROP TABLE part and the `db/db_test.go:83` citation) | "Tests then run, for example, `DELETE FROM rsi_lessons` on that database (`server/lessons_test.go:31,135`)." Drop the `exchange_rewrites` example (details below). |
| 9 | 3.3 Outbound destinations | CITATION OFF (Slack) | `notify/slack.go:34-35` (allowed webhook hosts, checked at :64-77), not :17, which is a comment. |
| 10 | 3.3 Server authentication | HOLDS | 333 routes, 7 public (method below). |
| 11 | 3.3 MCP over HTTP / Chat bridge / Privilege drop | HOLDS | — |
| 12 | §5 Turbo egress row | HOLDS (list slightly incomplete) | Also refused: `::/128`, `::1/128`. |
| 13 | §5 `rm` deny rule row | WRONG | "The 'Delete critical system directories' rule now denies only `/`, `/*` and the named system trees. Every `rm -rf` stays denied by the 'Recursive force delete' and 'Destructive system commands' rules. `rm -r` without `-f`, and plain `rm`, on `/home`, `/opt`, `/mnt`, `/workspace`, `/*/`, `/?*`, `/[a-z]*`, `/e*` or `/{etc,usr}` are no longer denied." |
| 14 | §1 para 1, §6 limits 1 and 8 | §1 and limit 1 HOLD; limit 8 OVERSTATED | Limit 8: "Report 18 read about 20 test files and searched the rest with patterns. About 296 of the 880 test files match database, process or network patterns." |

## Details

**1. H1.**
- **What enables the start.** The flag is read at `cmd/artex/main.go:122`: `flag.Bool("shared-browser", envBool("ARTEX_SHARED_BROWSER", false), …)`. `envBool` uses `strconv.ParseBool` (`:395-401`), so `1`, `t` and `true` all turn it on. Compose passes `${ARTEX_SHARED_BROWSER:-}` (`docker-compose.yml:97`); an empty value fails to parse and stays off. So the default is off.
- **What else is needed.** In required mode, `server/assembly.go:105-109` attaches the browser only if `isSharedBrowserMCP(m)` and `sharedBrowserAllowedInSandbox(ctx, m)` are true. That function (`:491-507`) returns true if any one of these holds:
  - the run's target gate is on (`:492`);
  - the row carries a `--proxy-server` argument (`:496-499`). `syncBrowserMCPProxy` adds it when traffic capture or a global proxy is on (`server/manager.go:902-913`; capture is off by default, `:674`);
  - the panel has a proxy variable set (`:501-505`).

  So `ARTEX_SHARED_BROWSER=1` alone is not enough. In practice the target-gate branch fires for any task with linked companies.
- **The command is not checked.** `isSharedBrowserMCP` checks only `m.Name`, `m.Transport` and a substring of the joined command line: `line := m.Command + " " + strings.Join(jsonStrSlice(m.Args), " ")` (`sharedbrowser_guard.go:31`). `isPreparedSharedBrowserMCP` (`:59-84`) checks only the `--cdp-endpoint` argument. `sharedBrowserMCPArgs` appends a valid endpoint to any argument list (`:111`). `connectLocalStdioMCP` then runs `m.Command` (`mcpdiscover.go:77`). A row with command `sh` and arguments `["-c","<cmd>","@playwright/mcp"]` passes every check.
- **Who can change the row, and when it runs.** `POST /api/mcp` with an id updates the row and needs only authentication (`server/server.go:1130`, `server_mgmt.go:1065-1084`). The command runs on the next agent run that sees the row, provided Chromium started (`assembly.go:111`, `sharedbrowser.go:342-387`).
- **Which uid.** The executor identity. The MCP server goes through the drop shim (`execpriv.go:122-131`) and Chromium through `applyExecCredential` (`sharedbrowser.go:424`). Both default to 10001 (`execpriv.go:26`) when the panel runs as root.
- **The two citations asked about.** `sandbox/types.go:224-229`: "`ModeFromEnv` reads ARTEX_SANDBOX. Unset/empty defaults to "required"" (holds). `agent/sandbox.go:256-264`: `ExecInSandbox(... "bash","-c" ...)` with "no local fallback" errors (holds).

**3. H4.** The three routes at `server/server.go:1174-1176` are `perm.Authenticated`, and their handlers (`server/intercept.go:162-231`) have no built-in floor. `perm.go:12-17` defines only `Public` and `Authenticated`. The seeds run once each: `db/db.go:555`, `:866/:904`, and `db/intercept_persistence_seed.go:12`. `MatchBuiltin` requires `strings.HasPrefix(r.Name, builtinRulePrefix)` (`intercept.go:1092`). But `Match`, which workers use, has no name filter. A renamed persistence "ask" rule loses `HumanOnly` (`persistence.go:48,58`). In the reduced guard such a call then passes with no prompt.

**4. H5.** `hasScope := len(opts.CompanyIDs) > 0 || len(opts.InterceptRules) > 0` (`db/tasks.go:313`). Task rules can be `block` or `allow` (`db/task_intercept.go:9`).

**5. H6.** Every citation checks out:
- `server.go:2095`: `Turbo: req.Turbo == nil || *req.Turbo`
- reducer `:123`: `turbo: true`
- `page.tsx:3282`: sends `turbo` explicitly; `:3718`: "Off by default."
- `orchestration.go:383`: `Turbo: true`
- `tasks.go:322-324`: `turbo` is passed as `$17`; the schema default is `false` (`db/schema.sql:587`).

No egress widening at HEAD: the egress builder reads approved `task_scope` rows, company grants and task allow rules (`server/sandbox.go:222-288`). Turbo target approval writes only a pin (`db/target_pins.go:445-470`). `AddAutoScope` writes `approved_by_operator=false` (`db/task_scope.go:111-136,155-187`).

**6. M6.** Request headers come from `Network.requestWillBeSent` (`background.js:181`), which carries no `Cookie` header, and the extension uses no ExtraInfo events. Response headers are copied in full (`:101-108`). Whether Chrome puts `Set-Cookie` in `responseReceived` headers cannot be settled by reading the code.

**8. M9.**
- The `DROP TABLE exchange_rewrites` is at `evidence/store_test.go:483`, run on `tr` from `traffic.Open(filepath.Join(dir,"traffic"),…)` with `dir := t.TempDir()` (`:45-46`). That store is SQLite (`sql.Open("sqlite", …)`, `traffic/traffic.go:367`). It never reaches PostgreSQL, suffixed or not.
- `db/db_test.go:83` is `TestOpenSeed`, which opens and seeds the resolved database; it drops nothing.
- The `DELETE FROM rsi_lessons` does reach the live database. `SuffixTestDatabase` returns early unless `ARTEX_PG_DSN` is set (`db/db.go:122-125`). `NewManager` uses `pgdb.DSN()` (`server/manager.go:493`), which falls back to the component variables or `config.json` (`config/config.go:198-214`). With only the component variables set, this runs on the unsuffixed database.
- The other PostgreSQL drops in tests (`db/users_test.go:84`, `db/migrate_test.go:243`) use scratch databases.
- The script calls hold: `rotate_secrets_test.go:37` and `egress_guard_export_test.go:54,194` run `bash`, and `sandbox_test.go:377` runs the host Python.

**9. Outbound.** The other hosts hold at their cited lines: `session_affinity.go:246-248`, `manager.go:1285-1288` (off by default, `:639`), `server.go:4792` and `:4864`, `telegram.go:101`, and `kube.go:148`. The update check is opt-in, sends a generic user agent and downloads nothing (`server/update_check.go:18-27,69`). Not in the bullet: `scripts/knowledge/build.py:28-33` fetches from `raw.githubusercontent.com` and `cwe.mitre.org`. It is a manual developer script and is not used by the Dockerfile, so the start/timer claim still holds.

**10. Routes.** Method: `/usr/bin/grep` for `s.handle(mux, "` in non-test `server/*.go` gives 324 literal calls (`server.go` 310, `finding_traffic.go` 7, `sharedbrowser_api.go` 5, `side_questions.go` 2). The loop at `side_questions.go:275-277` adds 3 paths × 3 methods = 9, for a total of 333. There is no other registration and no conditional one. `perm.Public` appears exactly 7 times (`server.go:879-887`). The UI at `/` sits outside the auth chain (`server.go:1254-1261`). That applies to the `embedui` build; the default build serves a stub.

**11.**
- **MCP servers over the HTTP API:** holds. `discoverAndCacheMCP` refuses stdio in required mode (`mcpdiscover.go:87-88`). The save, refresh, startup and ScopeSentry paths all go through it. `MCPRequest` has no command field (`sandbox/mcp.go:73-84`).
- **Chat bridge:** holds. Both migration defaults are `false`, and the only inserts are save functions.
- **Privilege drop:** holds. The self-test fails when the drop is off (`server/isolation_unix.go:66-67`). The final Dockerfile stage has no `USER`.

**12.** Holds. The upstream lines match:
- `worker.go:644` and `tools_insert.go:441` call `AddAutoScope`.
- `never.go:16-17` lists the refused prefixes.
- Domains are checked against block rules only (`db/turbo.go:233-244`); only target approvals also check resolved IPs (`:218-231`).
- `IsNeverAllowedPrefix` checks only `neverCIDRs`. The policy allows an address inside a scope CIDR even when it is default-denied (`sandbox/policy.go:770`), so 10/8, 172.16/12 and 192.168/16 can be promoted and reached.
- Company, ICP, keyword and app rows are promoted with no check at all (`turbo.go:290-291`).

**13.** I ran the regex test on the JSON tool input `{"command": "..."}`. The old pattern matched every case, which serves as the positive control.
- New "Delete critical system directories" pattern: matches `/`, `/*` and `/etc`; misses `/*/`, `/?*`, `/[a-z]*`, `/e*`, `/{etc,usr}`, `/home`, `/opt`, `/mnt` and `/workspace`.
- `recursiveForceDeletePattern` (`db/db.go:467`, enabled, deny, unchanged upstream at `:474`) and `destructiveSystemCommandsPattern` (`:761`, which matches `rm -rf /…`) both still match every `rm -rf` case.
- For `rm -r` and plain `rm`, nothing matches the listed escapes.

**14.** Section 1 qualifies its result with "parts read line by line and … pattern searches over the rest (section 6)". The phrase "for the full git history … for … Norma" sits inside that frame. Limit 1 states that about 860 test files and parts of Norma were only searched with patterns. Limit 8 contradicts this: the database/process/network patterns hit 296 test files, while about 20 were read.
