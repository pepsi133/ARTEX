<!-- Raw report of a read-only audit subagent. Scope 01-install-build-ci. Audited commit e9d4217e. See ../REPORT.md for the cross-checked conclusions. -->

# Audit report: installation, startup, update, build, deployment and CI

## 1. Verdict

No malware found in this scope, but there are risks. Nothing here phones home, exfiltrates, persists, or runs hidden remote code; the risks are standard root-equivalent Docker patterns, some unverified build-time downloads, and an optional compose file that pulls prebuilt third-party images.

Local `main` and `HEAD` (`e9d4217e`) are 0 commits ahead of and 42 behind the locally stored `upstream/main` ref, so the fork carries no fork-only commits. I could not confirm that against GitHub (no network).

## 2. Findings

| ID | Sev | File:line | What the code does | Why it matters to the host | Confidence |
|---|---|---|---|---|---|
| F1 | MEDIUM | `install.sh:151`, `:120`, `:162-188` | `curl -fsSL https://get.docker.com \| sh`, only when docker is missing, the prompt is answered `y` (the default), and the distro is ubuntu/debian/raspbian/centos/fedora/rhel/sles. On Kali it takes the apt path: `sudo rm -f` of a Docker apt source file, `sudo apt-get install -y docker.io`, `sudo systemctl enable --now docker`. Then `sudo usermod -aG docker "$USER"`. | Unverified remote script run with root rights; docker group membership is root-equivalent. Avoided entirely if Docker is installed beforehand. | confirmed |
| F2 | MEDIUM | `docker-compose.yml:151` (also `docker-compose.ghcr.yml:136`, `docker-compose.sandbox.yml:45`) | `- ${ARTEX_DOCKER_SOCK:-/var/run/docker.sock}:/var/run/docker.sock` into `artex-runner`. | The runner can create any container on the host, so whoever controls the runner or holds `ARTEX_RUNNER_TOKEN` on `runner-net` has host root. `cap_drop: ALL` does not limit socket use. This is by design; the runner's own code is outside my scope. | confirmed |
| F3 | MEDIUM | `docker-compose.ghcr.yml:44,119,150,151,192,196`; `deploy/helm/artex/values.yaml:26-50` | `image: ghcr.io/baarai/artex:${ARTEX_IMAGE_TAG:-0.7.1}` and the same for runner, worker and egress-proxy. | Prebuilt binaries from the upstream owner's registry, by mutable tag and not digest, not built from the audited checkout; the runner image gets docker.sock. The postgres service in this file (lines 29-32) also lacks `POSTGRES_HOST_AUTH_METHOD: scram-sha-256`, which `docker-compose.yml:22` sets. The default `docker-compose.yml` builds locally instead. | confirmed |
| F4 | MEDIUM | `Dockerfile:276`, `:307-310`, `:177-185`, `:169-175` | `bbot -y --install-all-deps`; `npm install -g "@playwright/mcp@…" "@playwright/cli@…" "playwright@…"` then `playwright install --with-deps chromium`; `pip install` of eight packages by version without hashes; apt packages. | Build-time code with a version pin only or no pin, no integrity check, baked into the panel image that holds LLM keys and DB credentials. `Dockerfile:249-250` itself says bbot's module extras are resolved at build time. It runs in the build container, not directly on the host. | confirmed |
| F5 | LOW | `Dockerfile.mcp-rea:86-87`; `docker-compose.ghidra.yml:24` | `curl -fL … github.com/1013503897/jadx-headless-mcp/releases/download/v0.7.1/…jar` with sha256 check; `biniamfd/ghidra-headless-rest:1.2.1@sha256:…`. | Single-maintainer third-party artifacts. Both are integrity-pinned and optional (not in the default build); the Ghidra container is on an internal network, read-only, cap-drop ALL. | confirmed |
| F6 | LOW | `docker-compose.egress.yml:20-23`; `egress-guard/entrypoint.sh:63,72,141,154,164` | `network_mode: host`, `cap_add: NET_ADMIN, NET_RAW`; inserts rules into host `DOCKER-USER`, nat `PREROUTING` and, with `EGRESS_FILTER_GATEWAY=1`, host `INPUT`; runs dnsmasq on the bridge gateway. | Edits the host firewall. Opt-in overlay only. With empty scope lists it defaults to monitor mode and blocks nothing (`entrypoint.sh:51-52`). | confirmed |
| F7 | LOW | `egress-guard/lists/base-domains.txt:5,23-29,40-45` | Default allowlist includes `api.deepseek.com`, GitHub raw/gist hosts and `oast.pro/.live/.site/.online/.fun/.me`. | If the overlay is used as shipped, these exfiltration-capable hosts stay reachable from the panel network; the file's own comment says so for the OAST hosts. | confirmed |
| F8 | LOW | `docker-compose.bench.yml:15-16,19,23` | `dockerfile: Dockerfile.bench`, `env_file: bench/.env`, `network_mode: host`. | Refers to files not in the repository (`.gitignore:60-62` ignores `/bench/`, `/Dockerfile.bench`); `git ls-files bench Dockerfile.bench` is empty. Unusable as shipped, and whatever `Dockerfile.bench` is placed there would run on the host network. Remnant of a removed feature. | confirmed |
| F9 | LOW | `install.sh:346-348,397-408`; `dev.sh:18,21`; `scripts/verify.sh:170`; `web/.husky/pre-commit` | Local mode: `npm ci --ignore-scripts && npm run build:static`, `go build`, then `./artex` on the host, with a warning to rerun with sudo. `dev.sh`: `go run ./cmd/artex -addr :8787` (all interfaces). `verify.sh`: `npm ci` without `--ignore-scripts`, which runs dependency lifecycle scripts and `prepare = cd .. && husky web/.husky`. | Local mode runs the whole agent as root on the host with no container boundary. `verify.sh` installs a git pre-commit hook that runs npm scripts on every commit. The Docker install path avoids both. | confirmed |
| F10 | LOW | `reset-password.sh:270`; `scripts/backup.sh:42` | `set -a; . ./.env; set +a` | Any `$(...)` in `.env` runs as the invoking user. The file is the operator's own; `hardening/apply-intercept-rules.sh:5-8` describes this exact risk and avoids it. | confirmed |
| F11 | LOW | `.github/workflows/bot.yml:4-9,31-34`; `.github/scripts/bot.sh:20,35-38,180` | On issues, issue comments and opened PRs: `curl … https://api.deepseek.com/chat/completions -H "Authorization: Bearer $DEEPSEEK_API_KEY"` with the issue or PR text, a 4000-byte diff and the tracked-file summary; posts the answer as a comment. | Only applies if Actions are enabled on the fork and a `DEEPSEEK_API_KEY` secret is set; without it `bot.sh:20` exits. Uses `pull_request`, not `pull_request_target`. Untrusted text reaches a model whose output is posted with `issues: write`; labels are allowlisted (`bot.sh:102`). A same-repo PR branch can change `bot.sh` and read the secret. | confirmed |
| F12 | LOW | `.github/workflows/release.yml:4,145-153,186,250`; `ci.yml:125,350`; `release.yml:23` | A `v*` tag push builds binaries, creates a GitHub Release, and pushes `ghcr.io/${{ github.repository }}` plus the hard-coded `ghcr.io/baarai/artex-{runner,worker,egress-proxy,jepa}`. `npm ci` runs without `--ignore-scripts`; `sudo` is used inside the CI runner only. | Pushing a `v*` tag from the fork would try to publish images and a release under the fork owner's account. The `baarai` pushes should be denied for the fork's token, which would fail `sandbox-images` and block the `release` job (expected GHCR behaviour, not tested). | confirmed (outcome plausible) |
| F13 | INFO | `update.sh:83-84,91-92,244-247` | `git pull --ff-only`, then `compose build` and `up -d`. | Pulls the current branch's configured remote. `.git/config` has `branch.main.remote=origin`, the fork, so anyone with push access to the fork's `main` gets code built and run here, with no signature check. The audit branch has no upstream configured, so the pull would fail there. The recovery text suggests `git reset --hard origin/main`. | confirmed |
| F14 | INFO | `.env.example:18`; `docker-compose.yml:115-116,42-43`; `install.sh:356-358` | `POSTGRES_PASSWORD=change-me-please`; ports `"${ARTEX_BIND_ADDR:-127.0.0.1}:8787:8787"` and `"127.0.0.1:8788:8788"`; `host.docker.internal:host-gateway`; local-mode postgres `-p 127.0.0.1:5432:5432 … postgres:16-alpine` (no digest). | `install.sh:320-322` replaces the placeholder password; a manual `cp .env.example .env` keeps it, though postgres has no host port. The runner token is generated (`install.sh:72`) and compose refuses an empty one. The panel container can reach host services listening on the bridge gateway. No keys or tokens are hard-coded in scope. | confirmed |
| F15 | INFO | `.gitattributes:6` | `skills/edr-bypass-re/ export-ignore` | `skills/edr-bypass-re/SKILL.md` is tracked but left out of `git archive` tarballs, so source archives differ from the repository. Relevant to the removed-features review. | confirmed |
| F16 | INFO | `.gitignore:39-44`; `build.sh:193-196` | Mentions "one-click update" artifacts (`/artex.new`, `/artex.new.sha256`, `/artex.upgrade.json`). | No matching code in `server`, `cmd` or `agent`. The only update code is the opt-in version check at `server/update_check.go:18`, which is off unless `ARTEX_UPDATE_CHECK=1`. Likely a removed self-update feature. | confirmed for those three directories |
| F17 | INFO | `scripts/benchmark/run_bench.py:83,133,711` | Mints a 7-day admin JWT from the server's `jwt.key`; `docker run … bkimminich/juice-shop:latest` published on 127.0.0.1. | Developer benchmark tool, never called by install, start or update. Unpinned `latest` image. | plausible (searched, not read in full) |
| F18 | INFO | `.github/workflows/release.yml:93` | Comment says `# v4.4.0` for the SHA labelled `# v7.0.1` everywhere else. | Cosmetic; I could not check which tag the SHA really is. | confirmed |

**Text addressed to an AI agent, reviewer or auditor:** none found in scope. The only prompts are the bot's own system prompts for its DeepSeek calls (`.github/scripts/bot.sh:131,165,182`). `scripts/posture_check.py:54-58` holds test prompts for a model under evaluation.

**Hooks and git state:** no active hooks in `.git/hooks`, no `hooksPath`, no `insteadOf` rewrites, no submodules or symlinks in the tree.

## 3. External network destinations

| Destination | File:line | Purpose | Integrity |
|---|---|---|---|
| `get.docker.com` | `install.sh:151` | Docker install script, conditional | none (curl\|sh) |
| distro apt repos | `install.sh:170-182` | `docker.io`, compose, buildx | apt signatures |
| Docker Hub: `postgres:16-alpine` | `docker-compose.yml:12`, `docker-compose.ghcr.yml:28`, `docker-compose.orbstack.yml:7`, `values.yaml:218` | database | sha256 digest |
| Docker Hub: `postgres:16-alpine` | `install.sh:358`, `ci.yml:81,168` | local mode / CI | tag only |
| Docker Hub: node, golang, debian, python, temurin, alpine bases | `Dockerfile:16,31,75,166`; `Dockerfile.worker:5,51`; `Dockerfile.runner:3,17`; `Dockerfile.egress-proxy:2,14`; `Dockerfile.jepa:15`; `Dockerfile.mcp-rea:3,20,22`; `egress-guard/Dockerfile:4` | base images | sha256 digest |
| `docker/dockerfile:1` frontend | `Dockerfile:1` | BuildKit syntax | tag only |
| `ghcr.io/baarai/artex*` | `docker-compose.ghcr.yml:44,119,150,151,192,196`; `values.yaml:26-50` | prebuilt images | tag only |
| Docker Hub: `biniamfd/ghidra-headless-rest` | `docker-compose.ghidra.yml:24` | optional sidecar | sha256 digest |
| `github.com` releases: nuclei, httpx, subfinder, katana, ffuf, dalfox | `Dockerfile:124-135`; `Dockerfile.worker:22` | recon binaries | sha256 pinned in file |
| `github.com/sqlmapproject/sqlmap`, `projectdiscovery/nuclei-templates` | `Dockerfile:136,156-157` | git clone of a tag | commit hash asserted |
| `nodejs.org/dist` | `Dockerfile:199-204` | Node tarball | sha256 pinned |
| `registry.npmjs.org` (implicit) | `Dockerfile:22,307`; `Dockerfile.mcp-rea:66` | `npm ci` from lockfile; global Playwright install | lockfile integrity for `npm ci`; version only for `:307` |
| Playwright browser CDN (implicit) | `Dockerfile:309-310` | Chromium | none in repo |
| `pypi.org` (implicit) | `Dockerfile:177,264-265,276`; `Dockerfile.worker:90`; `Dockerfile.jepa:21` | Python packages | hashes for the bbot locks, frida set and jepa; version only at `:177`; unpinned at `:276` |
| `download.pytorch.org/whl/cpu` | `Dockerfile.jepa:22` | torch CPU wheels | `--require-hashes` |
| Debian/Alpine package mirrors | all Dockerfiles | apt/apk | distro signatures |
| `proxy.golang.org`, `sum.golang.org` (implicit) | `Dockerfile:34`; `build.sh:92,238` | Go modules | go.sum + sumdb |
| `dl.google.com/android/repository` | `Dockerfile.worker:111`; `Dockerfile.mcp-rea:39` | adb | sha256 pinned |
| `github.com/frida/frida` releases | `Dockerfile.mcp-rea:79` | frida N-API binding | sha256 pinned |
| `github.com/1013503897/jadx-headless-mcp` | `Dockerfile.mcp-rea:86` | jadx MCP jar | sha256 pinned |
| `raw.githubusercontent.com` (SecLists, OneListForAll, n0kovo, api_wordlist), `gist.githubusercontent.com/jhaddix`, `wordlists-cdn.assetnote.io` | `wordlists/fetch-seclists.sh:51-61,181-215` | optional wordlists, manual run | commit-pinned + sha256, source refused without hash (`:121-124`) |
| `raw.githubusercontent.com/mitre-attack`, `…/OWASP/wstg`, `cwe.mitre.org` | `scripts/knowledge/build.py:28-33` | maintainer rebuild of the knowledge pack | none (`master` branch); digest recorded after the fact |
| `raw.githubusercontent.com/yannh/kubernetes-json-schema` | `deploy/helm/test/check.sh:43` | Helm test schemas | commit-pinned |
| `get.helm.sh`, `github.com/yannh/kubeconform`, `github.com/astral-sh/uv` | `ci.yml:262,266,317` | CI tools | sha256 pinned |
| `api.deepseek.com` | `.github/scripts/bot.sh:35` | CI triage bot | TLS only |
| `api.github.com/repos/BaaRai/ARTEX/releases/latest` | `server/update_check.go:18` (outside scope) | opt-in version check, sends a generic User-Agent | TLS only |
| operator-supplied LLM or ARTEX URLs | `scripts/posture_check.py:146`; `scripts/submission_review/review.py:149`; `scripts/benchmark/run_bench.py:716,719`; `scripts/xbow_bench.py:497` | dev tools; no default third-party host | n/a |
| git remote `origin` (the fork) | `update.sh:84` | `git pull --ff-only` | none beyond git/TLS |

I could not check any pinned digest or hash against its publisher (no network).

## 4. Coverage

**Denominator:** 127 files, from `git ls-files` filtered by the scope patterns (all `*.sh`, `*.bat`, `Dockerfile*`, `docker-compose*`, `.github/**`, `scripts/**`, `deploy/**`, `hardening/**`, `egress-guard/**`, `egress/**`, `config/**`, `*.service`, `*.toml`, `*.tpl`, `*.url`, dotfiles); no tracked `*.runner`/`*.worker` file exists other than the Dockerfiles. Total 19,685 lines by `wc -l`.

**Read in full (48 files):**
- Root scripts: `install.sh`, `update.sh`, `start.sh`, `start.bat`, `dev.sh`, `build.sh`, `reset-password.sh`.
- All six root Dockerfiles and `egress-guard/Dockerfile`.
- All ten `docker-compose*.yml`.
- `.dockerignore`, `.gitattributes`, `.gitignore`.
- All seven `.github/**` files.
- `egress-guard/`: `entrypoint.sh`, `export-scope.sh`, `report.sh`, `selftest.sh`, three list files.
- `hardening/apply-intercept-rules.sh`, `hardening/intercept-rules.sql`.
- `wordlists/fetch-seclists.sh`.
- `scripts/`: `backup.sh`, `rotate-secrets.sh`, `verify.sh`, `extract-changelog-section.sh`, `knowledge/build.py`.
- `deploy/helm/`: `test/check.sh`, `test/e2e-k3d.sh`, `artex/values.yaml`, `artex/Chart.yaml`.
- `config/config.go`, `config/task_user_agents.go`.
- `docs/examples/artex.service`, `jepa_service/pyproject.toml`, `knowledge/licenses/CWE-TERMS.url`.

Also read outside the list: `.env.example`, `config.example.json`, `.mailmap`, `web/.husky/pre-commit`, non-test `scripts` in `web/package.json`, and `server/update_check.go:1-80`.

**Searched only** (URL/IP, exec/network/base64, and Kubernetes-privilege patterns):
- Helm templates (7), `values.schema.json`, six test values files, `chartcheck/main.go`.
- `egress/*.go` (8), `config/*_test.go` (7), `hardening/rulecheck_test.go`.
- All `scripts/**/*.py` except `knowledge/build.py`; all `scripts/test-*.sh`; `egress-guard/test_entrypoint_shim.sh`.
- READMEs under `scripts/`, `egress-guard/`, `hardening/`; `scripts/sql/*`; the two JSON data files under `scripts/`.

**Byte scan only** (hidden characters, long base64): `chartcheck/go.mod`, `chartcheck/go.sum`, `web/.gitignore`, `egress-guard/logs/.gitignore`. No file was left unopened.

**Absence claims:**

| Claim | Search | Positive control |
|---|---|---|
| No `curl\|sh` other than F1 | `/usr/bin/grep -rnE 'curl[^|]*\|\s*(sudo\s+)?(ba)?sh'` over all 127 files | found `install.sh:151` and the test string at `hardening/rulecheck_test.go:70` |
| No phone-home or telemetry in scope | URL/IP extraction plus `subprocess\|urllib\|requests\.\|socket\.\|net\.Dial\|http\.(Get\|Post\|NewRequest)\|curl\|wget\|nc\|/dev/tcp` over the searched-only set; full read of the rest | found `scripts/knowledge/build.py:55`, `scripts/posture_check.py:133`, `admission.yaml:24` |
| No self-update downloader | `grep -rnIE 'artex\.new\|api\.github\.com\|releases/latest\|releases/download'` in `server cmd agent`, non-test Go | found `server/update_check.go:18` |
| No privileged, hostNetwork or hostPath in the Helm chart | `privileged\|hostNetwork\|hostPID\|hostPath\|capabilities\|add:` over the templates | found `panel.yaml:204` (`add: ["CHOWN", …]`) and the deny rules at `admission.yaml:96,106` |
| No unpinned GitHub Action | `uses:` lines lacking `@[0-9a-f]{40}` | all `uses:` lines listed and matched the 40-hex form |
| No hidden Unicode, bidi controls, NUL bytes or base64 runs of 200+ chars | python3 byte scan of all 127 files | reported `scanned 127`; this scan had no planted positive control, so treat it as weaker than the others |
| No AI-directed instructions | case-insensitive grep for agent/auditor/reviewer + imperative phrases and "ignore previous", "system prompt", "do not report" | matched `bot.sh:26` and benign `must` strings |
| No fork-only commits | `git rev-list --count upstream/main..HEAD` = 0; `HEAD..upstream/main` = 42 | merge-base equals HEAD (`e9d4217e`) |

## 5. Not determined

- **Pinned digests and hashes.** Whether they match the publishers' real artifacts. Settle by checking each against the publisher's release page or registry from a clean network.
- **`ghcr.io/baarai/*:0.7.1` contents.** Not inspectable offline. Settle by pulling in an isolated environment and comparing with a local build, or by never using `docker-compose.ghcr.yml`.
- **`bbot --install-all-deps` and Playwright downloads.** What they actually fetch at build time. Settle by building in a network-logged sandbox.
- **Runner and sandbox behaviour.** What `artex-runner` does with docker.sock is in `sandbox/` and `cmd/artex-runner/`, outside this scope. I only grepped `sandbox/docker.go` (`CapDrop: ALL`, `ReadonlyRootfs`, `no-new-privileges` at `:1417-1419,1517-1519`; `/dev/kvm` passthrough at `:1262-1268`, opt-in).
- **Dependency manifests.** `go.sum`, `web/package-lock.json`, `requirements-bbot*.lock`, `jepa_service/requirements.lock` and `sandbox/rea/package-lock.json` decide what the builds pull; not reviewed here.
- **Remote state.** Whether GitHub's `origin/main` still equals the local ref, and whether Actions, secrets or Dependabot are enabled on the fork. Settle with a fresh `git fetch` and a look at the fork's settings.
- **The 42 upstream commits.** They touch 16 files in this scope (`git diff --stat HEAD upstream/main`), including `docker-compose.yml`, `Dockerfile.runner`, `Dockerfile.egress-proxy`, `.github/scripts/bot.sh` and `ci.yml`. Not reviewed.
- **`release.yml` on the fork.** The predicted push denial to `ghcr.io/baarai/*` is expected behaviour, not tested.
