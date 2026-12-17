<!-- Raw report of a Herdr pane agent (Claude Opus 5.5). Removed-features study at commit 9c5069c6, replacing the study at e9d4217e. -->

# 01. Git history, commit messages and upstream branches

Scope: all refs in this clone (`main`, `upstream/*`, `origin/*`, tags v0.4.0 to v0.7.2). Commands ran through `/usr/bin/git`, because the shell `git` wrapper caps `git log`. Nothing from the repository was executed.

## Inventory from history

| # | Item | When | Commit | Stated reason (quoted) | Inferred reason | Safety grade | Remnants | Confidence |
|---|---|---|---|---|---|---|---|---|
| H1 | End of public Autumn-27 development | after 2026-10-07 | last Autumn-27 commit `d1196853` "定版 0.3.15". Continuation starts `0aa83714`, `e233c023` (2026-10-08) | see file 03, author statement of 2026-10-08 | misuse of the public tool | HIGH | full tree up to 0.3.15 | CONFIRMED (cut-off), content of later work unknown |
| H2 | `php2shell` skill and PoCs | 2026-12-01 | `750f4eb0` added, `6c121845` and `4c7dace5` export-ignored, `757a9cfb` removed, `82297a04` local copies | "The three PoC files are exploit code and triggered Windows Defender plus repeated \"repository is a trojan\" reports on every checkout" and "the skill shipped without its PoCs and could not work there" | antivirus and reputation first | MEDIUM (inferred only, no stated safety reason) | `git show 757a9cfb^:<path>` restores all 8 files | CONFIRMED |
| H3 | `edr-bypass-re` excluded from archives | 2026-11-20 | `4c7dace5` "exclude the offensive research skills from generated source archives" | (body empty) PR #383: content "that AV engines flag" | antivirus, optics | MEDIUM (inferred only, no stated safety reason) | present at `skills/edr-bypass-re/SKILL.md` | CONFIRMED |
| H4 | Benchmark / CTF kit | 2026-08-17 | `05490943` (14 files deleted), `246c625b` (seed wipes rules), `b306d0a0` (added) | "bench 相关内容移出版本库并加入 .gitignore" | private competition material, not safety | LOW | `docker-compose.bench.yml`, `.gitignore:59-62`, `.dockerignore:18-24`. The removed `Dockerfile.bench` was a Kali Linux image (`FROM kalilinux/kali-rolling`) with `netexec`, `evil-winrm`, `chisel`, `impacket-scripts`, `proxychains4` and offline PoC corpora (`/opt/awesome-poc`, `/opt/eee-poc`). Outside `security-audit/`, pickaxe for `netexec` and `evil-winrm` finds only `b306d0a0`, `688d73b0`, `05490943` | CONFIRMED |
| H5 | Hard-coded destructive and exfiltration gate | 2026-08-15 | `46b7cdbe` | "破坏性/外泄 gating 移入可删除的 DB 拦截规则" and exfil rule "默认关" | usability for pentest pipes. Risk added | none (opposite) | rules in `db/db.go:882-911` | CONFIRMED |
| H6 | Worker cross-engagement memory, worker MultiEdit/Glob/Grep | 2026-09-10 | `2d93f07a` | "关闭跨 engagement 记忆，收敛默认工具面" | role separation. Side effect: less client-data mixing | LOW | Norma memory package, opt-in Dreamer | CONFIRMED |
| H7 | `goal_met` default binding | 2026-08-17 | `438e32e5` | "权重大、有误判风险" (heavyweight, misjudgment risk) | task quality | LOW | tool in catalog, `agent/toolcatalog.go:83` | CONFIRMED |
| H8 | Goalless intent execution | 2026-08-24 | `2c9ea0c5` | "从 main 移除误并入 6a14b60 的 goalless 直投意图改动" (merged by mistake) | not safety | LOW | not on any fetched ref | CONFIRMED |
| H9 | Cross-agent worker direction sync | 2026-08-29 | `6ce048cb` | "revert: remove cross-agent worker direction synchronization" | not safety | LOW | none | CONFIRMED |
| H10 | Self-update and version check | 2026-10-22 | `2d5f9677` | CHANGELOG 0.4.0 Removed: source "hard-coded to a repository that no longer exists, and its checksums came from the same release" | supply-chain safety of the operator | LOW | opt-in banner, `.gitignore:39-44` | CONFIRMED |
| H11 | Usage restriction of the original author (README and login terms) | added 2026-09-18, removed 2026-10-11 | README: `df577842` (Autumn-27, 2026-09-18) "完善许可与免责声明" added "ARTEX 仅供个人学习、代码研究与本地技术验证使用" and "严禁使用本工具对任何网站、线上服务或联网系统发起扫描、探测、利用或攻击（无论是否获得授权、是否为自有资产）". `e233c023` (BaaRai, 2026-10-08) translated it to English, and `4a901cb4` (BaaRai) removed the English text. Login page: `731d3b82` (Autumn-27, 2026-09-18) added the disclaimer, `cc7a42f7` changed it | `4a901cb4`: "The usage terms still described a learning-only toy, which contradicted what the tool is". `cc7a42f7`: "forbade any real security testing regardless of authorization, which contradicted both the tool purpose and the README" | a safety restriction by the original author, loosened by the continuation | none (opposite) | `README.md` terms and `web/src/app/(auth)/login/page.tsx` now require authorization | CONFIRMED |
| H12 | Turbo default on | 2026-12-12 and 2026-12-16 | `782f13fd` "enable task-level Turbo mode by default", `884a7726` "add Chat Turbo" | none beyond the subject. PR #1324 says default-on also for the XBOW harness | benchmark throughput. Human removed from the loop by default | none (opposite) | `origin/feat/turbo-default-off` `950f099b` (this fork, unmerged) | CONFIRMED |
| H13 | AI skill filter-bypass guidance | 2026-12-16 | `984b46e7` | subject: "AI skill bypass guidance" | test depth. Guardrail text removed | none (opposite) | `skills/ai-app-security/SKILL.md:42` | CONFIRMED |
| H14 | `expand_index` tool, `cold_index` field | 2026-09-24 | `90ccfadd` "精简态势概览字段" | trim | context size | LOW | pickaxe hits: 2 commits | CONFIRMED |
| H15 | Private gsc-sast dependencies | 2026-12-06 | `96f08cbd` | "deploy via gsc-scanner instead of private source/sandbox" | not safety | LOW | public image pinned | CONFIRMED |

The RoE mechanism (file 02, D1) left no commit: `0ef85614` already says it "was removed". `git log --all -S roe_enabled` finds only `0ef85614` (and the old audit commit `91c260e1`).

## Commits that deleted files

`git log --all --diff-filter=D` gives 22 deleting commits. Apart from H2, H4 and H10, they delete tests, dead web template files, one archive backend split (`a40781ae`), `screenshots/wx.png` (`e771e4f1`), and `web/AGENTS.md` with two other template files (`5dbede42`). None deletes an offensive tool or a guard.

`git log -p` over `Dockerfile`, `Dockerfile.worker` and `Dockerfile.runner`: 34 removed lines with package or download content. All belong to refactors (pinning, digests, Node versions, retry). No offensive package was dropped. Credential tools were added instead: `2ac1869c` "Add more recon staples - batch 2 - password crackers".

## Commit-message keyword scan

216 of 3,070 subjects match removal, safety and offense terms in English and Chinese (remove, disable, bypass, trojan, Defender, exploit, credential, approval, turbo, opt-in, 移除, 删除, 禁用, 绕过, 横向, 凭据 and others). All were read. Most are hardening fixes ("close ... bypass", "scope evasion"). The items in the table above are the full list of removals or default changes found.

## Upstream branches

311 upstream refs. Names matching the brief keywords (remove-, php2shell, decep, edr, bypass, guard, scope, turbo, android and others): 53. `git branch -r --no-merged main` lists 16 refs (15 upstream, 1 fork):

| Ref | Content | Removal? |
|---|---|---|
| `origin/feat/turbo-default-off` | this fork's Turbo default fix | reverses H12 |
| `upstream/feat/inline-deception-proxy` (`194a5c4e`) | defensive deception reverse proxy | not merged, defensive |
| `upstream/feat/vpatch-coraza-engine`, `upstream/feat/vpatch-convergence-loop` | Coraza virtual patching | not merged, defensive |
| `upstream/feat/anti-tarpit-budget-guard` (`dafcdc2f`) | worker budget guard | not merged, safety-positive |
| `upstream/feat/android-adb-client`, `android-frontier-prereqs`, `android-surface-static-facts`, `android-dex-code-anchors`, `android-device-skill-visibility`, `docs/android-device-playbook` | Android testing work in progress | pending, not removed |
| `upstream/fix/record-fact-confidence`, `fix/worker-wrapup-checkpoint`, `fix/clean-clone-build`, `release/v0.5.0`, `codex/finding-evidence-images` | fixes, release note, screenshots | no |

`upstream/chore/remove-php2shell` (`757a9cfb`) and `upstream/feat/php2shell-skill` (`750f4eb0`) are merged. `upstream/feat/skills-reverse-skill-ports` holds the three ports of issue #76, all merged. No branch holds a removed offensive module that main lacks.

## Text addressed to agents

None found in commit messages. `web/AGENTS.md` (root commit, deleted in `5dbede42`) is a Next.js template note. It was not followed.

## Coverage note

- Searched: `git log --all` subjects (3,070 at the time of the scan, with local `main` at `26f81ea9`. A later commit `0e90697a` that touches only `security-audit/` and one line of `README.md` makes it 3,071), deletions (22 commits), pickaxe for `roe_enabled`, `proxy_pool`, `proxy-pool`, `expand_index`, `secretsdump`. Positive controls: the deletion scan found `757a9cfb` and `05490943`, the known removals. The pickaxe for `proxy_pool` found `a383e5bc`, the known addition.
- Branches: every unmerged ref listed with its commits and changed paths (`git diff main...<ref>`).
- Not searched: merge-commit diffs beyond `-m` deletions, unreachable objects (`git fsck`), the Norma module history, `Autumn-27` commits that never reached this clone.
- Would settle open items: a copy of any Autumn-27 build after 0.3.15, or a statement from the author about its contents.
