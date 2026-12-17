# ARTEX forks and copies with features outside upstream

Snapshot of 2026-12-17. It lists public GitHub forks and copies of ARTEX that add tools or features that the upstream `BaaRai/ARTEX` does not have. The evidence is in [../2026-12-17_9c5069c6/removed-features/04-forks-and-copies.md](../2026-12-17_9c5069c6/removed-features/04-forks-and-copies.md). A second agent spot-checked ten claims (`92-forks-spot-check.md` in the same folder).

> **Warning.** These repositories are third-party and unaudited. Many add offensive tools, some carry prebuilt binaries, and several add code that works around LLM refusals or weakens approvals. Do not clone, build or run them on a machine that you care about. This list is for reference only. It is not a recommendation.

How the list was made: an AI agent read repository metadata, commit subjects, file lists and a few file lines through the GitHub API. It cloned and ran nothing. "Fork" means a GitHub fork of `BaaRai/ARTEX`. "Copy" means an independent repository with ARTEX code.

## Items that upstream removed, found again

| Repository | Type | What it adds | Where to look |
|---|---|---|---|
| About 160 forks, for example `yogacp/ARTEX` | fork | Still hold the `php2shell` skill from before its removal | `skills/php2shell/` (blob `4905594` of `SKILL.md`) |
| `anonartex/Artex` | copy | `php2shell`, 47 offensive skills (exfiltration, privilege escalation, payload collections), a skill on routing refused requests | commit `9e7076b494`, `skills/`, `agenttools/` |
| `hakkavelli/ArtexImproved` | fork | The skill packs of `anonartex/Artex`, `php2shell` included | commit `872077ed81` |
| `azizakmal97/ARTEX` | fork | 43 skills of `anonartex/Artex`, `php2shell` included | commit `8ae79a4f8d` |
| `hunmeng2012/artex-hm` | copy | `php2shell-rce`, a bridge to a Kali Linux machine, credential and pivot skills, switching models after a refusal | commit `fa4bf2796a`, `skills/php2shell-rce/`, `skills/kali-toolbox/` |
| `MrTheSkream/ARTEX` | fork | Worker image with ligolo-ng, chisel, netexec, evil-winrm, BloodHound, impacket, certipy, hashcat and john, planner guidance after a foothold, and an image check for implant indicators | commits `b4880a802a`, `f8ae3547c6`, `Dockerfile.worker`, image check `03e96f8c1c` |
| `zealot00/ARTEX` | fork | chisel, proxychains4, netexec, impacket, BloodHound, a lateral-movement skill, password spraying, an internal PoC set | commits `437cbaf2ac`, `1e6030b819`, `d05e062e56` |
| `evilsquid888`, `xorrior`, `rabot1ga`, `mbelsis`, `dario933`, `ErnstBecker` (each `/ARTEX`) | fork | AD and cracking tools in their images (impacket, evil-winrm, netexec, responder, gophish, hydra) | commits `858de891d1`, `bd2e2bd5cc`, `eecdf07149`, `4a7fd39467` (gophish) |
| `sovaMavu/ARTEX` | fork | An optional Kali Linux runner container with a signed scope export | commit `c9b51dfec9`, `runner/Dockerfile` |
| `panda0x123/artex-ymh`, `D4rk-3ch0/artex-c` | copy | A rules-of-engagement module (off, warn, strict), HTTP shell sessions, attack-chain skills. Pushed before the withdrawal | commit `caa87d11dc`, `guard/roe.go`, `skills/chains-*` |
| `rdave666/ARTEX` | fork | About 50 offensive skills from another project, including EDR evasion, netexec, persistence and exfiltration | `skills/offensive-*/`, `deploy/import_claude_red.py` |

## Command and control, webshells and evasion

| Repository | Type | What it adds | Where to look |
|---|---|---|---|
| `narendrasaktip/sksdasasddad` | fork | Metasploit, mimikatz, Sliver, chisel, ligolo, kerbrute in the image, C2 and credential-dumping skills, goal targets approved as scope, a committed 10 MB binary | commits `5aa83daa5f`, `5560d49fb3`, `Dockerfile`, `skills/payload-c2/` |
| `andrewdavid48/ARTEX`, `TaxMachine/ARTEX` | fork | A Metasploit service behind the target gate, msfvenom payloads and handlers | commits `0a5f6c2106`, `848ff84c47` |
| `syrex1013/ARTEX`, `MrBray20/ARTEX` | fork | Sliver C2 integration, a loot tab, engagements | commit `3578befd6c`, `server/sliver.go` |
| `KelvinSitorus168/ParadoxRipper` | fork | Sliver and BloodHound skills | commit `f25de6b07b` |
| `barhaterahul/ARTEX` | fork | C2 operations through an MCP server, AD attacks, pivoting, Windows privilege escalation | commit `e79616e649` |
| `abdurrm/ARTEX` | fork | 15 gated CVE skills for remote code execution, built like `php2shell` | commit `b0dbe3d741` |
| `IMRNES/artex` | fork | A webshell generator with file-type disguise, a C2 console, antivirus-evasion loader templates, Frida scripts, its own rules-of-engagement policy | commits `2982e1b467`, `6fe92abc1e`, `server/evasion/`, `webshell/`, `guard/roe.go` |
| `F0ran9/forang`, `rizkrisk/forang` | copy | FORANG, a derivative for webshell deployment and C2, with evasion scripts | commit `aa2bfa02f1`, `agent/tools_webshell.go` |
| `chu0119/Pojun` and its line `Maplisky/qisha`, `3169417664/kaiyang`, `mshzy/hysec-artex` | copy | Native C2 with payloads, a webshell manager, red-team skills, automatic retry after a refusal, prebuilt binaries in some | commit `d4a3fb5a1f`, `c2/native/`, `agent/refusal.go` |
| `200210xsb/artex-full` | copy | A webshell server with payload encryption, a VPS manager, out-of-band callbacks | commit `2ce470adf5`, `server/webshell.go` |
| `2561769445/ycode-auto-pentest` | copy | Internal pivoting, credential reuse and post-exploitation clean-up skills (not confirmed) | commit `ffef5e28d9` |

## Changes to guardrails

| Repository | Type | What it changes | Where to look |
|---|---|---|---|
| `chu0119/Pojun` line | copy | Retries a refused request with added authorization context, on by default | `agent/refusal.go`, `llmguard/refusal.go` |
| `hunmeng2012/artex-hm` | copy | Detects refusals and moves the request to another model | `llmpool/refusal.go` |
| `anonartex/Artex`, `hakkavelli/ArtexImproved` | copy, fork | A skill about routing refused requests to another model | `skills/local-llm-routing/` |
| `mixmax18/ARTEX`, `renatomfn-a11y/ARTEX` | fork | Auto-approval of low-risk approval requests, a deny-rule bypass skill | commits `2f24d0d0ff`, `289d3cb781` |
| `narendrasaktip/sksdasasddad` | fork | Goal targets approved as scope | commits `5aa83daa5f`, `5560d49fb3` |

## Carrying these tools on a separate branch

1. Create a branch from `main`, for example `tools/<name>`. Keep `main` free of these tools.
2. Fetch the source repository as data into a separate remote: `git -c core.hooksPath=/dev/null fetch --no-tags <remote> <commit>`. Take only the files that you need, from the commit in the table.
3. Review the added files before the first build. Use the audit skill in `security-audit/skill/` as an update review, with the added files as its scope.
4. To stay in sync, take upstream into `main` with `security-audit/sync-upstream.sh`. Then merge `main` into the tools branch with `git -c core.hooksPath=/dev/null merge main`.
5. Record on the branch which file came from which repository and commit.

## Limits of this list

- About 16,000 forks exist. The agent compared 2,052 that changed after they were created, and looked closely at about 25. Branches other than the default branch were not checked.
- About 350 copies found by name were not profiled. GitHub code search does not index forks.
- Binaries were not opened. Hosts outside GitHub were not searched.
- The list shows what a fork adds, not whether it works or is safe.
