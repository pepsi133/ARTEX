<!-- Raw report of a read-only verification subagent (Claude Opus 5.5). Scope 21-second-verification: checks the corrections that report 20 raised in ../REPORT.md, commit e9d4217e and upstream/main. See ../REPORT.md section 8. -->

I checked all six items. Items 1, 3 and 4 hold. Item 2 understates the risk, item 5 overstates the rm -rf coverage, and item 6's count is too low.

| # | Passage | Verdict | Corrected text (only where needed) |
|---|---|---|---|
| 1 | H1, shared browser | HOLDS | — |
| 2 | H4, renamed rule | UNDERSTATED | "A renamed persistence ask rule is no longer applied, because `MatchPersistence` takes only `[built-in]` ask rules (`intercept/persistence.go:48`). The persistence tools are not in the default intercept-enabled tools (`intercept/intercept.go:450-458`). So a direct call of `create_skill`, `create_custom_tool` or `create_mcp` meets no rule in any agent, with Turbo on or off, and runs with no approval (`guard/guard.go:213,218-222`). Workers apply the renamed rule as an ordinary ask that Turbo accepts only when the call comes through `ExecuteExtraTool` or the operator has added the tool to the enabled list (`guard/guard.go:214,232-234`, `intercept/intercept.go:1003`)." |
| 3 | M9 | HOLDS | Small precision (optional): under `go test` the working directory is the package directory, so `config.json` means `server/config.json` or the path in `ARTEX_CONFIG` (`config/config.go:115-129`). A `config.json` at the repository root is not read. |
| 4 | §5 Turbo egress scope | HOLDS | Optional precision: the check refuses any prefix that overlaps the list (`sandbox/policy.go:194-203`). It also refuses the NAT64 forms of all default-denied IPv4 ranges, private ranges included (`sandbox/policy.go:204-214,25-37`). |
| 5 | §5 rm deny rule | OVERSTATED (and one citation off) | "Most `rm -rf` spellings stay denied by 'Recursive force delete rm -rf' (`db/db.go:474`, seeded at 590). 'Destructive system commands' (`db/db.go:781`, seeded at 898) matches as well only when the flags come directly before a path that starts with `/`. `rm --recursive --force /x`, `rm -rf -- /x`, `rm -rf -v /x` and a quoted path match only the first rule. `rm -r /home -f` (flag after the path, which GNU rm accepts) matches no enabled deny rule. The seed rewrites the rule only in rows that still carry the unmodified old pattern (`db/db.go:1053-1054`)." The rest of the row holds. |
| 6 | §6 limit 8 | UNDERSTATED | "About 400 of the 880 test files (406 with a narrow pattern, 480 with a broad one) refer to the database, start processes or use the network. Tests can also reach these through shared helpers, so this is a lower bound." |

## Details

**1 (HOLDS).** Each sentence is backed by code:
- **Off by default.** `cmd/artex/main.go:122` reads `envBool("ARTEX_SHARED_BROWSER", false)`, and `envBool` uses `strconv.ParseBool`, which falls back to false on error (`main.go:395-400`). `docker-compose.yml:97` passes `${ARTEX_SHARED_BROWSER:-}`; the empty string fails to parse, so the value is false.
- **Three conditions.** Without the flag `browser` is nil (`server/server.go:318-325`, `assembly.go:105`). The required-mode check is at `assembly.go:106`. `sharedBrowserAllowedInSandbox` (`assembly.go:491-506`) passes when the target gate is on (492), the row has a proxy argument (496-497), or the panel has a proxy variable set (501-503).
- **Command not checked.** The only check is `strings.Contains(line, "playwright-mcp") || strings.Contains(line, "@playwright/mcp")` over the command plus arguments (`sharedbrowser_guard.go:31-32`). `isPreparedSharedBrowserMCP` (59-84) checks only `--cdp-endpoint`, which the panel adds itself (line 111). `connectLocalStdioMCP` then runs `m.Command` (`mcpdiscover.go:74-81`).
- **Who can edit.** `POST /api/mcp` with an `id` updates the row and needs only an authenticated session (`server/server.go:1130`, `server_mgmt.go:1075-1088`).
- **uid.** `DefaultExecUID = 10001` (`server/execpriv.go:26`), applied through `execDropCommand`.
- Two small caveats the passage leaves out: the row must be visible to the agent (`assembly.go:99`), and the browser must start; otherwise the call falls back to the runner (`sharedbrowser_guard.go:286-288`, `mcpdiscover.go:26-27`).

**2 (UNDERSTATED).** The decisive lines:
- `intercept/intercept.go:1092`: `r.Action != "deny" || !strings.HasPrefix(r.Name, builtinRulePrefix)`. The planner and main agent apply only `[built-in]` deny rules.
- `persistence.go:48`: `ask == nil && r.Action == "ask" && strings.HasPrefix(r.Name, builtinRulePrefix)`.
- `guard/guard.go:213`: `rules := !g.targetOnly && ... IsToolEnabled(ev.ToolName)`.

The platform tools are host tools called directly (`server/platform_tools.go:20-31`, `server/orchestration.go:47`). They are not deferred, so they do not pass through `ExecuteExtraTool`. With a rule renamed, all of `persist`, `rules` and `gated` are false (gate off), and the guard returns at line 221 with no ask. The report's "Turbo accepts it" and "workers still apply it" describe only the non-default path.

**3 (HOLDS).**
- `server/testmain_test.go:42` calls `db.SuffixTestDatabase("server")`, which does nothing when `ARTEX_PG_DSN` is empty (`db/db.go:122-125`).
- `config/config.go:201-202` then builds the connection string from the component variables, with the database name unchanged.
- `NewManager` opens that database (`server/manager.go:493-498`), and `server/lessons_test.go:31` and `:135` run `` m.pg.Exec(`DELETE FROM rsi_lessons`) ``.
- No file cited in M9 contains `DROP TABLE`. The PostgreSQL `DROP TABLE` statements in tests (`db/users_test.go:84`, `db/migrate_test.go:243`) run on scratch databases named `<db>_mig_<suffix>` (`db/migrate_test.go:51`). `evidence/store_test.go:483` drops a table in the traffic SQLite index (`traffic/traffic.go:362`).

**4 (HOLDS).** Upstream `sandbox/never.go:16-17` lists `"::/128", "::1/128"`. Upstream `db/turbo.go:290-291` reads `case "company", "icp", "keyword", "app": return true`. Domains are checked against block rules only (`turbo.go:233-244`; `shouldTurboPromote` passes nil resolved addresses at line 306).

**5 (OVERSTATED).** Method:
- I copied every enabled regex deny rule at upstream as a string literal: the 17 rules seeded at `db/db.go:587-747` and the one at 898, plus "Delete-style endpoint paths" (941). "Data exfiltration pipe" is disabled (910). The v5 and v7 rules are ask rules, not deny rules.
- I tested each against `{"command":"<cmd>"}` and against the bare command with a `python3 -I -c` one-liner of my own.

What I found:
- **rm -r and plain rm.** No enabled upstream deny rule matches `rm -r`, `rm -R`, `rm -f`, `rm -d` or plain `rm` on `/home`, `/opt`, `/mnt`, `/workspace`, `/*/`, `/?*`, `/[a-z]*`, `/e*` or `/{etc,usr}`.
- **The old rule.** At HEAD, `db/db.go:582` is `` `\brm\b[^"'\n]{0,60}["'\s](/|/etc|...)` ``. It matched every one of those forms, since its `(/|...)` part matches any absolute path.
- **Positive controls.** `rm -rf /` matches all three new rm rules. `rm -r /etc` and `rm /etc/passwd` match the new "Delete critical system directories" rule. `rm -rf ./build` matches "Recursive force delete". Negative controls with no match: `rm -r ./build`, `ls /home`, `echo hi`.
- **Accidental match.** `rm -r /home --force` is caught by "Recursive force delete" only by accident: the `-for` inside `--force` satisfies its combined-flag alternative.
- **Citations.** `db/db.go:467` is 7 lines from the constant at 474, so it is fine. `761` is 20 lines from the constant at 781, but its comment starts at 762.
- **RE2 versus Python.** The patterns use `(?i)`, `\b`, `\s`, character classes, lazy and bounded repetition, `$` and non-capturing groups. Three of these differ between the engines:
  - `\s`: RE2 has `[\t\n\f\r ]`; Python adds `\v` and Unicode spaces.
  - `\b`: ASCII in RE2, Unicode in Python.
  - `$`: Python also matches before a final newline.

  My test strings are ASCII with no newline, so the results carry over to Go.

**6 (UNDERSTATED).** The repository tracks 880 `_test.go` files (`git ls-files '*_test.go' | wc -l`); none is under `security-audit/`. I counted files with `/usr/bin/grep -l -E <pattern>` over that list:

| Pattern | Matches |
|---|---|
| `NewManager\(\|pgdb\.Open\|db\.Open\(\|sql\.Open\(\|ARTEX_PG_DSN\|testDSN\(\|openScratch\|scratchDSN\|SkipPGUnavailable\|\.pg\.Exec\|pgx` (database) | 276 |
| `exec\.Command\|syscall\.Exec\|os\.StartProcess` (process) | 26 |
| `net\.Listen\|net\.Dial\|httptest\.NewServer\|httptest\.NewTLSServer\|httptest\.NewUnstartedServer\|http\.Get\(\|http\.Post\(\|DefaultClient\|tls\.Dial\|ListenAndServe` (network) | 163 |
| Union of the three | **406** |
| Broader variant (adds `os/exec`, `httptest.`, `net/http`, `http.Client`) | **480** |

The database pattern alone (276) comes close to 296. So the report's figure likely counts less than database, process and network together. Any grep counts only direct mentions, so the true number is higher.
