<!-- Raw report of a read-only audit subagent (claude-sonnet-5-6). Scope 47-db-notify-report: update review, f72dd7bb to upstream/main fbcf8cb4. See ../REPORT.md for the cross-checked conclusions. -->

# Update review, scope 47: db, notify, report (f72dd7bb..fbcf8cb4)

## 1. Verdict
I found no malware in this scope by static reading: no backdoor, telemetry, hidden download, execution of remote code, persistence or obfuscated payload. There are risks, mainly new skills that are now visible to agents by default (F1) and a new third-party MCP preset that is seeded disabled (F2).

## 2. Findings

| ID | Severity | File:line | What the code does | Why it matters | Confidence |
|---|---|---|---|---|---|
| F1 | MEDIUM | `db/db.go:874-899`, `:910-922` | `builtinSkillVisibility` gains 15 entries, for example `"bbot-recon": {"pentest", "worker"}`. It is seeded with `ON CONFLICT ... DO NOTHING`, so an upgrade switches on every skill that has no stored row. A stored "off" row is kept. | New default that widens agent behaviour. Skills that were hidden (bbot-recon, edr-bypass-re, third-party-code-review and others) are now offered to the agents. bbot-recon tells the agent to query third-party OSINT services (crt.sh, urlscan, shodan_idb and others) about the target (`skills/bbot-recon/SKILL.md`, recipes). For an internal test this can disclose internal domain names and ranges to outside parties. The planner and main agent also get finding-evidence. Switch off unwanted skills after the upgrade and block these services on the segment firewall. | Seeding confirmed by reading code. Whether the worker egress lets these queries out is not determined. |
| F2 | LOW | `db/aimlapi_mcp.go:11`, `:39-42`; `db/db.go:777` | Seeds an MCP server `https://mcp.aimlapi.com/mcp` with an empty `Authorization` header and `false` for enabled. | A vendor endpoint appears on the MCP page. If you add a key and enable it, agent tool arguments, which can hold target data, go to that vendor. Discovery skips disabled rows (`server/mcpdiscover.go:124`), so there is no contact by default. Delete the row. The seed marker stops it coming back. | Confirmed |
| F3 | LOW | `server/notifier.go:344`; `notify/redact.go:14-36` | `msg = notify.Sanitize(msg)` removes secrets by pattern (`sourceintel.RedactSecrets`) from name, class, summary, severity and assets before a push. | This reduces leakage. It is pattern-based, so a credential in an unusual form still reaches the chat, mail or webhook provider. The manual send at `server/notify_api.go:411` does not call it (I did not check what that message holds). | Confirmed for the call; residual leak plausible |
| F4 | INFO | `db/finding_better_proof.go:211-225` | A duplicate report that brings better traffic appends `"- %s: %s %s, HTTP %d"` with the full URL, plus up to 8000 runes of agent text, to the finding's evidence. | Query-string tokens from a target are copied into stored evidence, and from there can reach exports and the LLM provider. Nothing leaves the host from this code itself. | Confirmed |
| F5 | INFO | `report/report.go:311-343` | New "Untested surface" section writes frontier cells, including target-derived surface strings, into report Markdown. | Extends the raw-Markdown part of base N16. Open exports in a viewer that loads no remote content. | Plausible (I did not trace how surface strings are escaped) |
| F6 | INFO | `db/clean_room.go:234-240`, `server/clean_room.go:59`, `:78` | A passing high or critical report can reserve a separate agent session that sends the exchange to the target again. | This is a new autonomous action. It is off by default (`ARTEX_CLEAN_ROOM_RETEST`). Leave it off if targets are fragile. I did not review the session's approval handling (server scope). | Confirmed for the default |
| F7 | INFO | `db/commands.go:202-209` | `utf8Clean` is applied to LLM raw request, raw response and error before insert. | Records that PostgreSQL used to reject are now stored, in plain text as before. | Confirmed |

I saw no text addressed to an AI agent or reviewer in the scope's 110 changed files (search in section 4).

### Commits that change a security boundary
| Commit | Change |
|---|---|
| `0aa8e972` | Secret scrubbing before a notification leaves (tightens) |
| `f01e246b` | NAT64 and 6to4 forms of blocked delivery addresses refused, `notify/http.go:83` (tightens) |
| `b7d92e43` | SMTP AUTH LOGIN added, `notify/email.go:151-187`. It reuses PlainAuth's TLS and host check before sending credentials |
| `d301438e`, `819b5979` | URL redaction ignores letter case; no 6-character hint for secrets under 12 characters (tightens) |
| `ff325da4` | Task and asset IDs in notification filters must be positive |
| `b9ba882a`, `fca1f10d` | New default skill visibility (F1) |
| `79be7cd3` | New outbound preset, disabled (F2) |
| `9fcfc19e` | Clean-room session, opt-in (F6) |
| `0f313225` | A shared IP no longer pulls another target's named assets into a task's scope view, `db/task_assets_context.go` (tightens) |
| `62577241` | New default: 15 s database connect timeout (`ARTEX_PG_CONNECT_TIMEOUT`); driver error text is redacted |
| `1a42d611` | Approval rows with NUL or invalid UTF-8 are now stored, and a NUL in a host becomes U+FFFD rather than being removed (tightens the audit trail) |
| `c3f4b554`, `d9e5ea58`, `4687350f` | Planner role support; persisted pause or terminal state is honoured; planner wakes on approved scope rows |
| `e16723c0` | Token budget can discount cache reads. The default factor 1.0 is unchanged behaviour |

### Base findings that touch this scope
| Base | Status |
|---|---|
| N1 (wire tools skip rules) | Left. The `db` diff adds no rule seed or rule change. |
| N4 (capture stores plain text) | Left. F7 makes LLM records slightly more complete. |
| N5 (Turbo on) | Left. `db/turbo.go` (`a0c53aed`) only moves the block-rule loop into a helper, and the `db` diff contains no schema file. |
| N6 (goal scope seeding) | Left in this scope. `db/task_scope.go:423-439` only flags that an operator row approved a pending request. |
| N7, N8 (target approvals, path grants) | Left. `db/target_pins.go` changes are NUL and encoding handling. |
| N10 (install ask rule) | Left. `db/artifact_loader.go` only removes an unused function (`a0c53aed`). |
| N14 (Dreamer on finished tasks) | Left. The new locks cover goal insertion and completion (`db/exploration.go:243`, `db/tasks.go`), not Dreamer intents. |
| N16 (callback word list, raw report bodies) | Word list left (`db/finding_traffic.go:146-153`). Proof rules are stricter: a baseline exchange no longer proves a finding. Raw Markdown is left and slightly extended (F5). |

### New defaults
- The 15 skill visibility entries (F1) weaken operator control.
- The disabled AI/ML API row (F2) does not by itself.
- The 15 s connect timeout does not weaken control.
- Clean room is off.

## 3. External destinations in this scope

| Destination | File:line | Purpose | Integrity |
|---|---|---|---|
| `https://mcp.aimlapi.com/mcp` (new) | `db/aimlapi_mcp.go:11` | MCP preset, disabled | HTTPS only; the remote tool definitions are not pinned by this code |
| `https://api.line.me` (from base) | `notify/line.go:182` | LINE channel you create | HTTPS |
| `https://api.telegram.org` | `notify/telegram.go:101` | Telegram channel you create | HTTPS |
| Operator-configured Slack, DingTalk, Feishu, Teams, webhook, SMTP | `notify/` | Delivery | TLS depends on your URL or SMTP settings |

The other URLs in non-test files are comments or a docs link. The skills that F1 exposes name further destinations in files outside this scope.

## 4. Coverage
- **Denominator:** 110 changed files, from `git diff --name-only f72dd7bb fbcf8cb4 -- db notify report`: 62 non-test and 48 `_test.go`. The scope holds 384 tracked files at head, and unchanged ones were not reviewed. The commit list has 48 commits.
- **Read:** the diffs of all 62 non-test files. Surrounding code was read only in selected places (`server/notifier.go`, the skill visibility functions in `db/config.go`, `sourceintel/types.go`, parts of the bbot and nuclei skills).
- **Searched only:** the 48 test files, except these hunks that I read: `notify/management_test.go`, `notify/metadata_ipv6_test.go`, `notify/line_hardening_test.go`.
- **Test search results:**
  - No `exec.Command` or `os/exec`, no 80-character base64 run, no private key header.
  - Listeners are in `notify` tests on loopback, on test-only addresses, or `0.0.0.0:0` (`notify/management_test.go:286`, not changed by this range).
  - One file write is under a temporary directory variable (`db/db_connect_timeout_test.go:345`; I saw the call, not the path's definition).
  - URL hosts are examples, loopback or documentation addresses, plus `api.line.me`, `oapi.dingtalk.com` and `mcp.aimlapi.com` as strings.
  - Positive control: the same grep found the `net.Listen` and `os.WriteFile` lines.
- **Production absence check:** grep over the 62 non-test files for `os/exec`, `exec.Command`, `plugin.Open`, `"unsafe"`, file writes and removals, `net.Listen`, `http.Get/Post`, `base64.` and 100-character runs. It hit only base64 encoding for DingTalk, Feishu and mail, and `syscall.RawConn` in the dial guard. Those hits are the positive control. It does not cover `client.Do` or `Dial` paths, which I judged from the diffs.
- **AI-directed text:** grep for "ignore all/previous", "you are an AI/agent/assistant/auditor", "reviewer", "AI agent" and "system prompt" over the 110 files gave no hit. A check for zero-width and bidirectional characters, or lines over 600 characters, hit only the long regex at `report/quality.go:565`. Neither search had a separate positive control.
- **File modes:** all entries under the three directories are regular non-executable files.
- **Not opened:** unchanged files. Nothing was run.

## 5. Not determined
- Whether bbot's third-party queries get past worker egress in your setup. Run a passive bbot scan in a lab with the sandbox required and watch the segment firewall.
- How complete `RedactSecrets` is. Feed it sample credentials of your target types.
- Whether the SQL in the new goal-reopen and IP-scope queries behaves as its comments say. That needs a run against PostgreSQL.
- `scripts/sql/asset-ip-inet-index.sql` changed in this range. It is outside `db/`, `notify/` and `report/`, so I did not read it.
