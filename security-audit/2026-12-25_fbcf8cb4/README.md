# Review of upstream commits up to fbcf8cb4 (2026-12-25)

Audit trail for the review of the 188 upstream commits `f72dd7bb..fbcf8cb4`. The review changes no product file. It builds on `../2026-12-22_f72dd7bb/`, on `../2026-12-17_9c5069c6/` and on the full audit in `../2026-12-17_e9d4217e/`.

| Path | Content |
|---|---|
| `REPORT.md` | The consolidated report: result, findings, conditions for the update, coverage and limits. Start here. |
| `ADDENDUM-lab-tests.md` | Results of the lab tests of V1, V2 and V3 on 2026-12-25, with a correction to V3. The tests ran in a disposable virtual machine after the review. |
| `lab/` | The test code of these lab tests, for a disposable virtual machine only. |
| `reports/` | Raw reports of the agents, numbered by scope. Numbers continue from the earlier audits. |

## How it was produced

- Date: the agents read the code and the review steps finished on 2026-12-25.
- Tool: Claude Code. The lead session (Claude Mythos 5.2) planned the work, started the agents, wrote `REPORT.md` and made the commits. It followed the skill in `../skill/fork-security-audit/`.
- The repository was treated as untrusted. Nothing in it was executed during the review. The lab tests came later. The lead read repository content only through subagents, except the `go.mod` and `go.sum` lines that it compared with public sources, and file names and line counts from git.
- Scope agents: read-only agents, one per scope. Reports 42 to 46 (infrastructure, server, agent core, security controls, traffic) ran on Claude Opus 5.6. Reports 47 and 48 (database and notifications, web and skills) ran on Claude Sonnet 5.6.
- Module diff: report 49 (Norma v0.4.14 to v0.4.15) ran on Claude Opus 5.6.
- Open questions: report 50 ran on Claude Opus 5.6.
- Reviews: an adversarial review (report 51 on Claude Mythos 5.2), two verification rounds for the passages that changed (reports 52 and 54 on Claude Opus 5.6), and a reader review (report 53 on Claude Sonnet 5.6). Section 8 of the report gives the results.
- The agents read the head commit in a detached work tree and the diffs through git. That work tree is not part of this repository.
- External data fetched as data, never executed: `upstream/main` by `git fetch`, the module archives of `github.com/BaaRai/Norma` v0.4.14 and v0.4.15 from `proxy.golang.org`, and the `sum.golang.org` record of v0.4.15. The lead computed the `h1` hash of both archives with its own script and compared it with `go.sum`.

Identifiers of the audit machine (home paths, host names, session identifiers, email addresses) are not written here, because this repository is public.
