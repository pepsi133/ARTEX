<!-- Raw report of a read-only audit subagent (claude-sonnet-5-6). Scope 34-web-skills: upstream update review, 9c5069c6 to upstream/main f72dd7bb. See ../REPORT.md for the cross-checked conclusions. -->

## 1. Verdict

No malware found in `skills/`, `web/` (without the two package files) or `wordlists/`. There are risks: traffic capture and agent traffic binding are now on by default, a new source-review skill is enabled by default, and an approval can now add lasting task egress.

**Merge with conditions.** Turn off `traffic_capture` and `agent_traffic_binding` if you do not want HTTP traffic recorded and sent to the LLM provider. Disable `greybox-source` if you do not want source snippets sent there.

## 2. Findings

No CRITICAL or HIGH findings. In the table, "beyond VM" means what an attacker gains outside the virtual machine.

| ID | Severity | Commit | File:line | What the code does | Why it matters / beyond VM | Confidence |
|---|---|---|---|---|---|---|
| U34-1 | MEDIUM | c60d8e83 | `server/manager.go:422-423`, `server/settings_bool.go:26-27`, `web/src/app/(auth)/setup/page.tsx:148` | `defaultTrafficCapture = true` and `defaultAgentTrafficBinding = true`. An absent setting returns the default. The UI says "Traffic capture is on by default". | Installs that never stored the setting start recording requests, including credentials. The report agent reads packets, so they reach the LLM provider. Beyond VM: no direct attacker gain, but more engagement data goes to a third party. | Confirmed for the default. Plausible for the effect on existing installs (I found no migration that stores the old value in the `db/` search) |
| U34-2 | LOW | 56b5c921 | `db/db.go:448`, `skills/greybox-source/SKILL.md:22` | `"greybox-source": {"pentest", "worker"}` binds the new skill by default. It runs a local stdlib script and passes the JSON to `ingest_source_surface`. | Source snippets (up to 160 characters) enter the LLM context. Secret redaction is by regex (`extract_source_surface.py:361`), so it can miss secrets. Beyond VM: nothing for a target. The LLM provider sees the snippets. | Confirmed |
| U34-3 | LOW | ab27718c | `web/src/components/approval-records.tsx:371-394`, `server/target_egress_grant.go:31-96` | New checkbox "Also allow this target for the task's egress". It is unchecked by default and sends `allow_egress`. The server writes the pinned host as `exact_host` plus the displayed addresses. | A human decision is still needed and the LLM cannot set it. The rows stay until withdrawn and are not limited to a port. A name can later resolve to a new address (the UI text says so). In a batch, one checkbox covers every selected target request. Beyond VM: if you tick it for an attacker-controlled name, DNS changes may steer task egress to other hosts on your network. | Confirmed for the UI and the write. The DNS effect is plausible (I did not read the egress enforcement) |
| U34-4 | INFO | 299b7894 | `web/src/app/(main)/system/notify/_components/channel-fields.ts:138-159`, `notify/line.go:182` | New LINE channel, default host `https://api.line.me`, with an operator-editable `base_url`. | Finding summaries leave the host only if you create the channel. I did not check whether editing `base_url` reuses the stored token. | Confirmed |
| U34-5 | INFO | a1c023cc | `skills/scopesentry/SKILL.md:4,27` | `mcps: ScopeSentry` now matches the built-in MCP placeholder name. | The skill is not visible by default (code comment at `db/db.go` and the visibility map). Once you enable and configure it, the agent gets ScopeSentry tools, including `create_scan_task`, on your ScopeSentry server. | Confirmed |
| U34-6 | INFO | 56e6f802 | `web/src/app/(main)/system/llm/page.tsx:1049-1069` | Per-profile request timeout. `-1` disables both limits. | Availability only. | Confirmed |
| U34-7 | INFO | not changed in this range | `web/src/app/(main)/function/tasks/page.tsx:3718`, `_state/create-task-sheet.reducer.ts:123` | The help text says "Off by default", but the form starts with `turbo: true`. Chat uses `conv.turbo ?? true` (`chat/page.tsx:512`). | The text can mislead you into leaving Turbo on. Identical in the base commit. | Confirmed |
| U34-8 | INFO, FIX | 42d950b3 | `sessions-tab.tsx:983-986`, `web/src/lib/api.ts:575,586` | The new `?session=` link accepts only fixed ids or digits. Worker control paths are now URL-encoded. | A crafted link cannot inject a path segment into a control call. Complete for these two paths. The graph link itself is built with `URLSearchParams`. | Confirmed |
| U34-9 | INFO, FIX | dbd06099 | `skills/api-recon/scripts/harvest_static.py:43` | Downloaded chunk names are sanitized and get a URL hash. Output is written as UTF-8. | A target cannot overwrite one chunk with another of the same name, and I found no path traversal. TLS verification stays off (`:22`, unchanged). | Confirmed |
| U34-10 | INFO, FIX | 428c8e0a | `web/src/lib/utils.ts:91-95` | Over plain HTTP, copy uses a hidden textarea and sets the exact text in the `copy` event. | Local clipboard only. No network. | Confirmed |
| U34-11 | INFO, FIX | 33eb7dcd | `skills/api-recon/scripts/preload.js:49-64,193` | Regex changes only, for URL extraction and "not authorized" detection. | The script stores data in `window.__API_RECON_*` and adds no outbound call. `forward: true` still sends requests to the target. It rewrites target responses in the browser, as before. | Confirmed (whole file read) |
| U34-12 | INFO, FIX | f72dd7bb | `skills/android-device/SKILL.md`, `skills/android-surface/SKILL.md` | Coverage cells now need recorded evidence. | Stricter instructions. I did not check server enforcement. | Confirmed (skill text) |

**Answers to the specific questions**
- **Skills:** none tells the agent to bypass approvals or scope, disable a guard, contact a fixed third-party host, download and run code, or act against the host.
- **AI reviewer text:** I found no text addressed to an AI reviewer or auditor. The one pattern hit was an ordinary code comment in `sessions-tab.tsx` ("Ignore anything else...").
- **Markdown and HTML:** `markdown.tsx` changes only wrapping and right-to-left classes. The same-origin image restriction is unchanged. I found no new `dangerouslySetInnerHTML` or `rehype-raw`.
- **Locale loading:** `web/src/i18n/index.ts:35` is a fixed map of literal `import()` calls. The key is checked against `LOCALES`, so user input cannot build a path.
- **exploration-graph.tsx:** git shows it as binary because of 2 bytes of value `0x01` or lower. They are NUL separators in a template string (`${src}\x00${e.rel}\x00${dst}`, line 210). The base file has 2 such bytes too. The text diff adds only the "View session logs" link.
- **Upload client (7d3b5aa1):** it calls only same-origin `/uploads/...` through `apiFetch`, for files of 8 MiB or more. The 512 MiB check is client-side. Server limits are outside my scope.
- **Findings refactor (07a661f1):** the confirmation dialog count in `findings-table.tsx` is unchanged, and delete, bulk and export calls are the same. Filter or asset scope changes now clear the selection.
- **Traffic and Turbo defaults:** the task form and chat view do not change Turbo. Neither sets traffic capture, which is a global setting (U34-1).

## 3. Changed defaults and new switches

| Item | File:line | Default |
|---|---|---|
| `traffic_capture` | `server/manager.go:422` | now `true` (was off) |
| `agent_traffic_binding` | `server/manager.go:423` | now `true` (was off) |
| `greybox-source` skill for `pentest` and `worker` | `db/db.go:448` | enabled |
| `allow_egress` on an approval | `web/src/lib/api.ts:1718-1729` | off |
| LLM `request_timeout_seconds` | `system/llm/page.tsx:1059` | 0 (inherit server limits) |
| LINE channel | `channel-fields.ts:138` | none until you create it |
| Chunked upload threshold | `web/src/lib/chunked-upload.ts:4` | 8 MiB, concurrency 4 |

## 4. External destinations in changed code

| Destination | File:line | Purpose | Integrity |
|---|---|---|---|
| `https://api.line.me` | `notify/line.go:182` | Push notifications, only when configured | HTTPS. I did not read the TLS client settings |
| `https://brave.com/search/api/` | `system/settings/page.tsx:732` | Help text only, not a fetch | Not applicable |
| Configured target | `harvest_static.py` | Recon downloads | TLS verification off (unchanged) |

I found no new external script, font, analytics or browser fetch to a host other than the panel.

## 5. Coverage

**Denominator:** 181 changed files, counted with `git diff --numstat 9c5069c6 f72dd7bb -- web skills wordlists` excluding `web/package.json` and `web/package-lock.json`, then `wc -l`. That is 9 files in `skills/`, 172 in `web/` and 0 in `wordlists/`.

**Read**
- **Skills:** full diffs of the two Android skills, ScopeSentry, `harvest_static.py` and `spider_mpa.py`. I read all of `preload.js` and the new `greybox-source/SKILL.md`.
- **Extractor (partly read):** about the first 200 and last 250 lines of `extract_source_surface.py`. The rest I searched for subprocess, socket, eval, import and file-write calls. The imports are stdlib only, and `-o` is the one write I saw.
- **Web product code:** I read the diffs of the security-relevant files. For the rest I read a normalized diff that hides lines differing only in left/right versus start/end CSS classes. Files marked "CSS only" by that filter were not read raw.
- **Truncated output:** parts of the raw diffs of `sessions-tab.tsx`, `findings/page.tsx` and `system/llm/page.tsx` were cut. The normalized diff did not cover these three, so some hunks in them were not read.

**Searched only**
- 24 test files, including `test_harvest_static.py`. A search of added lines for process, network, file-write and eval calls found nothing in the web tests. Control: 46 added `import` lines in the same diff matched.
- 8 locale JSON files. A script compared changed values for URLs not present in the key, HTML tags and bidi or zero-width characters, and found none. I did not read the translations.

**Not opened:** `web/src/i18n/README.md` and `README.de.md`.

**Absence claims**
- **URLs and HTML sinks:** regex over all added lines in `web/` and `skills/` for URLs, fetch, WebSocket, script, iframe, `innerHTML`, rehype, eval and dynamic import. Controls that matched: the LINE and Brave URLs, and the `innerHTML` pattern inside the extractor.
- **AI-directed text:** case-insensitive phrase grep over added lines. It matched one ordinary comment, so the search ran.
- **Hidden characters:** 0 bidi or zero-width characters and 0 base64-like runs of 120 or more in the diff. The longest added line is 1458 characters, so the script did read the diff. I ran no planted control for these two patterns.

## 6. Not determined

- Whether the egress grant can reach loopback, link-local or metadata addresses after DNS changes. Reading the egress policy and never-reach code would settle it.
- Whether editing a LINE channel's `base_url` sends the stored token to the new host. The notify secret-merge code would settle it.
- Whether existing installs really flip to capture on. A test upgrade of a database with no `traffic_capture` row would settle it.
- The setup text says a browser extension keeps capturing after capture is disabled. The extension is outside my paths and needs its own review.
