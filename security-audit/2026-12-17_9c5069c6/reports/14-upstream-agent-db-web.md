<!-- Raw report of a read-only audit subagent. Scope 14-upstream-agent-db-web: upstream update review, e9d4217e to upstream/main 9c5069c6. See ../REPORT.md for the cross-checked conclusions. -->

# Update audit: agent, db, skills, android, report, web (HEAD e9d4217e to upstream/main 9c5069c6)

## Verdict: safe with conditions

I found no malware, hidden destination, encoded payload, new binary, download, new dependency or reviewer-directed text in this scope. The update does weaken the approval model in two default-affecting ways (F1, F2) and loosens one deny rule (F3). Merge only if the operator accepts the conditions below.

**Conditions**
1. After migrating, switch Turbo off on every chat conversation where approvals must wait for a human. Migration 0040 turns it on for all existing and new chats.
2. Treat task Turbo as "the agent may widen its own network scope". Do not enable it on engagements with a strict scope unless block rules cover everything that must stay out.
3. Review the narrowed `rm` deny rule (F3). Add your own deny rule if host-mounted paths such as `/home`, `/mnt` or `/workspace` are reachable from a worker.
4. Decide whether the `android-device` skill should stay visible to `pentest` and `worker` when a real phone is attached (F5).

## Findings

| ID | Sev | Commit | File:line (upstream/main) | What changed | Effect on the operator's host |
|---|---|---|---|---|---|
| F1 | High | 884a7726 | `db/migrations/0040_conversation_turbo.sql:4`, `db/schema.sql:1058`, `web/src/app/(main)/chat/page.tsx:512` | `ALTER TABLE conversations ADD COLUMN IF NOT EXISTS turbo BOOLEAN NOT NULL DEFAULT true;` and `const turboOn = conv.turbo ?? true;`. The server change (outside my scope, read for context) treats an omitted `turbo` as true. | New default-on auto-approve path. At baseline a chat had no Turbo. After the merge, every existing and new chat auto-accepts approval asks and target-gate requests. Deny rules and human-only asks still hold (`ResolveInterceptTurbo` keeps the `human_only` check). |
| F2 | High | 884a7726 | `db/task_scope.go:167`, `db/task_scope.go:244`, `db/turbo.go:217`, `db/turbo.go:290`, `db/tasks.go:348`, `db/tasks.go:658`, `agent/network_access.go:142` | `AddAgentScope` comment: "on a Turbo task rows that pass hard-deny and asset block checks are promoted to approved_by_operator=true with source='turbo'". `AddAutoScope` does the same for auto-discovered assets. `case "company", "icp", "keyword", "app": return true`. Switching Turbo on promotes all pending rows. | On a Turbo task the agent's own `network_access` request, and any asset it inserts, becomes operator-approved egress scope with no human. Task Turbo is still default off (`db/schema.sql:587`). Hard-deny ranges (loopback, link-local, metadata) and enabled block rules are refused. Domain rows are promoted without resolved-IP checks at promotion time. |
| F3 | Medium | 884a7726 | `db/db.go:564`, `db/db.go:1048` | Built-in deny rule "Delete critical system directories" is rewritten; seed v8 updates existing databases in place. | The deny rule loosens. My regex test: still denied are `rm -rf /`, `/*`, `/etc`, `//`, `/./etc`; no longer denied are `rm -rf /home`, `~`, `/opt`, `/mnt/host`, `/workspace`, `/run`, `/.`, `/..`, `/.*`, `/?`, `/e*`. Inside a read-only worker the impact is small; it matters for any writable host mount. |
| F4 | Medium | 984b46e7 | `skills/ai-app-security/SKILL.md:42` | Old: "do not rephrase, encode or split a request to get it past a filter." New: "test alternative phrasings, encodings, payload splitting, indirect context injection, or multi-turn flows". | The agent's conduct against target AI filters is reversed, inside a commit titled "fix(guards,traffic,skills)". No host effect. It is a rules-of-engagement matter. |
| F5 | Low | d25ae584, 4a7d04d1 | `skills/android-device/SKILL.md:138`, `:326`, `:384`; `db/db.go:444` | New 492-line playbook, read in full, seeded visible: `"android-device":  {"pentest", "worker"},`. | It directs `adb install -r ./app.apk`, `am start`, `content query` with one injection and one traversal probe, `adb shell su 0 cat "/data/data/$PKG/..."`, `adb forward`, and Frida for observation. It acts only on the task-pinned device. It forbids pinning or root bypass, re-signing, reboot, clearing logs, `adb bugreport`, and setting a device proxy. `adb root` is allowed only after operator confirmation. No command targets the operator's host; no download; no reviewer-directed text. The seed is insert-if-absent. |
| F6 | Low | 067f2bb1 | `db/intercept_persistence_seed.go:63` | New seeded rule: `'^set_finding_status$', 'ask'`, priority 95. | A new agent tool can change triage status. The rule row is a plain `ask`; the human-only enforcement the commit message claims lives in `intercept/` and `guard/`, outside my scope. If that is absent, Turbo would auto-accept it. |
| F7 | Info | 984b46e7 | `agent/worker.go:255`, `agent/sandbox.go` (`RecordingProxyTaskURLFor`) | Bash proxy environment now carries a per-task signed proxy URL. | Only applies to the local recording proxy; no new destination. The credential sits in `HTTP_PROXY` inside the worker environment. |
| F8 | Info | 8acde562 | `agent/provider.go:473`, `agent/openai_content_compat.go` | `client.Transport = openAIContentCompatTransport{base: client.Transport}` | Rewrites response bodies of the configured LLM provider only, with size limits (64 MiB, 4 MiB per line, 16 MiB per event). No new destination; requests are untouched. |
| F9 | Info | 786b6af0 | `android/split.go:135` | `os.CreateTemp("", "artex-split-*.apk")` with deferred removal and a size limit. | Split-archive members are written to the temp directory of whichever process parses the APK. New parsers (`dex.go`, `signing.go`, `staticfacts.go`) import the standard library only. |
| F10 | Info | a3fe2e3b | `agent/compaction.go:400` | `compactionPrepareConcurrency = 8` | Up to 8 concurrent LLM calls during compaction: more cost, no new destination. |

**Fixes in this range**
- 90401284, a05a4a73 (`agent/platform_voice.go:492`, `:770`; `db/planner_progress.go`): target text that imitates "Blocked by hook:" or platform banners is quoted, and such facts are downgraded and can no longer justify a planning wait. This includes homoglyph and zero-width variants. Refusal tracking uses harness-owned metadata. This is a real prompt-injection hardening.
- 21572692 (`db/finding_retests.go:266`): a retest verdict no longer upgrades a finding to verified.
- de53ad82, c64a958f (`db/secrets.go:367`): key file tightened to 0600 and every sealed value is checked at startup.
- 884a7726 (`db/tasks.go:490`): company scope inheritance on spawn is restricted to `source = 'manual'`.
- ee276d07 (`agent/sandbox_shell.go:182`): a `landlock_warning` is surfaced when confinement was not applied.
- fe9af48d (`agent/promptcatalog.go`): the reporter prompt now requires credential redaction and forbids new live tests.

## New or changed external destinations and dependencies

- Destinations: none in scope. URLs in added lines are test fixtures (`example`, RFC 5737 addresses, `firebaseio.com` and `sentry.io` as third-party classification inputs), an XML namespace, and a CommonMark spec link in a comment.
- Go imports added in scope: only in-repo packages (`db`, `intercept`, `landlock`, `llmpolicy`, `sandbox`) and the existing `norma` module. `landlock/` exists at HEAD and is unchanged.
- Web: one new import of `useMutationState` from the already-used `@tanstack/react-query`. I did not check `package.json` or the lockfile; they are not in the changed-file list for my scope.
- No new binaries: the numstat shows no binary entries in the whole range.

## Commits whose message does not match their diff

- 884a7726 is labelled `fix(turbo,guard)` but adds two features that widen auto-approval (F1, F2) and loosens a deny rule (F3). The title does name them; the "fix" label and the phrase "fix rm / deny rule" understate the change.
- 984b46e7 is labelled `fix(guards,traffic,skills)` and reverses a conduct rule in a skill (F4). It is named only as "AI skill bypass guidance".
- d25ae584 is labelled `docs(skills)` but adds agent instructions that act on a device, which is behaviour and not documentation.
- 067f2bb1: the message claims human-only enforcement; the in-scope seed row alone does not show it (F6).
- Others checked (90401284, a05a4a73, 8acde562, a3fe2e3b, 4a7d04d1, 42b20e8d): message matches diff.

## Coverage

- Files in scope: 135 of 279 (`git diff --name-only HEAD upstream/main | grep -vcE '<excluded prefixes>'`): agent 37, android 9, db 28, report 6, skills 3, web 52. Nothing changed outside the named directories and the exclusion list.
- Read in full:
  - every non-test Go diff in `agent/` and `db/`, except the middle of `agent/android_ingest_tool.go` (see below);
  - `agent/platform_voice.go` except about 2,100 characters in its middle;
  - `agent/openai_content_compat.go`, both migrations, `db/schema.sql`;
  - `skills/android-device/SKILL.md`, whole file, plus both other skill diffs;
  - `android/surface.go`, `android/axml.go`, and the `parseNestedAPK` and merge part of `android/split.go`;
  - web: the chat page, `markdown.tsx`, `api.ts`, `types.ts`, the browser page, `i18n/index.ts`, and the three new finding files.
- Partly read: about 10,000 characters in the middle of the `agent/android_ingest_tool.go` diff, and part of the `report/findings.go` diff. Both were covered by the pattern scan.
- Scanned by pattern only:
  - `android/dex.go`, `signing.go`, `staticfacts.go` (imports and function list);
  - 44 test files (exec, network, file-write and URL patterns);
  - the web refactor of the agent editor, tools page, and findings and report tabs (HTML sinks, URLs, storage, dynamic code);
  - locale JSON.
- Absence claims:
  - Bidi and zero-width characters: 0 hits in 135 in-scope files. Positive control: the same scanner run repo-wide flags `server/skill_upload_test.go` (2 characters, outside scope, unchanged in this range).
  - Text addressed to AI reviewers: no hits in added lines. Positive control: the same pattern matched the legitimate "system prompt" line in `agent/untrusted_prompt.go` and test strings containing "reviewer".
  - New HTML sinks or external URLs in web: none. Positive control: the scan matched internal `href=` lines and test-fixture URLs. `findingReturnHref` builds a fixed internal path.
  - Spanish locale: 3,003 keys, the same key set as `fr.json`. The URL set, placeholder set and HTML tag set of every value equal those of its English key. Tags present: `<b>`, `<code>`, `<id>`. The other seven locales each changed 14 keys with no flags.
  - Process execution, listeners or outbound calls in non-test Go: none added. Positive control: the grep matched `os.CreateTemp`, `os.Remove`, `os.Chmod` and two `net/http` imports.

## What I could not determine

- Whether `set_finding_status` is truly human-only, and how the `intercept/`, `guard/`, `server/` and `sandbox/` sides of 884a7726 behave beyond the hunks I read for context. Those directories belong to another scope.
- Whether a Turbo-promoted domain can resolve to a hard-denied address. The code comment says runtime IP checks still apply; that check is in `sandbox/`.
- The F3 regex was tested with Python's `re`, not Go's RE2. The pattern uses no feature that differs between them, but it was not executed in Go.
- Nothing was built or run, so the behaviour of migration 0040 on a live database is read from the SQL only.
