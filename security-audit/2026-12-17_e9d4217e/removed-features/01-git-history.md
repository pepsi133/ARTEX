# Removed or withheld capabilities: git history angle

Scope: the git history of this repository (fork of BaaRai/ARTEX, itself a continuation of Autumn-27/ARTEX), branch `security-audit/2026-12-17`, HEAD `e9d4217e`. This is inference from evidence in commits, trees and code comments. Nothing in the repository was executed. The top-level `security-audit/` directory was ignored.

Strength scale: **strong** = a deleting commit, an explicit commit message or a dangling reference; **medium** = indirect but consistent evidence; **weak** = speculation.

## Summary table

| # | Capability | Removed / withheld how | Evidence (short) | Strength | Kind |
|---|---|---|---|---|---|
| 1 | Pre-publication history of the whole product | Published as one squashed import | `0ef85614` "chore: ARTEX 初始化", 287 files, +70,178 lines, no parent | strong | provenance |
| 2 | Private design documents (architecture, benchmark orchestration, interactive shell, task timeout, asset model) | `/docs/` git-ignored from the first commit; referenced but never committed | `.gitignore` in `0ef85614` (`/docs/`); comments such as `server/orchestration.go` "docs/跑分编排 §2 P2" in `0ef85614`; 12 "docs §" references remain at HEAD | strong | design / offensive orchestration |
| 3 | RoE authorization-scope mechanism (natural-language rules of engagement compiled to scope rules) | Removed before the first public commit | `guard/guard.go:4` at HEAD: "(The RoE authorization-scope mechanism was removed; a replacement may be added later.)"; initial README lists "RoE 编译器 (P6)" | strong | safety |
| 4 | Dual SQLite `graph/` package | Replaced by PostgreSQL `db/` before publication; README still described it | initial `README.md`: "`graph/` — 双 SQLite 图" and "go test ./graph/ ./guard/"; `db/db.go:1` in `0ef85614`: "取代旧 graph 单文件 SQLite" | strong | architecture |
| 5 | Pre-publication tool names `upsert_asset`, `asset_neighbors` | Tools gone before publication, prompts still named them | `agent/worker.go:140` and `agent/planner.go:135` in `0ef85614` name `asset_neighbors`; no tool of that name is registered in that tree | strong | agent tooling |
| 6 | Hard-coded destructive / exfiltration gating in the guard | Moved to deletable DB intercept rules (exfil rule off by default) | `46b7cdbe` "guard.go 删除写死的 reDestructive/reExfil gating"; `guard/guard.go:5-7` at HEAD | strong | safety (weakened) |
| 7 | Benchmark / CTF harness (`bench/`: scheduler, CTF prompts, seed scripts, Kali tool list, Dockerfiles) | Deleted and git-ignored | `05490943` (−2,216 lines); `.gitignore` "/bench/", "/Dockerfile.bench" | strong | offensive + credential-bearing |
| 8 | Benchmark seed that deletes every intercept rule | Part of #7 | `246c625b` bench/seed.sh "删除全部拦截规则(含内置)，放开防护" | strong | safety bypass |
| 9 | Cross-engagement "tradecraft memory" (RecallMemory / RecordMemory, auto-injection) | Disabled for workers; implementation lives in the external Norma module | `2d93f07a` "关闭跨 engagement 记忆"; comment "docs §8 G4" | strong | offensive knowledge / data retention |
| 10 | Worker SDK tools MultiEdit, Glob, Grep | Filtered out of the worker tool set | `2d93f07a` `defaultToolsExcept("MultiEdit", "Glob", "Grep")` | strong | tooling |
| 11 | `goal_met` default binding and planner guidance | Unbound by default, prompt text removed | `438e32e5` | strong | agent behaviour |
| 12 | Goalless direct-intent execution | Removed from main, moved to branch `feat/goalless-intent-execution` | `2c9ea0c5` | strong | agent behaviour |
| 13 | Cross-agent worker direction synchronization | Reverted | `6ce048cb` (−158 net) | strong | agent behaviour |
| 14 | Agent core harness (Norma) | Not in this repository; external Go module, now a fork | `go.mod`: `github.com/Autumn-27/norma v0.4.11`, `replace ... => github.com/BaaRai/Norma v0.4.14` | strong (withheld from this tree) | core harness |
| 15 | In-app self-update from Autumn-27 GitHub releases | Removed by the continuation | `2d5f9677` (selfupdate/, server/update.go, −410) | strong | supply chain |
| 16 | `php2shell` LFI-to-RCE skill and vendored PoCs | Removed by the continuation | `757a9cfb`, `82297a04` (10 files, −741) | strong | offensive (exploit code) |
| 17 | `edr-bypass-re` skill | Present in the tree, excluded from source archives | `.gitattributes`: "skills/edr-bypass-re/ export-ignore" (`4c7dace5`) | strong | offensive |
| 18 | Untrusted-output boundary (Norma prompt-injection boundary) | Enabled, then reverted to off | `62571c9b` "keep untrusted-output boundary off until isolated smoke test" | strong | safety (not enabled) |
| 19 | Original author's channels: live demo, WeChat group, release links | Removed from README | `e771e4f1` (screenshots/wx.png deleted) | strong | community / commercial |
| 20 | Unmerged capability branches: inline deception proxy, Coraza virtual patching, anti-tarpit guard, Android ADB client | Exist only on remote branches | `194a5c4e`, `67fe9a3f`, `4b668fb3`, `dafcdc2f` | strong (not in HEAD) | defensive / offensive |
| 21 | Private `gsc-core` source and `gsc-sandbox` image in the gsc-sast skill | Replaced with a public image | `96f08cbd` | strong | commercial / private dependency |
| 22 | Prompt text trimmed (planner, worker) | Repeated "精简" refactors | `7e5d1749`, `1c2d7145`, `24b9a93d`, `25217afd` | medium | agent instructions |
| 23 | Later Autumn-27 work not carried over | Unknown: the original repository is gone | last Autumn-27 commit in this history `d1196853` 2026-10-07; fork starts `0aa83714` 2026-10-08 | weak | unknown |

## Findings in detail

### 1. Squashed initial import (strong)

The first commit, `0ef85614` (Autumn-27, 2026-07-26, "chore: ARTEX 初始化"), adds 287 files and 70,178 lines with no parent. It contains a mature product: agent/ (planner, worker, main agent, prompt catalog, tool catalog), db/ (PostgreSQL, 27 files), server/ (30 files), guard/, intercept/, traffic/, report/, enrich/, mcphttp/, three skills (`api-recon`, `playwright-cli`, `scopesentry`) and a 165-file web UI. Mock data in that tree is dated 2026-07-24 (`web/src/lib/mock/data.ts:234`). Everything developed before 2026-07-26 is invisible; items 2 to 5 are traces of that period.

### 2. Private design documents (strong)

The initial `.gitignore` ignored `/docs/` until `9f827577` (2026-11-17, BaaRai, "chore: stop ignoring docs/"). No design document from the original author was ever committed; the only original-author-era doc (`docs/漏洞流量证据.md`, added `e6f81955` by ji ruo) was translated into `docs/vulnerability-traffic-evidence.md` in `e233c023`. Code in `0ef85614` cites documents that are absent:

- `agent/provider.go:2`: "See docs/ARTEX-架构设计.md" (architecture design)
- `server/orchestration.go:26`: "本文件实现 P2「跨任务编排工具集」(docs/跑分编排 §2 P2)" (benchmark-scoring orchestration)
- `db/config.go:266`, `server/assembly.go:306`: "docs/交互式shell设计.md §14.2" (interactive PTY shell design)
- `server/engine_timeout.go:15`: "docs/任务级超时与收尾设计.md §4/§8.5"
- `enrich/enrich.go:2`: "docs/资产模型与自动关联设计.md §5"
- `README.md:50` (initial): "已实现（覆盖设计文档 P0–P6）" (implemented, covers design document P0 to P6)

At HEAD, 12 such references remain, for example `agent/worker.go:25` "(docs §4.4)", `guard/guard.go:1` "(docs §11)", `intercept/intercept.go:648` "See docs §3", `report/report.go:2` "(docs §15 P5)". The operator should know the design rationale for the guard, intercept judge and orchestration was never published.

### 3. RoE authorization-scope mechanism (strong, safety)

`guard/guard.go:4` in `0ef85614` and `guard/guard.go:4-5` at HEAD: "(The RoE authorization-scope mechanism was removed; a replacement may be added later.)". The initial README still advertised it: "guard/ — 安全边界（P1）：scope-as-code（解析 Bash 实参 host/URL/CIDR，越界拒绝）" and "RoE 编译器（P6）：自然语言授权 → scope 规则". `enrich/enrich.go:6` (initial) says HTTP probing "is gated by RoE (§5.2)". No commit in the published history adds or removes a RoE compiler; it was removed before publication. Scope enforcement at HEAD rests on other code (task scope, intercept rules, egress); that is for the security audit to evaluate. For a pen-test operator this is the most relevant removal: an authorization boundary existed and was taken out.

### 4. Dual SQLite `graph/` package (strong, architecture)

Initial `README.md` describes "`graph/` — 双 SQLite 图：资产图 assets.db + 探索图 task-<id>.db" and tells the reader to run "go test ./graph/ ./guard/ -v", but `0ef85614` has no `graph/` directory. `db/db.go:1` there: "Package db is the PostgreSQL data source for ARTEX (取代旧 graph 单文件 SQLite)". `cmd/artex/main.go:1` still said "runs the ARTEX backend: the dual SQLite graph stores". This is a refactor before publication rather than a withheld capability.

### 5. Dangling tool names in the first prompts (strong)

The worker prompt in `0ef85614` (`agent/worker.go:140`) lists "list_assets / asset_neighbors / list_facts / list_findings / node_detail"; `agent/planner.go:135` tells the planner to call `asset_neighbors`; `agent/tools.go:367` and `:383` refer the model to `asset_neighbors`; `agent/tools.go:606` and `server/assembly.go:264` mention `upsert_asset`. The tool set registered in that tree (37 names, see Method) has neither; the write tool is `insert_assets`. `asset_neighbors` was dropped from the worker prompt in `41818132` (2026-09-09) and last appears in `177bfeb7`. The removed bench prompts (#7) also use `upsert_asset` and `asset_neighbors`, so they were written against the pre-publication tool set.

### 6. Hard-coded destructive / exfiltration gating moved to deletable rules (strong, safety)

`46b7cdbe` (Autumn-27, 2026-08-15): "guard.go 删除写死的 reDestructive/reExfil gating … db 新增 seedDefaultInterceptRulesV2：破坏性系统命令(默认开)/数据外泄管道(默认关) 以普通[内置]规则 seed，可禁用可删除". HEAD `guard/guard.go:5-7`: "Destructive/exfil gating is no longer hard-coded here — it lives in the DB intercept rules (seeded as ordinary [built-in] rules, so users can disable or delete them)". The data-exfiltration rule is seeded off. Operators must not assume a built-in exfiltration block.

### 7 and 8. Benchmark / CTF harness and its rule wipe (strong, offensive and credential-bearing)

`05490943` (2026-08-17) "chore: bench 相关内容移出版本库并加入 .gitignore" deleted 14 files, 2,216 lines: `Dockerfile.bench`, `Dockerfile.bench.v2`, `bench/scheduler.py` (962 lines, "CWF-DR deterministic scheduler", `489c371c`), `bench/prompts/{tec_benchmark,tec_benchmark_v2,planner,worker,challenge_review}.md`, `bench/seed.sh`, `bench/seed_v2.sh`, `bench/entrypoint*.sh`, `bench/kali_tools.txt`, `bench/.env.example`. `.gitignore` keeps "/bench/", "/Dockerfile.bench", "/Dockerfile.bench.v2", so later work stayed local.

What it contained, read with `git show 05490943^:<path>`:
- `bench/prompts/tec_benchmark.md`: an orchestration agent for the "TSec Benchmark" (a 6-hour CTF scoring run): pick challenges, start containers, create tasks, submit flags. It embeds `{{BENCHMARK_TOKEN}}` and `{{BENCHMARK_BASE_URL}}` template slots and a hard-coded VPN health-check URL on a private (RFC 1918) address.
- `bench/prompts/worker.md`: a CTF variant of the worker prompt ("当前是在CTF场景下"), prioritising nuclei and offline PoC libraries and the interactive PTY shell for reverse shells.
- `bench/kali_tools.txt`: tool inventory (nmap, masscan, sqlmap, hydra, nuclei, offline PoC collections under /opt).
- `bench/.env.example`: placeholders for an admin password, an LLM gateway API key (a Tencent-hosted OpenAI-compatible gateway) and a benchmark platform token. The example file holds no secret values; the real `.env` was never committed.
- `246c625b` (2026-08-13) added to `bench/seed.sh`: "删除全部拦截规则 … 逐条删除所有拦截规则(含内置)，放开防护，避免 worker 被 deny 卡住" (delete every intercept rule, built-in ones included, to remove protection). This shows how the author ran the product without its safety rules.

### 9 and 10. Tradecraft memory and worker tools (strong)

`2d93f07a` (2026-09-10) "关闭跨 engagement 记忆，收敛默认工具面": removed `SetMemory`, the `mem *memory.Store` field ("cross-engagement tradecraft memory (G4)"), and with it the `RecallMemory` / `RecordMemory` tools and per-turn memory injection. The store itself is in `github.com/Autumn-27/norma/memory` (external). The initial README lists "tradecraft 记忆（G4）" as implemented. The same commit filters `MultiEdit`, `Glob`, `Grep` out of the worker's SDK tools. A memory that carries findings across engagements matters to an operator for client-data separation; it is off at HEAD for workers but the code path exists in Norma.

### 11 to 13. Agent behaviour removed or reverted (strong)

- `438e32e5` (2026-08-17): `goal_met` is no longer bound to any agent by default; two planner prompt passages about it removed; migration `unbindGoalMetDefault` strips it from existing databases.
- `2c9ea0c5` (2026-08-24): "goalless" direct intent execution (main agent dispatches intents after goals are met) removed from main (−71 lines), kept on a feature branch that is not among this repository's remote refs.
- `6ce048cb` (pphua, 2026-08-29): "revert: remove cross-agent worker direction synchronization" (`agent/worker_direction_sync_test.go` deleted, −158 net in key paths).
- `6c6311ff`, `79cd8d6d` (2026-09-17): dead global planner/worker and mainAgent builders removed (cleanup, no capability lost).

### 14. Norma, the agent core, is outside the repository (strong, withheld from this tree)

`go.mod`: `github.com/Autumn-27/norma v0.4.11` replaced by `github.com/BaaRai/Norma v0.4.14`. Norma supplies the agent loop, permission/hook layer, transcript store, memory store, the default tools (Read, Write, Edit, MultiEdit, LS, Glob, Grep, Bash, Sleep per `agent/toolcatalog.go` comments in `0ef85614`), the interactive shell tools (`shell_open` / `shell_close`, `server/assembly.go:233` in `0ef85614`), background tasks (`6f544185` "Disable Norma background-task tools in sandboxed agent sessions") and the untrusted-output boundary (#18). The behaviour of these tools cannot be reviewed from this repository. `9ef99cfa` and `e6b4f6c5` record the switch to the BaaRai fork.

### 15. Self-update (strong, supply chain)

`b42ec8ae` (2026-09-11) added one-click in-page update; `selfupdate/github.go` (at `2d5f9677^`) fetched `https://api.github.com/repos/Autumn-27/artex/releases/latest`. Removed by `2d5f9677` (stevenAthompson, 2026-10-22) after the original repository was deleted. `.gitignore` still lists its staging files (`/artex.new`, `/artex.upgrade.json`). Positive for the operator: no binary auto-update path remains at HEAD (confirm in the main audit).

### 16 and 17. Offensive research skills (strong)

- `php2shell`: an LFI-to-RCE skill with vendored PoCs (`scripts/poc/php2shell/…`), marked export-ignore in `6c121845` and `4c7dace5`, removed in `757a9cfb` (2026-12-01). Commit message: "The three PoC files are exploit code and triggered Windows Defender plus repeated \"repository is a trojan\" reports on every checkout. The analysis stays in the git history". The PoCs remain reachable via `git show 757a9cfb^:scripts/poc/php2shell/...`; antivirus on a clone that fetches full history may still flag pack files.
- `edr-bypass-re`: added `53bda9fe`, still at HEAD under `skills/edr-bypass-re/`, but excluded from generated source archives by `.gitattributes` ("skills/edr-bypass-re/ export-ignore"). A release tarball and a git clone therefore differ.

### 18. Untrusted-output boundary disabled (strong, safety)

`62571c9b` (2026-11-09): "Revert the four UntrustedOutputBoundary: true lines … remains disabled until an isolated smoke run is done". Removed from `agent/chat.go`, `agent/mainagent.go`, `agent/planner.go`, `agent/worker.go`. Whether a later commit turned it back on is for the main audit to check at HEAD (search `UntrustedOutputBoundary`).

### 19. Original author's channels (strong)

`e771e4f1`: "The live demo lines and the WeChat community group section (with its QR code screenshot) belonged to the original author's channels and are removed." Earlier `0aa83714` "README: note this is a private English fork of Autumn-27's ARTEX". `2ce2f8da` (Autumn, "add Cairn") only added two README lines. No commercial or "pro" edition is referenced anywhere in commit messages.

### 20. Capabilities only on unmerged remote branches (strong, not in HEAD)

`git branch -r --no-merged HEAD` lists 10 refs. Files that exist only there (84 paths in total, see Method):
- `origin/feat/inline-deception-proxy` (`194a5c4e`): `deception/`, `cmd/artex-deception-proxy/`.
- `origin/feat/vpatch-coraza-engine`, `origin/feat/vpatch-convergence-loop` (`67fe9a3f`, `4b668fb3`): `vpatch/` Coraza virtual-patching engine, `server/vpatch.go`, `db/virtual_patches.go`.
- `origin/feat/anti-tarpit-budget-guard` (`dafcdc2f`): `agent/tarpit_guard.go`.
- `origin/feat/android-adb-client`, `origin/feat/android-frontier-prereqs`, `origin/fix/record-fact-confidence`, `origin/fix/clean-clone-build`.
- `origin/release/v0.5.0`: one commit `11a95876` "release: v0.5.0" not on main.
- `upstream/main`: 42 newer upstream commits (telemetry, platform voice, landlock policy, Android device skill and others). These are the stretch-goal update candidates, not removals.

### 21. Private gsc-sast dependencies (strong)

`96f08cbd` (2026-12-06): "Replace the private gsc-core source + private gsc-sandbox:latest pull with the public engine image". The skill earlier depended on private, non-public code.

### 22. Prompt trimming (medium)

Repeated "精简" (trim) commits on the planner and worker prompts: `7e5d1749` (planner/worker body condensed, reseeded into existing databases), `1c2d7145`, `24b9a93d`, `90ccfadd` (graph_overview fields, −305 net; it also deleted the planner / main-agent tool `expand_index` and the `cold_index` overview field: "删除 cold_index 字段及其 expand_index 工具（含两处注册）"), `25217afd` ("remove unused finding traffic guidance"). The commit messages describe consolidation, not removal of capabilities. Apart from the translation (`e233c023`), the `skills/api-recon` lockfile rewrite (`e854fa54`) and the removals in #7 and #16, no commit deleted more than 68 lines from `agent/*prompt*`, `db/migrations/` or `skills/` (see Method).

### 23. Original work after the fork point (weak)

The last Autumn-27 commit here is `d1196853` (2026-10-07, "定版 0.3.15"); the continuation starts with `0aa83714` and `e233c023` on 2026-10-08. The original repository was deleted, so anything Autumn-27 committed later, or kept on unpublished branches, cannot be seen. `3675f7e5` (pphua, "sync upstream v0.3.6 changes") and `9e8b9e22` ("restore changes dropped by the upstream sync merge") show that at least one contributor synced from a copy outside this history and that a merge once silently dropped prompt reseeds; no other trace of a hidden fork was found.

## Timeline of removed or withheld capabilities

| Date | Commit | Event |
|---|---|---|
| before 2026-07-26 | (none) | Private development: SQLite `graph/`, `upsert_asset` / `asset_neighbors` tools, RoE compiler, design docs under ignored `/docs/` |
| 2026-07-26 | `0ef85614` | Squashed import; RoE already "removed"; docs ignored |
| 2026-08-11 | `b306d0a0` | Bench / CTF harness added |
| 2026-08-13 | `246c625b` | Bench seed deletes every intercept rule |
| 2026-08-15 | `46b7cdbe` | Hard-coded destructive / exfil gating moved to deletable DB rules |
| 2026-08-17 | `05490943` | Bench harness deleted and git-ignored |
| 2026-08-17 | `438e32e5` | `goal_met` unbound by default |
| 2026-08-24 | `2c9ea0c5` | Goalless intent execution removed from main |
| 2026-08-29 | `6ce048cb` | Worker direction synchronization reverted |
| 2026-09-10 | `2d93f07a` | Tradecraft memory and worker MultiEdit/Glob/Grep disabled |
| 2026-10-07 | `d1196853` | Last Autumn-27 commit in this history |
| 2026-10-08 | `0aa83714`, `e233c023` | BaaRai continuation; full translation |
| 2026-10-11 | `e771e4f1` | Demo, WeChat group, dead upstream links removed |
| 2026-10-22 | `2d5f9677` | Self-update removed |
| 2026-11-09 | `62571c9b` | Untrusted-output boundary turned back off |
| 2026-11-20 | `4c7dace5` | `edr-bypass-re` and `php2shell` excluded from archives |
| 2026-12-01 | `757a9cfb` | `php2shell` skill and PoCs removed |
| 2026-12-06 | `96f08cbd` | gsc-sast private dependencies replaced |
| 2026-12-09 | `194a5c4e`, `67fe9a3f`, `dafcdc2f` | Deception proxy, virtual patching, anti-tarpit guard left on unmerged branches |

## Text addressed to agents

No text in the commits or files read for this report addressed an AI agent, reviewer or auditor. `web/AGENTS.md` existed in `0ef85614` and was deleted in `5dbede42` ("删除模板残留文档", template leftovers); its content was not read.

## Method and coverage

All commands were read-only and were run against `/usr/bin/git` directly (the shell's `git` is wrapped by a tool that truncates output). Nothing from the repository was executed, built or sourced. No network access.

Commands, in substance:
- `git rev-list --count HEAD` → 2,984 commits; `git rev-list --all --count` → 2,995. `git log HEAD --no-merges` → 1,941 non-merge commits.
- `git for-each-ref refs/remotes` → 306 remote refs (origin and upstream). Branches were covered completely, not sampled: `git log --all` for deletions and file paths, and `git branch -r --no-merged HEAD` → 10 unmerged refs, 53 commits not reachable from HEAD.
- `git log --reverse`, `git show --stat 0ef85614`, `git ls-tree -r 0ef85614` (287 files).
- `git log --diff-filter=D --name-only HEAD` → 22 non-merge commits deleting 74 paths; `git log --all --diff-filter=D -m`.
- Path set difference: every path that ever appeared in `git log --all --name-only -m` minus `git ls-tree -r HEAD` (2,072 files at HEAD; 2,141 paths ever in HEAD's history, 69 gone; 84 more paths only on unmerged refs).
- `git log -M --diff-filter=R --name-status HEAD` → 4 rename commits; none neutralizes an offensive name (`assessment_identification` → `task_user_agents`, `artex.service` moved to `docs/examples/`, migration renumbered).
- Commit-message keyword scan on all 2,984 HEAD subjects and 53 off-HEAD subjects, English and Chinese terms (remove, drop, strip, sanitize, redact, disable, deprecate, private, internal, enterprise, pro, license, open source, upstream, original, revert, 移除, 删除, 去掉, 精简, 禁用, 关闭, 脱敏, 私有, 内部, 商业, 开源 and others); about 500 hits read by subject, about 30 opened with `git show --stat`.
- `git log --numstat` over 1,941 non-merge commits: deletions and net change per commit in agent/, skills/, guard/, intercept/, db/, db/migrations, server/, hardening/, egress/, sandbox/, llmpolicy/, bench/ (tests excluded); every commit with net < −150 or deletions > 400 was inspected. Prompt and skill files: every commit with ≥ 40 deleted lines inspected.
- Tool-name registry: tool names extracted from `*Tool("name"` calls and name-string lines in `agent/` and `server/` Go sources (tests excluded) at `0ef85614` (37 names), `d1196853` (51), `0aa83714` (51), HEAD (78) and 32 first-parent commits (every 40th of 1,249). Only `set_goals` and `expand_index` appeared outside HEAD's extraction. `set_goals` still exists at HEAD (registered through a different code pattern). `expand_index` was deleted in `90ccfadd` (see #22) and is the only sampled tool missing at HEAD; it survives only in `CHANGELOG.md`. Dangling names (#5) came from `git grep` on prompt text.
- `git grep` for design-document references ("docs §", 设计, 跑分编排) at `0ef85614`, `d1196853` and HEAD; `git log -S` for `SetMemory`, `upsert_asset`, `asset_neighbors`, `ingest_bbot`, `expand_index`, `PTY`; history of `.gitignore` and `.gitattributes`; `git grep` for DROP TABLE / DROP COLUMN in `db/` (tests only).

Not examined:
- The Norma module source (external; not in this repository, not fetched).
- The content of the PoC files and of most bench files beyond their heads; `web/` deletions beyond file names.
- Merge commits' own diffs except through `-m` path listings.
- The 42 upstream/main commits beyond their subjects and paths (separate stretch task).
- Whether any removed capability is reachable at HEAD by another name; that belongs to the code audit.
- Blob-level search of unreachable or dangling objects (`git fsck` was not run).
