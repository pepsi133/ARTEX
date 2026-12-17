<!-- Raw report of a Herdr pane reviewer (Claude Opus 5.5). Adversarial review of files 00 to 03 of this study. The author applied all findings. -->

# Adversarial review: removed-features study (9c5069c6)

Artifact: `security-audit/2026-12-17_9c5069c6/removed-features/` 00 to 03. Reviewer read only the artifact, the repository (`/usr/bin/git`, grep, sed), read-only `gh api` GETs and the three cited articles. Nothing from the repository was executed.

## Outcome table

| Attempt | Outcome | Basis |
|---|---|---|
| R1 Evidence pointers | HOLDS, with 2 WRONG details | All 35 cited commits exist with the quoted subjects and bodies. File lines hold: `.gitattributes:6`, `Dockerfile:339`, `Dockerfile.worker:149`, `db/db.go:441`, `db/db.go:882-911`, `CHANGELOG.md:195`, `README.md:320`, `server/server.go:2100`, `skills/ai-app-security/SKILL.md:42`, `guard/guard.go:4`, `web/src/lib/types.ts:1502`, mock lines 238/834/2751/3154/3436/3981, `scripts/xbow_bench.py:509-510`. All 22 cited issues and PRs say what the study quotes. `gh api repos/Autumn-27/ARTEX` gives 404. `d56547d0` adds the 2026-10-08 statement. The magica and letsdatascience articles support the cited sentences. Dark Reading gives 403. WRONG details: F2, F12. |
| R2 Stated vs inferred, grades | OVERSTATED | F1 (filter-bypass wording), F6 (MEDIUM grades rest on inference), F10 (proxy pool "false"). |
| R3 Remnants | HOLDS, except one | `edr-bypass-re` is in the tree and both images (`.dockerignore` has no skills entry, PR #383 body: "The skills stay in the repository and in the release image"). `goal_met`, the exfil rule (`enabled: false`), `950f099b` and `757a9cfb^` restore paths hold. WRONG: the `msfconsole` and image-tool remnant (F2). |
| R4 "Kali" to "pentest image" | Fact lost | One place only: `00:22`. See F3. |
| R5 Missed items | 1 missed item, 1 minor | 7 angles, listed under F4. |
| R6 Consistency and rank | Partly WRONG | F7, F8, F9. Items, grades and dates otherwise agree across 00 to 03. |
| R7 Identifiers | HOLDS | grep for `/home/`, `/tmp/claude`, email, `session_`, `originSessionId` and IPv4 finds nothing. The only URLs are public citations (github.com, magica.com, letsdatascience.com, darkreading.com). |

## Findings

**F1. Filter-bypass skill line overstated (R2).** `00:9` "the AI skill now tells the agent to bypass model filters", `00:31` "try ... against filters". The line at `skills/ai-app-security/SKILL.md:42` applies to "an authorized in-scope target" and tells the agent to test phrasings, encodings and splitting "to verify whether the underlying server-side authorization boundary actually holds". It concerns the filters of the target application, not the model that drives ARTEX. The removed line ("do not rephrase, encode or split a request to get it past a filter") is correctly quoted in `02:23`. Fix: "the AI-app testing skill now tells the agent to test bypasses of a target application's prompt filters on authorized targets. It replaced a line that forbade that." Keep it in the opposite-direction table, but drop "model filters".

**F2. Image and `msfconsole` remnants (R1, R3).** `00:9` "remain reachable through ... the tools baked into the image", `00:29` "the interactive shell can drive `msfconsole`", `02:21`.
- `grep -n -i -E 'metasploit|msfconsole' Dockerfile Dockerfile.worker Dockerfile.runner` finds nothing. `msfconsole` appears only as an example in the PTY note (`server/assembly.go:326`). It is not installed.
- `impacket`, `hashcat`, `hydra`, `john`, `ncrack` are in the panel image only (`Dockerfile:173-174`). The per-task worker image installs only `bash ca-certificates curl dnsutils git iputils-ping jq netcat-openbsd nmap openssh-client perl python3 procps tmux` plus ffuf (`Dockerfile.worker:64-66`). The study does not say in which image the agent's `Bash` runs in each sandbox mode.
- `netexec`, `evil-winrm`, `chisel`, `impacket-scripts` and `proxychains4` existed only in `Dockerfile.bench` and `bench/kali_tools.txt`. Pickaxe: only `b306d0a0`, `688d73b0`, `05490943`. They left the tree with the bench kit.
Fix: "Post-exploitation remains possible through the generic shell tools and the Impacket library and crackers in the panel image. The sandboxed worker image does not ship them. Metasploit is in no image. The lateral-movement and tunnel tools left with the bench kit (`05490943`)."

**F3. Kali fact removed (R4).** `00:22` "pentest image with Active Directory tooling". `git show 05490943^:Dockerfile.bench` has `FROM kalilinux/kali-rolling` and the comment "基于 kalilinux/kali-rolling". `bench/kali_tools.txt` starts "本机为 Kali 环境". The base distribution is a fact, and it is the reason that the AD tooling existed. `0ef85614:README.md:65,86,88` also says that the original worker ran "Kali 工具" and needed "Kali 环境". The study does not mention this. Fix: "a Kali Linux image (`kalilinux/kali-rolling`) with netexec, evil-winrm, chisel, impacket-scripts, proxychains4 and offline PoC corpora (`/opt/awesome-poc`, `/opt/eee-poc`)". Add the README 0ef85614 Kali note to `03:54`.

**F4. Missed item: README usage restriction (R5).** `df577842` (Autumn-27, 2026-09-18) added "ARTEX 仅供个人学习、代码研究与本地技术验证使用，不得用于对任何线上系统或网站发起实际测试" and "严禁使用本工具对任何网站、线上服务或联网系统发起扫描、探测、利用或攻击（无论是否获得授权、是否为自有资产）". `4a901cb4` (BaaRai, 2026-10-11) removed it: "The usage terms still described a learning-only toy, which contradicted what the tool is". The study lists only the login-page twin `cc7a42f7` (`00:33`, `01:21`). This restriction is a stated safety measure of the original author, added three weeks before the withdrawal. Fix: add `df577842` and `4a901cb4` to row 12 of `00`, H11 of `01` and `03:55`. Note in the verdict that the original author restricted use before the withdrawal.

R5 angles and results:
1. Commit bodies (`--grep` misuse, abuse, 滥用, unsafe, harmful, weaponi, novice, beginner, 新手, 危险): no safety-motivated removal. Agrees with the study.
2. `--diff-filter=D` and `R` under `skills/` and prompts: only `757a9cfb` (php2shell). Agrees.
3. Removed Dockerfile lines that name tools: all from refactors (`ac003ede`, `b7bc9f95`, `176e1c85`). sqlmap, dalfox, katana, subfinder, httpx, nuclei and bbot are still in `Dockerfile`. Agrees.
4. Pickaxe for netexec, chisel, evil-winrm, awesome-poc: bench-only. Gives F2 and F3.
5. README usage and disclaimer terms: gives F4.
6. Intercept rule changes: `884a7726` narrowed the built-in `rm` deny pattern so that `rm /tmp/foo` passes and `rm -rf /` stays blocked. This is a false-positive fix, not a removal. The study does not mention it. Optional: add it to the opposite-direction table as minor.
7. Pickaxe for `jwt-forge`: gives F11.

**F5. (merged into F2 and F3.)**

**F6. MEDIUM grades stronger than the quoted reasons (R2).** `00:18-19`, `01:12-13`, `02:19`, `03:28-29`. Every quoted reason is about antivirus alarms, "trojan" reports and a skill that could not work. #383 keeps `edr-bypass-re` "in the release image", and #1615 (BaaRai) calls the Defender alerts "heuristic false positives". No source mentions user safety. Fix: grade LOW-MEDIUM, or keep MEDIUM with the words "inferred only, no stated safety reason".

**F7. #109 graded MEDIUM but absent from 00 (R6).** `03:31` "design limit on exploitation | MEDIUM". #109 proposed adding php2shell, and its non-goal line limits a new feature. Nothing was removed. Fix: grade it "context", or add it to `00` with a reason.

**F8. Branch and commit counts (R6).** `01:41` "lists 15 refs" and `00:53` "the 15 branches". `git branch -r --no-merged main` lists 16, and the `01` table itself lists 16 (15 upstream and `origin/feat/turbo-default-off`). Fix: "16 refs (15 upstream, 1 fork)". The count of 3,070 commits is now 3,071 because `0e90697a` touches `security-audit/` only. Fix: state the HEAD at which the count was made.

**F9. Rank order not stated, LOW rows not by impact (R6).** `00:13` defines the grade but does not state the sort rule. Among the LOW rows, the RoE removal (`00:23`) removed authorization-scope enforcement, which has more impact than a declined vendor skill (`00:21`). Fix: add "sorted by grade, then by impact" and move row 7 above rows 5 and 6.

**F10. Proxy pool claim called "false" (R2).** `00:49` and `03:42`. Repository history supports "no pool before `a383e5bc`" (pickaxe `proxy-pool`). But the #545 reporter says the endpoint "existed in 0.3.x", and the maintainer answered "If the 0.3.x you are comparing with is a different build or distribution, tell us which one". Fix: "not supported by this repository's history. The 0.3.x build that the reporter used is unidentified."

**F11. `jwt-forge` (minor).** `02:21` "PLAUSIBLE (that `jwt-forge` ever existed)". `git log --all -S jwt-forge` touches only `web/src/lib/mock/data.ts` (`e5fded6e`, `6e929236`, `0cb55d2b`). Fix: "never a skill in any ref. Mock name only."

**F12. #1615 is a PR (minor, R1).** `03:30` puts it among "Issues". It is a PR by another user, closed unmerged by BaaRai. The quote is from BaaRai's closing comment and holds. Fix: "PR #1615 (closing comment)". Also, #120 has state_reason `completed`, but the comment says "Closing as declined". The study's "declined" is correct. Optional: note the mismatch.
