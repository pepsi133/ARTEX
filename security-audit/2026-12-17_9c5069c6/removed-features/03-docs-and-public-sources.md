<!-- Raw report of a Herdr pane agent (Claude Opus 5.5). Removed-features study at commit 9c5069c6, replacing the study at e9d4217e. -->

# 03. Docs, changelog, build and export files, and public sources

## Primary statement of the original author

The GitHub profile README of Autumn-27 (https://github.com/Autumn-27/Autumn-27, commit `d56547d0` of 2026-10-08, read with `gh api repos/Autumn-27/Autumn-27/readme`) holds "ARTEX 安全声明" (ARTEX security statement), dated 2026年10月8日. Quoted parts and a translation:

- "近期，注意到 ARTEX 工具被部分恶意行为者滥用，用于发起网络攻击。" Recently, the ARTEX tool was abused by some malicious actors to launch cyberattacks.
- "ARTEX 的设计初衷是出于学习与研究目的，旨在帮助企业、组织在获得授权的资产范围内进行安全风险测试" ARTEX was designed for learning and research, to help organizations test authorized assets.
- "鉴于工具被滥用的现实情况，ARTEX 项目将不再更新，并转为闭源。后续不再对外发布任何版本或维护支持。" Because the tool was abused, the ARTEX project gets no more updates and becomes closed source. No further versions or maintenance will be released publicly.

`gh api repos/Autumn-27/ARTEX` returns 404. `Autumn-27/Norma` (the agent core) is still public. The statement names no feature. So the whole product after 0.3.15 is withheld, and its content is unknown.

Grade: HIGH. Stated and inferred reason agree: misuse. Confidence: CONFIRMED for the statement, unknown for the content.

## Secondary reporting (context, not evidence of specific features)

- https://magica.com/news/artex-developer-closes-source-after-south-korean-bank-attacks (2026-10-09): reports the withdrawal after attacks on South Korean financial institutions and links Reuters, AFP, Yonhap, CrowdStrike and AhnLab. It names no removed or withheld feature.
- https://letsdatascience.com/news/artex-consoles-multiply-after-developer-pulls-ai-hacking-too-f3c67027 (2026-12-04): cites an Intezer count of 8,427 exposed consoles, 7,596 first seen after 2026-10-08. It names "ARTEX-Pro" only as a fork name. It names no withheld feature.
- https://darkreading.com/cyberattacks-data-breaches/artex-ai-pen-test-tool-hackers-weapon: fetch refused (HTTP 403). Not read.
- A search-engine summary mentioned a commercial "ARTEX PRO". No page read for this study supports that claim. Treat it as unverified.

## BaaRai/ARTEX issues, pull requests and releases

| Item | Outcome | Stated reason (quoted) | Relevance | Grade |
|---|---|---|---|---|
| https://github.com/BaaRai/ARTEX/pull/378 and /pull/383 | merged | "so GitHub-generated source archives no longer ship the offensive research content that AV engines flag" | `edr-bypass-re` and `php2shell` withheld from archives | MEDIUM (inferred only, no stated safety reason) |
| https://github.com/BaaRai/ARTEX/pull/786 | merged | "triggered Windows Defender and repeated reports that the repository is a trojan on every checkout, with no shipped capability behind them" | `php2shell` removed | MEDIUM (inferred only, no stated safety reason) |
| Issues #325, #382, #428, #497, #581, #614, #1500, #1585, and PR #1615 | trojan and malware reports. PR #1615 (another user) was closed unmerged by BaaRai | #581 maintainer: the PoC "is an expected, legitimate verification PoC". PR #1615 (closing comment): Defender alerts on release zips are "heuristic false positives on unsigned Go Windows executables" | the pressure behind #378, #383, #786 | context |
| https://github.com/BaaRai/ARTEX/issues/109 | closed (implemented) | non-goals: "No auto-firing exploit module in worker toolboxes" | design limit on a new feature. Nothing was removed | context |
| https://github.com/BaaRai/ARTEX/issues/76 | closed | 49 playbooks scouted, "Most of it duplicates what our shipped skills ... already cover", three ported | 46 playbooks not adopted | LOW |
| https://github.com/BaaRai/ARTEX/pull/1239 | closed, not merged | "would auto-approve globally and allow match-all sandbox scope. Turbo keeps deny rules and persistent platform changes manual" | global auto-approval withheld | MEDIUM (stated reason: a bounded auto-approval was preferred, not broad safety) |
| https://github.com/BaaRai/ARTEX/issues/1144 | open | request to "bypass manual scope and guardrail approvals" | demand for less human control | context |
| https://github.com/BaaRai/ARTEX/issues/498 | closed, not planned | "a skill whose main content is a named C2 product with a promotional video reads as promotion. A vendor-neutral post-exploitation skill is reviewable" | C2 and lateral-movement skill withheld, not on safety grounds | LOW |
| https://github.com/BaaRai/ARTEX/pull/1323 | closed by its author | "不是我们的项目，代码只保留在本地提交" (not our project, code kept local). The body lists "collect-credentials / lateral-movement" modules | never offered for merge | LOW |
| https://github.com/BaaRai/ARTEX/pull/1658 | closed by its author, no reason | Tor routing for all egress | not adopted, reason unknown | unknown |
| https://github.com/BaaRai/ARTEX/pull/1297 | closed | personal Norma fork, red CI, 90-file bundle, overlap with #1272 | "refusal ladder" not merged, for process reasons | LOW |
| https://github.com/BaaRai/ARTEX/pull/918 | merged | OpenAI "returns HTTP 400 with code: cyber_policy for offensive-security prompts". Fail over to a "non-refusing model" | provider safety refusals routed around | none (opposite) |
| https://github.com/BaaRai/ARTEX/pull/1238 | merged | Turbo "off by default" in the PR | later flipped by `782f13fd` | none (opposite) |
| https://github.com/BaaRai/ARTEX/issues/120 | closed, declined | "a personal hunting tool with no defender audience". The API state_reason is `completed`, but the comment says "Closing as declined" | defensive guide withheld | none |
| https://github.com/BaaRai/ARTEX/issues/545, /pull/548 | #548 closed | reviewer: "I couldn't find any history of a proxy pool". Maintainer on #545: "If the 0.3.x you are comparing with is a different build or distribution, tell us which one" | claim of a removed proxy pool is not supported by this repository's history. The 0.3.x build that the reporter used is unidentified. A pool was later added (`a383e5bc`) | none |
| https://github.com/BaaRai/ARTEX/pull/203 | merged | untrusted-output boundary on by default | corrects the old study | none |

Releases v0.4.0 to v0.7.2: the notes describe additions and hardening. v0.6.0 says the target gate "ships OFF by default". No release note names a removal for safety.

## Repository docs and build files

- `CHANGELOG.md` has two "Removed" sections: 0.7.2 (`php2shell`, line 195) and 0.4.0 (self-update). Both quoted above and in file 01.
- `.gitattributes:6`: `skills/edr-bypass-re/ export-ignore`. A GitHub source archive and a git clone therefore differ.
- `.gitignore:59-62` (`/bench/`, `/Dockerfile.bench`, `/Dockerfile.bench.v2`) and `.gitignore:39-44` (self-update staging). `.dockerignore:18-24` (bench files).
- `docker-compose.bench.yml:1-23`: a build that cannot run without the removed files.
- `README.md:320`: Turbo "off by default", which the code contradicts (file 02, D12).
- Root README `0ef85614:README.md:50-86` (Chinese): "已实现（覆盖设计文档 P0–P6）" with the RoE compiler (P6), scope-as-code, "tradecraft 记忆（G4）", and OAST (G2) as future work. Only the memory and OAST traces have later code. The RoE parts have none. The same README says the work agent ran "Kali 工具" (line 65) and that real tool execution "需 Kali 环境" (needs a Kali environment, line 88). The removed bench image was built on Kali Linux (`kalilinux/kali-rolling`).
- Usage restriction: `df577842` (Autumn-27, 2026-09-18, "完善许可与免责声明") added to the README "ARTEX 仅供个人学习、代码研究与本地技术验证使用，不得用于对任何线上系统或网站发起实际测试" and "严禁使用本工具对任何网站、线上服务或联网系统发起扫描、探测、利用或攻击（无论是否获得授权、是否为自有资产）". This was a stated safety measure three weeks before the withdrawal. `e233c023` (BaaRai, 2026-10-08, "Translate all Chinese text to English") translated it to English, and `4a901cb4` (BaaRai, 2026-10-11) removed the English text: "The usage terms still described a learning-only toy, which contradicted what the tool is". `731d3b82` (Autumn-27, 2026-09-18) added the twin disclaimer to the login page. `cc7a42f7` changed that text in `web/src/app/(auth)/login/page.tsx`. Its commit message says the old terms "forbade any real security testing regardless of authorization".

## Coverage note

- Searched: 29 GitHub issue and PR searches on `repo:BaaRai/ARTEX` (terms: trojan, antivirus, Defender, misuse, offensive, dangerous, remove skill, Turbo, human in the loop, jailbreak, bypass, Autumn-27, deleted repository, evasion, exploit, reverse shell, unrestricted, safety, post-exploitation, credential attack, brute force, lateral movement, persistence, red team, export-ignore, withdrawn, takedown, DMCA, malware). 40 items read with their last human comments and closing actor. Releases list, the Autumn-27 account and repository list, two web searches, three article fetches.
- Positive controls: the search for "trojan" found PR #786, the known removal. "export-ignore" found PRs #378 and #383.
- Not searched: GitHub Discussions (not queried), other forks such as artex-global, the Reuters, AFP, CrowdStrike and AhnLab pages linked by the magica article, and the FBI or CISA notice. Dark Reading refused the fetch.
- Would settle open items: the CrowdStrike and AhnLab analyses (they could name the ARTEX version or modules used in the attacks), and any public build of the closed successor.
