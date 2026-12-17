# security-audit

Audit trail for the review of this fork before its first use. Branch `security-audit/2026-12-17`, based on the audited commit `e9d4217e`. This branch changes no product file. It only adds this directory.

| Path | Content |
|---|---|
| `REPORT.md` | The consolidated audit report: result, findings, conditions for use, the review of the 42 commits that upstream published after the audited commit, coverage and limits. Start here. |
| `reports/` | Raw reports of the audit agents, numbered by scope. |
| `removed-features/` | A separate study of features, tools and instructions that were probably removed or withheld before publication. Not part of the audit. |

## How it was produced

- Tool: Claude Code. The lead session (Claude Mythos 5.2) planned the work, started the agents and wrote the first version of `REPORT.md`. For the final steps, the operator handed the audit to a new lead session on Claude Opus 5.5. That session ran reports 16 and 19 to 23, revised `REPORT.md`, wrote section 8 and made the commit.
- The repository was treated as untrusted. Nothing in it was executed. The lead session read repository content only through subagents.
- Audit agents: read-only agents (no file edit tools), one per scope. Reports 00 to 15 ran on Claude Fable 5.2. Reports 16 to 23 ran on Claude Opus 5.5.
- Web research: one agent with web access and no disk access.
- Removed-features study: three agents on Claude Opus 5.5 at medium effort, each with write access to one file in `removed-features/` only. The operator asked for Opus 5.0. The agent tool offered no way to select it, and it resolved the `opus` option to Opus 5.5.
- External data fetched as data, never executed: the Norma module zip from `proxy.golang.org` (hash checked against `go.sum`), three wheels and metadata from PyPI (hashes checked against the lock file), repository metadata from the GitHub API, and `upstream/main` by `git fetch`.
- An independent agent then tried to break the conclusions of `REPORT.md` (report 16). Three more fresh agents checked each passage that changed because of it (reports 20 to 22). A last agent read the report as an outside security specialist (report 23). Section 8 of the report gives the results.

Identifiers of the audit machine (home paths, host names, session identifiers, email addresses) are replaced by placeholders, because this repository is public.
