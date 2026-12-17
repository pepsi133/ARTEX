<!-- Raw report of a read-only audit subagent. Scope 07-git-history-provenance. Audited commit e9d4217e. See ../REPORT.md for the cross-checked conclusions. -->

# Git history and provenance audit — report

## 1. Verdict

No malware found in the git history, in the 9 unmerged remote branches, or in the install-script history, but there are provenance risks. All history up to 2026-10-23 (599 commits) has no signatures, and the core `norma` dependency is redirected to a maintainer-owned fork outside this repository.

## 2. Findings

| ID | Severity | Where | What the history shows | Why it matters to the operator's host | Confidence |
|---|---|---|---|---|---|
| G-01 | MEDIUM | `go.mod:79` (commits `9ef99cfa`, `e6b4f6c5`, `4fe80b86`, `46e81f5f`) | `replace github.com/Autumn-27/norma => github.com/BaaRai/Norma v0.4.14`. Introduced 2026-10-12 by a `chore:` commit and bumped since. | Code from a second repository, controlled by the same single maintainer, is compiled into the binary. It is outside this audit; `go.sum` pins a hash but says nothing about content. | Confirmed |
| G-02 | MEDIUM | All commits up to `5d3b1d14` (2026-10-23) | 119 commits have committer `GitHub` but no signature at all. The first signed commit is `9e63a803` (2026-10-25). | Genuine GitHub web commits are always signed, so these were rewritten or re-imported. The 599 commits up to 2026-10-23 cannot be tied to the deleted original. | Confirmed (fact); plausible (cause) |
| G-03 | LOW | `install.sh:151`, also `:120`, `:170-187` | `curl -fsSL https://get.docker.com \| sh`, `sudo usermod -aG docker "$USER"`, `sudo apt-get install -y docker.io`, `sudo systemctl enable --now docker`. Present since the root commit; narrowed to supported distros in `61478bb9`. | Unverified remote script run with root, and the docker group is root-equivalent. Only reached on the Docker-install path. | Confirmed |
| G-04 | LOW | `docker-compose.yml:12`, merge `39ae2562` (2026-11-22) | The postgres digest pinned by `90274e48` (`1d5b02d3…`) was replaced by `f2f98726…` inside a merge commit whose message is only "merge origin/main into hardening/pin-base-images". | A base-image pin changed with no reviewable commit of its own. Probably a newer upstream image, but not verifiable offline. | Confirmed (change); plausible (benign) |
| G-05 | LOW | 99 merge commits (23 in the last 300) | Merges carry their own content beyond conflict-free merging; 33 touch `.go`, `.sh`, Dockerfile, compose, workflow or `go.mod`/`go.sum`. | Merge-commit changes are invisible in normal `git log -p` review. The five I opened (`bcfcdc7c`, `39ae2562`, `0b1da28b`, `5da49193`, plus G-04) were ordinary conflict resolutions; the other 28 sensitive ones were only listed. | Confirmed |
| G-06 | LOW | `update.sh:84` | `git pull --ff-only` on whatever `origin` is, then rebuild. | For this fork, update pulls from the operator's own fork, so risk appears only once upstream is merged. 42 upstream commits are waiting (`main..upstream/main`), not reviewed here. | Confirmed |
| G-07 | INFO | whole history | 1,677 of 2,984 commits are by one author (BaaRai). 2,382 commits landed in Nov–Dec (peak 141 on 2026-12-11), with commits in every hour of the day. 228 trailers credit AI tools; one commit is authored as `Claude` (`0fa17b95`, touches `install.sh`, benign 5-line warning) and one as `Codex` (`832cdda1`). | Volume is beyond what one human reviewer can read; assume effectively single-maintainer, AI-assisted code. | Confirmed |
| G-08 | INFO | author metadata | 2,478 commits use GitHub noreply addresses. 10 commits use placeholder domains (`local`, `example.com`, a `localdomain` hostname, an AI-vendor domain, a bare `github.com`). No throwaway-mail domains seen. | Author identity is unauthenticated for every unsigned commit. Not hostile by itself. | Confirmed |
| G-09 | INFO | `2d5f9677` (2026-10-22) | A `chore:` commit removed the in-app self-updater (`selfupdate/*`), which fetched releases from the hard-coded `Autumn-27/artex`. | Good for the operator: a deleted account name could be re-registered. No `selfupdate` path remains at HEAD. | Confirmed |
| G-10 | INFO | `1ed154e8` (2026-11-02) | `image: autumn27/artex:${ARTEX_TAG:-latest}` became `artex:local`, and `docker compose pull` was dropped from `install.sh`/`update.sh`. | The only ownership change of a download source in the install path; it removed the third-party pull. `docker-compose.ghcr.yml` pulls `ghcr.io/baarai/*`, tag-pinned to `0.7.1`, not digest-pinned. | Confirmed |
| G-11 | INFO | `.gitattributes` (`4c7dace5`, `6c716956`'s era) | `skills/edr-bypass-re/ export-ignore`. | The skill is in git but left out of generated source archives, so a tarball and a clone differ. | Confirmed |
| G-12 | INFO | `web/src/components/exploration-graph.tsx` (since `15ee5994`), `CHANGELOG.md` (4 commits, Sept) | Literal NUL bytes make git treat these as binary. The NULs are a map-key separator in a template string and a quoted NUL in changelog text. | Diffs of that `.tsx` file show as "binary" and are skipped by text review. Content read as bytes is benign. | Confirmed |
| G-13 | INFO | `origin/feat/inline-deception-proxy` (`194a5c4e`) | Unmerged branch adds a reverse proxy that POSTs events to an operator-supplied `--webhook` URL. | No hard-coded destination. Only matters if that branch is checked out. | Confirmed (grep of `deception/proxy.go`) |
| G-14 | INFO | audit tooling | In this shell, bare `git log` was silently rewritten (10 commits, truncated subjects). | Not a repository issue. All figures here come from `/usr/bin/git --no-pager`, re-checked against `rev-list --count` (2984). | Confirmed |

No text addressed to an AI agent, reviewer or auditor was found in commit messages (regex over all refs; one false-positive hit, `e24929dd`, "do not report a call's own context ending").

### (a) Shape of history
- **Root:** `0ef85614`, 2026-07-26, Autumn-27, one import of 287 files / 70,178 lines. After that it is a real incremental history.
- **Handover:** Autumn-27's last commit is 2026-10-07; BaaRai's first is 2026-10-08.
- **Authors (187 names):** BaaRai 1677, Autumn-27 338, Coff0xc 61, sisantaChhatoi 49, renaesop 45, pphua 44, Autumn 43, Marco Azarmaneche 43, SREsAreHumanToo 32, AdrianSantamariaR 31, Chaitanya Deshpande 26, dependabot 20.
- **Rate per month:** Jul 11, Aug 263, Sep 171, Oct 157, Nov 1165, Dec 1217 (to the 16th).
- **Date outliers:** one commit only (`b61306f7`, committer date 14 days after author date, a rebased PR).
- **Signatures on main:** 898 signed (889 by GitHub's merge key, not verifiable locally), 2,086 unsigned.
- **Tags:** 7 (`v0.4.0`–`v0.7.2`), all annotated and all ancestors of main.

### (b) Message/diff mismatches
- **Last 300 commits** (`8c2750fe`..`e9d4217e`, 2026-12-12 to 12-16; 128 merges, 172 non-merges): 7 mismatches, all opened or trivially small, all benign.
  - `e2ffb596`, `ae45b9bc`, `305d2b12` (`style`) and `b8810f43` (`test`): one-line `.go` changes.
  - `26eacd95` (`test(sandbox)`): 3 compose files plus `sandbox/docker.go`, a memory-limit env var.
  - `1feb634a` (`chore(sandbox)`): compose plus `/dev/kvm` cgroup permission `rwm` → `rw`, a tightening.
  - `4032aef7` (`test(ci)`): `ci.yml` and `scripts/verify.sh`.
- **Whole history:** 75 mismatches by the same rule. I opened 12 of the older ones; all were comment, CI-step or wording edits:
  - `385a67a9`, `99e6c1dd`, `622b7490`, `eef0bb45`, `42fdb32a`, `2da59934`, `677c10d6`, `0d26f224`, `4be2fc5c` — benign.
  - `9ef99cfa`, `e6b4f6c5`, `46e81f5f` — the G-01 `go.mod` edits.
  - The rest were listed, not opened. The largest are `3675f7e5` ("chore: sync upstream v0.3.6", 22 code files), `2d5f9677` (G-09) and `05490943` (bench removal).
- **Binary/opaque files:** 33 `.png`, 1 `.webp`, 1 `.ico`, plus the NUL-byte text files in G-12. No executables, archives, keys, or files in `bin/`, `dist/`, `vendor/` or hidden directories. No base64 run of 300+ characters at HEAD.

### (c) Secrets in history
None that look real. Every hit is a test fixture or an identifier that happens to contain `sk-` (for example `task-…`).

| Type | Where | Commit | Real? |
|---|---|---|---|
| RSA private key header | `chatbridge/outbound_test.go` | `e84648f9` | No, header string only |
| AWS key id pattern | 7 `_test.go` files (e.g. `traffic/signals_test.go`) | `665f2e38`, `b315368b`, others | No, includes the AWS documentation example value |
| GitHub token pattern | `agent/passive_signals_test.go`, `traffic/signals_test.go`, `chatbridge/outbound_test.go` | `665f2e38`, `b83120b6` | No, sequential digits |
| Google API key pattern | `android/*_test.go`, `traffic/signals_test.go` | `786b6af0`, `665f2e38`, `e18da8e0` | No, fixtures |
| JWT | 2 test files | `b315368b`, `e84648f9` | No, sentinel signature |
| Slack webhook | `notify/slack*.go`, UI placeholder | `583c9ef3`, `82f35ba3` | No, placeholder path |
| Quoted password/secret/token literals | 33 files, all tests | various | No |
| Slack `xox` tokens | — | — | No hits |

### (d) Remote branches
304 `origin/*` branches (the task brief said 306; the difference is the `HEAD` pointer and the `upstream/main` ref). I checked all of them, not a sample. Counts by prefix: feat 106, fix 104, chore 19, docs 13, sec 11, security 8, maint 8, dependabot 8, release 7, perf 5, rsi 4, no prefix 4, ci 3, land 2, test 1, integr 1. Tips are by BaaRai (285), GRAB Racem (10), dependabot (8), sky (1).

295 tips are ancestors of main and carry nothing main lacks. The 9 that are not:

| Branch | Ahead | Sensitive files | Assessment |
|---|---|---|---|
| `feat/android-adb-client` | 2 | `Dockerfile.worker`, `Dockerfile.mcp-rea`, 2 compose files, `sandbox/*`, 3 new commands | Downloads Android platform-tools from `dl.google.com`, sha256-checked; listeners bound to loopback. Not hostile. |
| `feat/android-frontier-prereqs` | 2 | none | Coverage and DB code. |
| `feat/anti-tarpit-budget-guard` | 1 | none | Agent guard. |
| `feat/inline-deception-proxy` | 1 | new network code | See G-13. |
| `feat/vpatch-convergence-loop` | 2 | `go.mod`, `go.sum` | Adds `corazawaf/coraza/v3` and 12 indirect modules; loopback shim. |
| `feat/vpatch-coraza-engine` | 1 | `go.mod`, `go.sum` | Subset of the above. |
| `fix/clean-clone-build` | 1 | `Dockerfile`, `install.sh` | Stale (2,352 behind); an older, unpinned form of the build that main already has in digest-pinned form. A checkout would lose the pins. |
| `fix/record-fact-confidence` | 1 | none | 7 lines in `agent/tools.go`. |
| `release/v0.5.0` | 1 | none | Changelog only. |

No branch contains code that looks hostile. For these 9 I read diff stats and the added lines matching a suspicious-pattern grep, not every line.

### (e) `.mailmap`
One line, added in `57ff6312` (2026-11-16, a `docs:` commit). It maps one contributor's (Xiaobo) second address to their first. It hides no identity.

### (f) `install.sh` / `update.sh` / `start.sh`
24, 18 and 4 commits respectively. The download sources never moved to a new owner; the one ownership change is G-10, which removed a third-party image pull. The `get.docker.com` line is unchanged since the root commit. `start.sh` contains no URL, download, `sudo` or `git` command at HEAD. `update.sh` gained "refuse remote Docker contexts" and world-writable socket checks (`e9c8a988`, `677f1de8`).

## 3. External network destinations (this scope: scripts and build files seen through history)

| Destination | Where | Purpose | Integrity |
|---|---|---|---|
| `get.docker.com` | `install.sh:151` | Docker installer piped to `sh` | None |
| distro apt mirrors | `install.sh:170-182` | `docker.io`, buildx, compose packages | apt signatures |
| `origin` git remote | `update.sh:84` | `git pull --ff-only` | Git object hashes only |
| `github.com/BaaRai/Norma` via Go proxy | `go.mod:79` | Build dependency | `go.sum` hash |
| Docker Hub `postgres:16-alpine` | `docker-compose.yml:12` | Database image | Digest-pinned (see G-04) |
| `ghcr.io/baarai/artex*` | `docker-compose.ghcr.yml` | Prebuilt images, optional preset | Tag `0.7.1`, no digest |
| `api.deepseek.com` | `.github/scripts/bot.sh` | Issue-triage bot, CI only | Not on the operator's host |
| `dl.google.com` | unmerged `feat/android-adb-client` only | adb client | sha256 |
| `api.github.com/repos/Autumn-27/artex` | removed in `2d5f9677` | Former self-update | Gone at HEAD |

Dockerfile tool downloads, Go and web runtime code are outside this scope.

## 4. Coverage

- **Denominator:** 2,984 commits on main (`git rev-list --count HEAD`); 3,037 across all refs (`git rev-list --all --count`), of which 11 are outside both `main` and `upstream/main`; 304 origin branches; 2,072 blobs at HEAD excluding `security-audit/`.
- **Processed in full by script:** numstat for all 2,984 commits; remerge diff names for all 1,043 merges; ancestor check and file list for all 304 branches.
- **Opened and read:** 19 mismatch-commit diffs (7 recent, 12 older), 5 merge diffs, the root commit stat, URL/`sudo`/`git` lines of every revision of the three scripts, three diffs on unmerged branches.
- **Searched only:** secret patterns over all refs (`git log --all -p -G`), the 9 unmerged-branch diffs, commit messages.
- **Not opened:** 56 of the 75 mismatch commits, 28 of the 33 sensitive merges, the 42 upstream commits.
- **Commands outside the allowed list:** I also ran `git rev-parse`, `for-each-ref`, `merge-base --is-ancestor`, `remote -v`, `config --get-regexp`, `branch -r` and `tag`. All are read-only; nothing was written or executed from the repository.

Absence claims and their controls:

| Claim | Search | Positive control |
|---|---|---|
| No real secrets in history | 9 `-G` patterns over `--all` | Same search found the fixtures listed in (c) |
| No base64 blob ≥300 chars at HEAD | Byte scan of all 2,072 blobs | Same scan found 64-hex digests in 37 files |
| No large base64 blob ever added | `git log --all -G'([A-Za-z0-9+/]{100}){3}'` | Same grouped form found 8 Dockerfile commits for 64-hex |
| No odd binaries on main | numstat binary marker | Found 35 image files and the G-12 files |
| No odd binaries on the 9 unmerged branches | File-name lists only (no binary check run) | None; all 86 changed paths are source, SQL, config or docs by extension |
| No agent-addressed text in commit messages | Regex over `--all` messages | One hit (false positive) returned |
| No submodules or symlinks | `git ls-files -s` mode filter | 43 executable-mode entries listed by the same command |

## 5. Not determined

- **Whether the pre-2026-10-25 history matches the deleted original.** Needs an independent copy of `Autumn-27/ARTEX` (an archive or an old clone) to compare tree hashes.
- **Whether the 889 GitHub signatures are valid.** No key is configured locally; check on GitHub's "Verified" badge or import GitHub's web-flow public key.
- **What `BaaRai/Norma v0.4.14` contains.** Needs a source audit of that module at the `go.sum` hash and a diff against `Autumn-27/norma v0.4.11`.
- **Whether postgres digest `f2f98726…` is the official image.** Compare with the Docker Hub manifest for `postgres:16-alpine`.
- **The 28 unopened sensitive merges and 56 unopened mismatch commits.** Their net effect is in the HEAD tree, which the other audit scopes read.
- **The 42 pending upstream commits.** These include workflow, sandbox and a new opt-in telemetry change (`b6d2c1b2`); they are the stretch goal, not reviewed here.
- **Unreachable or dangling objects.** `git fsck` was not on the allowed command list.
