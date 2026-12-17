<!-- Raw report of a read-only audit subagent. Scope 02-dependencies. Audited commit e9d4217e. See ../REPORT.md for the cross-checked conclusions. -->

# Dependency, vendored and binary content audit — ARTEX fork at `e9d4217e`

## 1. Verdict

No malware found in this scope, but there are risks. Two items could not be cleared offline and should block use until checked: the `meteorjson` / `meteorjson-orjson` Python packages, and the Norma agent framework, whose source is not in this repository.

HEAD is an ancestor of `upstream/main` and `git rev-list --count upstream/main..HEAD` is 0, so the fork adds no commits of its own.

## 2. Findings

| ID | Severity | File:line | What the code does | Why it matters to the host | Confidence |
|---|---|---|---|---|---|
| D-01 | HIGH (unverified, not confirmed malicious) | `requirements-bbot-meteorjson.lock:10-14`, `Dockerfile:265,281-282` | Installs `meteorjson==3.13.0` and `meteorjson-orjson==0.1.0`, then `pip uninstall -y orjson`. The lock comment says "The hook is a .pth file, so it is active before bbot starts and shadows bbot's own `import orjson`". | A `.pth` file runs code at every Python start in the bbot venv inside the panel container. I cannot confirm these packages exist, that Trail of Bits publishes them, or that CVE-2026-111182/111186/111189 are real. The hashes fix the bytes, not the publisher. Added by one commit (`8d8d6af4`, author "jok"), also present upstream. | Confirmed by reading; registry facts unverified |
| D-02 | HIGH (unaudited core, no evidence of malice) | `go.mod:6,73`, `go.sum:1-2` | `replace github.com/Autumn-27/norma => github.com/BaaRai/Norma v0.4.14`. | Norma is the agent SDK (tools, harness, LLM, permission, MCP), imported by 222 Go files. It is a fork owned by BaaRai, the same account as the upstream ARTEX repository. Its source is not vendored, so it was not audited here. The repo's own text says Norma can run an unpinned `npm install -g @vscode/ripgrep` (`server/datadir_private.go:11-18` disables it by env) and that its `Monitor` tool starts shell commands in the panel process (`CHANGELOG.md:59`). | Confirmed |
| D-03 | MEDIUM | `install.sh:151` | `curl -fsSL https://get.docker.com \| sh` | Runs unverified remote code on the host when Docker is missing and the OS ID is ubuntu, debian, raspbian, centos, fedora, rhel or sles. Other apt distros (Kali included) take `sudo apt-get install -y docker.io` and `sudo systemctl enable --now docker` (`install.sh:170-188`). I did not read whether a prompt precedes this. | Confirmed (lines 130-200 only) |
| D-04 | MEDIUM | `docker-compose.ghcr.yml:44,119,192,196`, `deploy/helm/artex/values.yaml:23-52` | `image: ghcr.io/baarai/artex:${ARTEX_IMAGE_TAG:-0.7.1}` | Prebuilt images are pulled by mutable tag, not digest, so they are not this audited source. The runner image is the one that mounts `docker.sock` (`Dockerfile.runner:2`). `README.md:436` shows `docker pull ghcr.io/baarai/artex:latest`. | Confirmed |
| D-05 | MEDIUM | `Dockerfile:276` | `bbot -y --install-all-deps` | Build-time download of bbot module dependencies that the hashed lock does not cover; `Dockerfile:250` says so itself. | Confirmed |
| D-06 | MEDIUM | `Dockerfile:307-310` | `npm install -g "@playwright/mcp@…" "@playwright/cli@…" "playwright@…"` then `playwright install --with-deps chromium` | Versions are pinned, but there is no lockfile or integrity hash, lifecycle scripts are enabled, transitive dependencies float, and Chromium is downloaded without a repo-held hash. | Confirmed |
| D-07 | MEDIUM (optional image) | `sandbox/rea/package.json:5`, `Dockerfile.mcp-rea:66,86-87` | `"rea-agents": "6.8.0"`; `curl -fL … github.com/1013503897/jadx-headless-mcp/releases/download/v0.7.1/…-all.jar` | `rea-agents` is an npm package whose publisher I could not identify. The jar comes from a numeric GitHub account. Both are hash-pinned and run as uid 10001 in the optional REA container. | Confirmed; owners unverified |
| D-08 | LOW | `web/package.json:13`, `web/.husky/pre-commit:3-5` | `"prepare": "cd .. && husky web/.husky"`; the hook runs `npm run generate:presets` (ts-node) and `npm exec -- lint-staged` | A plain `npm ci` or `npm install` in `web/` (as `README.md:609,1115` show) points git hooks at the repo. Every later `git commit` in this checkout, including audit-branch commits, then runs repository code on the host. `.git/config` has no `hooksPath` now. `Dockerfile:22`, `build.sh:135`, `install.sh:397` and `update.sh:263` use `--ignore-scripts`. | Confirmed |
| D-09 | LOW | `Dockerfile:177-185` | `pip install … requests==2.32.3 …` | Version pins without `--require-hashes`, unlike the other Python installs. | Confirmed |
| D-10 | LOW | `Dockerfile:1`; apt/apk lines in every Dockerfile | `# syntax=docker/dockerfile:1` | The BuildKit frontend floats, and distro packages are unpinned (normal practice). All `FROM` lines are digest-pinned. | Confirmed |
| D-11 | LOW | `docker-compose.ghidra.yml:24`, `skills/gsc-sast/SKILL.md:21-23,48-56` | `biniamfd/ghidra-headless-rest:1.2.1@sha256:9715…`; `ghcr.io/poliakarmai/gsc-scanner@sha256:d563…` with `--security-opt seccomp=unconfined --security-opt apparmor=unconfined` | Third-party images from individual accounts, digest-pinned, both optional. The gsc-sast one is skill text asking for weakened container confinement on the host. | Confirmed (gsc-sast: first 60 lines) |
| D-12 | INFO | `go.mod:6` and `go.mod:73` | Require says `norma v0.4.11`; the replace builds `v0.4.14` | The require version is cosmetic. `go.sum` has only the BaaRai entry. Its `/go.mod` hash equals the one recorded for `Autumn-27/norma v0.4.3` in commit `9ef99cfa`, so the fork's `go.mod` file is byte-identical to that upstream release (the file alone, not the code). | Confirmed |
| D-13 | INFO | `skills/api-recon/scripts/package-lock.json` (history) | One historic revision resolved from `registry.npmmirror.com` | Fixed in `bbe95d08`; the current lock uses only `registry.npmjs.org`. | Confirmed |
| D-14 | INFO | `server/update_check.go:18,21-27` | GET `https://api.github.com/repos/BaaRai/ARTEX/releases/latest` | Opt-in via `ARTEX_UPDATE_CHECK`; sends only a generic User-Agent and reads `tag_name`. No self-update code found; the `/artex.new` entries in `.gitignore` are leftovers. | Confirmed (file read in full) |
| D-15 | INFO | `.github/workflows/bot.yml:3-9,33`, `.github/scripts/bot.sh:35` | The workflow runs `bot.sh`, which calls `https://api.deepseek.com/chat/completions`, on issues, comments and PRs | Runs on the fork only if Actions are enabled and `DEEPSEEK_API_KEY` is set. Not a host risk. All Actions are SHA-pinned. | Confirmed (`bot.sh` not read in full) |
| D-16 | INFO | `web/src/components/exploration-graph.tsx:196` | Two literal NUL bytes as separators in a template string | This is why `file` calls it "data". The file is valid UTF-8 with a 176-character longest line; benign. | Confirmed |
| D-17 | INFO | `server/skill_upload_test.go:24,56`; `db/coverage_ledger.go:131`; `db/coverage_ledger_test.go:253`; `server/finding_evidence_verify_test.go:207` | Literal U+202E, U+2028 and U+2029 | All sit inside string or rune literals used as sanitizer inputs. None reorders code. | Confirmed |
| D-18 | INFO | `web/package-lock.json` | Dev-only chain `shadcn@4.24.1` pulls `@dotenvx/dotenvx`, `systeminformation`, `socks`, `undici`, `open`, `cn@0.2.6`, `@modelcontextprotocol/server` | Host-fingerprinting and network-capable packages in the dev tree. `shadcn` is not invoked by any package.json script; the packages are still installed by `npm ci`. `cn` as a shadcn dependency is unusual to me. | Confirmed from lock; unverified against registry |

No text addressing an AI agent, reviewer or auditor was found in the scoped files (see section 4).

### Dependency facts

- **Go:** every module resolves to a well-known host and no name looks like a typosquat. The only replace directive is Norma. No `vendor/`, no `go.work`, no GOPROXY/GONOSUMDB/GOPRIVATE overrides; `build.sh:92` defaults to `sum.golang.org`.
- **go.sum:** 191 lines, 94 modules, all hashes well-formed `h1:`. Every `go.mod` requirement has both entries except the replaced Norma path, which is expected.
- **Second module:** `deploy/helm/test/chartcheck` (k8s libraries) is test-only, has no replace directive, and is used by `deploy/helm/test/check.sh:128` and CI.
- **npm:** three locks, all lockfileVersion 3 (675, 182 and 26 entries). Every `resolved` is `https://registry.npmjs.org/` with a tarball path matching name and version, and every entry has `sha512` integrity.
- **npm sources:** no git, URL, file or alias dependencies, no `link` entries, and no `.npmrc`. Root dependencies match each `package.json`.
- **Install scripts:** only `web/package.json` declares one (`prepare`, D-08). The only `hasInstallScript` entry is `frida@17.23.2` in the REA lock. `Dockerfile.mcp-rea:66` uses `--ignore-scripts` and fetches the native binding by SHA-256 (lines 77-84).
- **Python:**
  - `requirements-bbot.lock`: 60 packages, all `==` pinned with sha256 hashes.
  - `requirements-bbot-meteorjson.lock`: 2 packages, hashed (D-01).
  - `jepa_service/requirements.lock`: 15 entries, hashed, installed with `--require-hashes --only-binary :all:`.
  - No `--index-url`, git or URL lines in any lock.
  - `jepa_service/uv.lock` uses `pypi.org` and `download.pytorch.org/whl/cpu` only.
  - There are no `requirements*.txt` files.
- **Version reality:** many versions are newer than anything I can confirm (for example `next 16.4.6`, `cryptography 50.0.2`, `torch 2.15.0`, Go `1.26.12`). All are unverified.

## 3. External network destinations in scope

| Destination | File:line | Purpose | Integrity |
|---|---|---|---|
| Docker Hub: `node`, `golang`, `debian`, `python`, `eclipse-temurin`, `alpine`, `postgres` | `Dockerfile:16,31,75,166`; `Dockerfile.mcp-rea:20,22`; `egress-guard/Dockerfile:4`; `docker-compose.yml:12` | Base images | sha256 digest |
| Docker Hub: `docker/dockerfile:1` | `Dockerfile:1` | BuildKit frontend | None |
| Docker Hub: `biniamfd/ghidra-headless-rest` | `docker-compose.ghidra.yml:24` | Optional Ghidra | Digest |
| `ghcr.io/baarai/artex`, `-runner`, `-worker`, `-egress-proxy`, `-jepa` | `docker-compose.ghcr.yml:44,119,192,196`; `deploy/helm/artex/values.yaml:26-52` | Prebuilt images | Tag only |
| `ghcr.io/poliakarmai/gsc-scanner` | `skills/gsc-sast/SKILL.md:21` | Optional scanner (skill text) | Digest |
| `github.com/projectdiscovery/{nuclei,httpx,subfinder,katana}`, `ffuf/ffuf`, `hahwul/dalfox` releases | `Dockerfile:124-135`; `Dockerfile.worker:22` | Recon binaries | SHA-256 per architecture in the Dockerfile |
| `github.com/sqlmapproject/sqlmap`, `projectdiscovery/nuclei-templates` | `Dockerfile:136,157` | git clone of a tag | Commit hash asserted |
| `nodejs.org/dist` | `Dockerfile:199` | Node 22.23.4 | SHA-256 |
| `dl.google.com/android/repository` | `Dockerfile.worker:111`; `Dockerfile.mcp-rea:39` | adb platform-tools | SHA-256 |
| `github.com/frida/frida` releases | `Dockerfile.mcp-rea:79` | Frida N-API binding | SHA-256 |
| `github.com/1013503897/jadx-headless-mcp` | `Dockerfile.mcp-rea:86` | jadx MCP jar | SHA-256 |
| `registry.npmjs.org` | Three lockfiles; `Dockerfile:22`; `Dockerfile.mcp-rea:66` | npm ci | sha512 from lock |
| `registry.npmjs.org` | `Dockerfile:307` | Global Playwright packages | Version only |
| Playwright browser CDN (host not named in the repo) | `Dockerfile:309-310` | Chromium | Not verified by the repo |
| `pypi.org` / `files.pythonhosted.org` | `Dockerfile:264-265`; `Dockerfile.worker:82-90`; `Dockerfile.jepa:21` | Hashed installs | sha256 |
| `pypi.org` | `Dockerfile:177` | requests, lxml and others | Version only |
| Unknown hosts chosen by bbot | `Dockerfile:276` | Module dependencies | None |
| `download.pytorch.org/whl/cpu` (and `download-r2.pytorch.org` in `uv.lock`) | `Dockerfile.jepa:22` | torch CPU wheel | sha256 |
| `proxy.golang.org` / `sum.golang.org` (Go defaults) | `Dockerfile:34`; `build.sh:92` | Go modules, including `github.com/BaaRai/Norma` | `go.sum` h1 |
| Debian and Alpine mirrors | All Dockerfiles | apt/apk | Distro signatures, unpinned versions |
| `get.docker.com` | `install.sh:151` | Docker installer on the host | None |
| `raw.githubusercontent.com` (SecLists, OneListForAll, n0kovo, api_wordlist), `gist.githubusercontent.com/jhaddix`, `wordlists-cdn.assetnote.io` | `wordlists/fetch-seclists.sh:51-61,181-215` | Optional wordlists, operator-run | Commit-pinned URLs plus a required SHA-256 per file |
| `api.github.com/repos/BaaRai/ARTEX/releases/latest` | `server/update_check.go:18` | Opt-in update banner | TLS only; tag string only |
| Operator-supplied https URL | `docker-compose.jepa.yml:107-122` | JEPA weights | `--sha256` named in the compose comment; `fetch_weights.py` not read |
| `get.helm.sh`, `github.com/yannh/kubeconform`, `github.com/astral-sh/uv`, `api.deepseek.com` | `.github/workflows/ci.yml:262,266,317`; `.github/scripts/bot.sh:35` | CI only | Not checked |

## 4. Coverage

**Denominator:** 2072 tracked files, from `git ls-files | /usr/bin/grep -v '^security-audit/' | wc -l`. No symlinks or missing files.

**Read in full:**
- `go.mod`, `go.sum`, `deploy/helm/test/chartcheck/go.mod`
- `web/package.json`, `sandbox/rea/package.json`, `skills/api-recon/scripts/package.json`
- `web/.husky/pre-commit`, `jepa_service/pyproject.toml`, `requirements-bbot-meteorjson.lock`
- `Dockerfile`, `Dockerfile.egress-proxy`, `Dockerfile.jepa`, `Dockerfile.mcp-rea`, `Dockerfile.runner`, `Dockerfile.worker`, `egress-guard/Dockerfile`
- `wordlists/fetch-seclists.sh`, `server/update_check.go`, `.gitattributes`

**Parsed programmatically, every entry:** the three `package-lock.json` files, `requirements-bbot.lock`, `jepa_service/requirements.lock`, `deploy/helm/test/chartcheck/go.sum`. `jepa_service/uv.lock` was checked for sources only.

**Partly read:** `install.sh` (130-200), `build.sh` and `update.sh` (grep), `skills/gsc-sast/SKILL.md` (1-60), `.github/workflows/bot.yml` (1-40), `server/datadir_private.go` (1-40), compose and helm files (image lines only).

**Byte-scanned only:** all other files. Go, TypeScript, SQL, skills, `knowledge/data/*.json` and locale JSON were not read as code.

**Binary and opaque sweep:**
- `file --mime` over all 2072 files: 17 are binary images (15 PNG, 1 WebP, 1 ICO). The only other non-text hit is `exploration-graph.tsx` (D-16). `traffic/external_test.go` is labelled PDF by a `file` false positive; its first bytes are `package traffic`.
- Images: all 15 PNGs have correct magic, valid CRCs and 0 bytes after IEND. Only `web/media/dashboard.png` has a text chunk (Adobe XMP). The WebP RIFF size equals the file size. The ICO has 3 BMP entries and 0 trailing bytes. The three SVGs have no `script`, `foreignObject`, `image`, `href`, `on*=` or `data:` content.
- Files over 200 kB (19): `dashboard.png`, six screenshots, `attack.json`, `cwe.json`, seven locale JSON files, `web/package-lock.json`, `CHANGELOG.md`, `server/server.go`. All are of the expected type.
- No archives, executables, jars, wasm, fonts, `.pyc` or key/certificate files are tracked (extension histogram).

**Absence claims and controls** (scanned set: 2055 non-image files as raw bytes):

| Claim | Search | Positive control |
|---|---|---|
| No base64 run of 400+ characters | `[A-Za-z0-9+/=_-]{400,}`; also no run of 160+ outside locks | Same regex at 80 found 675 integrity strings in `web/package-lock.json` |
| No long hex blob | 400+ hex characters, or 100+ `\x..` escapes | Same regex at 64 found 18 digests in `Dockerfile` |
| No large byte or number arrays | 60+ `0x..,` or 100+ decimal elements | None run; treat as weaker |
| No minified or obfuscated JS | Any line over 2000 characters | The same scan flagged `web/public/logo.svg` (64006), `SECURITY.md` and `CHANGELOG.md`; no JS/TS/MJS file |
| No bidi or zero-width characters outside the listed test literals | UTF-8 bytes of U+202A-E, U+2066-9, U+200B-D, U+FEFF, U+2060, U+00AD, U+2028/9, tag block | Found U+202E in `server/skill_upload_test.go` |
| No non-registry `resolved` host | Parse of all lock entries, plus history of each lock | History scan found the old `registry.npmmirror.com` revision |
| No agent-directed text in scoped files | Case-insensitive grep for common injection phrases over Dockerfiles, locks, manifests, compose, shell scripts and `.github` | None; treat as weak. The rest of the tree was not searched. |
| No self-updater | `git grep` for `artex.new`, `releases/latest`, `api.github.com`, `/releases/download`, `selfupdate` in Go, shell and TS | Found `server/update_check.go:18` |
| No `go:generate`, cgo or `linkname` | `git grep '^//go:(generate|embed|linkname)|import "C"|#cgo'` | Found 4 `go:embed` lines (SQL, knowledge JSON, web UI dist) |

## 5. Not determined

1. **meteorjson (D-01).** Whether the two packages exist on PyPI under Trail of Bits, whether the CVE IDs are real, and what the `.pth` file contains. Settled by PyPI metadata and provenance, downloading the three hashed files, reading the `.pth`, and checking the CVE records.
2. **Norma v0.4.14 (D-02).** Its contents. Settled by fetching the module zip, checking its `h1:` against `go.sum:1`, diffing against `Autumn-27/norma`, and auditing it.
3. **Registry authenticity of all versions and hashes** (npm, PyPI, Go, image digests, release SHA-256s, `rea-agents`, `incur`, `cn`). Settled by comparing lock integrity with the registries and the Go checksum database.
4. **`web/package-lock.json` has no `hasInstallScript` field** despite containing `sharp` and native packages. I could not tell whether that is genuine for these versions or stripped. Settled by a registry metadata comparison or regenerating the lock in a sandbox.
5. **`bbot --install-all-deps` and Playwright browser downloads.** What they fetch. Settled by a network-logged build in an isolated builder.
6. **`install.sh` outside lines 130-200.** Whether the Docker install is prompted. Settled by reading the caller.
7. **`fetch_weights.py`, `.github/scripts/bot.sh`, and the content of the knowledge and locale JSON.** Not read in full.
