<!-- Raw report of a read-only verification subagent (Claude Opus 5.5). Scope 22-third-verification: checks the corrections that report 21 raised in ../REPORT.md, commit e9d4217e and upstream/main. See ../REPORT.md section 8. -->

All three items hold. The only caveat is a configuration condition on item 1, which I suggest adding as a short qualifier.

| # | Verdict | Corrected text |
|---|---|---|
| 1 | HOLDS with the default enabled-tools list | Optional qualifier: "…runs with no approval, with Turbo on or off (with the default `intercept_enabled_tools` list; if an operator adds these tools to that list, worker agents meet the renamed rule as a plain ask, which Turbo can accept)." |
| 2 | HOLDS, every sentence | None. The citations `db/db.go:474` and `:781` point to the pattern constants; the rule entries that use them are at `:590` and `:898`. Both are acceptable. |
| 3 | HOLDS, fair | None. My own patterns give 378 to 397 (narrow), 457 (middle) and 537 (very broad), out of 880. |

## 1. H4, persistence approval (HEAD)
- `intercept/persistence.go:48`: `if ask == nil && r.Action == "ask" && strings.HasPrefix(r.Name, builtinRulePrefix) {`. A renamed rule is skipped, `ask` stays nil, and the function returns `Decision{}, false`. Only an enabled deny rule that matches would still decide.
- `intercept/intercept.go:1092`: `MatchBuiltin` takes only deny rules carrying the `[built-in]` prefix. Planner and main agent (`targetOnly`) see nothing else (`guard/guard.go:196-205`).
- Full guard, `guard/guard.go:213`: `rules := !g.targetOnly && ... IsToolEnabled(ev.ToolName)`. By default this is false for the persistence tools, because `defaultEnabledTools` (`intercept/intercept.go:450-458`) lists Bash, WebFetch, web_search, shell_*, Write/Edit/MultiEdit, ExecuteExtraTool and Monitor only. So `Match` and the LLM judge are never consulted. The `persist` path is the only check, and it finds nothing.
- Caveat: if the operator saves a list that includes `create_skill` and the others, `Match` in worker agents does apply the renamed ask rule, or the judge if no rule matches. That decision is not `HumanOnly` unless a deny rule also matches, so `HandleAsk` lets Turbo accept it.
- No other human check exists:
  - Every platform tool is built with `wrTool` (`server/orchestration.go:141-148`), whose `Permissions` returns `permission.Allowed()`.
  - The handlers for `create_skill`, `create_custom_tool` and `create_mcp` in `server/platform_tools.go` only validate input. `create_mcp` also refuses stdio when `ARTEX_SANDBOX=required`, which is a refusal, not an approval.
  - A grep for approv/HandleAsk/confirm/pending in `server/platform_tools.go` finds nothing.
  - The HTTP layer is not on the agent tool-call path.

## 2. Section 5, the narrower `rm` rule (upstream/main)
I copied all 18 enabled upstream deny patterns as string literals (17 from the v1 seed at `db/db.go:590-743`, plus "Destructive system commands" at `:898`). I also copied the HEAD "Delete critical system directories" pattern (`db/db.go:582`, identical to upstream `oldDeleteCriticalDirsPattern:557`). I tested them with `python3 -I -c` and `re.search` against `{"command":"<cmd>"}` (compact JSON, as Go produces) and against the bare command.

| Command | Upstream enabled deny rules that match | HEAD old rule |
|---|---|---|
| rm -rf /home | Recursive force, Destructive | yes |
| rm --recursive --force /home | Recursive force only | yes |
| rm -r /home | none | yes |
| rm /home | none | yes |
| rm -r /home -f | none | yes |
| rm -r /\*/ | none | yes |
| rm -r /e\* | none | yes |
| rm -r /{etc,usr} | none | yes |
| rm -rf / | Recursive force, Delete critical, Destructive | yes |
| rm -r /etc | Delete critical | yes |

Positive controls matched: `rm -r /*`, `rm /etc/passwd`, `rm -fr /var`, `rm -r -f /home`, `mkfs.ext4 /dev/sda1`. Negative controls matched nothing: `ls -la /home`, `echo hello`. The extra paths and globs the report names (`rm -r /opt`, `/mnt`, `/workspace`, `/?*`, `/[a-z]*`) match no upstream rule and only the HEAD rule.

So each sentence holds:
- The new rule anchors `/` and the named trees.
- The old rule's `["'\s](/|…)` matches any `rm` followed by an absolute path.
- "Destructive" needs `rm\s+<flags>\s+/`.
- The v8 seed updates only rows where `pattern=$3`, the old pattern (`db/db.go:1053-1054`).

RE2 versus Python: no difference affects these results.
- All inputs are ASCII, so `\b` and `\s` behave the same in both engines.
- The JSON subject ends in `"}`, so `$` in Python (which also matches before a final `\n`) never comes into play. The bare-command run gave the same hits.
- Upstream also matches a decoded form of the command (`intercept/intercept.go:1180`). For these inputs, which have no quotes or backslashes, that form equals the bare command.
- No upstream built-in rule uses `argv` matching.

## 3. Section 6, limit 8
There are 880 tracked `_test.go` files, the same with or without `security-audit/`. I counted with:

`git grep -l -E '<re>' -- '*_test.go' ':!security-audit/**' | wc -l`

| Pattern | Files |
|---|---|
| Narrow: `exec\.Command\|os/exec\|net\.Listen\|net\.Dial\|httptest\.\|http\.(Get\|Post\|NewRequest)\|sql\.Open\|pgx\|pgxpool\|db\.Open\|testDB\|DATABASE_URL\|ARTEX_TEST_DB\|openTestDB\|postgres` | 378 |
| Narrow plus the repo's DB helpers (`*db.DB`, `TestDB`, `db.New(`, `requireDB`, `ARTEX_TEST`…) and `os.StartProcess` | 397 |
| Middle: the above plus the imports `"net"`, `"net/http"`, `"database/sql"`, and `Listen(`, `Dial(`, `OpenDB(`, `openTargetDB`, `newGateDB`, `openSingleConnectionTestDB` | 457 |
| Very broad: adds `http\.`, `db\.`, `exec\.` | 537 (inflated, for example by `http.StatusOK`) |

Sub-counts: database 113 to 166, process 30, network 308. Tests that import the repository's `db` package: 292.

"About 400 (406 narrow, 480 broad)" is fair. The exact numbers depend on the pattern, and the report already calls the figure a lower bound.
