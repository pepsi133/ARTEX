<!-- Raw report of a read-only audit subagent. Scope 06-web-extension-ml. Audited commit e9d4217e. See ../REPORT.md for the cross-checked conclusions. -->

# Audit report: web UI and peripheral components (HEAD e9d4217e)

## 1. Verdict

No malware found in this scope: no backdoor, phone-home, analytics, obfuscated payload, hidden remote control or hard-coded credential in `web/`, `extension/`, `android/`, `ghidra/`, `jepa/`, `jepa_service/`, `sandbox/rea/`, the two Dockerfiles or the images. There are residual risks, mainly the browser extension's broad capture power, unaudited third-party artifacts pulled into optional containers, and host-side npm lifecycle behaviour.

## 2. Findings

| ID | Sev | File:line | What the code does | Why it matters to the operator | Confidence |
|---|---|---|---|---|---|
| F1 | MEDIUM | `extension/manifest.json:6-7`, `extension/background.js:56,149-153` | `"permissions": ["debugger", "storage", "tabs"]`, `"host_permissions": ["<all_urls>"]`. On "Start" it attaches CDP to the active tab and POSTs every request and response (all request headers including Cookie and Authorization, post data, text bodies up to 256 KiB) to `${serverUrl}/api/traffic/ingest`. | No scope filter: everything the recorded tab loads is captured, including third-party and personal sessions. Destination is operator-configured only (`chrome.storage.local`), with no fixed or fallback host. `http://` is accepted, so captures and the ARTEX JWT can travel in cleartext. The JWT is stored unencrypted in extension storage. Capture is manual, one tab, and stops on detach; there are no content scripts and no cookie or history API use. | Confirmed |
| F2 | MEDIUM (supply chain) | `Dockerfile.mcp-rea:66,86-87`, `sandbox/rea/package.json:5`, `docker-compose.ghidra.yml:24` | `npm ci --omit=dev --ignore-scripts` of `rea-agents@6.8.0` (176 locked packages, including `playwright-core`, `@lydell/node-pty`, `isomorphic-git`, `openpgp`, `frida`). `curl` of `jadx-headless-mcp-0.7.1-all.jar` from a personal GitHub account. Ghidra image `biniamfd/ghidra-headless-rest:1.2.1@sha256:9715…` from a personal Docker Hub account. | All are integrity-pinned (lockfile sha512, SHA-256, image digest), so the content is fixed, but I could not inspect it offline. They run inside optional containers, not on the host; the isolation of the REA container is defined in `sandbox/` Go code, outside my scope. | Confirmed pins; content unaudited |
| F3 | LOW | `web/package.json:15`, `web/.husky/pre-commit:1-5` | `"prepare": "cd .. && husky web/.husky"`; the hook runs `npm run generate:presets`, `git add src/lib/preferences/theme.ts`, `npm exec -- lint-staged`. | A plain `npm install` or `npm ci` in `web/` on the host repoints the repo's git hooks at `web/.husky`. Every later `git commit`, including audit-branch commits, then executes repository code (`ts-node`, `biome`). It is not active now: `.git/config` has no `hooksPath` and `.git/hooks` holds only samples. `Dockerfile:22` and `build.sh:135` use `--ignore-scripts`. | Confirmed |
| F4 | LOW | `web/src/lib/auth.ts:37`, `web/src/lib/api-fetch.ts:6` | `localStorage.setItem(TOKEN_KEY, token)`. The session JWT lives in localStorage; the `artex_token` cookie holds only the marker `1`. | Any script running in the UI origin could read the token. I found no HTML-injection sink (see F9), so exposure depends on a future XSS or a hostile browser extension. | Confirmed |
| F5 | LOW | `web/next.config.mjs:17,35-38`, `web/src/lib/api.ts:228-232` | `allowedDevOrigins: ["*.*.*.*"]`; dev rewrite of `/api/*` to `AUTOPENTEST_API ?? "http://localhost:8787"`; in dev, SSE goes straight to `http(s)://<hostname>:8787`, and the comment says the backend's "CORS is open". | Applies only to `next dev` (`dev.sh:21`), not to the static export in the Docker image. Dev mode accepts HMR and asset requests from any IPv4 origin. The open-CORS claim concerns the Go backend, outside my scope. | Confirmed for config; CORS claim unverified |
| F6 | LOW | `dev.sh:21` versus `Dockerfile:17` | `ENV NEXT_TELEMETRY_DISABLED=1` exists only in the Docker build stage. | A host-side `npm run dev` or `npm run build` would let Next.js send its default anonymous telemetry. This is framework behaviour, not repo code. | Plausible |
| F7 | LOW | `ghidra/client.go:51,105-117,148-151`, `docker-compose.ghidra.yml:26-28` | The client uploads target binaries to `ARTEX_GHIDRA_URL` with an optional bearer; proxy is disabled and cross-origin redirects refused. The sidecar has no authentication, no host port, and sits on an `internal: true` network. | If the operator points `ARTEX_GHIDRA_URL` at an external or `http://` host, binaries and the API key go there. The default is the internal sidecar. | Confirmed |
| F8 | INFO | `jepa_service/src/jepa_service/fetch_weights.py:44-53,173`, `model.py:176`, `serve.py:245-252`, `docker-compose.jepa.yml:40-58,118-137` | Weights are downloaded only by the manual `jepa-fetch` job from an operator-supplied `--url`: https only, redirects re-checked, 512 MiB cap, `hmac.compare_digest` on the SHA-256 before `os.replace`. Loading uses `safetensors.safe_open` only. The service requires a bearer token (16+ characters, constant-time compare) on every route including health. | No built-in weight URL and no pickle path. The service binds `0.0.0.0:8790` inside the container but has no host port; its network is internal with an isolated gateway; root is read-only and capabilities are dropped. | Confirmed |
| F9 | INFO | `web/src/components/markdown.tsx:40-66,81-105,123`, `web/src/lib/http-href.ts:4-17`, `web/src/app/(main)/function/workspace/_state/file-preview.ts:7-8` | Agent and target markdown renders through `react-markdown` + `remark-gfm` with no `rehype-raw`. Images load only for same-origin `/api/` or `/uploads/` paths; other URLs become a plain link filtered to http(s). SVG and HTML workspace files are shown as source. | The only `dangerouslySetInnerHTML` uses are static: `web/src/scripts/theme-boot.tsx:112` (constant boot script) and `web/src/components/ui/chart.tsx:95` (chart CSS from code config). No `iframe`, `srcDoc`, `innerHTML`, `eval` or `new Function`. | Confirmed |
| F10 | INFO | `jepa/sink.go:19-35`, `jepa/canon.go:70-79`, `jepa/engine.go:544-568` | With `ARTEX_JEPA_RECORD` on, the panel appends transitions to a 0600 day file: plaintext target `host`, `task_id`, hashed endpoint keys, and booleans plus an entropy bucket for credentials. The actor is a keyed HMAC whose salt is never stored. | Target hostnames persist on disk under `./data/jepa`; no header values, cookies or bodies are written. What is sent to the sidecar is the same descriptor set. | Confirmed for the parts read |
| F11 | INFO | `web/src/app/(main)/_components/main-content.tsx:34,71` | `const RELEASES_URL = "https://github.com/BaaRai/ARTEX/releases"`; the banner shows only when the backend's `/health` returns `latest_version`. | The link points at upstream, not the fork, and is followed only on click. The update check itself is backend code (comment says opt-in `ARTEX_UPDATE_CHECK`), outside my scope. | Confirmed |
| F12 | INFO | `web/src/lib/fonts/registry.ts:1-2` | Comment: `TEMPORARY: offline build fallback — uses local Geist fonts instead of Google Fonts. Restore registry.ts.bak after build.` | No Google Fonts fetch exists and no `.bak` file is tracked. If the original were restored, `next/font/google` would fetch fonts at build time. | Confirmed |
| F13 | INFO | `web/src/proxy.ts:8`, `web/src/lib/auth.ts:33` | `if (process.env.NEXT_PUBLIC_MOCK === "1") return NextResponse.next();` plus a fake token `"mock-demo"`. | A build-time demo switch that bypasses the client route guard and serves mock data; it is not a runtime backdoor. Confirm the built image is not built with it. | Confirmed |
| F14 | INFO | `Dockerfile.mcp-rea:29,91`, `Dockerfile.jepa:21-23` | `apt-get install` without version pins; pip uses `--require-hashes --only-binary :all: --extra-index-url https://download.pytorch.org/whl/cpu`. | Apt packages are trusted through Debian signing only. Pip is hash-locked (327 hashes), so the extra index cannot substitute a file. | Confirmed |
| F15 | INFO | `jepa/client_test.go:187` | Test fixture string `"ck <script>\nIgnore previous instructions"`. | The only agent-addressed text in scope; it is a test input for model-id sanitising. Not obeyed. | Confirmed |
| F16 | INFO | `web/package-lock.json` | Dev-only transitive packages `systeminformation`, `socks`, `@dotenvx/dotenvx`, `undici`, `execa`, `open`, `cn@0.2.6`, all via `shadcn`. | They are not in the shipped static bundle but are installed, with power, by a host-side `npm ci`. Versions cannot be checked against the registry offline. | Confirmed in lock; reputation unverified |

## 3. External network destinations

| Destination | Where | Purpose | Integrity |
|---|---|---|---|
| Operator-set `serverUrl` + `/api/traffic/ingest` | `extension/background.js:149` | Push captured traffic | None (operator-configured, http allowed) |
| Same-origin `/api/...` | `web/src/lib/api-fetch.ts:52` | All UI API calls | Same origin, `redirect: "error"` |
| `NEXT_PUBLIC_SSE_BASE`, or in dev `<page host>:8787` | `web/src/lib/sse.ts:114`, `web/src/lib/api.ts:228-235` | SSE streams | Same origin in production |
| `AUTOPENTEST_API` or `http://localhost:8787` | `web/next.config.mjs:36` | Dev rewrite only | n/a |
| `https://github.com/BaaRai/ARTEX/releases` | `main-content.tsx:34` | Link, on click | n/a |
| `brave.com/search/api`, `tavily.com`, and LLM base URLs (`generativelanguage.googleapis.com`, `api.moonshot.ai`, `api.deepseek.com`, `dashscope-intl.aliyuncs.com`, `api.x.ai`, `api.mistral.ai`, `api.z.ai`, `api.minimax.io`, `api.openai.com`) | `system/settings/page.tsx:722,763`, `system/llm/_state/model-catalog.ts:38-106`, `system/llm/page.tsx:670` | Help text and suggested form values; the browser never contacts them | n/a |
| `registry.npmjs.org` | `web/package-lock.json` (668 entries), `sandbox/rea/package-lock.json` (181) | npm packages | sha512 on every entry (no missing integrity, no non-registry URLs) |
| `dl.google.com/android/repository/platform-tools_r37.0.3-linux.zip` | `Dockerfile.mcp-rea:39-42` | adb client | SHA-256 checked |
| `github.com/frida/frida/releases/download/17.23.2/...` | `Dockerfile.mcp-rea:79-82` | frida N-API binding | SHA-256 per architecture |
| `github.com/1013503897/jadx-headless-mcp/releases/download/v0.7.1/...jar` | `Dockerfile.mcp-rea:86-87` | jadx MCP jar | SHA-256 checked |
| Base images `golang:1.26.12-bookworm`, `eclipse-temurin:21-jdk-jammy`, `node:24.22.1-bookworm-slim`, `python:3.12-slim-bookworm` | `Dockerfile.mcp-rea:3,21,23`, `Dockerfile.jepa:15` | Build bases | Digest-pinned |
| Debian apt mirrors | `Dockerfile.mcp-rea:29,91` | `ca-certificates python3 curl procps` | Apt signing only, versions unpinned |
| `files.pythonhosted.org`, `pypi.org`, `download.pytorch.org`, `download-r2.pytorch.org` | `jepa_service/uv.lock`, `Dockerfile.jepa:21-23` | Python wheels | `--require-hashes` |
| `biniamfd/ghidra-headless-rest:1.2.1` (Docker Hub) | `docker-compose.ghidra.yml:24` | Ghidra sidecar | Digest-pinned |
| `ghcr.io/baarai/artex-jepa:<tag>` | `docker-compose.jepa.yml:11-12` (comment, opt-in via `ARTEX_JEPA_IMAGE`) | Prebuilt sidecar | Tag only if the operator opts in |
| Operator `--url` | `fetch_weights.py:149` | Checkpoint download, manual job | https only, SHA-256 required |
| `ARTEX_GHIDRA_URL`, `ARTEX_JEPA_URL` | `ghidra/client.go:51`, `jepa/config.go:48` | Sidecar clients | Bearer token, no proxy, no cross-origin redirect |

- **Test-only loopback:** the `web/scripts/*-browser.py` Playwright scripts use `127.0.0.1:18xxx`.
- **Remaining URL literals:** everything else in `web/` is mock data, tests or placeholders (`acme.com`, `*.example`).

## 4. Coverage

**Denominator:** 463 tracked files, counted with `git ls-files -- <dir> | wc -l`: web 395, extension 4, android 3, ghidra 3, jepa 22, jepa_service 19, sandbox/rea 2, screenshots 13, plus the two Dockerfiles. I also read `docker-compose.jepa.yml` and `docker-compose.ghidra.yml`.

**Read in full:**
- `extension/`: all 4 files.
- Dockerfiles: `Dockerfile.mcp-rea`, `Dockerfile.jepa`.
- `sandbox/rea/package.json`.
- `jepa_service/`: `fetch_weights.py`, `serve.py`, `model.py`, `pyproject.toml`, `tests/test_no_pickle.py`, `tests/conftest.py`.
- `ghidra/client.go`, `jepa/sink.go`, `jepa/archive_unix.go`.
- `web/` config: `package.json`, `next.config.mjs`, `.husky/pre-commit`, `biome.json`, `components.json`, both tsconfigs, `postcss.config.mjs`.
- `web/src/`: `proxy.ts`, `app/layout.tsx`, `lib/api-fetch.ts`, `lib/auth.ts`, `lib/cookie.client.ts`, `lib/local-storage.client.ts`, `lib/http-href.ts`, `components/markdown.tsx`, `scripts/theme-boot.tsx`, `i18n/index.ts`, `app/(main)/function/workspace/_state/file-preview.ts`.
- `web/scripts/`: `alias-loader.mjs`, `register-alias.mjs`.

**Read in part:**
- `jepa/client.go`, `jepa/config.go`, `jepa/canon.go`, `jepa/engine.go`.
- `web/src/lib/api.ts`, `sse.ts`, `tamper-hooks.ts`.
- `main-content.tsx`, `chart.tsx`, `generate-theme-presets.ts`, `fonts/registry.ts`.
- Several page components at their `href` and `img` sites.

**Searched only:**
- The other roughly 350 `web/src` files, `train.py`, `features.py`, `android/*.go`, and the remaining jepa Go files (import lists plus API grep).
- All tests and `web/scripts/*.py`.
- Both lockfiles and the 7 locale files, parsed as JSON.

**Not opened as text:** image binaries. 12 screenshots, `web/media/dashboard.png`, `web/public/logo.png`, `logo.webp` and `favicon.ico` were checked with `file` and a chunk walk. All are real images with 0 trailing bytes; `dashboard.png` has one XMP `iTXt` metadata chunk. The 3 SVGs contain only `path`, `g`, `rect`, `text` and filter elements: no script, event handlers or hrefs.

**Absence claims:**

| Claim | Search | Positive control |
|---|---|---|
| No analytics or tracking | `rg --no-ignore --hidden -a` over `web` and `extension` for `google-analytics`, `gtag(`, `sentry`, `posthog`, `plausible`, `umami`, `hotjar`, `@vercel`, `mixpanel`, `segment.`, `sendBeacon`, `telemetry` and similar; plus a package-name scan of both lockfiles | The same search hit `ScopeSentry` strings and `sendBeacon` in `web/scripts/auth.test.mjs:378`; the lock scan hit `text-segmentation` |
| No fetch to a fixed external URL | Pattern `\bfetch\(`, `XMLHttpRequest`, `new EventSource`, `new WebSocket`, `axios` over `web/src` | Found the two real sites, `sse.ts:114` and `api-fetch.ts:52` |
| No HTML sinks beyond two static ones | `dangerouslySetInnerHTML`, `innerHTML`, `srcDoc`, `<iframe`, `rehype-raw`, `eval(`, `new Function(`, `document.write` | Found `chart.tsx:95` and `theme-boot.tsx:112` |
| No service worker in `web/`; no exec or child process in shipped UI | `serviceWorker`, `importScripts`, `child_process`, `spawn(`, `atob(` | Found `generate-theme-presets.ts:19` (build script) and `atob` at `auth.ts:59` and `tamper-hooks.ts:219` (JWT display and base64 trace decode) |
| No pickle or `torch.load` | `/usr/bin/grep -rnE` for `pickle`, `torch.load`, `np.load`, `marshal`, `subprocess`, `eval(`, `exec(` over `jepa_service/` | Found `pickle` in `tests/test_checkpoint.py:6` and in comments |
| No exec or raw network in `android/`, `ghidra/`, `jepa/` Go beyond the two HTTP clients | grep for `os/exec`, `net.Dial`, `net.Listen`, `http.`, `syscall`, `unsafe`, `InsecureSkipVerify`; plus import lists | Found `net/http` in both clients and `syscall` in `archive_unix.go:9`; `android/` imports only parsing and zip packages |
| No hidden Unicode, long lines, base64 blobs or `_0x`-style obfuscation | Byte-reading Python one-liner over the 450 non-screenshot files (lockfiles, locales and SVGs exempt from the long-line test only) | It reported `scanned 450` with no hits; this check had no positive control |
| Locale files carry no injected URL, script or handler | JSON parse of all 7 files (2989 string values each), comparing URL, `<script`, `javascript:`, `on*=` and `data:` matches in each value with its English key | URLs present are `brave.com/search/api`, `tavily.com`, `http://host:port`, differing from keys only by punctuation; tags are only `<b>`, `<code>`, `<id>`, rendered by split-and-map at `system/settings/page.tsx:38` and `system/llm/page.tsx:63` |
| No install scripts in the web lock; one in the rea lock | Lock parse for `hasInstallScript` | Found `frida@17.23.2` in the rea lock, neutralised by `--ignore-scripts` |

Plain `rg` in this shell is wrapped and failed once, so the security-relevant searches were run with `rg --no-ignore --hidden -a` or `/usr/bin/grep`.

## 5. Could not determine

- **Content of pinned third-party artifacts** (`rea-agents@6.8.0` and its 176 packages, the jadx-headless-mcp jar, the `biniamfd/ghidra-headless-rest` image, the 633 web npm packages, PyTorch wheels). Settled by fetching each by its pinned hash in an isolated environment and scanning or diffing against the publisher's source, and by checking registry advisories for the exact versions.
- **Whether the web lock's versions are genuine registry releases** (for example `next ^16.4.6`, `cn@0.2.6`). Settled by comparing lock integrity values with the registry online.
- **How the REA MCP container is launched** (mounts, network, capabilities) and whether the backend's CORS is really open on `:8787`. Both are in `sandbox/` and `server/` Go code, outside this scope.
- **Backend handling of `/api/traffic/ingest`, the update check behind `latest_version`, and who reads `./data/jepa`.** Outside this scope.
- **Whether this fork differs from upstream in these directories.** I did not compare against the `upstream` remote (no network, and no comparison against a local upstream ref was run). Settled by `git diff upstream/main -- web extension jepa jepa_service ghidra android sandbox/rea` after a fetch.
- **`jepa_service/train.py` and `features.py`** were grepped, not read line by line. The grep shows only `O_NOFOLLOW` reads of the archive and an atomic safetensors write, and the job runs with `network_mode: none`. A full read would settle it.
