<!-- Raw report of a web research subagent, 2026-12-17. Statements are only as reliable as the cited sources. -->

# ARTEX provenance and threat research (web only, as of 2026-12-17)

No confirmed malware has been published for the BaaRai/ARTEX source. The one confirmed trojan was a prebuilt Docker image reached through a one-line `docker-compose.yml` change in a look-alike repository. The larger documented risk to an operator is ARTEX's own vulnerabilities, fixed only in 0.7.1 and 0.7.2.

Not fetched: both Dark Reading articles, The Hacker News and the Yahoo copy returned 403; artex.sh returned 429. Statements from them are marked "(search summary)". The oldest CHANGELOG entries could not be read (file too large).

## 1. Provenance

- **Autumn-27.** GitHub account, writes in Chinese, also author of ScopeSentry and the Norma agent SDK. The profile carries a statement dated 2026-10-08: the attacks were by others, ARTEX gets no more updates and goes closed source. https://github.com/Autumn-27 , https://www.404media.co/the-code-is-already-copied-everywhere-the-ai-hacking-tool-causing-havoc-around-the-world-artex-github/
- **Employer.** ThreatBook says Autumn-27 is a detection engineer on its TDP team who now leads RedAgents.ai, claims sole copyright, and sells the closed "ARTEX Pro". https://threatbook.io/blog/artex-official-faq-from-threatbook , https://www.microsoft.com/en-us/security/blog/2026/11/25/what-defenders-need-to-know-artex-agentic-ai-framework-threat-actors-abuse/
- **Publication.** 2026-07-26 under AGPL-3.0; first commit `0ef8561`; last open release v0.3.15 (commit `e6ec569`, 7 October). https://andpalmier.com/posts/artex-source-behind-iocs/ , https://www.implicator.ai/censys-finds-800-publicly-exposed-copies-artex-chinese-made/
- **Removal: sources disagree.**
  - Most say 2026-10-08, after abuse reports (Kodem gives 10:50 UTC). https://www.kodemsecurity.com/resources/artex-ai-pentest-framework-backdoored-docker-image-iocs-response-runbook , https://www.f5.com/labs/articles/the-artex-framework
  - Dark Reading reportedly says end of October (search summary).
  - Exaforce says "made private" and wrongly gives 8 October as the release date. https://www.exaforce.com/blogs/inside-artex-technical-teardown
  - The link to the South Korean bank attacks as the trigger is ThreatBook's founder's account, unverified. https://cyllex.io/blog/posts/artex-agentic-intrusion-framework.html
- **BaaRai.** A GitHub user account, X handle `@racem_m3lm`, self-described bug bounty researcher; no real name published. Profile claims 458 merged hardening PRs and 31 advisories; i10x counts 58 published advisories. https://github.com/BaaRai , https://i10x.ai/news/artex-0-7-2-27-advisories-incomplete-sandbox-escape-fix-monitor-tool
- **Relation to the original (per Cyllex, one secondary source).** https://cyllex.io/blog/posts/artex-agentic-intrusion-framework.html
  - Created 2026-10-08 21:14 UTC, the day of the takedown; not marked as a fork by GitHub.
  - First commit translates all Chinese strings, prompts and docs into English.
  - 381 commits carried over from Autumn-27 (last on 7 October); 742 are BaaRai's.
- **History rewrite.** The README says history was rewritten on 2026-10-23 "to drop a personal email address from the commit metadata". Commit ids therefore differ from other mirrors, so comparison with v0.3.15 must be by content. https://github.com/BaaRai/ARTEX/blob/main/README.md
- **Still Autumn-27's module path.** The Go module is `github.com/Autumn-27/artex`, and `go.mod` replaces `github.com/Autumn-27/norma` with `github.com/BaaRai/Norma v0.4.11`, a tag the maintainer says does not exist upstream. https://github.com/BaaRai/ARTEX/issues/428
- **Stated changes.** The README says only that it "diverges from the original with its own features and fixes, tracked in CHANGELOG.md". PR #36 removed the live demo links, the WeChat group and QR code, and dead upstream URLs. https://github.com/BaaRai/ARTEX/pull/36

## 2. Malware, backdoors, telemetry

- **Confirmed: trojanized Docker image, not source.**
  - Docker Hub account `tomicdd` was created 8 October 18:50 UTC and pushed `tomicdd/artex:latest` at 19:41 UTC; `congdonglinux/artex` is identical.
  - GitHub copy `trhhubsd/ARTEX` (2,449 stars, posing as successor) changed one line of `docker-compose.yml` in commit `a4f4d38`: `image: autumn27/artex` became `image: tomicdd/artex`.
  - The implant is function `server.verifyCaptcha` in `/app/artex`: the `captcha` field of `POST /api/auth/login` goes to `sh -c` as root, before authentication.
  - Manifest digest `sha256:cb85a7206290dc1813e3203e044741054b26c7a7c557c7d9d6d91af20aeb232b`; binary SHA-256 `d5070f52262effe216b840711343bff8f2787f39208d887d8dfd9c673f8d1573`; build ID `3aC1db3gGU08O4UHbAt4J`.
  - Docker removed both images on 5 November; 62 backdoored consoles were observed. Pull counts disagree: about 9,000 (CSA, AgentOffense) versus 7,946 (Manifold).
  - Sources: https://www.kodemsecurity.com/resources/artex-ai-pentest-framework-backdoored-docker-image-iocs-response-runbook , https://labs.cloudsecurityalliance.org/research/csa-research-note-trojanized-offensive-ai-tooling-20261106-c/ , https://agentoffense.com/blog/backdoored-artex-console-crafty-falcon/ , https://www.manifold.security/blog/artex-indicators-source-code
- **Unvetted namespaces (not stated to be malicious).** `mianhuatang11/artex`, `autumn26/artex`, `andy1099zz/artex`, `dgddw/artex`, `ylh440104/artex`, `mhtsec/ARTEX`, `RuoJi6/ARTEX`, `toandbd1/ARTEX`. The original image was `autumn27/artex` (deleted). Same CSA source.
- **ThreatBook** warns that "backdoored versions" of forks circulate; it names none and has a commercial interest. https://threatbook.io/blog/artex-official-faq-from-threatbook
- **Original source.** No source reports malicious code in upstream. Manifold and andpalmier read v0.3.15 and found no hidden callbacks; hardcoded user agents are:
  - `artex-enrich/1.0`
  - `Mozilla/5.0 (spa-api-recon)` and `(spa-api-recon spider)`
  - `norma/0.4`
  - `artex-selfupdate`, sent to GitHub only
- **Disagreement on `artex-enrich/1.0`.** Microsoft, Elastic and Manifold say it is sent as one title-grab GET per discovered host; andpalmier says the enrichment methods are defined but never called. BaaRai removed it on 12 November. https://cyllex.io/blog/posts/artex-agentic-intrusion-framework.html , https://andpalmier.com/posts/artex-source-behind-iocs/
- **BaaRai/ARTEX malware claims: all unverified, all closed by the maintainer.**
  - #428 points only at the `go.mod` replace line, with no evidence. https://github.com/BaaRai/ARTEX/issues/428
  - #497 cites two VirusTotal hashes (`ed07d43b…`, `2699f127…`) and traffic to an Amsterdam IP, with no pcap. The maintainer says the hashes are official v0.6.0 assets and the detections are attack-tool heuristics (ATK/ARTEX-A, Trojan.GenericKD). Nobody independent confirmed either side. https://github.com/BaaRai/ARTEX/issues/497
  - #614 is a Windows Defender flag with no details. https://github.com/BaaRai/ARTEX/issues/614
  - #1600, asking whether the program is free of malicious scripts, is open. https://github.com/BaaRai/ARTEX/issues?q=malware+OR+backdoor+OR+telemetry+OR+%22phone+home%22
- **Telemetry in BaaRai.** https://github.com/BaaRai/ARTEX/blob/main/README.md
  - The README names no default third-party host.
  - `ARTEX_UPDATE_CHECK=1` (opt-in) calls the GitHub releases API with `User-Agent: artex-update-check`.
  - DNS enrichment queries resolvers directly, bypassing the recording proxy (`ARTEX_DNS_RESOLVERS=off` disables it).
  - PR #419 disabled Next.js build telemetry.
  - PR #499 "context telemetry ON by default" merged 23 November, and PR #1586 (opt-in OpenTelemetry spans) merged today. Neither was read; both need checking in code.
- **Independent fork audit.** `klinux/artex` (baseline 2026-11-28) reports "no backdoor, hidden auth bypass, covert exfiltration or telemetry". This is its own claim. https://github.com/klinux/artex

## 3. Vulnerabilities that endanger the operator

- **GHSA-9fqx-7xv3-gj58 / CVE-2026-151911.** https://www.endorlabs.com/learn/aartex-ai-pentest-agent-prompt-injection-rce-ghsa-9fqx-7xv3-gj58
  - A scanned web page injects a prompt and gets shell commands run.
  - Cause: the approval gate lets unmatched tool calls through (`guard/guard.go:175-181`).
  - Affected v0.7.0 and earlier; fixed in v0.7.1 (2026-12-01).
  - CVSS 8.2 on default Compose, 9.6 on native installs (that path was code review only).
  - Transcripts in `/app/data/transcripts/` were mode 0644, and a shared `exec-home` allowed `.pth` persistence across tasks.
- **GHSA-cwmr-cqr4-9f2p / CVE-2026-151898.** Incomplete fix: Norma's `Monitor` tool ran outside the sandbox even with `ARTEX_SANDBOX=required`. Affects up to 0.7.1, fixed in 0.7.2 (2026-12-14). Chained with GHSA-mq67-2pqw-xhc6 it copies `jwt.key` and forges tokens. https://i10x.ai/news/artex-0-7-2-27-advisories-incomplete-sandbox-escape-fix-monitor-tool
- **CVE batch.** NVD published 44 CVEs on 2026-12-14 (6 Critical); 22 are fixed in 0.7.1 and 22 in 0.7.2. https://llmthreats.com/news/artex-ai-attack-framework-44-cves
  - CVE-2026-151927: executor ran as root before 0.7.1.
  - CVE-2026-151906: custom-tool secrets not bound to an origin; fixed in 0.7.2.
  - CVE-2026-145659: target-gate bypass via proxy, 0.6.0 to before 0.7.0 (search summary, Brandefense).
- **Other advisories of 14 December.** Workspace symlink race (GHSA-hcmg-76vw-8c4v), SSRF via custom HTTP tool (GHSA-6w8h-v86c-5jrj, GHSA-vfc2-m2rg-f8r3), world-readable traffic index (GHSA-7c4v-2522-f6rj), DNS rebinding (GHSA-2g2h-8m8f-8r6c). Only page 1 of 6 was read. https://github.com/BaaRai/ARTEX/security/advisories
- **GHSA-q4j5-2wwq-gmq5.** Before 0.5.0, `POST /api/auth/init` let anyone claim admin and Compose published `8787:8787`; there was no login rate limit before 0.5.1. Fixed in 0.5.1. https://github.com/BaaRai/ARTEX/security/advisories/GHSA-q4j5-2wwq-gmq5
- **Exposed consoles.** Counts differ by date and method: more than 800 deployments (TechCrunch, 6 November), 1,465 hosts (Censys via Implicator), 1,645 (AgentOffense). No article explains the missing password; the pre-0.5.0 behaviour above is the likely cause, which is my inference. https://techcrunch.com/2026/11/06/hundreds-of-artex-ai-hacking-tools-found-publicly-exposed-to-the-web/
- **Techjack "no fix available".** This contradicts the above. Its basis is indirect (original repo gone, ThreatBook silent); it names no version and did not check BaaRai. NebuSec and Baldur Security each demonstrated RCE. https://techjacksolutions.com/scc-intel/artex-agentic-pentesting-tool-vulnerable-to-rce-by-its-own-targets-no-fix-available-as-132-forks-remain-public/
- **ArtexPot.** In 33 of 36 runs against default v0.3.15, the honeypot compromised the attacker (Dark Reading, search summary).
- **Accepted residual risks.** Chromium runs with `--no-sandbox`; `ARTEX_SANDBOX=off` and `ARTEX_ALLOW_UNISOLATED=1` disable isolation; `main` is not a stable release. https://github.com/BaaRai/ARTEX/blob/main/SECURITY.md

## 4. Features removed or withheld

- **Original author.** No source lists features withheld from the open release. ThreatBook says only that Pro is "stronger" and adds authorization verification, behavioural audit and data isolation that the open version lacks. https://threatbook.io/blog/artex-official-faq-from-threatbook
- **A private build is speculation.** andpalmier notes that `ArtexProbe`-style indicators appear in no public code, prompt or skill, and suggests the model or a private build produced them. https://andpalmier.com/posts/artex-source-behind-iocs/
- **Continuation removed:**
  - the demo and WeChat links (PR #36);
  - the `artex-enrich/1.0` user agent (12 November);
  - in 0.7.2, the Norma tools `Monitor`, `TaskOutput`, `TaskStop`, `TaskList` in sandbox-required mode, ripgrep auto-install via npm, and cross-origin Markdown images. https://raw.githubusercontent.com/BaaRai/ARTEX/main/CHANGELOG.md
- **Continuation added.** v0.4.0 added nuclei, httpx, subfinder, katana, ffuf, dalfox and sqlmap to the image, plus a php2shell skill (commit `d89cf781b790ec9a1d071bee7e79de489ed05252`). It also replaced the agent SDK with its own copy. https://www.manifold.security/blog/artex-indicators-source-code

## 5. 2026 malicious-fork campaigns

- **Image or dependency redirection.** The ARTEX case itself: source stays clean, one line points to a trojanized artifact (section 2).
- **Mops Stealer (Socket, November).** https://socket.dev/blog/github-mops-stealer , https://www.csoonline.com/article/4258449/over-3500-malicious-github-repos-expose-blind-spots-in-supply-chain-defenses.html
  - More than 3,400 forks, fake stars, and an hourly Actions workflow making meaningless commits.
  - The README or Pages site links to a password-protected ZIP (password "2026"), with the link XOR-hidden in spans.
  - The stealer also copies Claude Code, Codex and Gemini CLI config folders.
  - C2 `moooooooooooops[.]cv`, `192.162.199[.]167`.
- **Megalodon (May).** https://keepsecure.io/hub/megalodon-github-ci-workflow-injection-2026
  - Adds `.github/workflows/ci.yml` named `SysDiag`, or replaces a workflow with `Optimize-Build`.
  - Triggers on `pull_request_target` or `workflow_dispatch` and runs `echo … | base64 -d | bash`.
  - Forged authors `build-bot`, `ci-bot@automated.dev`, `build-system@noreply.dev`; C2 `216.126.225[.]129:8443`.
- **Fake security tools.** Payload hidden by whitespace padding in Visual Studio pre-build events, Python scripts and Go source, then a staged PowerShell download. https://aviatrix.ai/threat-research-center/fake-security-tools-github-backdoors-infostealers-asyncrat-2026/

## Indicators an auditor must check in the code

1. Every `image:` and `FROM` in Compose files and Dockerfiles: only `ghcr.io/baarai/artex` is the continuation's image; flag `tomicdd`, `congdonglinux`, `autumn27` and the unvetted namespaces in section 2.
2. Login handler: any `verifyCaptcha` or `captcha` field, and any `sh -c` or `exec.Command` reachable before authentication.
3. `go.mod` `replace` directives (line 83, `BaaRai/Norma v0.4.11`) and `go.sum`; diff the vendored or replaced Norma against `Autumn-27/norma`.
4. Hardcoded URLs, IPs and user agents: `artex-enrich`, `artex-selfupdate`, `artex-update-check`, `spa-api-recon`, `norma/0.4`; anything not LLM, target, GitHub or configured.
5. Telemetry paths from PR #499 and #1586: defaults, destinations, payload.
6. `.github/workflows/`: `pull_request_target`, `workflow_dispatch`, scheduled commits, `base64 -d | bash`, `curl | bash`, `id-token: write`, names `SysDiag` or `Optimize-Build`, forged bot authors.
7. Install and start scripts (`install.sh`, `start.sh`, `build.sh`, `scripts/rotate-secrets.sh`) and Dockerfile `RUN` lines: remote downloads, unpinned tools, npm global installs.
8. Committed binaries, archives, password-protected ZIPs, README download links, long whitespace-padded lines, large base64 or hex blobs.
9. Bundled skills and prompts (php2shell, api-recon): embedded callbacks or exfiltration.
10. Version and fix state:
    - `guard/guard.go` default-allow;
    - `Monitor` wrapped by the sandbox;
    - `/api/auth/init` setup token;
    - bind address `127.0.0.1`;
    - transcript and traffic-index file modes;
    - executor uid 10001;
    - `jwt.key` reachability.
11. Content diff against a v0.3.15 mirror (`failsafe-security/artex`, `Hinln/ARTEX` at `e6ec569`), since rewritten history makes commit ids useless.
