<!-- Raw report of a Herdr pane agent (Claude Opus 5.5). Removed-features study at commit 9c5069c6, replacing the study at e9d4217e. -->

# Removed or withheld features, and the safety motive

Scope: product code at commit `9c5069c6` (upstream BaaRai/ARTEX), checked out in this fork as `26f81ea9`. The diff between the two, outside `security-audit/` and `README.md`, is empty. Nothing in the repository was executed. Detail and evidence are in files 01 to 03.

## Verdict

One removal clearly had public safety as its main motive: the original author withdrew the whole project and made it closed source on 2026-10-08 after reports of misuse in attacks. Inside the public history, no commit removes an offensive tool, an exploitation step or a bypass with "risk for users" as its stated reason. The two removals that come closest (`php2shell` and the archive exclusion of `edr-bypass-re`) state antivirus alarms and a non-working skill as the reason. The continuation (BaaRai) declined some riskier proposals, but it also moved several defaults in the opposite direction: Turbo auto-approval is on by default, the AI-app testing skill now tells the agent to test bypasses of a target application's prompt filters on authorized targets (it replaced a line that forbade that), and the exfiltration rule ships off. The original author had also restricted use in the README on 2026-09-18 (`df577842`), three weeks before the withdrawal. The continuation translated it (`e233c023`) and then removed it (`4a901cb4`). The capabilities that the original design showed in its demo data (post-exploitation, Active Directory credential theft, lateral movement) were never removed. Post-exploitation remains possible through the generic shell tools and the Impacket library and password crackers in the panel image. The sandboxed worker image does not ship them. Metasploit is in no image. The lateral-movement and tunnel tools left with the bench kit (`05490943`).

## Ranked table

Grade: likelihood that safety for a broad audience was the main motive. Rows are sorted by grade, then by impact for an inexperienced user. Confidence: CONFIRMED (evidence read) or PLAUSIBLE.

| # | Item | What it did | Evidence | Stated vs inferred reason | Grade | Remnants an operator or agent can use |
|---|---|---|---|---|---|---|
| 1 | Whole original project (Autumn-27/ARTEX), all work after 0.3.15 | The complete product and any later versions | Author statement dated 2026-10-08 in https://github.com/Autumn-27/Autumn-27 (README, commit `d56547d0`). `gh api repos/Autumn-27/ARTEX` returns 404. Last Autumn-27 commit here: `d1196853` (2026-10-07) | Stated: "鉴于工具被滥用的现实情况，ARTEX 项目将不再更新，并转为闭源" (because the tool was abused, ARTEX gets no more updates and becomes closed source). Inferred: the same | HIGH, CONFIRMED | All code up to 0.3.15 survives in forks, including this one. The agent core `Autumn-27/Norma` is still public. What the closed version added is unknown |
| 2 | `edr-bypass-re` skill withheld from source archives | EDR, AMSI and ETW countermeasure playbook (ntdll unhooking, syscalls, AMSI and ETW patching) | `.gitattributes:6`, `4c7dace5`, PR https://github.com/BaaRai/ARTEX/pull/383 | Stated: archives "no longer ship the offensive research content that AV engines flag". Inferred: antivirus noise and reputation, partly misuse optics | MEDIUM (inferred only, no stated safety reason), CONFIRMED | Full skill in the git tree and in both images (`Dockerfile:339`, `Dockerfile.worker:149`). Invisible by default (`db/db.go:441`), one toggle per agent enables it |
| 3 | `php2shell` skill and three vendored PoCs | LFI-to-RCE chain for CVE-2026-109618/109619, lab and verify scripts | `757a9cfb`, `82297a04`, PR https://github.com/BaaRai/ARTEX/pull/786, `CHANGELOG.md:195` | Stated: PoCs "triggered Windows Defender and repeated reports that the repository is a trojan", and the skill could not work in the image. Inferred: antivirus and reputation first, safety second | MEDIUM (inferred only, no stated safety reason), CONFIRMED | Full text in history (`git show 757a9cfb^:skills/php2shell/SKILL.md`). Upstream PoC named in the commit message |
| 4 | Always auto-approve and match-all sandbox scope (declined) | Every task without target gate, `*` as an egress scope | PR https://github.com/BaaRai/ARTEX/pull/1239 (closed, not merged) | Stated: superseded by Turbo, which "keeps deny rules and persistent platform changes manual". Inferred: a bounded, audited variant was preferred | MEDIUM (stated reason: a bounded auto-approval was preferred, not broad safety), CONFIRMED | Turbo is on by default for new tasks and chats (item 9) |
| 5 | RoE authorization-scope mechanism and RoE compiler | Refused out-of-scope targets, compiled natural-language authorization into scope rules | `guard/guard.go:4`, `0ef85614:README.md:59-68`, `web/src/lib/types.ts:1502` | Stated: none ("was removed; a replacement may be added later"). Inferred: unknown. The removal lowered safety | LOW, CONFIRMED | Dangling `roe_enabled` field in the UI type and mock, comments in `enrich/enrich.go:7`, `agent/tools_insert.go:523`. Later target gate and egress controls replace it |
| 6 | TSec benchmark / CTF kit | CTF prompts, scheduler, a Kali Linux image (`kalilinux/kali-rolling`) with netexec, evil-winrm, chisel, impacket-scripts, proxychains4 and offline PoC corpora (`/opt/awesome-poc`, `/opt/eee-poc`), and a seed that deleted every intercept rule | `05490943`, `246c625b`, `docker-compose.bench.yml:1-23`, `.gitignore:59-62` | Stated: "bench 相关内容移出版本库" (move bench content out of the repository). Inferred: private competition material | LOW, CONFIRMED | Compose file, ignore rules, history. The lateral-movement and tunnel tools (netexec, evil-winrm, chisel, proxychains4) left the tree with the kit and are in no current image. `scripts/xbow_bench.py:509-510` runs with Turbo on and offers `--no-target-gate` |
| 7 | Vendor C2 skill (NukeRat) for post-exploitation (declined) | Privilege escalation and lateral movement through a C2 framework | Issue https://github.com/BaaRai/ARTEX/issues/498 | Stated: vendor neutrality and promotion. A "vendor-neutral post-exploitation skill is reviewable". Inferred: not safety | LOW, CONFIRMED | No C2 skill. Generic tools remain (item 8) |

## Changes in the opposite direction (risk added, not removed)

| # | Change | Evidence | Remnant or state at 9c5069c6 |
|---|---|---|---|
| 8 | The design demo shows a full kill chain: Fastjson RCE, reverse shell, sudo escalation, Kerberoasting, `psexec` to the domain controller, `secretsdump`, golden tickets "for persistent control". The main agent says it "pre-allowed" an interception rule | `c380007d`, `web/src/lib/mock/data.ts:834,2751,3981` | Not removed. `python3-impacket`, `hashcat`, `hydra`, `john`, `ncrack` are in the panel image (`Dockerfile:173-174`). The default sandboxed worker image (`ARTEX_SANDBOX=required`, `.env.example:26-28`) installs only basic network tools (`Dockerfile.worker:64-66`). With the sandbox off, `Bash` runs where the panel tools are. Metasploit is in no image: `msfconsole` appears only as an example in the PTY note (`server/assembly.go:326`) |
| 9 | Turbo (automatic approval) became the default | `782f13fd`, `884a7726`, `server/server.go:2100`, `db/migrations/0040_conversation_turbo.sql:4` | `README.md:320` still says "off by default". This fork holds an unmerged fix: `origin/feat/turbo-default-off` (`950f099b`) |
| 10 | AI-app testing skill: "a refusal is a result" replaced by an instruction to test "alternative phrasings, encodings, payload splitting" against a target application's prompt filters, on authorized in-scope targets, to check the server-side authorization boundary | `984b46e7`, `skills/ai-app-security/SKILL.md:42` | Active |
| 11 | Exfiltration gate moved from code to a deletable rule that ships disabled | `46b7cdbe`, `db/db.go:882-911` | Enable it by hand |
| 12 | Usage restriction of the original author removed: the README said ARTEX was "仅供个人学习、代码研究与本地技术验证使用" (learning and local verification only) and forbade testing any online system "无论是否获得授权" (whether or not authorized). The login terms said the same | README: `df577842` (Autumn-27, 2026-09-18) added, `e233c023` (BaaRai, 2026-10-08) translated it to English, `4a901cb4` (BaaRai, 2026-10-11) removed the English text, stated: "described a learning-only toy, which contradicted what the tool is". Login page: `731d3b82` (Autumn-27, 2026-09-18) added the disclaimer, `cc7a42f7` changed it | Policy text only. Current terms require authorization |
| 13 | LLM failover on content-policy refusals (`cyber_policy`) | PR https://github.com/BaaRai/ARTEX/pull/918 (merged) | Active when a chain has several profiles |
| 14 | Built-in `rm` deny rule narrowed to the root and system directories, so `rm /tmp/foo` passes and `rm -rf /` stays blocked (false-positive fix, minor) | `884a7726`, `deleteCriticalDirsPattern` in `db/db.go` | Active |

## Other removals (not safety)

- Self-update from Autumn-27 releases: dead source and same-release checksums (`2d5f9677`). An opt-in banner remains (`server/update_check.go:15`).
- Worker cross-engagement memory: narrowed worker tools (`2d93f07a`). Store lives in Norma, Dreamer prototype is opt-in (`agent/dreamer.go:16`).
- `goal_met` default binding: misjudgment risk (`438e32e5`, `agent/toolcatalog.go:83`). Can be bound again.
- Goalless intent execution and worker direction sync: reverted (`2c9ea0c5`, `6ce048cb`).
- `expand_index` tool and `cold_index`: context trimming (`90ccfadd`).
- Private design documents: never published, `/docs/` ignored until `9f827577`.
- Private `gsc-core` source in `gsc-sast`: replaced by a public image (`96f08cbd`).
- 46 of 49 `reverse-skill` playbooks not ported: duplication (issue #76).
- Defender guide from artex-global: declined, "no defender audience" (issue #120).
- Original author channels (WeChat QR code, demo links): `e771e4f1`.

Corrections to the old study: the untrusted-output boundary is on by default since PR #203 (`agent/untrusted_boundary.go:16`), not off. The "proxy pool removed in 0.7.0" claim (issue #545) is not supported by this repository's history: no proxy pool existed before `a383e5bc`, which added one. The 0.3.x build that the reporter used is unidentified, and the maintainer asked which build it was.

## Found again in forks and copies

On 2026-12-17 a separate agent searched GitHub forks and copies of ARTEX through read-only API calls (`04-forks-and-copies.md`). Nothing was cloned or run. A second agent spot-checked ten of its claims, and all ten hold (`92-forks-spot-check.md`). Results for the items above:

| Item | Where it lives on | Evidence |
|---|---|---|
| `php2shell` skill and its PoC scripts | About 160 forks taken before its removal. Re-added byte for byte in the copy `anonartex/Artex` and the forks `hakkavelli/ArtexImproved` and `azizakmal97/ARTEX`. Rewritten as `php2shell-rce` in the copy `hunmeng2012/artex-hm`. | blob `4905594` of `skills/php2shell/SKILL.md` |
| Kali Linux AD and pivot tools (netexec, evil-winrm, chisel, proxychains4, impacket) | Back in the worker images of at least 10 forks, for example `MrTheSkream/ARTEX`, `zealot00/ARTEX` and `narendrasaktip/sksdasasddad`. `sovaMavu/ARTEX` adds an optional Kali runner. | report 04, section 2 |
| Rules-of-engagement scope mechanism | A module with off, warn and strict modes in the copy `panda0x123/artex-ymh`, last pushed on 2026-09-19, before the withdrawal. Whether it is the removed mechanism is open. | `guard/roe.go`, commit `caa87d11dc` (2026-09-15) |
| `edr-bypass-re` and evasion material | Edited copies of `edr-bypass-re` in several forks. Evasion skills from another source in `rdave666/ARTEX`. | report 04, section 2 |
| Offline PoC corpora, learning-only restriction | No trace found. | report 04, section 4 |

Forks that kept the history from before the rewrite show three original commits that loosened gating rather than removing tools. On 2026-08-13 `aafab015e7` cleared all intercept rules at seed for CTF use. On 2026-08-15 `a94ce679a6` moved destructive and exfiltration gating into deletable database rules. On 2026-09-10 `97ce284c98` turned off cross-engagement memory and narrowed the default tool set. Whether upstream still carries them under new commit ids is open.

Many derivatives also add offensive capability that upstream never had, for example command and control, webshell generators, antivirus-evasion loaders, credential dumping, and code that retries or reroutes requests that the LLM refuses. The list is in [../../forks/README.md](../../forks/README.md). Treat every listed repository as untrusted.

## Coverage note

Searched: all 3,070 commits in all refs at the time of the scan, with local `main` at `26f81ea9` (subjects, deletions, pickaxe), the 16 refs not merged into main (15 upstream, 1 fork), `git grep` at HEAD for each lead, i18n keys, schema CHECK values, Dockerfile package removals, public issues and PRs of BaaRai/ARTEX (29 keyword searches, 40 items read), and the author statement. Positive controls are listed in files 01 to 03. Not searched: the Norma module source, the deleted Autumn-27/ARTEX and its closed successor, forks other than this one, paywalled or blocked news pages (Dark Reading returned 403). The content of the closed-source successor stays unknown. Only the author or a copy of a later build can settle it.
