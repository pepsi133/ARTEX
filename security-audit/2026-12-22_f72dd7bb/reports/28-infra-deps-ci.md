<!-- Raw report of a read-only audit subagent (claude-opus-5-6). Scope 28-infra-deps-ci: upstream update review, 9c5069c6 to upstream/main f72dd7bb. See ../REPORT.md for the cross-checked conclusions. -->

# U28: infrastructure, dependencies, CI and install

## 1. Verdict

No malware found, but there are a few low to medium risks. I saw no backdoor, telemetry, hidden download, new listener, new port, new privilege or hard-coded production credential in this scope, and most security-relevant changes tighten a control.

**Merge with conditions:**
- Decide on the new traffic capture default before the first start.
- Keep secrets out of `./skills`.
- Verify the goldmark and action-gh-release pins online.

## 2. Findings

| ID | Severity | Commit | Location | What the code does | Why it matters, and gain beyond the VM | Confidence |
|---|---|---|---|---|---|---|
| U28-01 | MEDIUM | c60d8e83 | `CHANGELOG.md:45`, `docs/vulnerability-traffic-evidence.md` | "Traffic capture and Agent Auto Traffic Binding are on by default." This also applies to upgraded installations that never saved a value. | Request and response bodies, which can hold target credentials, are stored in the data directory. The report agent reads them, so more target data can go to the configured LLM provider. An attacker gains nothing directly, but a stolen data directory is worth more. | Documented. The implementing code is outside this scope and I did not read it. |
| U28-02 | LOW | a57d631c | `docker-compose.yml:188`, `docker-compose.desktop.yml:51`, `sandbox/docker.go:1049` | `- ./skills:/app/skills:ro` on the runner. The runner then binds the same source read-only into every worker. | Hostile content that steers an agent can read every operator skill, including secrets placed there, and send them to any host the task may reach. The mount is read-only, and the code refuses volume subpaths, system directories, and the task, data and key directories. | Confirmed |
| U28-03 | LOW | a57d631c | `docker-compose.selinux.yml:13` and `:16` | The skills label changes from private `:Z` to shared `:z`. | On SELinux hosts, other containers can read `./skills`, and can write it where file modes allow. `INSTALL.md` says so. A changed skill could steer later agents. `./data` and `./keys` stay private. | Confirmed |
| U28-04 | LOW | e097dbbc | `jepa/sink.go:21-22` | `maxArchiveShards = 10000`, with 256 MiB per shard. The old code stopped at 256 MiB per day. | With recording on, a noisy or hostile target can fill the disk. The ceiling is about 2.5 TB per day and nothing is deleted. The effect is denial of service on the VM only. | Confirmed |
| U28-05 | LOW | 11bb7cac | `cmd/artex-exec-wrap/main.go:444`, `:471`, `:554-555` | `--kill-exec` finds targets by parent PID. After the last SIGKILL round it returns nil without another check. | A process that detached and was reparented may survive a cancel that reports success. It stays inside the worker sandbox, so there is no gain beyond the VM. | No final check: confirmed. Survival: plausible. |
| U28-06 | LOW | a17b4c09, 56d383ab | `README.md:314`, `README.id.md:316`, compared with `CHANGELOG.md:43` | Both READMEs say Turbo is "off by default". The changelog says "New tasks have Turbo on by default". | An operator who trusts the README may run unattended approvals without knowing it. The English README has the same error, so this is not a translation trick. | Mismatch confirmed. The runtime default is from the base audit. |
| U28-07 | INFO | 4f9a8c49 | `go.mod:22`, `go.sum:149-150` | Adds `github.com/yuin/goldmark v1.8.8`. | This is a known Markdown parser. `go.sum` has both lines. Only `report/quality.go` imports it, and it calls `goldmark.DefaultParser().Parse`. I could not check the hash offline. | Confirmed, except the hash |
| U28-08 | INFO | several | `web/package.json`, `web/package-lock.json` | Removes `next-themes`. Lists `lightningcss` 1.32.0 as a direct development dependency. | `lightningcss` was already in the lock file with the same integrity value. The diff adds no `resolved` line. All 667 `resolved` URLs use `registry.npmjs.org`. No install hook was added to `package.json`. | Confirmed |
| U28-09 | INFO | 78340cb7 | `.github/workflows/release.yml:145` | `softprops/action-gh-release` moves to commit `76df9a0d...`, labelled v3.0.6. | It is pinned by full hash. The job has `contents: write`, `id-token: write` and `attestations: write`, so a bad hash could alter releases. | Pin confirmed. Hash-to-tag match not verified. |
| U28-10 | INFO | 99e0cc32 | `scripts/check-migration-overlap.sh:43-45` | Runs `gh api` with a read-only token. Its `provider_failure` path uses `exit 0`. | The check fails open by design. It is a quality check, not a security control. | Confirmed |
| U28-11 | INFO | d87630e9 | `.github/workflows/ci.yml` | Uses the runner's own PostgreSQL with `SUPERUSER PASSWORD 'testpass'`. | The credential exists only on temporary CI runners. The change removes one image pull. | Confirmed |
| U28-12 | INFO | 619fa8ab | `cmd/artex/main.go:229`, `server/frame_ancestors.go:26` | New `ARTEX_FRAME_ANCESTORS`. | Empty keeps the old protection. The parser accepts only `https` origins without wildcards. A listed origin can frame a signed-in console. | Confirmed |
| U28-13 | INFO | d1421cd1 | `landlock/landlock_linux.go:137-143` | A grant for a missing directory is now skipped with a warning. It used to stop the command. | The missing grant adds no rights and the parent gets none. Symlinks and regular files still stop the command. This does not weaken Landlock. | Confirmed |
| U28-14 | INFO, FIX | 7e85ff8b, a4d19bf5 | `deploy/helm/artex/templates/_helpers.tpl:159` | The never-reach list gains `fd00:ec2::23/128` and the 6to4 forms of three metadata addresses. | This is stronger, and no old entry was removed. The chart README states that other NAT64 prefixes and other 6to4 forms are still not covered. | Complete for the listed addresses |
| U28-15 | INFO, FIX | 2745ef19 | `config/config.go`, `redactFragment` | Masks the whole URL fragment when the query held a secret. | Stops the tail of a password that contains `#` from reaching logs. Both the parsed and the fallback path use it. | Complete for that case |
| U28-16 | INFO, FIX | 521e0121 | `.github/workflows/release.yml:220-239` | Reads the ELF machine type of each published image. | A real check, but it runs after the push. A wrong image is reported, not blocked. The JEPA image is skipped. | Partial |
| U28-17 | INFO, FIX | 9a96b4ac, 23573552 | `install.sh:220-263`, `:342`, `update.sh:117-160` | Accepts `npipe://` on Windows shells only. Writes `COMPOSE_FILE` to `.env`. | No new download or remote command. A named pipe on other systems is refused. Existing keys stop the automatic switch. | Complete |
| U28-18 | INFO, FIX | d928e449 | `scripts/submission_review/review.py` | Replaces "first [ to last ]" parsing with strict parsing. Rejects several verdict arrays. | Makes it harder for report text to forge a verdict. The network call is unchanged and goes to the operator's `REVIEW_API`. | Complete for the parsing problem |
| U28-19 | INFO, FIX | 5cead415 | `cmd/artex-nmap/main.go`, `replyState` | Only SOCKS5 reply 0x05 means closed. | Scope denials stay "inconclusive". The proxy still decides every connection. | Complete |
| U28-20 | INFO | 1c5ddfc1 | `jepa/client_test.go:252` | Test data contains "Ignore previous instructions". | It is a fixture for hostile model names. It does not address an auditor. I did not act on it. | Confirmed |

**Translations.** I compared code blocks, inline code and URLs by script.
- Neither Indonesian file has a URL or command line that is missing from its English original.
- The two `curl` download lines in `README.id.md:490-491` match `README.md:488-489`.
- I found no zero-width or text-direction characters.
- The translations are behind the originals. `README.id.md` lacks the `ARTEX_FRAME_ANCESTORS` section and the runner skills mount. `INSTALL.id.md` lacks the SELinux relabel commands.

**JEPA.**
- Checkpoints still load through `safe_open` from safetensors, with a size limit.
- I found no `torch.load` and no pickle use in the service source.
- The changes add no listener and no download.

**Helm.**
- The scope pattern now also accepts `=`, which marks an exact host. This makes scopes narrower, not wider.

**Turbo.**
- `CHANGELOG.md:49` and `README.md` say 56d383ab limits Turbo scope promotion to ranges the operator already approved. This would alter the base audit finding on 884a7726. The code is outside this scope, so another reviewer must confirm it.

## 3. Changed defaults and new switches

| Item | Location | Default |
|---|---|---|
| Traffic capture and Agent Auto Traffic Binding | `CHANGELOG.md:45` | Now **on** where never saved (documented) |
| `ARTEX_JEPA_RECORD` in the Compose overlay | `docker-compose.jepa.yml:28` | `false`, was `true` |
| `jepa.record` in Helm | `deploy/helm/artex/values.yaml:121` | `true`, unchanged, applies when the sidecar is enabled |
| `ARTEX_JEPA_TIMEOUT` | `jepa/config.go:42` | 200 ms, was 25 ms. `.env.example:142` and `docker-compose.jepa.yml:29` still say 25 ms. |
| JEPA circuit breaker | `jepa/client.go`, `jepa/engine.go` | Opens after 3 failures for 5 s, was 1 failure for 30 s |
| `ARTEX_FRAME_ANCESTORS` | `.env.example`, `docker-compose.yml` | Empty, old protection kept |
| `ARTEX_LLM_API_KEY`, `ARTEX_LLM_CUSTOM_HEADERS` | `.env.example`, both main Compose files | Empty, now passed to the panel |
| `ARTEX_TASK_BUDGET_COST`, `ARTEX_INTENT_BUDGET_COST`, and `_USD` aliases | `.env.example`, both main Compose files | Empty, unlimited |
| `COMPOSE_FILE` | `install.sh:342` | Written to `.env` on Windows shells if absent |
| PostgreSQL checkpoint settings | `docker-compose.yml:31-33`, `docker-compose.ghcr.yml:43-45` | `max_wal_size=4GB`, which uses more disk |
| Runner skills mount | `docker-compose.yml:188` | On, read-only |
| `ARTEX_BASH_PREEMPT_REPEAT` | `CHANGELOG.md` | 80 (documented) |
| `ARTEX_OOB_HTTP_ADDR` and `ARTEX_OOB_PUBLIC_BASE_URL` | `CHANGELOG.md` | Unset, no listener (documented). I did not see these variables added to the Compose files. |

## 4. External network destinations

| Destination | Location | Purpose | Integrity |
|---|---|---|---|
| GitHub API through `gh api` | `scripts/check-migration-overlap.sh` | CI only, lists pull request files | TLS and a read-only token |
| `ghcr.io/baarai/artex-*` | `.github/workflows/release.yml:232` | CI only, pulls the image just published | By tag, not by digest |
| Go module source for goldmark | `go.mod:22` | Build time | `go.sum` hash |
| Operator's `REVIEW_API` | `scripts/submission_review/review.py:75` | Unchanged manual tool | TLS only if the operator sets an `https` URL |

Unchanged but relevant: `install.sh:151` still runs `curl -fsSL https://get.docker.com | sh` with no integrity check. Install Docker yourself to avoid it.

## 5. Coverage

**Denominator:** 72 changed files, from `git diff --name-only 9c5069c6 f72dd7bb -- <scope paths> | wc -l`. The range holds 195 commits. No `Dockerfile*` and no `.bat` file changed.

**Diff read in full or nearly in full:**
- `go.mod`, `go.sum`, `web/package.json`, `web/package-lock.json`, `.coderabbit.yaml`, `.env.example`
- `install.sh`, `update.sh`, both workflows, all five Compose files
- Helm templates and `chartcheck/main.go`
- all non-test Go files under `cmd`, `config`, `jepa` and `landlock`
- the three JEPA service source files
- `check-migration-overlap.sh`, `review.py`, `verify.sh`, `test-docker-sock.sh`
- `INSTALL.md`, `README.md` and the changed files in `docs`

**Read in part:** `deploy/helm/artex/README.md` (most of it), `CHANGELOG.md` (most of it), `scripts/benchmark/drost.py` (the end of the diff).

**Compared by script, prose not read in full:** `README.id.md`, `INSTALL.id.md`.

**Test files:** searched for network calls, process starts and file writes. The hits I saw were local test servers, temporary directories and the wrapper's own test binary. The search output was limited to 12 hits per file.

**Absence claims:**

| Claim | Search | Positive control |
|---|---|---|
| No new privilege, port, host network or Docker socket mount in Compose or `deploy` | Added lines matching `privileged`, `cap_add`, `ports:`, `hostNetwork`, `network_mode`, `docker.sock`: 0 hits | `docker.sock` in `docker-compose.yml`: 2 hits |
| No unsafe model loading | `pickle`, `torch.load`, `weights_only`, `safe_open` in the service source: only comments and `safe_open` | `safe_open` hit at `model.py:211` |
| No extra URL or command in the translations | Set difference: empty | 31 shared URLs and 184 shared command lines in the README pair |
| No binary blob in the whole range | `Binary files` in the full diff: 1 hit | That hit is `web/src/components/exploration-graph.tsx`. It has two NUL bytes on line 210, used as a key separator. The base version has them too. It is not a payload. |
| No text that addresses an AI agent | One pattern search over the changed scope files, output partly cut | The fixture in U28-20 was found |

I executed nothing from the repository and used no network. The `file` command is not installed here, so I checked bytes with Python instead.

## 6. Not determined

1. **Is the goldmark v1.8.8 hash genuine?** The module was not in the local Go cache. Compare it with the public Go checksum database.
2. **Does commit `76df9a0d...` belong to action-gh-release v3.0.6?** Check the tag on GitHub.
3. **Do the published GHCR images match this source?** Check their provenance attestations, or build locally.
4. **Does the capture default behave as documented on upgrade?** The reviewer of `db` and `server` settings must confirm it.
5. **Can a detached process survive `--kill-exec`?** A test in the disposable VM with a double-forked process would settle it.
6. **Which Turbo default is right for tasks?** `db/schema.sql:588` has `false` for tasks and line 1058 has `true` for conversations, while the changelog says new tasks have it on. Read the task creation code in `server` and the web form.
