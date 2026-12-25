# Security audits

## Latest report

[2026-12-25_fbcf8cb4/REPORT.md](2026-12-25_fbcf8cb4/REPORT.md): review of the 188 upstream commits `f72dd7bb..fbcf8cb4`. It builds on the review of the 195 commits before them in [2026-12-22_f72dd7bb/REPORT.md](2026-12-22_f72dd7bb/REPORT.md), on the review of the 42 commits before those in [2026-12-17_9c5069c6/REPORT.md](2026-12-17_9c5069c6/REPORT.md) and on the full audit in [2026-12-17_e9d4217e/REPORT.md](2026-12-17_e9d4217e/REPORT.md). Read the full audit first.

## All audits

Each audit has its own folder, named `<date>_<commit>`: the date of the audit and the short id of the commit that it covers. For a review of a range of commits, the id is the head of the range.

The table lists the newest audit first. The order number decides which audit is newer, also when two audits share a date.

| Order | Folder | Date | Commit | Scope |
|---|---|---|---|---|
| 4 (latest) | `2026-12-25_fbcf8cb4/` | 2026-12-25 | `fbcf8cb4` | Review of the 188 upstream commits `f72dd7bb..fbcf8cb4`, on top of the three audits below. Lab tests of V1, V2 and V3: [`2026-12-25_fbcf8cb4/ADDENDUM-lab-tests.md`](2026-12-25_fbcf8cb4/ADDENDUM-lab-tests.md). |
| 3 | `2026-12-22_f72dd7bb/` | 2026-12-22 | `f72dd7bb` | Review of the 195 upstream commits `9c5069c6..f72dd7bb`, on top of the two audits below. |
| 2 | `2026-12-17_9c5069c6/` | 2026-12-17 | `9c5069c6` | Review of the 42 upstream commits `e9d4217e..9c5069c6`, on top of the full audit. Also holds the study of features removed or withheld, mainly for safety ([`2026-12-17_9c5069c6/removed-features/00-removed-for-safety.md`](2026-12-17_9c5069c6/removed-features/00-removed-for-safety.md)). |
| 1 | `2026-12-17_e9d4217e/` | 2026-12-17 | `e9d4217e` | Full static audit of this fork before first use. |

## Removed features and forks

The study of features removed or withheld from the public ARTEX, mainly for safety, is in `2026-12-17_9c5069c6/removed-features/`:

- [00-removed-for-safety.md](2026-12-17_9c5069c6/removed-features/00-removed-for-safety.md): the ranked summary. Start here.
- [01-history-and-branches.md](2026-12-17_9c5069c6/removed-features/01-history-and-branches.md): evidence from git history and branches.
- [02-dangling-references.md](2026-12-17_9c5069c6/removed-features/02-dangling-references.md): evidence from references left in the code.
- [03-docs-and-public-sources.md](2026-12-17_9c5069c6/removed-features/03-docs-and-public-sources.md): evidence from documentation and public sources.
- [04-forks-and-copies.md](2026-12-17_9c5069c6/removed-features/04-forks-and-copies.md): removed items found again in GitHub forks and copies.
- [90-adversarial-review.md](2026-12-17_9c5069c6/removed-features/90-adversarial-review.md), [91-correction-check.md](2026-12-17_9c5069c6/removed-features/91-correction-check.md), [92-forks-spot-check.md](2026-12-17_9c5069c6/removed-features/92-forks-spot-check.md): the reviews.

[forks/README.md](forks/README.md) lists forks and copies that add tools or features outside upstream, in a readable form. Treat every repository in it as untrusted.

## Branches of this fork

State on 2026-12-25. This section is for people and for AI agents that work on a clone.

| Branch | Content | Review state |
|---|---|---|
| `main` | The upstream code at the newest reviewed upstream commit, plus this directory and the notice at the top of `README.md`. No product file differs from upstream. No tool from another fork is added. | This is the audited branch. The audits in this directory cover it, within their stated limits. |
| `feat/turbo-default-off` | Three product commits on top of `main` at `a0ebc23e`, which holds upstream `fbcf8cb4`. Commit `7509523d` makes Turbo off by default for new tasks and chats. Commit `24c43388` adds an operator switch that turns Turbo on for the MCP server (`ARTEX_MCP_SERVER_TURBO`) and for `scripts/benchmark/run_bench.py` (`--turbo`). Commit `2af95d94` sets the default of the column `conversations.turbo` to false, switches Turbo off once at the upgrade for existing chats and tasks (settings flag `turbo_default_off_reset_v1`), and makes `scripts/xbow_bench.py` send `turbo` false unless `--turbo` is given. | Not part of an audit. Agents wrote the commits. Two reviews by agents, no human check. On 2026-12-25 the branch at `2af95d94` passed these steps in an isolated VM: `go build`, `go vet`, the Go tests of the packages `db`, `server` and `cmd/artex-mcp-server` with the race detector, and the Python tests. Not run at `2af95d94`: the tests of the package `intercept`, the web tests, and an upgrade of a database with real data. The other Go test packages did not run either. |
| `security-audit/2026-12-17` | An old work branch of the first audit. `main` contains all of it. | Superseded. Use `main`. |
| `audit/<date>_<commit>` | A work branch of one audit, if present. It changes only this directory. | Merged into `main` when the audit is done. |

Limits of `feat/turbo-default-off`:

- `spawn_task` copies the Turbo setting of its caller. A task or chat with Turbo on thus creates new tasks with Turbo on.
- The first start after the upgrade switches Turbo off once for every existing task and chat. A choice that an operator made before the upgrade is reset too. Switch Turbo on again where you want it. Later starts keep that choice.
- An unattended task that is running at the upgrade loses Turbo. Its approval requests then wait for a human, or until their timeout if they have one.
- An API client that omits the `turbo` field now creates a task with Turbo off. Its approval requests wait for a human, or until their timeout if they have one.
- Stop all old ARTEX instances and back up the database before the upgrade. An old instance that still runs can create tasks and chats with Turbo on after the reset, and the reset does not run again. Commands such as `-rotate-secrets` also apply the reset if it is still pending.

No branch of this fork carries tools, skills or features from other forks. [forks/README.md](forks/README.md) only lists such forks, as untrusted references. If such a branch is added later, it will be named `tools/<name>`, it will be listed here, and it will not be covered by an audit unless a row of this table says so. Treat every branch that this table does not list as unreviewed.

## Audited code and this fork

The folder names use the upstream commit id of the code that the agents read. The commit ids of this fork differ, because the fork adds its own commits on top of upstream.

| Audit | Audited code (upstream commit) | Fork reference |
|---|---|---|
| `2026-12-17_e9d4217e/` | `e9d4217e` | The fork's `main` was this upstream commit itself. |
| `2026-12-17_9c5069c6/` | `9c5069c6` | Tag `audited/2026-12-17_9c5069c6` on the merge commit `b267809c` |
| `2026-12-22_f72dd7bb/` | `f72dd7bb` | Tag `audited/2026-12-22_f72dd7bb` on the merge commit `c4b03d79` |
| `2026-12-25_fbcf8cb4/` | `fbcf8cb4` | Merge commit `12025b67` on `main` |

Apart from the audited code, the fork's `main` adds only this directory and the notice at the top of `README.md`. To check this on a checkout of `main`, run the command below. It must print nothing:

```
git diff --stat fbcf8cb4 HEAD -- . ':!security-audit' ':!README.md'
```

Then run `git diff fbcf8cb4 HEAD -- README.md`. It must show only the added notice at the top.

The script `verify-fork.sh` in this directory does both checks in one step. It also checks that the fork contains the audited commit, and that the commit is in `upstream/main` if you have that remote. It uses only git and standard shell tools, and it runs no repository code. Run it from the repository root:

```
sh security-audit/verify-fork.sh fbcf8cb4
```

It ends with `RESULT: PASS` or `RESULT: FAIL`.

When you merge later upstream commits, review them in a new folder named with the new upstream head. Then use that commit id in the command.

## Disclaimer

These audits are a best-effort review by AI agents. They read the source without running it, except for the lab tests that the table above names. No human has yet checked the code or the findings. They give no guarantee that the tool is safe, now or after any update.

Treat this whole repository, and every image and dependency that it pulls, as potentially malicious. The audits are an attempt to give the industry a version of ARTEX with a documented review. They do not certify it.

The tool can harm its users in ways that these audits cannot detect, for example:

- code that the agents only searched with patterns or did not read
- third-party code, prebuilt images and downloads at build time
- the behavior of the LLM when target content holds a prompt injection
- later upstream updates that no audit here covers.

Each report lists what it did not cover and the conditions for use. Read them before you run the tool, and run it only in an isolated machine.

When you take later upstream commits, add a new folder for their review. Do not rewrite an old folder, except to correct an error, and say so in the commit message.

The skill in [skill/fork-security-audit/](skill/fork-security-audit/SKILL.md) describes the whole audit flow for the next run. To use it in Claude Code, copy that folder to `~/.claude/skills/` and type `/fork-security-audit`. Copy it again after each update of this fork, once step 1 of the skill shows that only your own commits changed it.
