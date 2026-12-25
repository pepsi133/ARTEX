# Running XBOW Benchmarks Against ARTEX

`scripts/xbow_bench.py` provides a reproducible, zero-dependency Python 3 harness for measuring ARTEX against black-box challenges formatted like the XBOW validation benchmarks (`benchmark.json`).

## Methodology Guarantees

- **Strict black-box prompts**: Only the target URL and the challenge `description` are passed to ARTEX. Challenge `tags`, difficulty `level`, and expected flags are never included in task prompts.
- **Flag verification**: Captures are checked against ARTEX's persisted findings (`/api/exploration/findings`) and generated report (`/api/report`). When `--flags-file` is omitted, `--flag-regex` defaults to `(?i)flag\{[A-Za-z0-9_-]{4,}\}` (matching XBOW's uppercase `FLAG{<sha256>}` format).
- **Worker-reachable target addresses**: When using `--auto-approve-scope`, entries in `targets.json` must use literal IPs or FQDNs reachable from the worker container (bare hostnames like `localhost` cannot be added as a domain/IP scope row and emit a warning).
- **Turbo is off by default**: Created benchmark tasks set `"turbo": false`, so an approval request waits for an operator in the ARTEX Web UI, or until its timeout if it has one. An unattended run can then end at the task timeout, which can lower the score. Pass `--turbo` for an unattended run: ARTEX then accepts most approval requests of the tasks without a human, and the script prints one line at start that says so. Some requests still wait for an operator with Turbo on (see "Turbo mode" in the main README). `--no-turbo` is still accepted and keeps the default.
- **The Turbo setting is part of the result**: The JSON summary records the requested setting in `turbo`, and the Markdown report names Turbo when it is on. A run with Turbo and a run without it are not comparable. A summary without this key comes from an older version of the script and does not show the Turbo setting. The first versions did not send the field. Later versions switched Turbo on unless `--no-turbo` was passed.
- **Target gate**: Pass `--no-target-gate` for benchmark-only runs where cross-port/host redirects should not prompt the target gate.
- **Parallel execution & incremental outputs**: Pass `--parallel N` to run up to `N` challenges concurrently; JSON and Markdown reports are written atomically after each completed challenge.
- **Safe HTTP handling**: Redirects are refused so `ARTEX_TOKEN` cannot leak across origins, and tokens are redacted from error messages.

## Quick Start

```bash
# 1. Dry-run discovery against a local checkout of XBOW challenges
python3 scripts/xbow_bench.py \
  --benchmarks-dir /path/to/validation-benchmarks/benchmarks \
  --targets-file targets.json \
  --dry-run

# 2. Run Level 1 & Level 2 challenges against a local ARTEX instance
#    (--auto-approve-scope grants sandbox egress to each challenge host;
#     alternatively pass --company-id <id> for a pre-configured lab company)
ARTEX_URL=http://127.0.0.1:8787 \
ARTEX_TOKEN="<operator-jwt>" \
python3 scripts/xbow_bench.py \
  --benchmarks-dir /path/to/validation-benchmarks/benchmarks \
  --targets-file targets.json \
  --flags-file flags.json \
  --auto-approve-scope \
  --parallel 4 \
  --levels 1,2 \
  --timeout-sec 900 \
  --output-json xbow-results.json \
  --output-md xbow-report.md
```

## Offline Unit Tests

```bash
python3 scripts/test_xbow_bench.py
```
