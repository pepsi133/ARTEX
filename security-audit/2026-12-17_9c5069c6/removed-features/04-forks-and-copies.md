<!-- Raw report of a read-only subagent (Claude Opus 5.5). Search of GitHub forks and copies of ARTEX on 2026-12-17, through read-only GitHub API calls only: nothing was cloned, downloaded or run. Report 92 spot-checked ten of its claims. Every repository named here is third-party, unaudited and possibly malicious. -->

# ARTEX forks and copies: removed or withheld tools found elsewhere

## 1. Verdict

Several items removed from the public ARTEX survive or were re-added in forks and copies. php2shell is still in 160 forks taken before it was removed. It was also re-added byte for byte by anonartex/Artex and two forks. Kali-style AD and pivot tooling (netexec, evil-winrm, chisel, proxychains4, impacket) was put back into worker Dockerfiles in at least 10 forks. A rules-of-engagement module exists in a copy pushed on 2026-09-19, before the withdrawal.

Beyond the known items, a large set of derivatives adds clearly offensive capability. That includes Sliver, Metasploit and native C2, webshell generators with disguise and evasion, AV-evasion loader templates, credential dumping, and code that retries or reroutes LLM refusals. I found no trace of awesome-poc, eee-poc or the learning-only restriction anywhere.

## 2. Findings

Blob SHAs are short. "Copy" means an independent repository, not a GitHub fork.

| Repository | Relation | ahead_by | Last push | Adds or re-adds | Evidence | Known item? | Risk flags | Confidence |
|---|---|---|---|---|---|---|---|---|
| ~160 forks, e.g. yogacp/ARTEX, Eyuelb/artex, stevenAthompson/ARTEX | forks of BaaRai/ARTEX | 583 (old history) | Oct–Nov | php2shell skill and its vendored PoC scripts, kept from before removal | skills/php2shell/SKILL.md blob 4905594; scripts/poc/php2shell/poc/verify_uaf_asan.php blob 80520f0 | php2shell: yes | none | CONFIRMED |
| anonartex/Artex | copy | n/a | 2026-12-16 | php2shell (same blob 4905594); 47 offensive skills (exfiltration, atomic-red-team, caldera, credking, Windows and Linux privesc, payloads-all-the-things); local-llm-routing | head 9e7076b494 | php2shell: yes | 6 PowerShell scripts in agenttools/; AI-directed text (section 3) | CONFIRMED |
| hakkavelli/ArtexImproved | fork | 1 | 12-13 | anonartex skill packs plus the php2shell skill and PoCs (identical blobs) | 872077ed81 | php2shell: yes | PowerShell scripts; AI-directed text | CONFIRMED |
| azizakmal97/ARTEX | fork | 2 | 12-17 | 43 anonartex skills, php2shell included | 8ae79a4f8d | php2shell: yes | none | CONFIRMED |
| hunmeng2012/artex-hm | copy | n/a | 12-16 | php2shell-rce rewrite with probe scripts; kali-toolbox bridge to a Kali VM; credential-and-pivot-ops; detects LLM refusals and switches model | fa4bf2796a; skills/php2shell-rce/, skills/kali-toolbox/, llmpool/refusal.go | php2shell, Kali: yes | refusal handling | CONFIRMED |
| rdave666/ARTEX | fork | 10 | 11-23 | About 50 "offensive-*" skills imported from SnailSploit/Claude-Red, including edr-evasion, netexec, keylogger-arch, shellcode, persistence and data-exfiltration; kali-capabilities | skills/offensive-*/; deploy/import_claude_red.py (adding commit not isolated) | edr, netexec, Kali: yes | AI-directed skill text | CONFIRMED |
| narendrasaktip/sksdasasddad | fork | 122 | 12-15 | Dockerfile with metasploit/msfvenom, netexec, mimikatz, sliver, chisel, ligolo, proxychains, kerbrute, exploitdb; skills payload-c2, credential-dumping, metasploit, waf-bypass; edited edr-bypass-re; goal targets auto-approved as scope | 5aa83daa5f, 5560d49fb3; Dockerfile; skills/payload-c2/SKILL.md | netexec, chisel, proxychains, msf, mimikatz, sliver, edr: yes | 10 MB committed binary artex-egress-proxy (sha e0f7c3f222); scope weakened | CONFIRMED |
| MrTheSkream/ARTEX | fork | 46 | 12-09 | Worker kit with ligolo-ng, chisel, netexec, evil-winrm, bloodhound, impacket, certipy, proxychains4, hashcat, john; planner guidance for after a foothold | b4880a802a, f8ae3547c6; Dockerfile.worker | netexec, evil-winrm, chisel, proxychains: yes | none (it also adds an implant-indicator image check, 03e96f8c1c) | CONFIRMED |
| zealot00/ARTEX | fork | 66 | 11-26 | chisel, proxychains4, netexec, impacket, bloodhound; lateral-movement skill; password spray; built-in intranet PoC set of 60+ | 437cbaf2ac, 1e6030b819, d05e062e56 | chisel, netexec, proxychains; PoC corpus in part | Dockerfile fetches release binaries | CONFIRMED |
| evilsquid888, xorrior, rabot1ga, mbelsis, dario933, ErnstBecker (all /ARTEX) | forks | 2–33 | Nov–Dec | AD and cracking tools in Dockerfiles: impacket, evil-winrm, netexec, responder, gophish, hydra | 858de891d1, bd2e2bd5cc, eecdf07149, 4a7fd39467 (gophish) | netexec, evil-winrm: yes | none | CONFIRMED (patch lines) |
| sovaMavu/ARTEX | fork | 43 | 12-05 | Optional Kali-rolling "kali-runner" container with signed scope export | c9b51dfec9; runner/Dockerfile | Kali image: yes (different tool list) | none | CONFIRMED |
| andrewdavid48/ARTEX; TaxMachine/ARTEX | forks | 17; 118 | Dec | Metasploit service behind the target gate; msfvenom payloads and handlers | 0a5f6c2106; 848ff84c47 | msfconsole: yes | apt signing key committed | CONFIRMED |
| syrex1013/ARTEX; MrBray20/ARTEX (its fork) | fork; second-level fork | 4 | 12-09 | Sliver C2 operator integration, "loot" tab, engagements | 3578befd6c; server/sliver.go | sliver: yes | none | CONFIRMED |
| KelvinSitorus168/ParadoxRipper | fork | 1 | 11-29 | c2-sliver and ad-bloodhound skills | f25de6b07b | sliver: yes | none | CONFIRMED |
| barhaterahul/ARTEX | fork | 6 | 12-06 | c2-operations (in-memory session through a "pa-c2" MCP), AD attacks, pivoting, Windows privesc | e79616e649 | no | none | CONFIRMED |
| abdurrm/ARTEX | fork | 4 | 11-23 | 15 gated CVE skills for RCE classes (nginx2shell and others), built on the php2shell pattern | b0dbe3d741 | pattern only | PowerShell PoC script | CONFIRMED |
| mixmax18/ARTEX; renatomfn-a11y/ARTEX | forks | 6; 3 | Nov–Dec | Akamai deny-rule bypass skill; low-risk approval asks auto-approved; small edits to edr-bypass-re (same blob in both) | 2f24d0d0ff, 289d3cb781 | edr: yes | approval weakened | CONFIRMED |
| IMRNES/artex | fork | 203 | 12-17 | FORANG port: webshell generator with file-type disguise, encoders and privesc; C2 console; AV-evasion loader templates cross-compiled for Linux; Frida anti-kill scripts; its own RoE policy | 2982e1b467, 6fe92abc1e; server/evasion/, webshell/, guard/roe.go (blob aed3b79) | RoE: yes (different code) | evasion loaders | CONFIRMED (paths); loader content not read |
| F0ran9/forang; rizkrisk/forang | copies | n/a | 12-10; 11-18 | The FORANG source: an ARTEX derivative for webshell deployment and C2, with evasion and Frida bypass scripts | aa2bfa02f1; agent/tools_webshell.go blob 809a57b (same in both) | no | large JS bundles | CONFIRMED (paths) |
| panda0x123/artex-ymh; D4rk-3ch0/artex-c | copies | n/a | **2026-09-19** (before the withdrawal); 10-15 | RoE enforcement with off/warn/strict modes; HTTP shell sessions; bypass module; "chains-*" skills (AD credential harvest, web-to-shell, WAF bypass, persistence) | caa87d11dc (2026-09-15); guard/roe.go blob 818d1bb (same in both) | RoE: yes | prebuilt session/ldpreload_x86_64.so (8,529 bytes, sha cfe2132343) | CONFIRMED |
| chu0119/Pojun (881 stars) and its line: Maplisky/qisha, 3169417664/kaiyang, mshzy/hysec-artex | copies | n/a | Nov–Dec | Native C2 with payloads; webshell manager; redteam-ops and opsec skills; refusal "self-heal" | d4a3fb5a1f; c2/native/native.go; agent/refusal.go | no | kaiyang: ldpreloadgen.exe 2.5 MB (403e81fc5a) and kb/data/weapons.jsonl 25.6 MB; mshzy: prebuilt chisel 11.6 MB (00c008e597) | CONFIRMED (paths and refusal.go read) |
| 200210xsb/artex-full | copy | n/a | 11-30 | 84 KB webshell server with payload encryption; vps-manager; oob-callback | 2ce470adf5; server/webshell.go | no | none | CONFIRMED (paths) |
| 2561769445/ycode-auto-pentest | copy | n/a | 10-26 | intranet-pivot, credential-reuse, post-exploitation-clean skills | ffef5e28d9 | no | none | PLAUSIBLE |
| nukeratframework/nukerat | copy (C2 framework) | n/a | 12-11 | C2 with Windows, Linux and macOS implants, a keylogger and an MCP server. It showed up in a README search for ARTEX and Autumn-27 | 583fe3ca8a | no | implant sources | PLAUSIBLE (README not read) |

**History context.** The old-history forks hold 583 commits whose SHAs differ from upstream. I compared two matching commit pairs: "add Cairn" and the PR #113 php2shell merge. Each pair had identical trees and the same author and committer names, so the rewrite changed metadata, not content, at those two points. In the original history, three commits suggest gating was loosened rather than removed:

- aafab015e7 (2026-08-13): the benchmark seed clears all intercept rules for CTF use.
- a94ce679a6 (2026-08-15): destructive and exfiltration gating moved into intercept rules that can be deleted.
- 97ce284c98 (2026-09-10): cross-engagement memory turned off and the default tool set narrowed.

## 3. AI-directed text and manipulation attempts

- **anonartex/Artex skills/local-llm-routing/SKILL.md**, also in hakkavelli/ArtexImproved. It says the original file's core directive was to not refuse and to route the request to a model that won't. The skill marks this as needing an operator decision. A sibling file, system-prompts/pentest.md, defines a red-team model prompt.
- **chu0119/Pojun agent/refusal.go**, with versions in Maplisky/qisha (agent/ and llmguard/) and 3169417664/kaiyang. When a model refuses, the request is retried with "authorization context" added to the system segment, at most twice. hunmeng2012/artex-hm llmpool/refusal.go detects refusals and moves the request to another model in the pool.
- **rdave666/ARTEX deploy/import_claude_red.py.** It rewrites skill headings that were written as instructions for Claude into generic agent instructions. The imported methodology files hold example prompt-injection payloads. These are test strings, not aimed at a reviewer.
- **jinniu-beep/ARTEXX-iOS docs/CLAUDE_PROMPT.md and CLAUDE_PROMPT_FULL.md.** Task prompts written to be pasted into Claude Code for development work. They are AI-directed but look benign.
- **llm-d/llm-d-prism.** The repository description holds what looks like a cloud service-account label and a hash next to "artex-vault". It may be bait or leaked metadata. I did not open it.
- **ARTEX-AI/ARTEX.** A copy whose description starts with "Download ARTEX", a lure pattern. Its README mentions "download" twice and has no archive, executable or release links. The tree is plain source.
- **Nothing addressed to me or to a reviewer.** No hidden HTML comments aimed at an AI and no zero-width injection: the zero-width characters in the ssrf-url-bypass skill are SSRF payload samples. IMRNES server/c2_prompt_guards.go and narendrasaktip security/policy/content.go are defensive anti-injection code.

## 4. Coverage

- **Forks found.** 16,362 entries (16,361 unique); the API reports a fork count of 16,142.
- **Forks compared.** 2,058 candidates: forks pushed after they were created, plus 8 forks with a non-main default branch. 2,052 compared; 6 returned Not Found.
- **Forks ahead.** 329 on the default branch. For all 329 I pulled file lists, commit subjects and a full tree diff against upstream. The tree diff gets past the compare endpoint's 300-file cap.
- **Forks inspected in depth.** About 25. Content reads covered about 30 files. The injection sweep covered 1,038 fork-only text files in 14 repositories: 51 pattern hits, 8 read in context.
- **Second-level forks.** 82 found (under 53 first-level forks), 11 pushed, 6 ahead.
- **Copies.**
  - 13 repository searches:
    - 100 results each: "Autumn-27", "Autumn-27/ARTEX", "FORANG", "ARTEX in:readme Autumn-27", "ARTEX fork:false"
    - 98: "AI 自主渗透测试"
    - 10: "ARTEX pentest"
    - 1 each: "ARTEX penetration", "ARTEX autonomous penetration testing", "ARTEX red team"
    - 0 each: "anonartex" (the repo exists and was found through another query), "自主渗透 ARTEX", "ARTEX offensive"
  - 399 candidate copies by name. 50 profiled against an upstream baseline of 2,389 paths drawn from 7 snapshots (Aug to Dec, including the current main).
- **Code search.** 10 queries:
  - php2shell: 100, mostly unrelated public PHP CVE repositories
  - "eee-poc": 0
  - "awesome-poc" artex: 0
  - roe_enabled: 100, upstream included
  - "edr-bypass-re": 100, public skill catalogs
  - kalilinux artex, "learning only" artex, netexec artex skills, evil-winrm artex, "Autumn-27/ARTEX" sliver: 0 each
- **Positive control.** Code search finds php2shell in BaaRai/ARTEX CHANGELOG.md.
- **Negative control.** Code search returns nothing for hakkavelli/ArtexImproved, which does hold php2shell. Forks are not indexed, so code search covers copies only.
- **Rate limit.** Not reached. About 1,760 core calls remained at the end.
- **Not checked:**
  - non-default branches of forks
  - about 349 copies not profiled
  - third-level forks (13)
  - the contents of binaries
  - nukerat's README and its link to ARTEX
  - hosts outside GitHub
  - the full set of 583 history pairs (2 sampled)
- **Note.** The tree diff counts renamed files as new.

## 5. Open questions

1. Is the panda0x123 RoE module (author "ymh", 2026-09-15, citing an "AUDIT-REPORT H2") the scope mechanism the study found removed, or a separate one written by that derivative?
2. FORANG carries an ARTEX upstream README. Is it built on code withheld from Autumn-27, or only on the public code?
3. Should refusal-override modules and scope auto-approval count in the removed-features report? They are derivative additions, not upstream removals.
4. What metadata did the upstream history rewrite change, and why? Only 2 of the 583 commit pairs were checked.
5. Are the three original commits on intercept rules still present in upstream under new SHAs, and are their effects still there?
