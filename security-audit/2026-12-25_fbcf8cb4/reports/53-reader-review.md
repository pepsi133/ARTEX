<!-- Raw report of a read-only audit subagent (claude-sonnet-5-6). Scope 53-reader-review: reader review, f72dd7bb to upstream/main fbcf8cb4. See ../REPORT.md for the cross-checked conclusions. -->

# Reader review of `security-audit/2026-12-25_fbcf8cb4/`

**Fix first: the report is unfinished.** Section 8 reads `REVIEW_SECTION_PLACEHOLDER`. The README reads `Reviews: REVIEWS_PLACEHOLDER Section 8 of the report gives the results`, and it says the review steps finished. I cannot tell whether anyone challenged the findings. The report cites report 51, an adversarial review, but the README lists scopes only up to 50.

## 1. Bottom line

1. The agents saw no malware in what they read, and the update can be taken under the listed conditions, but no human checked any of it.
2. The main new risk is that a steered agent can change or delete data on in-scope hosts through seven tools that no ask or deny rule sees (V1); traffic capture saved as off removes them.
3. The older High findings H1 to H6 stay open, Podman users have an isolation gap (V3), and shared-host targets need manual block rules (V2).

Where the report made this hard:
- H1 to H6 first appear in section 6 and are never described. Section 1 should say: "Six High findings from the full audit remain open, except where an earlier update reduced one: [one line each]."
- The conditions are split over two reports, plus "the conditions of the three earlier reports". Print one complete checklist here.
- "One base finding became worse" is followed by V2, which also reads as worse.
- "Baseline" is defined only in the old report.

## 2. Text that needs the author's context

| Where | Problem | Proposed rewrite |
|---|---|---|
| Header, "Finding IDs" | H, N, U and V number series | "H = full audit, N = 22 December review, V = this review. U = raw agent notes; you can skip them." |
| §1 | "baseline" | "These risks assume a disposable virtual machine whose network firewall allows only the engagement scope and the LLM endpoint." |
| V1 | "permission function always allows", "target gate", "login guard", "mutation lease", "stateful guard" | "The tools never ask. Scope limits and lockout protection still apply." |
| V1 | "match target `tool_name`", "existing names plus all seven" | Give the full `GET` and `PUT` commands, with authentication. |
| V2 | "CONNECT tunnel", "segment firewall" | "Commands could already send any Host header through a tunnel." |
| V3 | "checked on reuse" | "Podman never isolated these networks. The update stops detecting this." |
| V7 | "every host in play looks banned" | "The task pauses when all its active targets seem to refuse requests." |
| V9 | "confined root", "no-follow flag", "mode 3775", "sticky bit" | "A leftover symbolic link from an earlier task can redirect a file write inside the virtual machine." |
| V11 | "a refused target no longer stops the loop" | "With Turbo on, ARTEX now decides each target of a command, even after it refuses one." |
| V12 | "capability path grows from 4 to 8 steps" | "The planner now chains up to eight attack steps." |
| V14 c, d | `sqlmap -d`, "mutation lease" | State the consequence, or drop the item. |
| §3 | "A hook holds the planner to its role", "bypass mode" | Say what the planner can no longer do. Say that ARTEX turns off most of Norma's permission prompts. |
| §7 | "positive control" | "For some 'not found' results, the agents did not confirm that the search could find anything." |

**Data leaving the network (§5).** The table is the best part, but it shows only changes and does not give the whole picture. Gaps:
- The LLM provider receives captured credentials and cookies (N4). "As before" hides this.
- The proxy pool (V14 b) can send all target traffic through a third party. It has no row.
- An OTLP collector receives spans even without content capture. The table shows only the content case.
- Notification channels are missing.
- "Or with the sandbox off" ignores that the baseline firewall still blocks these hosts.
- §1 counts "two fixed outbound hosts", but V4 names crt.sh, urlscan and Shodan.

Proposed lead text: "With default settings and the baseline firewall, engagement data goes to your LLM provider and the targets. It includes captured credentials unless you turn capture off. All other rows need your action or are blocked." The author must verify this.

## 3. Gaps

**Stated:** no human check; no execution; unchanged code relies on earlier reports; test files only pattern-searched; eight locale files and one hunk partly read; Norma unchanged files, go-mitmproxy and most new skill text unread; no vulnerability scan; images not verified; panel access not reviewed; Kubernetes not concluded; Podman, Host override, migrations, upgrade and prompt injection untested.

**Expected but not stated (proposed text):**
- "We did not assess who maintains upstream, whether commits are signed, or whether history was rewritten."
- "We did not review authentication or authorization of panel endpoints." Report 51 finds no route change, so say that too.
- "We did not test whether target-supplied content can run script in the web UI."
- "We did not check how long credentials stay in the database, in backups or in exports."
- "We did not test rollback. Restore the snapshot if the upgrade fails."
- "ARTEX may not give a complete audit trail of requests. With capture off, we found no record of a changed Host header." This matters because V1's simplest fix turns capture off. State that trade-off in V1: evidence for the client report is probably lost.
- "Block rules for neighbouring sites cover only names you know. Exclude a shared host if the client cannot accept this." Also say whether HTTPS through a tunnel allows a different server name or Host.

## 4. Guarantee and clean-bill wording

The disclaimer is plain, early and good: "This review does not guarantee that the tool is safe."

| Sentence | Proposed rewrite |
|---|---|
| "they saw no malware: no backdoor, no phone-home, no hidden download and no persistence" | "Static reading of the changed non-test files showed no sign of these. This does not show that none exist." |
| "**The agents saw no malware by static reading. You can take the update under the conditions of section 6.**" | "Six High findings remain. If you accept them, apply section 6 before you update." |
| "Docker is not affected." / "No action on Docker." / "Docker behavior did not change." | "We saw no change for Docker. Nobody tested it." |
| "It does not leave the scope by this alone." | "We found no route out of scope through these tools alone." |
| "A hostile target alone cannot do it." / "No code execution." / "This affects the report, not the host." | Prefix each with "We found no way to…". |
| "The network policy enforces the scope." | "The network policy is designed to enforce the scope." |
| "no new network destination, dependency, process start or encoded content" | "The agent saw none in the 15 changed files." |
| §3 "Changes that reduce risk" | "Changes intended to reduce risk (read, not tested)". |

## 5. Proportion against the baseline

The report contains no "never" instruction. These are the absolute actions:

| Action | Covered by baseline? |
|---|---|
| V3 "**Required** on Podman… use Docker, or block traffic" | Partly. The segment firewall stops a forwarder from leaving the segment scope. It does not protect a narrower task scope or the disposable machine. **Recommended** fits, unless the task scope is narrower than the firewall. |
| V10 "leave content capture unset" (Required) | Yes, the firewall blocks an external collector. An internal collector stays reachable if allowed. |
| V13 "keep `ARTEX_SANDBOX=required`" | Yes, it is the default and old condition 1. A Low finding marked Required confuses; write "Already covered". |
| "do not add `raw.githubusercontent.com` to a task scope" | Mostly; the firewall blocks it unless someone opens it. |
| "Keep the OSINT hosts out of the scope" | Mostly, for the same reason. |
| "leave content capture unset unless you own the collector" (condition 13) | Ownership is the wrong test. Use "unless the engagement allows it". V10 and the tier definition say different things. |
| `ARTEX_TASK_EXTRA_HOSTS` "Leave it empty" | No. Proportionate. |
| "Build from source" | No. Proportionate, but it is missing from the numbered conditions except through old ones. |

V1's "Required when systems in scope are fragile or hold data that must not change" covers nearly every internal test. Say "Required unless the client accepts unapproved changes and deletions."

## 6. Structure, consistency and style

- Fill both placeholders.
- Conditions jump from 2 to 10. A reader cannot see that 1 and 3 to 9 include Turbo off and keeping the LLM judge off.
- §7 says the baseline is Docker Compose, yet Podman gets a Required condition. Say whether Podman is supported.
- §1 lists N4 and N5 as remaining risk but omits N2, where the report says an overlapping scope range still opens a Docker network.
- §4 "New defaults that do not" includes `cve_lookup`, which contacts GitHub when the sandbox is off.
- V14 bundles thirteen unrelated items in one cell. Split the items that need action.
- Finding cells are walls of text. Use "What happens / Who is affected / Do this", and move evidence to an appendix.

**Worst style cases:**
- V1 "Controls that still apply: …" is a long chain of undefined controls. Split it into a list.
- Tier definition, "Required: without it, …": "Required means that skipping it risks one of three outcomes." Then list them.
- §1 "A name that resolves… unless a scope range covers it": "The panel now refuses metadata addresses. It also refuses names that point to itself, unless your scope includes them."
- Passive or unclear actor: "the call fails before DNS" (the egress policy refuses it); "Such an exchange is refused as better proof" (ARTEX refuses it); "Nobody tried these rule changes" (we did not test them).
- "`docker-compose.ghcr.yml` and `install.sh` are unchanged in their download behavior" conflicts in tone with V14 (k). Say: "Their downloads did not change. The compose file gained one variable."
