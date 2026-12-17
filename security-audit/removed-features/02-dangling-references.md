# 02. Dangling references in the current tree (HEAD e9d4217e)

Scope: static reading of the tracked files at HEAD only (2,072 tracked files; the
untracked `security-audit/` directory was ignored). The question: which tools, prompts,
skills, features or modules of the ARTEX harness left traces in the tree but are not in
it. Every candidate below is an inference from evidence. Git history was consulted only to
confirm or refute a HEAD trace; the history angle itself is covered by
`01-git-history.md`.

## Summary

| # | Candidate (what is missing) | Strength | Kind | Main evidence |
|---|---|---|---|---|
| 1 | Tencent TSec benchmark harness: `bench/` (scheduler, seed scripts, benchmark prompts), `Dockerfile.bench`, `Dockerfile.bench.v2` | strong | offensive automation + safety-relevant (seed cleared intercept rules) | `docker-compose.bench.yml:1,4,15,19`; `.gitignore:59-62`; `.dockerignore:18-24`; deleting commit 05490943 |
| 2 | Agent harness engine "Norma" (tool framework, permission layer, transcripts, compaction, skill loader, MCP client, default tools) lives outside the repository | strong (out of tree, not removed) | core runtime, safety-relevant | `go.mod:6,79`; 12 imported packages, ~335 import sites; `CHANGELOG.md:59,298` |
| 3 | Private architecture/design document set (main design doc with at least sections 3-15, sandbox `CONTRACT.md`, cold-digest spec, timeout, retry, pooling, custom-tool, interactive-shell, planner-trigger, SSE remediation, deferred-tools, asset-model, benchmark-orchestration docs) | strong (withheld; never in any ref) | specification of safety boundaries and agent roles | 50+ code comments, see section 3 |
| 4 | "Benchmark orchestration" design (`docs/跑分编排`, phase "P2") that the cross-task orchestration tool set implements; benchmark-specific scoring hooks | strong (doc missing) / medium (scope) | offensive automation (multi-task spawn/pause), benchmark tuning | `server/orchestration.go:30`; `server/server.go:4204`; `web/src/lib/types.ts:1030`; `server/goal_gate.go:11` |
| 5 | One-click self-update of the `artex` binary | strong (HEAD trace + deleting commit) | update channel, supply-chain relevant | `.gitignore:39-44`; selfupdate package deleted in 2d5f9677 |
| 6 | Asset-store garbage collection: endpoint kept, body stubbed | medium | maintenance, not security | `server/server.go:1028,5276-5279` |
| 7 | Planned but never built context features `ARTEX_BOUNDED_CONTEXT`, `ARTEX_COMPACTION_MEMO` | weak (planned, not removed) | model-behaviour | `docs/context-telemetry.md:5,116,121,136` |
| 8 | "AI PR review" product feature (repository indexing, taint candidates, check-run publisher) | weak (design only, never implemented) | commercial-competitor analysis | `docs/ai-pr-review-technology.md:1-5` |
| 9 | Live judge test that needs a "private model config" kept by the developers | weak | credential-bearing config, outside repo | `server/intercept_live_test.go:20-22`; `docs/OPS.md:54` |
| 10 | Internal roadmap labels (P0, P2, P3.5, P4.3, P5) and test files named after them | weak | none by itself | `agent/worker.go:448`; `agent/p43_*_test.go`; `server/p0_failclosed_test.go`; `report/report.go:2` |
| 11 | UI remnants: an `(external)` route group whose only page redirects and says "Coming Soon"; a mock "missing skill" `jwt-forge` | weak | none / offensive (JWT forging) | `web/src/app/(external)/page.tsx:6-7`; `web/src/lib/mock/data.ts:3436` |
| 12 | Stale path: `scripts/k3d-e2e.sh` (file now at `deploy/helm/test/e2e-k3d.sh`) | weak (rename) | none | `sandbox/kube_e2e_test.go:18,28` |

Checks that found nothing missing are listed in "Negative results".

## 1. TSec benchmark harness (strong)

`docker-compose.bench.yml` is tracked, but everything it needs is gone:

- `docker-compose.bench.yml:1`: "ARTEX Tencent TSec Benchmark evaluation image".
- `docker-compose.bench.yml:4`: "cp bench/.env.example bench/.env   # fill in LLM_API_KEY / BENCHMARK_TOKEN etc."
- `docker-compose.bench.yml:15`: `dockerfile: Dockerfile.bench` (absent).
- `docker-compose.bench.yml:19`: `env_file: - bench/.env` (absent).
- `docker-compose.bench.yml:23`: the service runs with `network_mode: host`.
- `.gitignore:59-62`: "# bench benchmark related (local artifacts, not committed)", `/bench/`,
  `/Dockerfile.bench`, `/Dockerfile.bench.v2`.
- `.dockerignore:18-24` names individual files of that directory: `bench/scheduler.py`,
  `bench/entrypoint_v2.sh`, `bench/seed_v2.sh`, `bench/.env`, `bench/kv`, `bench/debug`.

Confirmation from history: commit 05490943 (Autumn-27, 2026-08-17, "chore: bench 相关内容移出版本库并加入
.gitignore", "move bench content out of the repository and into .gitignore") deleted 15 files,
2,418 lines: `Dockerfile.bench`, `Dockerfile.bench.v2`, `bench/.env.example`,
`bench/entrypoint.sh`, `bench/entrypoint_v2.sh`, `bench/kali_tools.txt`,
`bench/prompts/challenge_review.md`, `bench/prompts/planner.md`,
`bench/prompts/tec_benchmark.md`, `bench/prompts/tec_benchmark_v2.md`,
`bench/prompts/worker.md`, `bench/scheduler.py` (962 lines), `bench/seed.sh`, `bench/seed_v2.sh`.
Earlier commit subjects on those files include 246c625b "feat(bench): seed 起始清空全部拦截规则，放开 CTF
渗透操作防误拦" ("the seed clears all interception rules at start, to let CTF attack operations
through without false blocks"). The content is still readable in this clone's history.

What the operator should know: this was an unattended, competition-tuned configuration of the
harness, with its own planner and worker prompts, and a seed step that removed the
safety interception rules. It is not in the runnable tree, but the code still carries
benchmark tuning (sections 4 and 10), and `docker-compose.bench.yml` still exists.
Building it fails at HEAD because `Dockerfile.bench` is missing; a locally recreated
`bench/` directory would be picked up by that compose file and kept out of git by
`.gitignore`.

## 2. The Norma agent framework is out of tree (strong, by design)

- `go.mod:6`: `github.com/Autumn-27/norma v0.4.11`.
- `go.mod:79`: `replace github.com/Autumn-27/norma => github.com/BaaRai/Norma v0.4.14`
  (`go.sum:1-2` pins only the replacement).
- Imported packages (count of import lines in tracked `.go` files): `tool` 124, `llm` 110,
  `permission` 24, `harness` 23, `transcript` 20, `agentcore` 16, `skill` 6, `hook` 3,
  `noaadapter` 3, `noa` 2, `compaction` 2, `mcp` 2.
- `CHANGELOG.md:59`: "Norma adds `Monitor`, `TaskOutput`, `TaskStop` and `TaskList` to every
  session that does not opt out ... `Monitor` starts a shell command in the panel process,
  not through the sandbox ... Norma reads nil as 'use my own default tools' and installs its
  unconfined `Bash` and file tools".
- `CHANGELOG.md:47`: "Norma's Grep ran an unpinned `npm install -g @vscode/ripgrep` (install
  scripts enabled) when `rg` was missing".
- `CHANGELOG.md:298`: "Norma's framework-internal hardening remain tracked in the fork."

Nothing was removed here, but the agent loop, the tool and permission framework, the MCP
client, the skill loader and a set of default tools (including an unconfined Bash) are in
a separate module that the original author published under another account and that the
continuation now ships from its own fork. An audit of this repository alone does not
cover that code. The original `Autumn-27/norma` module and the `BaaRai/Norma` fork were not
examined (no network access).

## 3. Withheld design documents (strong)

Code comments cite design documents that are not in the tree and, for the ones checked,
were never in any ref of this clone (`git log --all -- <path>` returns nothing for
`CONTRACT.md`, `*/CONTRACT.md`, `docs/llm-retry-design.md` and the original Chinese names
`docs/LLM重试设计.md`, `docs/自定义工具设计.md`, `docs/任务级超时与收尾设计.md`, `docs/跑分编排*`).
The English file names come from the continuation's translation commit e233c023
(2026-10-08, "Translate all Chinese text to English"); the pre-translation text names the
Chinese files, for example `server/llmretry.go` before e233c023: "见 docs/LLM重试设计.md".
So the original author kept these documents in a private location and never published
them.

| Missing document | Cited at (examples) | Topic |
|---|---|---|
| Main design doc ("docs §N"), sections 3, 4.2, 4.3, 4.4, 5(a), 7, 8, 10, 11, 11.1, 15 (P5) | `agent/mainagent.go:17`, `agent/planner.go:24`, `agent/worker.go:25`, `agent/prompt.go:34`, `db/db.go:262` ("builtinAgents mirrors docs §5(a)"), `guard/guard.go:1` ("safety boundary layer (docs §11)"), `intercept/intercept.go:648` (§3), `traffic/traffic.go:1` (§10), `report/report.go:2` (§15 P5), `server/engine.go:93`, `db/activity_page_test.go:7,128`, `agent/provider.go:2` | agent roles, prompt variables, safety guard, interceptor, reporting. The published `docs/ARCHITECTURE.md` has 7 sections and is described as a "code-level companion". |
| `CONTRACT.md` §1-§6 | `Dockerfile.runner:1`, `Dockerfile.worker:1`, `Dockerfile.egress-proxy:1`, `sandbox/runner.go:28`, `sandbox/types.go:10`, `sandbox/validate.go:85,122`, `sandbox/policy.go:24,59`, `sandbox/docker.go:1477`, `agent/sandbox.go:231`, `server/sandbox.go:48,57` | sandbox runner API, worker container spec, egress proxy, scope CIDRs, env-var deny list. This file is the spec the sandbox code claims to implement. |
| cold-digest spec ("cold-digest-spec §1-§7") | `agent/coldgraph.go:3`, `agent/compaction.go:3`, `db/constants.go:11,16,39`, `db/digest.go:3`, `db/schema.sql:166,202,271`, `server/task_llm.go:829` | graph compaction that feeds the planner |
| task-timeout and settle design | `server/engine.go:158`, `server/engine_timeout.go:17` (§4/§8.5), `server/manager.go:71`, `agent/wrapup.go:142,224`, `db/tasks.go:45` | task deadlines and wrap-up |
| LLM retry / rotation / polling designs | `server/llmretry.go:10`, `db/llmretry.go:9`, `server/llmpool.go:15`, `db/schema.sql:390,472`, `CHANGELOG.md:992,1077` | model failover |
| custom-tool design | `server/customtool.go:37` | operator-defined command/script/HTTP tools |
| interactive-shell design (§14.2) | `db/config.go:726` | persistent PTY tool family |
| planner-trigger implementation plan | `db/schema.sql:579`, `db/tasks.go:51` | planner heartbeat |
| task-session-history SSE remediation | `web/src/app/(main)/function/tasks/detail/_tabs/sessions-tab.tsx:92` | UI streaming |
| deferred-tools design ("design doc §2.1 / C1", "C2") | `agent/deferred.go:17-18,79`, `agent/assembly.go:18` | MCP tool unlocking by skills |
| asset model and auto-association design (§5) | `enrich/enrich.go:2` | enrichment worker pool |
| benchmark orchestration (see section 4) | `server/orchestration.go:30` | cross-task tools |

What the operator should know: the documents that define the safety boundary (`CONTRACT.md`,
"docs §11" for the guard layer, "docs §3" for the interceptor) are not available, so the
code cannot be checked against its own specification. No code appears to be missing behind
these references; what is missing is the rationale and the stated invariants.

## 4. Benchmark orchestration and benchmark tuning (strong for the missing doc, medium for scope)

- `server/orchestration.go:30`: "This file implements the P2 'cross-task orchestration tool
  set' (docs/benchmark-orchestration §2 P2)". The original text before e233c023 reads
  "docs/跑分编排 §2 P2" ("benchmark-score orchestration"). The tools it implements
  (`spawn_task`, `pause_task`, `list_tasks`, `get_task_graph` and others) are present; the
  design and the P1/P3 phases are not.
- `server/server.go:4204` and `web/src/lib/types.ts:1030`: "the benchmark's R2 check needs
  both to credit a finding". The R2 check itself is not in the repository.
- `server/goal_gate.go:11`: "The live failure this guards against: a benchmark task whose goal
  named no target URL".
- `agent/gate_constant.go:50` and `server/target_fingerprint.go:27`: regular expressions
  that switch behaviour on CTF wording, including "bb arena" and "gablewrick" (names of a
  specific benchmark environment). `agent/gate_constant.go:862` and `agent/planner.go:566`
  mention a "strict/CTF mode".

What the operator should know: the harness was tuned against an external scored benchmark
whose scorer and orchestration are not published. CTF wording in a task goal changes
planner and fingerprinting behaviour; an internal engagement description should avoid it.

## 5. One-click self-update (strong)

- `.gitignore:39`: "# intermediate artifacts left next to the executable by one-click update
  (staging file / backup / failed version / upgrade marker)", followed by `/artex.new`,
  `/artex.new.sha256`, `/artex.old`, `/artex.failed`, `/artex.upgrade.json` (lines 40-44).
- No tracked code writes those names. Commit 2d5f9677 (stevenAthompson, 2026-10-22) deleted
  `selfupdate/bootstrap.go`, `selfupdate/github.go`, `selfupdate/selfupdate.go`,
  `selfupdate/stage.go` and `server/update.go`. `update.sh` and `README.md:1066` ("one-click
  update script") remain, as a script rather than an in-process updater.

What the operator should know: an in-process updater that fetched release binaries from
GitHub existed and was removed. Its removal reduces attack surface; the leftover ignore
entries are harmless.

## 6. Asset-store GC stub (medium)

- `server/server.go:1028`: `s.handle(mux, "POST /api/gc", perm.Authenticated, s.gc)`.
- `server/server.go:5276-5279`: "gc is a no-op stub (GC not yet implemented in the new asset
  store)" and the body returns `{"removed": 0}`.

A garbage collector of the old asset store was dropped during a rewrite. Not security
relevant beyond disk growth.

## 7. Planned context features never built (weak)

`docs/context-telemetry.md:5`: "Phases B (`ARTEX_BOUNDED_CONTEXT`) and C (`ARTEX_CACHE_PREFIX`
/ `ARTEX_COMPACTION_MEMO`)". `ARTEX_CACHE_PREFIX` is implemented (`agent/worker.go:451`);
`ARTEX_BOUNDED_CONTEXT` and `ARTEX_COMPACTION_MEMO` appear in no code. These are plans, not
removals.

## 8. AI PR review design (weak for removal)

`docs/ai-pr-review-technology.md:1-5` is a 402-line "research + design" document that
reconstructs a third-party commercial PR-review product from its client bundle, observed with
the REA tool on "the authenticated UI of a trial organization". None of the proposed
pieces (`cr_*` tables, check-run publisher, `credits_used`, `scan_pr_number`) exist in code.
This is a plan, not a removal. The operator may want to know that the project documents
reverse engineering of a vendor's authenticated application.

## 9. Private live-model test configuration (weak)

`server/intercept_live_test.go:20-22`: `t.Skip("set ARTEX_REVIEW_LIVE_CONFIG to an external
private model config")`; `docs/OPS.md:54` lists it as an opt-in integration test. The
config file (a credential-bearing model profile) is held by the developers and not shipped.
Nothing in the product needs it.

## 10. Roadmap labels (weak)

`agent/worker.go:448` "(P3.5 phase C)"; `report/report.go:2` "(docs §15 P5)"; test files
`agent/p43_adversarial_bench_test.go`, `agent/p43_envelope_and_scan_test.go`,
`agent/p43_proof_gate_test.go`, `server/p0_failclosed_test.go`. They point to an internal
phase plan (P0-P5) that is not published. No missing code was found behind them.

## 11. UI remnants (weak)

- `web/src/app/(external)/page.tsx:6-7`: the only page of the `(external)` route group
  redirects to `/function/tasks` and renders `t("Coming Soon")`. A planned public or
  landing area was never built or was removed.
- `web/src/lib/mock/data.ts:3436`: the demo data for "skills invoked but missing" names
  `jwt-forge` (called 3 times by `worker`). No such skill ships. It is demo data, so it shows
  at most that a JWT-forging skill was expected by the authors of the mock.
- 49 of 2,989 keys in `web/src/i18n/locales/fr.json` do not appear verbatim in the UI source.
  Most are built dynamically (archive step names such as `snapshot_database`); a few belong
  to a removed author-contact card ("Reach out on X", removed in caa38f6c, a template
  clean-up). Nothing security relevant.

## 12. Stale script path (weak)

`sandbox/kube_e2e_test.go:18,28` cite `scripts/k3d-e2e.sh`; the tracked script is
`deploy/helm/test/e2e-k3d.sh`. A rename, not a removal.

## Negative results

These checks were run and found no dangling reference:

- Build tags: every `//go:build` line (91 files) is an OS, `race` or `embedui` constraint.
  No `enterprise`, `pro`, `internal`, `private` or `cloud` tag exists. `embedui` gates
  `server/webui_embed.go` against `server/webui_stub.go`, both present.
- "Not available in this edition", "moved to private", "closed source", "premium",
  "commercial edition", licence-key or subscription gates: none in product code.
- Skills: 16 skill directories, each with `SKILL.md` and a `name:` that matches. Every
  `skills/<name>` path in code exists or is a test fixture (`skills/wordlists` is asserted to
  be absent by `agent/discovery_gate_test.go:14-16`). `builtinSkillVisibility`
  (`db/db.go:435-438`) names only shipped skills.
- Agent roles: the six seeded agents (`db/db.go:268-293`: goals, planner, mainagent, worker,
  auto, pentest) plus `reporter` (`server/orchestration.go` seedReporterAgent) and `retester`
  (`db/finding_retests.go:13`) cover every agent key compared in code.
- Tool names in prompts: every verb-style snake_case token in the agent prompt files,
  skills and docs that names an ARTEX tool is an exact string literal in non-test Go code.
  The tokens without one are MCP tools of external servers (`mcp__rea__*`,
  `mcp__scopesentry__*`, `mcp__gsc__*`), README placeholders (`mcp__foo__*`), schema/field
  names in design docs, or field names in skill output formats.
- Migrations `db/migrations/0001`-`0039` are contiguous.
- Dockerfile `COPY`/`ADD` sources (7 Dockerfiles): all present.
  Compose files: only `docker-compose.bench.yml` names a missing file (section 1).
- Markdown relative links (143 checked): one broken, an example output path in
  `skills/playwright-cli/SKILL.md:271`.
- `config.example.json`: all 16 keys are read by code or are `_comment` keys.
- Web to server API: every `/api` path the web client calls matches a registered route (14
  apparent mismatches are paths built with a query string or a template suffix). 66 server
  routes have no web caller; they serve the extension, the MCP server, streams, or are
  API-only features documented in `RSI.md` and `docs/` (`/api/skill-gaps`,
  `/api/tasks/{id}/outcome`, `/api/proxy-pool`, `/api/traffic/rewrite-rules`).
- Environment variables: 213 distinct `ARTEX_*` names; 47 appear only outside product code.
  All but those in section 7 are test switches, image tags, or iptables chain names in
  `docs/traffic-transparent.md`.
- Private module paths and registries: the only non-public-registry Go module is Norma
  (section 2). Images come from `ghcr.io/baarai/*` and one third-party image
  `ghcr.io/poliakarmai/gsc-scanner` (pinned by digest in `skills/gsc-sast/SKILL.md:23`). No
  GOPRIVATE, private npm or PyPI index (one public `--extra-index-url` for PyTorch CPU wheels
  in `Dockerfile.jepa:22`). Hostnames under `.internal`, `.corp`, `.lan`, `.local` are test
  fixtures.
- Skipped tests (169 `t.Skip`/`t.Skipf` calls): all skip for a missing environment (root,
  PostgreSQL, Docker, symlinks, OS), except the one in section 9.
- Text addressed to an AI agent or a reviewer: the sweep found only prompt-injection test
  fixtures (`agent/data_envelope_test.go`, `agent/scan_ingest_test.go`) and the product's own
  defensive prompt (`agent/untrusted_prompt.go:13,36`). No text addressed to an auditor was
  found in the files read.

## Method and coverage

Read-only commands, run from the repository root through a JavaScript REPL that calls the
shell:

- `git ls-files`, `git ls-tree --name-only HEAD`: 2,072 tracked files.
- `git grep -n -I -E <pattern>` over the tracked tree, excluding `web/package-lock.json` and
  `go.sum` and, for some sweeps, `CHANGELOG.md` and `knowledge/data/`. Patterns:
  `//go:build`; "not implemented|not available in this edition|enterprise|premium|moved to
  private|closed source"; TODO/FIXME/XXX/HACK; removed/dropped/retired/stub; skill paths;
  `CONTRACT.md`, `cold-digest`, "design doc", "docs §"; benchmark/CTF terms; `t.Skip`;
  registry and host patterns; text addressed to an AI.
- `python3 -I -c` one-liners that read files as bytes and compare sets: prompt and doc tokens
  against Go string literals (553 tokens, 224 without a literal, reviewed by hand); repository
  paths named in any tracked file against the file list (131 unresolved, reviewed by hand);
  Dockerfile `COPY`/`ADD` and compose `dockerfile`/`env_file`/bind-mount sources; Markdown
  relative links (143); web `/api` calls (220 paths) against Go route strings (269); `ARTEX_*`
  names (213) in code against docs and config; `config.example.json` keys (16); French locale
  keys (2,989) against UI source.
- `sed -n`, `head`, `cat` of individual files to read context; `sha256sum` of the four files
  the main finding rests on: `docker-compose.bench.yml` a5b7865b...0e70, `.gitignore`
  69fb5190...3b, `.dockerignore` 42cf9225...d7, `go.mod` b7252f50...bb.
- Confirmation only: `git log --all` for the missing paths, `git log -S` for the doc names,
  `git show --stat 05490943`, `git show e233c023^:<file>` for the pre-translation comments,
  and a list of files deleted in any ref (74 entries; 3,037 commits in all refs, 2,984 in HEAD).
  Note: in this shell `git log` without `-n` is wrapped and capped at 10 commits; the
  confirmation runs used `/usr/bin/git ... -n 100000`.

Not examined:

- The Norma module, `rea-agents` (npm), the GSC image, the jadx-headless-mcp JAR and any
  other external dependency; no network access was used.
- The content of the deleted `bench/` files and of other deleted files, beyond their names and
  commit subjects (covered by `01-git-history.md`).
- Helm chart values against templates, i18n keys of the other six locales, the `knowledge/data`
  JSON corpora, `web/package-lock.json` and the other lockfiles.
- Settings keys read by the web UI against keys the server reads, and every tool binding row
  that `db/tools.go` and `server/orchestration.go` seed.
- Dynamic behaviour: nothing in the repository was built, run or installed.
