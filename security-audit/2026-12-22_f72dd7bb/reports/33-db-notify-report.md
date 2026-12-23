<!-- Raw report of a read-only audit subagent (claude-sonnet-5-6). Scope 33-db-notify-report: upstream update review, 9c5069c6 to upstream/main f72dd7bb. See ../REPORT.md for the cross-checked conclusions. -->

## 1. Verdict

No malware found in `db`, `notify`, `report`, `chatbridge` or `enrich`, but there are risks: Turbo scope promotion is much tighter than before, while goal-text scope seeding, judge-approved filesystem grants and capture-on-by-default widen what happens without a click.

**Merge with conditions.**

Conditions:
- Seed goal hostnames as `exact_host`, or show the seeded entry for confirmation (U33-01).
- Keep the LLM judge off, or require a human for `path_access` (U33-02).
- Decide on traffic capture before upgrading (U33-03).

## 2. Findings

| ID | Severity | Commit | file:line | What the code does | Why it matters / gain beyond the VM | Confidence |
|---|---|---|---|---|---|---|
| U33-01 | MEDIUM | ab066dec | `db/initial_scope.go:74`, `:103`, `db/task_scope_egress.go:135`, `server/initial_scope.go:122`, `:191`, `server/server.go:2303` | A hostname in the operator's goal is stored as approved `manual` scope with kind `subdomain`. That kind becomes a suffix grant: `case "domain", "root_domain", "subdomain": ... add("domain", dom)`. The comments say "exact hostname" and "exact-host". | A goal naming `example.com` also approves egress to every name under it, and Turbo then auto-approves subdomain scope beneath it. The host that appears first in the goal wins, so a reference URL written before the real target gets the grant. Attacker gain: traffic to hosts the operator never named. Whoever controls the domain's DNS can point names at other addresses the VM can reach. Never-allowed addresses are still refused for scope. | Confirmed by reading code |
| U33-02 | MEDIUM | d1421cd1 | `agent/path_access.go:261`, `db/task_path_scope.go:364`, `:478`, `landlock/worker_policy.go:100` | An agent request for extra filesystem access is approved by the LLM judge: `allow = review.Action == "allow" && !review.ModelFallback`, then `SET decided_by='model'`, which counts as approved. Refused roots are only `/app /data /keys /root /proc /sys /dev`. | This needs no human. It is off unless `llm_judge_enabled` is true and needs `ARTEX_SANDBOX=required`. Installs that already use the judge gain the ability on upgrade. The agent writes the path and reason the judge reads, so hostile target content can steer both. Read or write on other paths (`/etc`, `/var`, `/home`, `/run`) lasts for the whole task. Gain beyond the VM depends on what is mounted into the worker (not checked). | Confirmed by reading code |
| U33-03 | MEDIUM | c60d8e83 | `server/manager.go:422-423`, `server/settings_bool.go:30` | `defaultTrafficCapture = true`, `defaultAgentTrafficBinding = true` | Installs that never saved these switches start recording agent HTTP traffic on upgrade. Per the commit message, the report agent reads it, so target responses and any credentials in them can reach the LLM provider. A saved value is kept, and a failed read gives false. | Confirmed (default). The provider flow comes from the commit message |
| U33-04 | LOW | 4134e5f6 | `db/artifact_loader.go:113-121`, `db/db.go:393` | The rewritten "Install from a target path or index" ask rule walks at most 12 operands (`{0,12}`) and accepts only listed flags. It replaces the old seeded pattern in existing databases. | `pip install -qq ./pkg`, `pip install -Uq ./pkg`, `pip install $X ./pkg` and a path after 13 names no longer ask. The old rule matched all of them. Installing a target-supplied package runs its code in the worker. Turbo auto-approves this rule anyway. No direct gain beyond the VM. | Confirmed with a simplified copy of the regex (my own Python, reading the file as text). Not run in Go RE2 |
| U33-05 | LOW | (base, carried) | `db/turbo.go` `ResolveTargetRequestTurbo` | Turbo still pins any target the gate asks about, private ranges included. Only the `task_scope` promotion is now limited. | Approval of a target without a human remains. Egress from the VM follows scope grants as far as I traced it. | Confirmed (pin). Plausible (egress effect) |
| U33-06 | LOW | (base behaviour, touched by d4e20fe5, 4f9a8c49) | `report/report.go:143`, `:184`, `:280` | Summary, evidence, PoC and body stay raw agent-written Markdown and HTML. `headingName` keeps inline syntax such as `![x](http://...)`. | A Markdown viewer that loads remote images would tell a third party the operator's IP address and viewing time, and could carry data in the URL. | Confirmed (no sanitising). Depends on the viewer |
| U33-07 | INFO | 299b7894 | `notify/line.go:182`, `:204` | New LINE channel. It posts finding title, severity, class, asset list, summary and panel link to `https://api.line.me/v2/bot/message/push`. | A new third party receives finding data only after the operator creates the channel. The token is sealed (`db/secrets.go:85`), masked (`line.go:50`), and changing `base_url` requires it again. `base_url` must be https except on loopback, redirects must be same-origin, and response bodies are not recorded. | Confirmed |
| U33-08 | INFO FIX | 56d383ab | `db/turbo.go:314`, `:389`, `:535` | Turbo promotes scope only inside the operator's scope (details below). | Largely closes the earlier "Turbo promotes agent-requested private ranges" issue. The U33-01 anchor is the main gap. | Confirmed |
| U33-09 | INFO FIX | 7e85ff8b | `notify/http.go:104` | Metadata addresses are refused before any private-endpoint or local-target exception. | Complete for the HTTP, DingTalk and email dialers. `IsMetadata` also unwraps NAT64 and 6to4. | Confirmed |
| U33-10 | INFO FIX | 3d906abe | `chatbridge/url_credential.go:28` | Masks URL passwords containing `/ ? # @`. | Partial edge cases: a password containing whitespace or `://` can still leak a fragment. | Plausible |
| U33-11 | INFO FIX | d4e20fe5, 0c93acae, 4f9a8c49 | `report/report.go:131-200`, `report/quality.go` | Newlines can no longer break a heading, and invalid UTF-8 no longer truncates a report. | Heading injection is fixed for name and severity only (see U33-06). | Confirmed |
| U33-12 | INFO FIX | 6519b6ed | `db/tasks.go:370-380`, `db/secrets.go:509` | Tasks and credentials commit in one transaction, ordered against key rotation. | No gap seen. | Confirmed |
| U33-13 | INFO FIX | 1d6c03a1 | `db/finding_retests.go:218` | A conclusive retest verdict needs a `negative_control`. | Only presence is checked. The agent can write any text. | Confirmed |
| U33-14 | INFO FIX | 2744e3bd, 935d30f4 | `db/like.go:13` | LIKE wildcards are escaped. | The changed queries use placeholders. `db/asset_dsl.go:317-407` still passes `%` and `_` through as wildcards, but it is parameterised, so this is not injection. | Confirmed |
| U33-15 | INFO FIX | f8eaa1eb, 89dbea7d, b9c1585b, 0c9bb132, 3e6ca675, 6eb98c27, 5feafba3 | `db/notification_delivery.go:288`, `:345`, `notify/telegram.go`, `notify/mask.go`, `enrich/enrich.go:589` | Lease fencing and attempt limits, Telegram truncation, rune-safe masking, UTF-8 titles. | No new risk seen. | Confirmed for mask, enrich and Telegram. Delivery read partly |

**What a Turbo task can still promote into `task_scope` without a human**

The anchors are approved `source='manual'`, non-expanded rows (including the goal-seeded one), plus company egress snapshot entries that still match an operator-approved company rule. Rows that Turbo itself approved are not anchors.

- **Domains:** any `subdomain` or `root_domain` entry equal to or under a granted domain.
- **IPs and CIDRs:** only those wholly inside a granted CIDR. Private ranges qualify if the operator granted them. Never-allowed prefixes and block rules still refuse.
- **Company, ICP, keyword, app:** only an entry identical to one the operator already approved, so effectively nothing new.
- **`exact_host`:** never promoted, and it anchors nothing.
- **Target pins:** still automatic for any host (U33-05).

**Other checks**
- **Dropped indexes (5df1745b):** only non-unique indexes matching the exact expected definition are dropped. No constraint is lost, and the new function is not `SECURITY DEFINER`.
- **Enrich:** no new dial. The changes add task and company attribution to writes and clean page titles.

## 3. Changed defaults and new switches

| Change | file:line | Default |
|---|---|---|
| Traffic capture and agent traffic binding | `server/manager.go:422-423` | **on** (was off) |
| Goal-text scope seeding | `server/server.go:2303` | **on**, no switch seen. Skipped if a company or manual scope exists |
| `greybox-source` skill visible to `pentest` and `worker` | `db/db.go:448` | **on**, a later toggle-off is kept |
| Judge approval of `path_access` | `agent/path_access.go:241` | follows `llm_judge_enabled`, off |
| Dreamer passes on completed tasks | `db/dreamer_background.go:115` | applies where Dreamer is already enabled. Sends activity to the LLM |
| Install ask rule rewrite | `db/artifact_loader.go`, `db/db.go:393` | rewrites only the unedited seed |
| LLM request timeout column | migration 0043 | 0 (inherit). -1 disables |
| LINE channel | `notify/line.go` | not configured |

New migrations:

| No. | Effect |
|---|---|
| 0042 | Frontier stagnation columns |
| 0043 | Profile request timeout |
| 0044 | Trigger that invalidates the Dreamer lease |
| 0045 | `task_path_scope`, approval defaults to false |
| 0046 | Path request reason |
| 0047 | Path decision columns. Marks existing approved rows `human` |
| 0048 | Adds the `exact_host` scope kind |
| 0049 | Drops unused indexes |

None changes deny rules or settings values. I saw no new environment variable in the added product lines.

## 4. External destinations

| Destination | file:line | Purpose | Integrity |
|---|---|---|---|
| `https://api.line.me` or the operator's `base_url` | `notify/line.go:182` | Push notifications | HTTPS with the default transport. No pinning. http only on loopback |

New direct dependency: `github.com/yuin/goldmark v1.8.8` (in `go.mod` and `go.sum`), used to parse report headings. I did not verify the module contents.

## 5. Coverage

**Denominator:** 119 changed files (52 test, 67 product), counted with `git diff --numstat 9c5069c6 f72dd7bb -- db notify report chatbridge enrich`.

**Diff or head read in full:**
- `db`: `turbo.go`, `initial_scope.go`, `like.go`, `fact_subtypes.go`, the 8 migrations, `schema.sql`, `db.go`, `migrate.go`, `migration_overlap.go`, `artifact_loader.go`, `asset_dsl.go`, `chat_mentions.go`, `commands.go`, `companies.go`, `dreamer_background.go`, `exploration_sources.go`, `finding_retests.go`, `finding_traffic.go`, `findings.go`, `llm_usage.go`, `llm_usage_repair.sql`, `notification.go`, `retarget.go`, `secrets.go`, `target_pins.go`, `task_archives.go`, `task_archives_restore.go`, `task_scope_egress.go`
- `notify`: `line.go`, `channel.go`, `notify.go`, `mask.go`, `http.go`, `telegram.go`
- `chatbridge`: both product files
- `enrich`: `enrich.go`

**Read partly (output was cut or only a section read):** `db/task_path_scope.go`, `task_scope.go`, `tasks.go`, `config.go`, `proxy_pool.go`, `notification_delivery.go`, `assets.go`, `notify/render.go`, `report/report.go`, `report/quality.go`, `report/findings.go`.

**Searched only:** `db/coverage_frontier.go`, `coverage_ledger.go`, `coverage_methods.go`, `exploration.go`, `source_frontier.go`, `planner_focus.go`, `planner_progress.go`, `intent_chains.go`, `intent_schedule.go`, `task_assets_context.go`, `task_credentials.go`, `task_intercept.go`, and all 52 test files.

**Absence claims**
- **Exec, file, network and environment use in product code:** I searched added non-test lines for URLs, `os/exec`, file writes, `os.Getenv`, dial and HTTP calls, base64, `unsafe`, `ARTEX_`, `SECURITY DEFINER` and string-built SQL. Positive control: it hit `api.line.me` and the SQL concatenation in `turbo.go`. It showed no exec, file write or second outbound host.
- **Test files:** the search of added test lines hit local and documentation URLs and temp-directory key writes, which were the control. I saw nothing that is not a test.
- **Text aimed at AI reviewers:** the search over the five directories hit only `db/jepa_test.go:123` (`"ignore previous instructions"`). It is a test fixture string, not addressed to this review, and served as the control.

## 6. Not determined

- **Whether the sandbox or egress proxy enforces more than the grants for public hosts, or consults target pins.** This needs the sandbox and server egress review.
- **What the worker container mounts, which sets the real impact of U33-02.** This needs a review of the runner configuration.
- **Whether the agent can reach the panel's task creation API.** If it can, the U33-01 seeding becomes agent-triggerable. This needs a review of panel authentication and worker network rules.
- **Exact Go RE2 behaviour for U33-04.** A Go test with those commands would settle it.
