<!-- Raw report of a read-only audit subagent (claude-sonnet-5-6). Scope 41-reader-review: reader review of README.md and REPORT.md, 9c5069c6 to upstream/main f72dd7bb. See ../REPORT.md for the cross-checked conclusions. -->

# Reader review of REPORT.md

## 1. Bottom line

The AI agents found no malware in what they read of the 195 commits, but this is a static, partial reading that no human checked. The update lets a steered agent send raw requests that skip the approval rules, and unless I saved the settings off, it records traffic that can reach my LLM provider. I would take it only with the scope firewall, capture saved as off, Turbo off and no scope range that overlaps a Docker network.

Where the report made this hard:

- Section 1 says "under the conditions of section 6", but that section mixes Required, conditional and Recommended items. Item 9 has no tier.
- "Without them, the update gives the agent two request tools..." is not accurate for every condition. The firewall does not change either effect. A saved "off" (N4) prevents both.
- No place gives one short list of exact steps. N4 says "save both settings as off" without saying where or how.

## 2. Text that needs the author's context

| Text | Problem | Proposed rewrite |
|---|---|---|
| "H6", "U30-1", "base finding on commit `884a7726`" | Needs older reports | "A problem from the first full audit (H6): Turbo is on by default." |
| "IDs N1 to N16" next to ask, deny, human-only rules | Rule types are not defined | "Ask rules wait for a human. Deny rules block the call." |
| "origin-form path inside `raw_wire`" (N1) | HTTP jargon | "a path such as `/users/1` in the request line of the raw text" |
| "A per-host mutation lease applies when the stateful guard is active" | Two unexplained terms | "An optional guard lets only one task at a time change data on a host. It does not ask for approval." |
| "absolute-form request", "empty route" (N2) | Internal | "a request that names a full URL, which the recording proxy forwards with no task policy" |
| "desync fields" (N3) | Unexplained | "the fields for request smuggling tests" |
| "goal-seeded", "anchor for Turbo promotion", "pins targets" (N6, N7, section 3) | Internal | "Turbo can approve more hosts below a row that already exists." |
| "freeform mode and fail action" (N13) | Settings are not explained | Name the settings as the panel shows them. |
| "Dreamer", "intent", "JEPA", "noise profile", "wrap-up", "greybox-source", "OOB", "DNSLog", "Norma", "GHCR" | Not in Terms | Add one line each to Terms. |
| "The fork branch `feat/turbo-default-off`" (N5) | Means nothing outside the team | "Our team has an untested patch for an older version. Do not use it yet." |
| "READER_RESULT" (section 8) | Unfilled placeholder | Insert the result, or delete the row. |
| "lead followed the second", "floors are listed" (section 8) | Process talk | "The report rates N6 Low when a scope firewall is in place." |

**Data that leaves the network.** Section 5 is a good table of changes, but it does not answer the question alone.

- It defers all unchanged destinations to the base reports. A reader needs the full list here.
- It does not say that ordinary agent work sends command output and target responses to the LLM provider, if that is true. I expect it is. In that case, condition 3 is not enough: capture off does not stop credentials in command output from reaching the provider. Please confirm and state this.
- The baseline allows only the scope and the LLM endpoint. So LINE cannot work, and the report does not say so.
- "Callback hits: Nobody" hides that targets need an inbound path to the listener.

Proposed text: "Even with capture off, the agent sends what it reads, including target responses and command output, to your LLM provider. Do not use a provider that the engagement does not allow."

## 3. Gaps

**Stated:** no run-time test, no human check, test files only searched, unchanged code not read again, `goldmark`, Norma, go-mitmproxy and Playwright MCP not read, regex tested in Python, some files read in part.

**Expected but not stated:**

| Gap | Proposed text |
|---|---|
| Known vulnerabilities in dependencies | "We did not run a vulnerability scan on Go, npm, Python or image packages." |
| Published images | "We did not check that published images match this source. Build from source." |
| Fixes not tried | "Nobody tried the rule changes or settings in this report. Test them against a lab host first." |
| Upgrade and rollback | "We did not test the migrations or a downgrade. Take a snapshot before the update." |
| Panel exposure | "Restrict who can reach the panel. The baseline firewall does not say this." (The baseline covers outbound traffic only.) |
| Unchanged risks | "Open High findings of the earlier audits: [list]." Without this list I cannot judge the total risk. |
| Model behavior | "We did not test prompt injection by a hostile target." |
| Later commits | "This review says nothing about commits after `f72dd7bb`." |

## 4. No guarantee

Yes. The box before section 1 says plainly and early: "It does not guarantee that the tool is safe." It comes after a long reassuring paragraph. Move that sentence to the first line of the box, and repeat it in section 1.

| Sentence that reads as a clean bill of health | Rewrite |
|---|---|
| "They found no malware in these changes: no backdoor, no phone-home, no hidden download, and no new fixed outbound host..." | "By reading only, the agents saw no backdoor, hidden download or new fixed host in the parts that they read." |
| "**The agents found no malware. You can take the update under the conditions of section 6.**" | "The agents saw no malware by static reading. The conditions of section 6 lower known risks. They do not remove all risk." |
| "The defaults are safe." (N13) | "With the default settings, this case does not occur." |
| "the agents found nothing of value that a grant newly opens" (N8) | "The agents saw no sensitive file there. They did not run the image." |
| "They add no download." and "No install script was added." | Add "as far as the diff shows". |
| "The new panel routes all require a session." | "In the code, each new panel route checks for a session. Nobody tested this." |
| "The 195 commits add no fixed third-party host that the tool contacts by itself." | "The agents saw no such host. They did not watch network traffic." |
| "The agents found no text that addresses a reviewer or auditor." | "The agents' searches found no such text except test fixtures." |
| "No finding overturned. No malware claim falsified." | "The reviewers did not disprove a finding. They checked only some of the code." |

"They found nothing hostile, by search and partial reading only" is well qualified. Keep it.

## 5. Proportion to the baseline

| Action or absolute | Covered by the baseline? | Comment |
|---|---|---|
| "**Required**: keep the scope firewall on the segment" (N2, condition 1) | Yes, it is the baseline | State it once as an assumption. |
| "Do not approve a range that overlaps a Docker network" | No, this traffic stays in the virtual machine | Proportionate. But the tier text says Required means leaving the VM or scope. Explain that the Docker networks are outside the scope. |
| N1 "**Required** when systems in scope are fragile" | No | Proportionate, but it contradicts the tier definition. N1 "does not leave the scope by this alone". Add "or damages a system in scope" to the definition. |
| N3 "**Required** when a target sits behind a shared CDN" | No | Proportionate. |
| N4 "destroy the virtual machine disk" | Partly, the VM is disposable | Fine. |
| N6 "**Required** when the scope firewall does not enforce the engagement scope" | Yes | This case is outside the baseline. Move it to a note. |
| "Do not trust the README on this point" | No | Say: "The README is wrong. Turbo is on." |
| "keep the LLM judge off", "keep credentials out of `./skills`" | No | Cheap and proportionate. |
| "do not rely on argv rules as the only control" | Partly | Fine as Optional. |
| "Keep `ARTEX_SANDBOX=required`" | Not part of the stated baseline | It matters for N12 and section 3. Add it to the baseline or the conditions. |
| "no ask or deny rule sees them" | Not an action | N1 shows that a tool-name deny rule does see them after the fix. Write "with default settings, no ask or deny rule sees them". |

## 6. Structure, consistency and style

**Consistency**

- Section 8 cites report 41, and the README does too. The `reports/` folder ends at 40 at the time of this review.
- Section 8 says "the 23 hardening commits of section 3". I count 22 commit IDs there.
- N6 sits under Low but is "Medium when no scope firewall enforces" the scope.
- "Optional" means "a second control", but N12 uses it for "no action".
- "Conditions of use", "Baseline" and section 6 "conditions" are three different sets with similar names.

**Structure**

- The N1, N2 and N6 cells are essays. Give each one three lines: risk, when it applies, action. Move the proof below the table.
- Put an action checklist directly after section 1.
- Move the review history of section 8 to the README.

**Long sentences**

- "It is skipped when a company is linked or a manual scope row exists, when..." (N6). Rewrite: "The product skips this step in four cases." Then list them.
- "A Turbo task can promote a requested entry only when..." (section 3). Split after "covers it".
- "On a tag push, `release.yml` also runs the published runner..." Rewrite: "On a tag push, the workflow starts three published images. It checks their binary architecture."
- "The roles" in "A scope range that covers the Docker networks of the host... lets `RawHTTP` reach..." Split after the example range.

**Passive voice that hides the actor**

- "An approved range becomes an anchor" and "are written, not refused" (N7). Write "The panel writes these addresses."
- "Grants are refused for `/app`..." (N8). Write "The panel refuses grants for these paths", if the panel is the actor.
- "It was narrowed twice" (section 8). Write "The lead narrowed it twice."
- "They were not read line by line." Write "No agent read them line by line."
