<!-- Raw report of a read-only reader-review subagent (Claude Opus 5.5). Scope 23-reader-review: reads ../README.md and ../REPORT.md as an outside security specialist who wants to use the tool, and checks that risks, gaps and the absence of a guarantee are clear. See ../REPORT.md section 8. -->

I am reviewing as a security specialist deciding whether to run ARTEX. I read `security-audit/README.md` and `security-audit/REPORT.md` in full. I opened one raw report, `security-audit/reports/07-git-history-provenance.md`, and only searched it for the signature and history-rewrite claims. I read no product code, ran nothing and changed no file.

# Reader review of security-audit/REPORT.md and README.md

## 1. Bottom line

**What I understood, in 3 sentences.** The auditors read the source and found no malware, backdoor or phone-home. The tool is still dangerous because it runs commands an LLM chooses, and hostile target content can steer that LLM. It is acceptable only in a dedicated, disposable virtual machine (VM), built locally, with the sandbox on, Turbo off, the panel on loopback and scope enforced by an outside firewall, and internal data still goes to the LLM provider.

**What made this hard:**
- Section 1 opens with "**No malware was found.**" in bold. The real risk is in H1 to H6, and section 1 sums it up in a single sentence.
- Sections 1 and 4 never say what risk remains when you follow every condition. That remaining risk is H2 (root through the Docker socket), H4 (any session can remove deny rules), H5 and section 5 (an agent can widen its own scope) and data sent to the LLM provider.
- The data-flow statement is a Low/informational bullet in 3.3. For an internal test it is a deciding fact.

## 2. Understanding the findings without context

**Terms that need a definition or a rewrite:**

| Passage | Problem | Proposed text |
|---|---|---|
| "panel", "panel process" | Never defined | "The panel is the ARTEX web server. It holds the database password and the LLM keys." |
| "runner", "runner token", "runner network" (H2) | Never defined | "The runner is the container that starts worker containers. It holds the Docker socket." |
| "worker", "executor uid" | Never defined | "Workers are the containers that run agent commands, as user ID 10001." |
| "Turbo" (H4, H6, section 5) | Used in H4 before H6 defines it | Define it once in a glossary before 3.1: "Turbo: a per-task switch that auto-approves actions that would otherwise wait for a human." |
| "target gate", "target-gate requests" | Never defined | "Target gate: a check that asks for approval before an agent contacts a host outside the task scope." |
| "intercept rule", "deny", "ask", "[built-in] prefix", "seed" | Internal terms | "Intercept rules are approval rules stored in the database. Deny blocks a command. Ask waits for a human. The installer creates the default rules once." |
| "required", "required mode", "fails closed" | Mode values without context | "`ARTEX_SANDBOX=required` (the default) runs every agent command in an isolated container. If the container cannot start, the command does not run." |
| "LLM judge", "reduced guard", "planner and main agent" (H3) | Agent roles not explained | Name the agent roles once and say what each one is allowed to do. |
| "row", "operator-approved rows", "ICP, keyword and app rows" (H5, section 5) | Database jargon | "Scope entries in the database." Explain or drop "ICP". |
| "shared browser" (H1) | Not defined | "An optional Chromium instance that all agents share." |
| "sidecars (Ghidra, REA, JEPA, gsc-sast)" (condition 5) | JEPA appears nowhere else | List each item with a one-line purpose. |
| "Norma" | Only "agent-core module" | "Norma: the agent library that ARTEX compiles in, kept by the same maintainer." |
| "stdio MCP server" | Jargon | "A helper program that the tool starts locally and talks to over its standard input and output." |
| "no text that tries to instruct an AI reviewer" | The reader does not know why this matters | "No hidden text that tries to steer an AI model, including the AI agents used for this audit." |
| "This was M5 before the adversarial review" (H6), the M5 row "Raised to High" | Leftover from the audit process | Delete both. Renumber the Medium findings or keep a gap without the row. |
| "report 18, T-1 and T-4" (M9), "report 19" (3.3), "(A3)", "F4", "Q-a" (section 8) | Internal numbers | Replace with the fact the citation supports. Keep the report path only as evidence. |
| "Stretch goal" (section 5 title) | Process term | "Section 5. Risks in the 42 newer upstream commits not yet merged into this fork." |
| "42 pending upstream commits" (README) | "Pending" is unclear | "42 commits that upstream published after the audited commit." |
| `hardening/intercept-rules.sql` (H4) | It is unclear who wrote this file and whether anyone reviewed it | Say who wrote it, whether it was audited, and what running it changes. |
| "Claude Mythos 5.2", "Fable 5.2" (README) | Model names mean nothing to the reader | "AI models from Anthropic." Keep the names in a footnote. |

**Data leaving your machine.** The report does not make this clear. The facts are scattered across the 3.3 bullets and section 5. Proposed new section 4a, "What leaves your network":

| Data | Recipient | When |
|---|---|---|
| Prompts, tool output, target names, internal host names, traffic excerpts, findings, and possibly credentials found during the test | LLM provider (default `api.openai.com` or `api.anthropic.com`) | Every agent step |
| Search queries | DuckDuckGo, Brave, Tavily, Keenable | Only if web search is on |
| Notification text | Telegram, Slack | Only if configured |
| Chat text | Telegram bridge | Only if the bridge is on |
| Your public IP | `api.ipify.org`, `api.github.com` | Proxy test, update check |
| Traces | OpenTelemetry endpoint | After the update, if `OTEL_*` is set |
| Full HTTP traffic with headers | The server URL that you type into the extension | While the extension records |

The report must also state:
- Whether credentials found during a test go to the LLM.
- That the report does not cover the provider's retention or training terms.

## 3. Gaps: stated and missing

**Gaps the report states:**
- Section 1 bullets: static only, Go code searched with patterns, prebuilt images, unsigned history. A reader will notice these.
- Section 6 items 1 to 8 and "Not checked for the update" in section 5. These are visible only to a reader who reaches section 6.
- "Left open" in section 8: `cdncheck`, runner profile refusal, PostgreSQL root, `Set-Cookie`. This is at the very end and a reader will likely miss it.
- M7 "content not audited", and 3.3 "`.so` files checked with strings only". These are buried.
- The `go.sum` check in section 5, condition 5. Easy to miss.

**Gaps the report does not state, with proposed text:**
1. **AI auditors.** "All analysis was done by AI agents. No human security engineer reviewed the code or checked the findings. AI agents can miss code, misread logic and cite wrong lines. The adversarial review found six wrong or weak citations in the first version."
2. **Tooling reliability.** Section 6 says the shell wrappers skip files, and report 07 notes that `git log` was silently rewritten. Add: "The audit machine's tools gave incomplete output in some cases. The agents switched to `/usr/bin` binaries. Searches made before that switch may be incomplete."
3. **Model behaviour.** "Nobody tested how the LLM behaves when target content contains a prompt injection. The audit found only that such content can steer the agent. It did not measure how easily."
4. **Harm to targets.** "This audit covers risk to the operator. It does not cover damage that the agent may do to in-scope or out-of-scope internal systems."
5. **Not a full vulnerability assessment.** "The audit looked for hostile code and operator risks. It did not test the panel for web vulnerabilities, such as cross-site request forgery, session theft from `localStorage` or injection."
6. **Future updates.** "This result applies only to commit `e9d4217e`. Each later update, including the 42 commits in section 5, needs its own review. A single maintainer writes most of the code and can publish at any time."
7. **LLM provider.** "The audit did not assess the LLM provider."
8. **Untested deployment modes.** The Kubernetes backend is mentioned but not assessed. Say whether it was covered.
9. **Container escape.** "Worker isolation relies on Docker and the host kernel. A kernel or Docker vulnerability defeats it."
10. **Secrets at rest.** "The audit did not check how keys and findings are stored in the database or in logs."

## 4. The guarantee

The report never says that it does not guarantee safety. The words "guarantee" and "warrant" do not appear.

**Sentences that read as a clean bill of health:**

| Quote | Problem | Rewrite |
|---|---|---|
| "**No malware was found.**" (section 1) | Opens the report in bold | "In the parts we read and searched, we found no malware. This does not show that none exists." |
| "None of these is malware." (section 3) | Makes the findings sound minor | "These are not malware, but H1 to H6 can each give an attacker control of the host or of the engagement." |
| "**The update is safe to take only with conditions**" (section 5) | Uses the word "safe" | "We found no malware in the update. It weakens approvals and lets an agent widen its own scope. Take it only with the conditions below." |
| "The review did not break the main result." (section 8) | Reads as confirmation | "The adversarial review found no malware. It corrected several findings, which shows that the first version had errors." |
| "found no malware" (section 8, reports 17 and 18) | Repeated without scope | Add "in the files it read". |

**Proposed box for the top of REPORT.md:**

> **What this result means.** AI agents read this commit's source without running it and found no malware, backdoor or phone-home. They found serious operator risks, listed in section 3. **What it does not mean.** It does not guarantee that the tool is safe, now or after any update. Not every line was read, nothing was run, third-party code and prebuilt images were not inspected, and no human checked the findings. Internal data goes to your LLM provider. Use the tool only under the conditions in section 4, and treat the remaining risk as yours.

## 5. Structure and consistency

**Structure:**
- Put the conditions (section 4) and a "Remaining risk" paragraph right after section 1. Provenance (section 2) can follow later.
- Move the process paragraph "How the work was done" in section 6 to the README.
- Shorten section 8 to a summary and move the attempt table to an appendix. The reader needs corrected facts, not their history.
- The README's detail on Opus 5.0 and 5.5 model selection is irrelevant to this reader.

**Inconsistencies:**
- Condition 4 says "Use one account." Section 8, attempt A5 says "'Keep one account' removed, because the code has no roles." The phrase is still in the report.
- Section 1 says "The first 599 commits (up to 2026-10-23) carry no signatures." Section 2 says 2086 of 2984 commits are unsigned, with the first signed commit on 2026-10-25. Section 6 says "pre-October history." These are three different framings, and section 1 implies that later commits are signed.
- Section 1 states "the upstream history was rewritten once" as fact. Section 2 gives no evidence for it. Report 07 marks the cause as "plausible", not confirmed. Rewrite: "The early history was probably rewritten or re-imported."
- Section 1 says "all 304 remote branches." Report 07 refers to "9 unmerged remote branches." State both numbers.
- README says the new lead session "ran reports 16 and 19". Section 6 attributes reports 17, 18 and 20 to 22 without naming their model. Say who ran which reports.
- Section 6 says "About 400 of the 880 test files (406 ... 480 ...)." Saying "about 400" when the broad count is 480 and the text calls it a lower bound understates it. Write "at least 406, probably more."
- Section 8 says "It broke three statements." The A1 row says six citations were wrong or weak, and A5 to A7 found incomplete findings. Rewrite: "It corrected three claims, six citations and three incomplete findings."
- M4 says "Fixed upstream." Section 5 says the default `enforce` mode does not fail closed. Rewrite M4 as "Partly fixed upstream."

## 6. Style

There are no semicolons, no em-dashes and no real contractions. The `'s` forms found are possessives. The main problem is sentence length.

| Passage (words) | Fix |
|---|---|
| Section 1: "This holds for the parts of the tree that the agents read ... flagged." (56) | "This result covers four things. They are the files read or searched (section 6), the git history and all branches, the Norma module, and two Python packages." |
| 3.3: "Other fixed hosts are reached only after the operator configures ..." (50) | Turn it into a table of host, purpose and switch, the same as the data table in point 2. |
| H1: "With `ARTEX_SHARED_BROWSER` true, the panel starts ... proxy variable set." (49) | "If you set `ARTEX_SHARED_BROWSER`, the panel starts the browser helper itself. It does so when the target gate is on or a proxy is set." |
| Section 1: "The audit found no backdoor, no phone-home, ... AI reviewer." (49) | Make it a bullet list. |
| 3.3 Norma: "Its own weaknesses (...) are **not reachable** ... confined ones." (45) | Split into: the weaknesses, then why they are unreachable by default. |
| Section 6, item 3: "**Third-party code was not audited**, except ..." (40) | "Third-party code was not audited. This covers 94 Go modules, 883 npm packages, the Python locks, base images and pinned tool binaries." |
| H4 as a whole (about 190 words in one cell) | Split it into "What is wrong", "Effect" and "Detail". |

**Passive voice.** Passive voice that hides who acted ("was found", "were read", "was not audited") appears about 36 times. In the result statements, name who acted: "The agents found no malware", "Nobody audited third-party code".
