<!-- Raw report of a read-only audit subagent. Scope 12-upstream-infra-deps: upstream update review, e9d4217e to upstream/main 9c5069c6. See ../REPORT.md for the cross-checked conclusions. -->

# Update audit: HEAD e9d4217e to upstream/main 9c5069c6 (infrastructure, dependency, telemetry and LLM-plumbing scope)

## Verdict: safe to merge, with conditions

I found nothing malicious or deceptive in this scope, and no baseline property is weakened by default. The update adds one new outbound path (OTLP trace export) that is off unless an endpoint variable is set, plus 16 new Go modules (5 direct, 11 indirect) that support it.

Conditions:
1. Before starting the panel, confirm no `OTEL_EXPORTER_OTLP_*ENDPOINT` variable is set in the shell or `.env` (see F1).
2. Have the `go.sum` hashes checked against the Go checksum database on a networked machine; I could not do that offline.
3. Update runner, worker and egress-proxy images together and merge the Compose file, as the CHANGELOG entry says, and consider `ARTEX_LANDLOCK=required` (see F5).
4. The Go changes under `cmd/`, `server/`, `sandbox/`, `agent/`, `guard/` and `intercept/` that these files depend on are outside this scope and must be cleared by their own review.

## Findings

Line numbers are approximate; they are counted from the hunks and file dumps I read.

| ID | Severity | Commit | File:line (upstream/main) | What changed | Effect on operator host |
|---|---|---|---|---|---|
| F1 | Low | b6d2c1b2 | `telemetry/telemetry.go:83-89`, `docker-compose.yml:104-114`, `docker-compose.ghcr.yml:105-115` | New OTLP/HTTP trace exporter, switched on by ambient standard variables: `return strings.TrimSpace(os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")) != "" \|\| ...TRACES_ENDPOINT")) != ""`. Compose passes `OTEL_EXPORTER_OTLP_ENDPOINT: ${OTEL_EXPORTER_OTLP_ENDPOINT:-}`. | Off by default; no hard-coded endpoint. Compose interpolates from the invoking shell as well as `.env`, so an OTEL variable already exported there turns export on with no ARTEX-specific switch. `OTEL_SDK_DISABLED=true` forces it off. |
| F2 | Low | b6d2c1b2 | `llmrec/otel.go:29-53, 85-120`, `telemetry/genai.go:51-64` | Span attributes when export is on: operation, provider, model, session id, worker name, task id, LLM profile name, token counts, finish reason, error type. Reply text only with `OTEL_INSTRUMENTATION_GENAI_CAPTURE_CONTENT=SPAN_ONLY` or `SPAN_AND_EVENT`; reasoning also needs `ARTEX_OTEL_CAPTURE_REASONING=true`. | Prompts, API keys and error bodies are not exported: the status carries `errorType(err)`, never `err.Error()`. With content capture on, model replies go to the collector, and I would expect those to contain target hosts and findings. Values are capped at 16384 characters. The resource uses only `resource.WithFromEnv()`, so no hostname or process arguments are added. |
| F3 | Info | b6d2c1b2 | `server/env_scrub.go:30` (outside scope, read for context) | `"OTEL_EXPORTER_OTLP_HEADERS", "OTEL_EXPORTER_OTLP_TRACES_HEADERS"` added to the startup secret scrub. | The collector credential is not inherited by agent child processes. The endpoint variables are not scrubbed, so a URL with embedded credentials would remain visible to children. |
| F4 | Info | b6d2c1b2, 1295d94c | `go.mod:22-48, 85` | 5 direct and 11 indirect modules added; `logrus` became direct; `golang.org/x/exp` bumped. Norma replace unchanged. | Larger supply-chain surface: gRPC, grpc-gateway and genproto are now in the module graph, although only the HTTP exporter is imported. |
| F5 | Info (fix, with caveat) | ee276d07 | `docker-compose.yml:193-197`, `docker-compose.sandbox.yml:72-76`, `docker-compose.ghcr.yml:179-183`, `deploy/helm/artex/templates/runner.yaml:173-174`, `values.yaml:146-153`, `templates/admission.yaml:83-100` | Runner now receives `ARTEX_LANDLOCK: ${ARTEX_LANDLOCK:-enforce}`. Admission policy allows a worker annotation `artex.landlock` restricted to `['enforce', 'required', 'off']`. | Hardening: filesystem confinement for worker commands. The default `enforce` runs commands unconfined, with a stderr warning, when the kernel or runtime cannot apply it; `required` fails closed. `docs/LANDLOCK.md` now states that panes in an interactive tmux session inherit the server's policy and that approving or revoking a path does not change a running server. |
| F6 | Info (fix) | b2c5a4c6 | `Dockerfile.runner:13-41`, `Dockerfile.egress-proxy:11-40` | Build fails on empty or unsupported `TARGETARCH`, and checks the binary with `go version -m` and the ELF machine field. | No new download, no FROM or USER change; egress-proxy still `USER 10001:10001`. |
| F7 | Info | ab220e0d | `Dockerfile.worker:37`, `internal/clihelp/clihelp.go:1-36` | `COPY internal/clihelp/ ./internal/clihelp/`; new package returns Indonesian CLI text when `ARTEX_CLI_LOCALE` selects `id`. | Reads one environment variable only. The diff also confirms the panel default `127.0.0.1:8787` in `cmd/artex/main.go:115` is unchanged. |
| F8 | Low | a3fe2e3b | `llmpool/pool.go:151-201, 277-345`, `llmpolicy/compat.go`, `llmpolicy/quota.go` | Pool retries once on the same profile with `compatReq.Thinking = "between_tools"` when the provider error text instructs it. A 400 whose text matches quota markers now fails over: `return isContentPolicyRefusal(err) \|\| llmpolicy.IsQuotaExhaustedMessage(err.Error())`. Status parsing is a broader regex. | No new destination: failover goes only to LLM profiles the operator configured. Decisions rest on provider-controlled error text, so a hostile gateway could steer failover or open a breaker; the worst case is cost or availability. |
| F9 | Info | a3fe2e3b | commit message | The message describes only concurrent compaction batches, but the commit adds 277 + 58 lines of new `llmpolicy` code and changes pool failover. | Under-described, not deceptive: the code does what its comments say. |
| F10 | Low | 7aad9af7 | `scripts/benchmark/run_bench.py:141-168, 182-188` | With a non-loopback `--target-host`, the benchmark target container is now published on that address too: `specs.append(f"{host_part}:{port}:{container_port}")`. `0.0.0.0`, `::`, multicast and hostnames are refused. | Opt-in script and opt-in argument (default `127.0.0.1`). If used with a LAN address, a deliberately vulnerable container listens there. |
| F11 | Info | 2f6c12c3, 25415052, 9d6e7c3d, 01f45e6d | `.github/scripts/bot.sh:119-219, 263`, `.github/workflows/ci.yml:9-12, 86, 148-204`, `scripts/test-bot-mention.sh` | Bot answers only unquoted mentions; Go tests are sharded; the new aggregate `go` job has `permissions: {}`. Postgres service image is now `public.ecr.aws/docker/library/postgres:16-alpine`. | CI only. Every `uses:` is still SHA-pinned and the trigger is still `pull_request`. The service image is tag-pinned, not digest-pinned, as it was before; only the registry changed. The test script uses `eval "$(sed -n ...)"` on text from `bot.sh`, in the repository's own CI. |
| F12 | Info | 9c5069c6 | `docker-compose.jepa.yml:90`, `jepa_service/src/jepa_service/train.py:278-388, 440-512` | `--eval-only CHECKPOINT` prints diagnostics and writes nothing; the entrypoint skips `chmod 0640` in that mode. | No network, no new imports. I did not read `load_checkpoint`, which is unchanged; the CHANGELOG says safetensors only. |
| F13 | Info | 4fcdb1d4 | `jepa/engine.go:376-390` | Hold is rechecked under the lock after scoring. | Race fix only. |
| F14 | Info (docs) | e08bdb61 | `README.md:264-271` | Documents opt-in `-shared-browser-headed` / `ARTEX_BROWSER_HEADED=true`, which needs "an X socket mount, or an Xvfb + VNC/noVNC sidecar". | Off by default. Mounting the host X socket into the panel container would give it access to the desktop session; prefer the Xvfb sidecar. The implementing code is outside this scope. |

No text addressed to AI agents, reviewers or auditors was found in the added lines of this scope.

## New or changed external destinations

| Destination | Default | Pin / integrity |
|---|---|---|
| OTLP/HTTP collector, operator-supplied URL (`OTEL_EXPORTER_OTLP_ENDPOINT` or `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT`) | Off | None hard-coded; the example value is `http://otel-collector:4318`. |
| `public.ecr.aws/docker/library/postgres:16-alpine` | CI runners only | Tag, no digest (was `postgres:16-alpine`). |

No other new URLs: the remaining URLs in added lines are loopback, `172.17.0.1`, `.example` test fixtures and a documentation example.

## Dependencies (go.mod, go.sum)

**Norma replace: unchanged.** Both sides read `replace github.com/Autumn-27/norma => github.com/BaaRai/Norma v0.4.14` with the requirement at `v0.4.11`, and the `go.sum` lines for `BaaRai/Norma v0.4.14` are not in the diff. The Go directive stays `1.26.11`.

Added direct requirements:
- `go.opentelemetry.io/otel v1.48.0`
- `go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp v1.48.0`
- `go.opentelemetry.io/otel/sdk v1.48.0`
- `go.opentelemetry.io/otel/trace v1.48.0`
- `go.opentelemetry.io/proto/otlp v1.12.0`
- `google.golang.org/protobuf v1.36.12`

Added indirect requirements:
- `github.com/cenkalti/backoff/v7 v7.0.3`
- `github.com/cespare/xxhash/v2 v2.3.0`
- `github.com/go-logr/logr v1.4.4`
- `github.com/go-logr/stdr v1.2.2`
- `github.com/grpc-ecosystem/grpc-gateway/v2 v2.34.0`
- `go.opentelemetry.io/auto/sdk v1.2.2`
- `go.opentelemetry.io/otel/exporters/otlp/otlptrace v1.48.0`
- `go.opentelemetry.io/otel/log v1.48.0`
- `go.opentelemetry.io/otel/metric v1.48.0`
- `google.golang.org/genproto/googleapis/api v0.0.0-20261208174415-ec42e8b014cb`
- `google.golang.org/genproto/googleapis/rpc v0.0.0-20261208174415-ec42e8b014cb`
- `google.golang.org/grpc v1.85.0`

Changed:
- `github.com/sirupsen/logrus v1.9.4` moved from indirect to direct, same version (imported by `traffic/proxy_log_quiet.go`).
- `golang.org/x/exp` bumped from `v0.0.0-20260112195511-716be5621a96` to `v0.0.0-20261113113407-e3970619a1a4`.

`go.sum` only (not in `go.mod`):
- `go.yaml.in/yaml/v3` bumped `v3.0.5` to `v3.0.6`.
- Added: `github.com/golang/protobuf v1.5.4`, `go.opentelemetry.io/otel/sdk/metric v1.48.0`, `go.uber.org/goleak v1.3.0`, `gonum.org/v1/gonum v0.17.0`, and a `go.mod`-only line for `github.com/go-logr/logr v1.2.2`.

Removed: none. All entries are version-pinned with `h1:` hashes in `go.sum`. No new Python, npm or apt dependency appears in this scope; the apt lines in the Dockerfiles are unchanged.

## Commits whose message does not match their diff

- **a3fe2e3b** ("prepare major compaction batches concurrently"): also adds the `llmpolicy` thinking-compatibility and quota classifiers and changes `llmpool` failover (F9).
- **1295d94c** ("quiet canceled proxy request stack dumps"): touches `go.mod`, which is consistent with making `logrus` a direct import.
- Nothing else in scope mismatched.

## Coverage

- **Files in scope: 42** (12 added, 30 modified, no binary files), from `git diff --name-status HEAD upstream/main -- <scope paths>`. The whole update is 279 files; the other 237 are outside this scope.
- **Read in full (every hunk):**
  - `go.mod`, `go.sum`, `.env.example`
  - the three Dockerfiles and four Compose files
  - four Helm files
  - `.github/scripts/bot.sh`, `.github/workflows/ci.yml`, `scripts/test-bot-mention.sh`, `scripts/verify.sh`, `scripts/benchmark/run_bench.py`
  - `telemetry/telemetry.go`, `telemetry/genai.go` (whole files), `llmrec/llmrec.go`, `llmrec/otel.go`
  - `llmpool/pool.go`, `llmpolicy/compat.go`, `llmpolicy/quota.go`
  - `jepa/engine.go`, `internal/clihelp/clihelp.go`, `jepa_service/src/jepa_service/train.py`
  - `README.md`, `CHANGELOG.md`, `docs/LANDLOCK.md`, `docs/OPS.md`, `jepa_service/README.md`
- **Read outside scope for context:** `cmd/artex/main.go:285-300` (the `telemetry.Init` call), `server/env_scrub.go:1-60`, and the two `WithFormat` call sites in `server/server.go`.
- **Scanned by pattern only (8 test files):** `telemetry/telemetry_test.go`, `llmrec/otel_test.go`, `llmpolicy/compat_test.go`, `llmpool/compat_test.go`, `jepa/engine_test.go`, `internal/clihelp/clihelp_test.go`, `jepa_service/tests/test_train.py`, `scripts/benchmark/test_run_bench.py`. I checked the import blocks of the five Go test files that have one and ran the pattern scans below. The telemetry tests use only `httptest` servers and loopback addresses.
- **Absence claims** (over the 3211 added lines of the scope diff at `-U0`):
  - No bidirectional, zero-width or other hidden characters: 0 hits, and in fact no non-ASCII character in any added line. Positive control: the same code-point walk over the full diff, including removed lines, finds 2 non-ASCII characters.
  - No encoded payloads: 0 lines with base64-like runs of 80 or more characters or long `\x` sequences. The scan itself is shown working by the URL and keyword scans on the same lines (9 lines contain `OTEL_EXPORTER_OTLP_ENDPOINT`).
  - No new privileged setting, host mount, port publication or listener in Compose or Helm: the keyword scan (`privileged|cap_add|docker.sock|network_mode|ports:|volumes:|hostPath|hostNetwork|0.0.0.0`, among others) hit only the benchmark docstring and its test. Control: the same regex matched `subprocess`, `urllib` and `chmod` lines.
  - No changed `FROM`, `ADD` or `USER` line: 0 matches on the Dockerfile diff. Control: `Dockerfile.runner` in upstream/main has 2 `FROM ...@sha256:` lines.
  - No text addressed to AI reviewers: the only hit of the phrase regex was a code comment naming a model ("e.g. Claude Sonnet 5.5, #550").

## What I could not determine

- Whether the `go.sum` hashes and the new module versions match the public checksum database (no network), and what the dependency source code does; no module code is vendored here.
- Whether Norma's HTTP client reacts to the span context now passed to it (`r.inner.Stream(spanCtx, req)`). ARTEX sets no global tracer provider or propagator, so header propagation is unlikely, but I did not read the Norma source.
- The real Landlock enforcement (`sandbox/`, `landlock/`, `cmd/artex-exec-wrap`), the headed-browser implementation, the Turbo/guard change in 884a7726 and the target-gate changes: all outside this scope.
- Which other standard `OTEL_*` variables the SDK honours internally (sampler, TLS, timeout): they are read by the dependency, not by repository code.
