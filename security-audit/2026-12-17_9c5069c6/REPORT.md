# Review of the 42 upstream commits after the audited fork

| | |
|---|---|
| Reviewed range | `e9d4217e..9c5069c6` (`upstream/main` of `BaaRai/ARTEX` on 2026-12-17), 42 commits, 279 files |
| Base audit | `../2026-12-17_e9d4217e/REPORT.md`, the full static audit of commit `e9d4217e` |
| Review date | 2026-12-17 |
| Method | Static reading of the diffs only. No file of the repository was executed, built, installed or tested. |

> **What this review means.** AI agents read the changes that the 42 commits make on top of the audited commit `e9d4217e`. They found no malware in these changes. They found changes that weaken the approval model, listed in section 1.
>
> **What it does not mean.** This is not a full audit of commit `9c5069c6`. It relies on the base audit for all code that the 42 commits do not change, and it inherits all limits of that audit (section 6 of the base report). It does not guarantee that the tool is safe. No human has yet checked the findings.

Finding IDs such as H6 and M4 refer to the base audit.

## 1. Result

Range: `e9d4217e..9c5069c6` (`upstream/main` on 2026-12-17), 42 commits, 279 files. Three agents read the diffs. Reports: `reports/12-upstream-infra-deps.md`, `reports/13-upstream-server-sandbox.md`, `reports/14-upstream-agent-db-web.md`.

**Result: the agents found no malware, no hidden destination, no new binary and no change of the Norma pin. But one commit weakens the approval model and lets an agent widen its own network scope. Take the update only with the conditions below.**

| Change | Commit | Effect |
|---|---|---|
| **Chat Turbo, on by default** | `884a7726` | Migration 0040 adds `turbo BOOLEAN NOT NULL DEFAULT true` to conversations. Every existing and new chat then auto-accepts "ask" rules and target-gate requests. Deny rules and human-only rules still hold. |
| **Turbo tasks approve their own egress scope** | `884a7726` | In a Turbo task, scope rows that the agent requests, and every asset that a worker records (`AddAutoScope`, `agent/worker.go:644`, `agent/tools_insert.go:441`), become operator-approved with no human. Only these are refused: `0.0.0.0/8`, `127.0.0.0/8`, `169.254.0.0/16`, the cloud metadata addresses, `::/128`, `::1/128`, `::ffff:0:0/96`, `fe80::/10`, the management-overlay prefixes and their NAT64 forms (`sandbox/never.go:16-17`), and block rules. Domains are checked against block rules only. Company, ICP, keyword and app rows are promoted with no check (`db/turbo.go:290-291`). Private ranges (10/8, 172.16/12, 192.168/16) can be promoted and then reach egress. Hostile target content can steer the agent to do this. The update keeps Turbo on by default for new tasks (H6 in the base audit), so this applies to every task that the operator does not switch off. |
| **The `rm` deny rule is narrower** | `884a7726` | The rule "Delete critical system directories" now denies only `/`, `/*` and the named system trees such as `/etc`. The old rule matched every `rm` on an absolute path. Most `rm -rf` spellings stay denied by the rule "Recursive force delete" (upstream `db/db.go:474`). "Destructive system commands" (upstream `db/db.go:781`) matches only when the flags come directly before a path that starts with `/`. No enabled deny rule matches `rm -r` without `-f`, plain `rm`, or `rm -r /home -f` (flag after the path), on `/home`, `/opt`, `/mnt`, `/workspace` or on root-wide globs such as `/*/`, `/?*`, `/[a-z]*`, `/e*` and `/{etc,usr}`. The seed rewrites the rule only in rows that still carry the unmodified old pattern (upstream `db/db.go:1053-1054`). |
| A skill reverses a conduct rule | `984b46e7` | `skills/ai-app-security` now tells the agent to try filter bypass phrasing against target AI applications. This is a rules-of-engagement matter. |
| New Android device skill, visible by default | `d25ae584`, `4a7d04d1` | It acts on an attached device with `adb` and Frida. No command targets the host. |
| Opt-in OpenTelemetry export | `b6d2c1b2` | Off unless `OTEL_EXPORTER_OTLP_ENDPOINT` or the traces variant is set. Compose reads these from the shell, so an exported variable turns it on. 16 new Go modules. Prompts and keys are not exported. Reply text needs a second switch. |
| Opt-in headed browser | `e08bdb61` | Off by default. If on, an agent-driven Chromium gets the X display of the operator. |
| **Fix:** Landlock applied to worker commands | `ee276d07` | Partly closes M4 of the base audit. The default `enforce` does not fail closed. `ARTEX_LANDLOCK=required` does. Rebuild all images together. |
| **Fixes:** key file modes, exec stream isolation, prompt-injection hardening, architecture check, finding status needs human approval | `de53ad82`, `c64a958f`, `96b7b5d9`, `90401284`, `a05a4a73`, `b2c5a4c6`, `067f2bb1` | Reduce risk. |

Conditions for the update. Each starts with its tier, as defined in section 3 of the base report:

1. **Required** when no firewall on the network segment holds the scope, otherwise **Recommended:** after the migration, set Turbo off on every chat and task. The task default stays on after the update, unless you merge the branch `feat/turbo-default-off`. Gain over the baseline: a Turbo task can approve its own egress scope, private ranges included.
2. **Optional:** add your own deny rule for `rm -r` and plain `rm` on top-level directories. The deletions stay inside the virtual machine, but they can remove task files under `/workspace`.
3. **Required:** set no `OTEL_*` variable in the shell or in `.env`, unless the collector is yours. Traces go to that endpoint, and engagement data must not reach a party that the engagement does not allow. **Recommended:** leave `ARTEX_BROWSER_HEADED` unset.
4. **Required** if you rely on this review: rebuild the panel, runner, worker and egress-proxy images together. **Optional:** set `ARTEX_LANDLOCK=required`. It is a second layer over the container settings.
5. **Recommended:** check the new `go.sum` lines against the Go checksum database on a networked machine. This review did not.
6. **Recommended:** keep GitHub Actions off on the fork, or keep its secrets empty and its workflow token read-only (section 3).

Not checked for the update: the content of the 16 new Go modules, and the Landlock package itself.

## 2. Turbo and private ranges: answers to operator questions

The operator asked whether the Turbo concerns above are valid, and how to take the update safely. One read-only agent answered from the code at both commits (`reports/24-turbo-private-ranges.md`). No second agent checked these answers. Treat them as unverified until one does.

- **The concerns are valid.** In a Turbo task, the agent can get 10/8, 172.16/12 and 192.168/16 approved for egress with no human. Migration 0040 turns Turbo on for every existing chat. Chats started by automation triggers are always Turbo on. Tasks that an agent creates copy the Turbo setting of their parent.
- **No global Turbo setting exists.** You can switch Turbo off per task (form, API or task overview) and per chat (chat header or API). A change of the column default in SQL has no effect, because the code always passes a value.
- **Global CIDR block rules** for the private ranges stop Turbo from approving them, and they also make the egress proxy refuse those ranges. They therefore also block your own internal testing of those ranges.
- **Skipping commit `884a7726` is possible but fragile.** If you skip it, still take its migration file `0040_conversation_turbo.sql` unchanged. Otherwise a later upstream migration stops the panel from starting. Never add local migration files.
- **Recommendation of the agent:** take all 42 commits, then set Turbo off on every chat and task, and enforce scope with a firewall outside the tool.
- **Local change.** The branch `feat/turbo-default-off` of the fork, based on `9c5069c6`, is meant to make Turbo off by default for new tasks, new chats, automation chats and spawned tasks without a parent setting. It does not change existing rows, so after the migration you still switch Turbo off on existing chats. Its commit message says what it changes and how it was checked.

## 3. GitHub workflows of the fork

One read-only agent read the workflow files at both commits (`reports/25-ci-workflows.md`). The lead checked the fork settings through the GitHub API.

- A push to `main` starts `ci.yml` if Actions are on. It builds and runs the repository's Go tests and shell scripts on a GitHub runner. It publishes nothing and uses no secret. Some of its jobs get the default workflow token of the fork.
- `bot.yml` runs on issues and pull requests. Without the secret `DEEPSEEK_API_KEY` it exits before any external call.
- `release.yml` runs on a `v*` tag push. It can create a release and a GHCR package with the built-in token, without any secret.
- The 42 commits change only `ci.yml` (job split, a new image source `public.ecr.aws`) and `bot.sh`. Triggers and secrets stay the same.
- State on 2026-12-17: the fork had no secrets, variables or environments. The owner turned Actions off for the fork.

## 4. Removed or withheld features

A separate study asks which tools and features were removed or withheld from the public ARTEX, mainly to make it safer for a broad audience. Start at `removed-features/00-removed-for-safety.md`. One agent wrote it in a Herdr pane. An independent reviewer tried to break it (`removed-features/90-adversarial-review.md`), and a third agent checked the corrections (`removed-features/91-correction-check.md`). The author applied all findings. It replaces the first study of the base audit. A search of GitHub forks and copies (`removed-features/04-forks-and-copies.md`, spot-checked in `92-forks-spot-check.md`) found several removed items again. `../forks/README.md` lists the forks and copies that add features outside upstream.

## 5. Coverage and limits

- Three agents read the diffs of the 42 commits (reports 12 to 14). They did not read the unchanged code again.
- The adversarial review of the base audit (attempt A7, base report section 8) and the checks in base reports 20 to 22 tested the statements on commit `884a7726`. The `rm` row and the refused address list come from those checks.
- Not checked: the content of the 16 new Go modules, the Landlock package, and the new `go.sum` lines against the Go checksum database.
- Reports 24 and 25 come from one agent each, with no second check.
- Raw reports 16 and 20 to 22 of the base audit refer to "section 5" of the base report. That section moved here as section 1.
