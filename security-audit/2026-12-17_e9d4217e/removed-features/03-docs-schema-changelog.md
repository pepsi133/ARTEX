# Removed or withheld features: documents, changelog and data model

Scope: fork of BaaRai/ARTEX at HEAD `e9d4217e` (branch `security-audit/2026-12-17`). This report infers what existed in a private or earlier version of the ARTEX harness and was removed, disabled, stubbed, sanitized or kept out of the repository. Every statement is an inference from repository evidence. Sources: `CHANGELOG.md`, `README.md`, `RSI.md`, `SECURITY.md`, `docs/`, the SQL schema and migrations, the seed code in `db/`, the web locale catalogue, and git history (2,984 commits, root `0ef85614`, 2026-07-26).

Strength scale. **Strong**: a direct trace, such as a deleting commit, a commit message that states the removal, or a dangling reference to a named mechanism. **Medium**: several indirect traces that agree. **Weak**: speculation from a single indirect hint.

## Summary table

| # | Candidate | Removed or withheld by, and when | Strength | Nature |
|---|---|---|---|---|
| 1 | RoE authorization-scope mechanism, the "RoE compiler" (natural-language authorization to scope rules) and "scope-as-code" in the guard | Autumn-27, before the first public commit (`0ef85614`) | Strong | Safety |
| 2 | Hard-coded destructive-command and exfiltration gating in `guard/guard.go` | Autumn-27, `46b7cdbe` (2026-08-15): moved into DB rows the operator can delete. The exfiltration rule ships disabled | Strong | Safety |
| 3 | TSec Benchmark / CTF competition kit: two agents, two custom tools, triggers, CTF prompts, a scheduler, and a Kali image with AD and lateral-movement tooling and offline PoC corpora. Its seed script deleted every intercept rule | Autumn-27, `05490943` (2026-08-17): "moved out of the repository and added to .gitignore" | Strong | Offensive, safety, credential-bearing (placeholders) |
| 4 | Private design documents (at least 9, cited by section number from code) | Autumn-27: `/docs/` was git-ignored from the root commit until `9f827577` (2026-11-17) | Strong | Documentation of safety and orchestration design |
| 5 | Cross-engagement "tradecraft memory" for workers (`RecallMemory` / `RecordMemory`, automatic memory injection) | Autumn-27, `2d93f07a` (2026-09-10) | Strong | Offensive capability, cross-client data retention |
| 6 | `goal_met` tool bound to the planner by default | Autumn-27, `438e32e5` (2026-08-17): unbound by default, prompt text removed | Strong | Safety and quality |
| 7 | In-app self-update and version check (`selfupdate` package, `/api/update/*`) | stevenAthompson in the fork, `2d5f9677` (2026-10-22) | Strong | Safety (supply chain) |
| 8 | `php2shell` research skill with three vendored exploit PoCs | BaaRai, `757a9cfb` (2026-12-01); local copies `82297a04` | Strong | Offensive (exploit code, still in history) |
| 9 | `edr-bypass-re` skill: present in the tree and in the Docker images, excluded from generated source archives | BaaRai, `4c7dace5` (2026-11-20), `.gitattributes:6` | Strong (withheld from archives, not removed) | Offensive (EDR, AMSI and ETW countermeasures) |
| 10 | Agent runtime: Bash, file tools, interactive PTY shell, skill loader, MCP, background-task tools, memory store, compaction. All of it lives in the external module Norma | Out of tree since the root commit. Now replaced by the fork-owned `BaaRai/Norma v0.4.14` | Medium (not removed; never in this repo) | Everything that executes. Audit scope |
| 11 | Upstream terms of use that forbade any real penetration test | BaaRai, `cc7a42f7` (2026-10-11) | Strong | Legal and safety restriction removed |
| 12 | Pre-public versions up to v0.3.1, squashed into one 70,178-line root commit; a separate "upstream" line synced by hand | Autumn-27 (root `0ef85614`); `3675f7e5`, `9e8b9e22` | Medium | Provenance |
| 13 | `graph/` dual-SQLite module and OAST (G2) described in the root README but absent from the root tree | Autumn-27, before `0ef85614` | Medium (most likely a refactor) | Architecture |
| 14 | Original author's community channel (WeChat QR code), live demo links, and the "learning only" usage terms | BaaRai, `e771e4f1`, `4a901cb4` (2026-10-11) | Strong (trivial) | Commercial and community |
| 15 | Data model: dropped tables, columns or seed rows | none found | Negative result | — |
| 16 | Chinese-to-English translation of all prompts, comments and UI | BaaRai, `e233c023` (2026-10-08) | Weak (no removal found; semantics not compared) | Prompts (agent behaviour) |
| 17 | Text in the repository that addresses an AI agent | history only (`web/AGENTS.md` in `0ef85614`, deleted `5dbede42`) | Finding | Prompt-injection surface (benign template) |

## Findings

### 1. RoE authorization-scope mechanism, RoE compiler, scope-as-code (strong; safety)

- `guard/guard.go:4`: "(The RoE authorization-scope mechanism was removed; a replacement may be added later.)" The same sentence is already in the root commit `0ef85614:guard/guard.go:4`, so the removal happened before the first public commit.
- `enrich/enrich.go:7`: "probing is gated by RoE (§5.2)". This is a dangling reference: no RoE code exists in the tree.
- `agent/tools_insert.go:507`: "taskScopeLabel is the honest description of task_scope while the RoE is not back".
- The root README (`0ef85614:README.md:58-61, 68, 75`, Chinese) describes three things the root tree does not contain. The guard had "scope-as-code (parses Bash argument host/URL/CIDR, refuses out-of-scope)" and "RoE hot reload (mutex-protected, tightening takes effect immediately while running)". An "RoE compiler (P6): natural-language authorization → scope rules (LLM, with regex fallback)". A "security boundary" UI page with "scope/RoE compile/audit/failure attribution".
- The root frontend still had the field: `0ef85614:web/src/lib/types.ts:477` `roe_enabled: boolean;` and `0ef85614:web/src/lib/mock/data.ts:98` `roe_enabled: true,`.

What the operator should know: the original private design had an authorization (Rules of Engagement) layer that refused out-of-scope targets. It was removed before publication. The continuation later added its own target gate, task scope and egress controls (`CHANGELOG.md` 0.7.x Security sections). Those controls are what an internal engagement relies on. They are not the original RoE design.

### 2. Hard-coded destructive and exfiltration gating moved to deletable rules (strong; safety)

- Commit `46b7cdbe` (Autumn-27, 2026-08-15), subject translated: "destructive/exfil gating moved into deletable DB intercept rules". The diff deletes `reDestructive` (`rm -rf /`, `mkfs`, `dd if=`, fork bomb, `shutdown`, `reboot`, `> /dev/sd`) and `reExfil` (`curl|wget|nc ... | curl|wget|nc`) from `guard/guard.go`.
- Now: `guard/guard.go:4-7` says the gating "lives in the DB intercept rules (seeded as ordinary [built-in] rules, so users can disable or delete them)". `db/db.go:858-889` seeds `[built-in] Data exfiltration pipe`, and `db/db.go:862` says "The exfil rule ships DISABLED by default".

What the operator should know: no destructive-command block is compiled into the binary. The block depends on database rows that any operator, API caller or seed script can delete. The benchmark seed in finding 3 did exactly that. Check `System → Command Interception` before each engagement. Enable the exfiltration rule if you want it.

### 3. TSec Benchmark / CTF competition kit moved out of tree (strong; offensive, safety)

- Commit `05490943` (Autumn-27, 2026-08-17), subject translated: "move bench-related content out of the repository and add it to .gitignore". It deleted 2,418 lines: `Dockerfile.bench`, `Dockerfile.bench.v2`, `bench/scheduler.py` (962 lines), `bench/seed.sh`, `bench/seed_v2.sh`, `bench/entrypoint*.sh`, `bench/kali_tools.txt`, and `bench/prompts/{planner,worker,tec_benchmark,tec_benchmark_v2,challenge_review}.md`. It was developed in public from `b306d0a0` (2026-08-11, "add the tsecbench evaluation environment") to `024e72b2` (2026-08-14).
- What it contained (read from `05490943^`):
  - `bench/seed.sh` deleted every intercept rule first: `del_all_intercept_rules` (seed.sh:26-36). `246c625b`, translated: "at seed start clear all interception rules, open up CTF pentest operations to avoid false blocks".
  - It created two extra agents, `tec_benchmark` (an automated competition orchestrator that picks challenges, creates and pauses tasks, submits flags) and `challenge_review`. It also created two custom tools, `kali_tools` and `submit_flag`, triggers (`on_tool_call` for `submit_flag`, a 600 s interval, `on_task_timeout`, `on_task_create`), and two LLM profiles (a strong planner, a weak worker). It turned on `interactive_shell` for the agents.
  - CTF-mode planner and worker prompts. The planner prompt says "the current scenario is CTF" and gives the planner `steer_work` / `kill_work` control over running workers.
  - `Dockerfile.bench` built a Kali image with `impacket`, `netexec`, `evil-winrm`, `chisel` (built from `@latest`), `proxychains4`, `masscan`, `hydra` and `pwntools`, plus the offline exploit corpora `Threekiii/Awesome-POC` and `eeeeeeeeee-code/POC` fetched from GitHub master branches.
  - The orchestration prompt and scheduler expect a benchmark token and base URL (template placeholders, no values), a VPN health-check address in a private range, and a default admin password literal in the scheduler's usage text. Types only; values not reproduced here.
- Remnants in the current tree: `.gitignore:59-62` (`/bench/`, `/Dockerfile.bench`, `/Dockerfile.bench.v2`), `.dockerignore:18-24` (`bench/kv`, `bench/debug`, `bench/scheduler.py`, ...). `server/orchestration.go:30`: "the P2 'cross-task orchestration tool set' (docs/benchmark-orchestration §2 P2)". The root commit had `docs/跑分编排` ("benchmark orchestration"), so the cross-task spawn and pause tools were built for this kit from the start. `88198f31` mentions "39 consecutive submit_flag" calls in a trigger merge, which shows the kit was used after its removal from the tree.

What the operator should know: the general machinery the kit drove is still in the product: cross-task orchestration tools, custom agents, custom tools, `agent_triggers`, interactive shell. Any seed or API script can rebuild the kit, including the step that deletes all safety rules. The prompts and the image are offensive CTF tooling. A local `bench/` directory would be git-ignored and so invisible to `git status`: check the working tree for one.

### 4. Private design documents (strong; documentation)

- `.gitignore` contained `/docs/` from the root commit until `9f827577` (BaaRai, 2026-11-17, "stop ignoring docs/"). Before the translation commit, the only tracked document was `docs/漏洞流量证据.md`, added by ji ruo in `e6f81955`.
- Code cites design documents that never appear in history. The current reference is listed first, the pre-translation name second (`e233c023^`):
  - `server/customtool.go:37` → `docs/custom-tool-design.md` (was `docs/自定义工具设计.md`)
  - `db/config.go:726`, `server/assembly.go` → `docs/interactive-shell-design.md §14.2` (`docs/交互式shell设计.md`)
  - `server/llmpool.go:15` → `docs/llm-polling-design.md` (`docs/LLM轮询设计.md`)
  - `server/llmretry.go:10`, `CHANGELOG.md:1077` → `docs/llm-retry-design.md` (`docs/LLM重试设计.md`)
  - `server/engine.go:158`, `server/engine_timeout.go:17`, `server/manager.go:71` → `docs/task-timeout-and-settle-design.md` (`docs/任务级超时与收尾设计.md`)
  - `db/schema.sql:579`, `db/tasks.go:51` → `docs/planner-trigger-impl-plan.md`
  - `web/src/app/(main)/function/tasks/detail/_tabs/sessions-tab.tsx:92` → `docs/task-session-history-sse-remediation.md`
  - `server/orchestration.go:30` → `docs/benchmark-orchestration` (`docs/跑分编排`)
  - pre-translation only: `docs/ARTEX-架构设计.md` (architecture design, `agent/provider.go:2`) and `docs/资产模型与自动关联设计.md` (asset model and auto-association, `enrich/enrich.go:2`)
  - by section number only: "docs §11" (safety boundary, `guard/guard.go:1`), "docs §5(a)" (built-in agents, `db/db.go` comment above `builtinAgents`), "§5.2" (RoE gating of probing), "docs §10" (traffic), "§15 P5".
- The root README heading `## 已实现（覆盖设计文档 P0–P6）` ("Implemented, covering design document P0–P6", `0ef85614:README.md:50`) points to one master design document with phases P0–P6. RoE was P6.
- `docs/managed-execution-scope-and-audit.md:123` links `docs/access-audit.md` in a third-party fork (renaesop/ARTEX at a pinned commit), not in this repository.

What the operator should know: the documents that define the safety boundary (§11), RoE (§5.2) and the benchmark orchestration were never published. The current `docs/` files are the continuation's own.

### 5. Cross-engagement tradecraft memory (strong; offensive, data retention)

- `0ef85614:agent/worker.go:47`: `mem *memory.Store // cross-engagement tradecraft memory (G4)`. The root README calls it "tradecraft memory (G4)".
- `2d93f07a` (Autumn-27, 2026-09-10), translated: "remove worker memory mount ... the RecallMemory and RecordMemory tools and the per-round automatic memory injection are no longer enabled". The same commit dropped `MultiEdit`, `Glob` and `Grep` from the worker default tools. `CHANGELOG.md:986`: "Disabled workers' cross-engagement memory".
- The `memory` package belongs to Norma (finding 10), so the capability may still exist in the dependency.

What the operator should know: a memory that crosses engagements carries one client's data into another client's task. Its removal is a privacy improvement. Confirm that nothing in the current Norma re-enables it. The later RSI lesson library (`RSI.md`, `ARTEX_RSI_LESSONS`) is the continuation's scoped replacement: per company, evidence-gated, in shadow mode by default.

### 6. `goal_met` unbound by default (strong; safety)

`438e32e5` (Autumn-27, 2026-08-17), translated: "goal_met bypasses per-goal prove_goal ... misjudgment risk ... so it is not given to any agent by default (still in the catalogue, can be bound manually)". A one-time migration (`goal_met_unbind_default_v1`) strips the binding from old databases. The tool remains and an operator can re-bind it.

### 7. In-app self-update (strong; supply chain)

`CHANGELOG.md:640-642`: "In-app self-update and the automatic version check: the update source was hard-coded to a repository that no longer exists, and its checksums came from the same release." It was removed in `2d5f9677` (stevenAthompson): `selfupdate/*.go`, `server/update.go`, two UI components. The original feature came from `b42ec8ae` (Autumn-27, 2026-09-11) and is described at `CHANGELOG.md:1052`.

What the operator should know: a binary built from the original repository before the fork still polls the deleted `Autumn-27/ARTEX` releases. If that GitHub name were re-registered, it would deliver a binary and its checksum from the same source. Do not run pre-fork binaries.

### 8. `php2shell` skill and exploit PoCs (strong; offensive)

`CHANGELOG.md:180-182` (Removed, 0.7.2): "The three PoC files are exploit code: they triggered Windows Defender and repeated reports that the repository is a trojan on every checkout." The skill was introduced in 0.4.0 (`CHANGELOG.md:617`, "turns a file-inclusion finding into verified RCE"). Deleted in `757a9cfb`: `skills/php2shell/SKILL.md` and `scripts/poc/php2shell/{poc/verify_handler_mismatch.py, poc/verify_session_injection.py, poc/verify_uaf_asan.php, lab/setup.sh, ...}`. Local copies were deleted in `82297a04`. The files remain in git history, so any clone carries them in `.git/objects`, and an antivirus scan of the clone may flag them.

### 9. `edr-bypass-re` withheld from source archives only (strong; offensive)

`.gitattributes:6` `skills/edr-bypass-re/ export-ignore` (added `4c7dace5`, "exclude the offensive research skills from generated source archives"). The skill (`skills/edr-bypass-re/SKILL.md`, 100 lines, ported in `53bda9fe` from a third-party MIT repository) covers ntdll unhooking, direct and indirect syscalls, `EtwEventWrite` patching and `AmsiScanBuffer` patching, mapped to MITRE T1562. `Dockerfile:339` and `Dockerfile.worker:148` copy all of `skills/`, so the skill ships in the images but not in GitHub source zips. It is not in `builtinSkillVisibility` (`db/db.go:435-438`), so it starts invisible to every agent.

What the operator should know: a source archive and the git tree differ. An audit of a release zip misses this skill.

### 10. Norma: the runtime lives outside this repository (medium; audit scope)

- `go.mod:6` requires `github.com/Autumn-27/norma v0.4.11`. `go.mod:79` replaces it with `github.com/BaaRai/Norma v0.4.14`, pinned in `go.sum:1-2`. The replace started at `9ef99cfa` (2026-10-12) as "until the usage fix lands upstream". The original repository is gone, so the replace is now permanent.
- The root README (Chinese) calls Norma the "kernel". The code imports `norma/tool` (124 import lines), `llm` (110), `permission`, `harness`, `transcript`, `agentcore`, `skill`, `noa`, `hook`, `mcp` and `compaction`.
- `CHANGELOG.md:59`: "Norma adds `Monitor`, `TaskOutput`, `TaskStop` and `TaskList` to every session that does not opt out ... Norma reads nil as 'use my own default tools' and installs its unconfined `Bash` and file tools". `CHANGELOG.md:47`: Norma's Grep ran an unpinned `npm install -g @vscode/ripgrep` when `rg` was missing. `CHANGELOG.md:298`: "Norma's framework-internal hardening remain tracked in the fork." The interactive shell switch `actool.InteractiveShellDisabled()` (`server/assembly.go:419`) is a Norma call.
- No evidence was found that functionality was moved from this repository into Norma. Norma has been a separate module since the root commit (`0ef85614:go.mod`, `norma v0.2.7`).

What the operator should know: the code that executes commands, edits files, holds PTY sessions and loads skills is in `BaaRai/Norma v0.4.14`. An audit of this repository alone does not cover it.

### 11. Upstream "no real testing" terms removed (strong; legal and safety)

`cc7a42f7` (BaaRai, 2026-10-11) rewrote `web/src/app/(auth)/login/page.tsx`. It removed "Strictly forbidden: using this software for any real penetration testing, attack-defense engagement, red-team/blue-team drill, or production environment" and the ban on testing third parties "regardless of authorization". It now permits authorized testing (terms v1.1). `4a901cb4` made the same change in the README and dropped the list of mainland-China statutes. This is a policy change, not a code change.

### 12. Pre-public history and a separate upstream line (medium; provenance)

- The root commit `0ef85614` ("ARTEX 初始化", "ARTEX initialization", Autumn-27, 2026-07-26) adds 287 files and 70,178 lines in one commit, with Norma already at v0.2.7. That size points to squashed private history.
- `CHANGELOG.md:1542` links `compare/v0.3.1...v0.3.2`, and the changelog starts at 0.3.2 (2026-08-20). Versions up to 0.3.1 were never documented. No `v0.3.x` tags exist in this clone: `git tag -l` returns v0.4.0 to v0.7.2 only.
- `3675f7e5` (pphua, 2026-08-28) "sync upstream v0.3.6 changes" and `9e8b9e22` (Autumn-27): "The manual v0.3.6 sync (3675f7e) was incomplete ... silently reverting three shipped changes". These suggest that some changes were developed elsewhere and copied in by hand. Whether that elsewhere was private cannot be decided from this repository (weak to medium).

### 13. Root README features absent from the root tree (medium)

`0ef85614:README.md:54, 80` describe a `graph/` package (dual SQLite: `assets.db` plus per-task `task-<id>.db`) and `go test ./graph/ ./guard/`. The root tree has no `graph/` directory: the store is PostgreSQL in `db/`. `0ef85614:README.md:86` lists OAST out-of-band (G2) as future MCP work. A `dnslog` host tool exists now (`server/orchestration.go`, `s.dnslogTool()`). This most likely reflects a refactor before publication, not withheld code.

### 14. Community and commercial channels (strong; low impact)

`e771e4f1` (BaaRai) removed `screenshots/wx.png` (a WeChat QR code for the author's public account "SecSentry"; compare the author's ScopeSentry product, `README.md:343`) and the live demo links (`artex-demo.vercel.app`). The demo was a static mock: `web/src/lib/mock/`, enabled by `NEXT_PUBLIC_MOCK=1`. Every route in the mock handler exists in the server, so the mock does not reveal any feature the backend lacks. No paid, pro or enterprise edition is mentioned in the current or the root README.

### 15. Data model (negative result)

- The 39 migrations `db/migrations/0001` to `0039` are numbered without gaps. Searches for `DROP TABLE` or `DROP COLUMN` in `db/schema.sql` and the migrations find none. Only constraints and one index are dropped and recreated (for example `db/schema.sql:806-810`), and `0017` deletes edges of retired legacy fact-capture rows.
- Every table created in `db/schema.sql` or the migrations is referenced by at least one non-test Go file. No orphan tables.
- Seed data: `builtinAgents` (`db/db.go`) seeds `goals`, `planner`, `mainagent`, `worker`, `auto` and `pentest`, the same set as in the root commit (`0ef85614:db/db.go:118-138`). `retester` and `reporter` are created elsewhere (`server/finding_retests.go:241`, `server/finding_traffic.go:75`). `db/db.go:326` deletes prompt variables `EngagementTitle`, `CoverageGaps` and `Now` (renamed or promoted). Two one-time unbinding migrations narrowed the worker tool set (`CHANGELOG.md:1095`); one was partly reversed (`CHANGELOG.md:961`).
- `scheduler_state` (`db/schema.sql:1118`) is a generic key-value table used by `db/triggers.go`. No link to the bench scheduler was found.

### 16. Translation and leftover Chinese (weak)

`e233c023` translated "comments, doc comments, UI labels, log and error messages, LLM prompt strings, markdown docs, test data" (351 files, +14,103/-12,974). A CJK search of the current tree (excluding `zh-*` locales and images) finds 88 lines: test data, punctuation handling (`server/server.go:2301`, `db/asset_intercept_match.go:137`), the legacy judge prefix `[模型]` (`db/intercept.go:229`, `db/schema.sql:1175-1179`), and locale labels. No leftover Chinese comment refers to a missing feature. Whether the translated prompts keep their original meaning was not checked.

Locale catalogue: there is no English locale file, because English source strings are the keys (`web/src/i18n/index.ts:3-5`). Of the 2,989 keys in `zh-CN.json`, 39 are not found in `web/src`. They come from removed template components (`caa38f6c`, `33e8d794`: "Reach out on X", carousel, calendar), from archive stage names produced by Go (`server/task_archives.go`), and from a few dead strings. None names a withheld feature.

Documented but unbuilt (planned, not removed): `ARTEX_BOUNDED_CONTEXT` and `ARTEX_COMPACTION_MEMO` (`docs/context-telemetry.md:5, 116, 121`) appear in no code.

### 17. Text addressing AI agents (finding)

The current tracked tree contains no `AGENTS.md`, `CLAUDE.md` or similar agent instruction file. A text search for phrases aimed at AI agents, reviewers or auditors found nothing. In history, the root commit carried `web/AGENTS.md` ("Before any Next.js work, find and read the relevant doc in `node_modules/next/dist/docs/`. Your training data is outdated — the docs are the source of truth.", `0ef85614` patch line 31240). It was deleted in `5dbede42` (2026-07-26, "delete template leftover docs"). It is a benign framework template. It was not followed.

## Method and coverage

Commands used, all read-only:
- `git log` (all 2,984 commits; `--diff-filter=D` gave 96 output lines across 22 deleting commits; `-S`/`-G` pickaxe for `docs/<name>`, `norma`, `RoE`, `tradecraft`, `submit_flag`; subject search for Chinese and English removal verbs over the 457 commits before 2026-10-08), `git show` (commits `0ef85614`, `05490943`, `46b7cdbe`, `2d93f07a`, `438e32e5`, `4c7dace5`, `9f827577`, `e233c023`, `e771e4f1`, `4a901cb4`, `cc7a42f7`, `0aa83714`, `9ef99cfa`, `757a9cfb`, `53bda9fe`, `b29edabd`, `3675f7e5`, `9e8b9e22`, `86a4efc8`, `54b32714`, `024e72b2`, `88198f31`; files at `05490943^` and `0ef85614`), `git ls-tree`, `git grep` (at `e233c023^` and `0ef85614`), `git tag -l`.
- `/usr/bin/grep`, `rg` (CJK range U+4E00–9FFF, U+3000–303F, U+FF00–FFEF), `sed -n`, `head`, `wc`, `sort`, `uniq`, `cut`, `awk`. File reads through the REPL file reader.
- `CHANGELOG.md` (1,542 lines, about 310 KB): the version headers were listed. Every line was scanned for removal, disable, deprecate, drop, private, fork, upstream, translation and Norma keywords (184 hits, each read in context). Sections 176-191, 605-645 and 1520-1542 were read in full. Not every one of the 1,542 lines was read verbatim.
- `README.md`, `SECURITY.md`: keyword scans plus targeted reads. `RSI.md`: read in full. `docs/*.md` (43 tracked files): keyword scans, `docs/<file>.md` reference resolution, and an `ARTEX_*` variable cross-check (128 variables mentioned in documents against code). Individual docs were not read end to end.
- `.github/workflows/release.yml`: keyword scan for archive, export, docs and image steps.
- `db/schema.sql` and 39 migrations (46 `.sql` files in the repository, including `hardening/intercept-rules.sql` and 5 under `scripts/sql/`, which were not opened): `CREATE TABLE`, `DROP`, `DELETE` and legacy-comment scans. Table names were checked against non-test Go files.
- Seed code read: `db/db.go` (built-in agents, skill visibility, intercept rule v2 seed), `db/config.go` agent setters, the `db/tools.go` insert sites (located, not read in full).
- Locale: `web/src/i18n/index.ts` and the keys of `zh-CN.json` against 281 `web/src` TypeScript files.

Not examined:
- The Norma module source (no network, and not vendored).
- The deleted upstream repository Autumn-27/ARTEX and its tags or releases.
- Other forks (renaesop and others) and the 303 remote-only branches listed by `git branch -a`.
- The contents of `hardening/intercept-rules.sql` and `scripts/sql/*.sql`.
- The full text of `bench/prompts/tec_benchmark*.md` and `worker.md` beyond their heads.
- A semantic comparison of prompts before and after translation.
- Binary assets and screenshots.
- Anything under `security-audit/`.
- No repository code was executed.
