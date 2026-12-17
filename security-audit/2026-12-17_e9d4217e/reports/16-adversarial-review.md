<!-- Raw report of a read-only adversarial review subagent (Claude Opus 5.5). Scope 16-adversarial-review: attempts A1 to A9 to break ../REPORT.md, commit e9d4217e. See ../REPORT.md section 8 for how the lead used it. -->

I could not break the report's main claim. I found no malware, no hidden destination, and no AI-directed text in the places I checked. I did break three of its statements:

- **M5 understates Turbo.** At HEAD, Turbo is on by default on every task-creation path.
- **Section 3.3 is wrong twice.** The fixed-vendor-host sentence contradicts the bullet after it, and the route count of 317 is not what the code registers (I count 333).
- **Several sentences in H3, H4, H5, M6 and section 5 go beyond their evidence.**

All of this was static reading. I ran nothing from the repository. One check could not be finished: the transitive cdncheck module is not on this machine.

| # | Outcome | Basis |
|---|---|---|
| A1 | Mostly holds; 6 citations are weak or wrong (F2, F10, F11) | Opened every cited line of H1–H5, M1–M8, 3.3 and section 5 |
| A2 | **Settled: Turbo is ON by default.** M5 is understated | F1 |
| A3 | CLAIM WRONG as worded (F3); holds in substance | Listed every `https?://host` in non-test Go, Python and JS. Read `enrich/enrich.go:128-133` (dnsx: no CDN option, resolvers from `/etc/resolv.conf`). cdncheck appears only as `// indirect` in `go.mod:59`; its module source is not on this machine, so it is NOT ATTEMPTED beyond ARTEX's own calls |
| A4 | "No pre-auth process": CLAIM HOLDS. "7 of 317": CLAIM WRONG (F4) | Read `requireAuth` (`server/auth.go:785-799`), `requirePerm` (`server/routes.go`), `authInit`, `login`, `authChangePassword`, `authLogout`, `issueSession`, `checkSetupToken`, `health` (`server/server.go:1270-1285`) and `ready` (`server/ready.go:68-80`). None of them starts a process. `health` calls the update check only for a valid session |
| A5 | CLAIM HOLDS; incomplete (F5) | |
| A6 | CLAIM HOLDS for Norma tools; one panel-process exception is missing from the report (F8) | |
| A7 | Holds; OVERSTATED or incomplete in three places (F9) | |
| A8 | Several overstatements (F3, F4, F12); the counts check out | `git log --format=%G?` gives 2086 N and 898 E. I confirmed 2984, 1677, 2382, 50 after v0.7.2, and 9e63a803 dated 2026-10-25 |
| A9 | Nothing hostile found | Three places checked, see below |

## Findings

**F1 (A2, the main finding). Turbo is ON by default at HEAD on all three creation paths.**
- API: `server/server.go:2095` reads `Turbo: req.Turbo == nil || *req.Turbo,`. An omitted field means Turbo on. The schema default at `db/schema.sql:587` never applies, because `db/tasks.go:322-324` always inserts `opts.Turbo`.
- Web UI: `web/src/app/(main)/function/tasks/_state/create-task-sheet.reducer.ts:123` sets `turbo: true,`. `.../tasks/page.tsx:3282` sends it every time: `turbo, // always sent explicitly because the server defaults omitted turbo to true`.
- The UI misleads the operator. The help text at `page.tsx:3718` says "Off by default.", and the reducer comment at line 64 says "off by default". The API client at `web/src/lib/api.ts:448` says `turbo?: boolean; // omitted = off`. All three are false.
- Agent-spawned tasks: `server/orchestration.go:383` sets `Turbo: true,` for every `spawn_task` child, whatever the parent's mode.
- Turbo also auto-accepts target-gate requests and every ask that is not human-only (`intercept/intercept.go:1280-1283`).
- Upstream does not change the task default: `git diff HEAD upstream/main -- server/server.go` has no turbo lines.
- **Fix:** rewrite M5 as "Turbo is ON by default for every new task: the API treats an omitted field as on (`server/server.go:2095`), the web form is pre-checked although its label says 'Off by default' (`create-task-sheet.reducer.ts:123`, `page.tsx:3718`), and `spawn_task` always creates Turbo tasks (`server/orchestration.go:383`)." Raise M5 to High. Delete "two reports disagree". Add to section 4: "Untick Turbo in the create form; check every agent-spawned task."

**F2 (A1).** M5 cites `server/server.go:2100`, which is `writeErr(w, 400, "task category not found or invalid")`. **Fix:** cite `:2095`.

**F3 (A3, A8).** Section 3.3 says "The only call to a fixed vendor host is the update check". The next bullet contradicts it: `agent/session_affinity.go:246-248` falls back to `https://api.openai.com/v1` and `https://api.anthropic.com`. Other fixed hosts:
- `server/manager.go:1285-1288`: duckduckgo, brave, tavily, keenable (search backends)
- `server/server.go:4792`: api.deepseek.com
- `server/server.go:4864`: api.ipify.org
- `notify/telegram.go:101` and `notify/slack.go:17`

Every one of these needs operator configuration or action. I found nothing that contacts a host at start or on a timer by itself. **Fix:** "The only fixed vendor host contacted without operator configuration or action is the opt-in update check. The following fixed hosts are reached only after the operator configures or triggers them: …"

**F4 (A4).** The code registers 333 routes, not 317:
- 310 in `apiRoutes` (`server/server.go:879-1228`)
- 11 in side questions (a 3×3 loop at `server/side_questions.go:275-283`, plus 285-286)
- 5 in `server/sharedbrowser_api.go:26-30`
- 7 in `server/finding_traffic.go:85-91`

The 7 public routes are correct. The embedded UI at `/` is also served without auth (`server/server.go:1257`). **Fix:** "7 of 333 API routes are public; the static UI at `/` is public."

**F5 (A5).** H4 holds. There is no code floor:
- `MatchPersistence` returns nothing when no `[built-in]` ask row matches (`intercept/persistence.go:48-53`).
- `MatchBuiltin` keys on the name prefix (`intercept/intercept.go:1092`).
- The seed functions run once, guarded by a settings flag (`db/db.go:904`: `SetSetting("intercept_default_rules_v2", "done")`), so a restart does not restore deleted rows.

H4 is incomplete in two ways:
- Rules can also be disabled (`POST .../toggle`, `server/server.go:1176`). They can also be edited (`PUT`, `:1174`), for example by renaming a rule so it loses the `[built-in]` prefix.
- `server/perm/perm.go:14-16` defines only `Public` and `Authenticated`, and there is no user-management route. So "any logged-in user" means any session of the seeded `ARTEX` account (`server/auth.go`: `artexUsername = "ARTEX"`).

**Fix:** name all three routes. Say that seeds do not restore deleted or edited rows. Drop "Keep one account".

**F6 (A1, H3).** "Reduced guard that skips all 'ask' rules" is imprecise in both directions:
- It also skips all user deny rules (`guard/guard.go:42`: `built-in deny rules and target gate only, no user rules`).
- It still applies the built-in persistence asks (`guard/guard.go:216-217`: `in the target-only guard too`).

**Fix:** "applies only built-in deny rules, the persistence approvals and the target gate."

**F7 (H5).** "The target gate is opt-in" is overstated. `db/tasks.go:315-320` sets `t.TargetGate = hasScope` when the field is omitted, so the gate is on for tasks with linked companies or block rules. Under the default Turbo (F1), the gate's requests are accepted automatically. **Fix:** state both facts.

**F8 (A6).** The claim holds:
- All sessions go through `agent/session.go:22-29` (a nil tool list becomes empty, and background tools are disabled in required mode), or through `agentcore.Run` with an explicit empty list (`agent/provider.go:858`).
- The file tools are wrapped (`agent/filetools.go:47-60`).
- `ShellSessionTools` is used only outside required mode (`server/assembly.go:427-428`).
- Custom tools call `actool.NewBash` only outside required mode (`server/customtool.go:586`).
- `agent/toolrag.go:163` only reads tool names.

The report misses one exception: `server/mcpdiscover.go:57-58` says "the sole exception to the required-mode panel stdio ban". It starts the seeded Playwright MCP, an agent-driven Chromium, in the panel through Norma's `mcp.NewStdioClient`, and `server/assembly.go:491-506` allows it whenever any proxy variable is set. **Fix:** add this to H1 and to section 4, condition 5.

**F9 (A7).**
- **(a) The rm regex.** The new pattern (`db/db.go` at upstream, `deleteCriticalDirsPattern`) requires `/` to be followed by `*`, a separator, end of input, or a listed directory name. It therefore no longer denies root-wide glob forms that the old bare-`/` alternative denied: `rm -rf /*/`, `/?*`, `/[a-z]*`, `/{etc,usr}`, `/e*`. **Fix:** list these.
- **(b) The refused address ranges.** The refused set is `sandbox/never.go:16-17` (upstream): `0.0.0.0/8`, `127/8`, `169.254/16`, the cloud metadata addresses, `::ffff:0:0/96`, `fe80::/10`, plus the management-overlay prefixes and their NAT64 forms. Domains are checked only against block rules (`db/turbo.go:233-244`). Private ranges do reach egress once approved (`sandbox/policy.go`, the CIDR loop). **Fix:** correct the list.
- **(c) Promotion is wider than the report says.** Every asset a worker records is promoted as well (`AddAutoScope` at upstream `agent/worker.go:644` and `agent/tools_insert.go:441`), not only scope the agent requests. **Fix:** say so, and say that the task Turbo default stays ON after the update.

**F10 (M6).** "With cookies" is not supported by the cited lines. `extension/background.js:132` stores `requestHeaders: info.headers` from `requestWillBeSent`, which does not normally carry the Cookie header, and the file uses no ExtraInfo events. It does capture response bodies (`:115-121`). **Fix:** "headers, including Authorization, and response bodies"; cite `:111-136`.

**F11 (A1, minor citations).**
- H1 cites `server/sandbox.go:58-65`, which is only the off-banner. The default is at `sandbox/types.go:224-229`, and the fail-closed path at `agent/sandbox.go:256-264`.
- M8 cites `web/package.json:15`, which is `generate:presets`. `prepare` is at `:14`.
- M7 cites `Dockerfile.mcp-rea:66`, which is `npm ci`. The `rea-agents` package is at `sandbox/rea/package.json:5`.
- H4 cites `intercept/persistence.go` without a line. Use `:45-53`.

**F12 (A8).** The first paragraph of section 1, "This holds for the tree…", reads as complete coverage. Section 6, item 1 says about 60 percent of the non-test Go lines and most of `web/src` were only pattern-searched. **Fix:** "No malware was found in what was read, or by pattern search elsewhere (see section 6)."

## A9: the three places I checked

1. **Code that runs at process start.** The only non-test `init()` is `agent/triage.go:49`, which stores a float. The container entrypoint `start.sh` is only a restart loop. The seeded MCP rows are disabled (`db/schema.sql:938-940`, `db/db.go:351-353`). Clean.
2. **Web UI runtime.** I read `web/src/proxy.ts` and `web/next.config.mjs` (rewrite to localhost only). The two HTML sinks are static: `web/src/scripts/theme-boot.tsx:112` and `web/src/components/ui/chart.tsx:95`. There is no `sendBeacon`, WebSocket or absolute-URL fetch. The public SVGs have no scripts. Clean.
3. **Code that runs on the host, and text aimed at an AI reader.**
   - `web/.husky/pre-commit` runs `web/src/scripts/generate-theme-presets.ts`. That script calls `execFileSync` on biome and writes one file.
   - `.gitattributes` keeps `skills/edr-bypass-re/` out of `git archive`; that folder holds one file, `SKILL.md`.
   - Several text files carry an executable bit, for example `skills/*/SKILL.md` and `egress/pace_test.go`. They are not binaries.
   - A search for AI-directed text found only test fixtures and the agent's own defensive prompt (`agent/untrusted_prompt.go:13`).

   Clean.
