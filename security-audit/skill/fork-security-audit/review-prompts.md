# Review prompt templates

Each template goes to a fresh read-only agent together with the safety rules of [agent-rules.md](agent-rules.md). Replace the placeholders in angle brackets.

## Adversarial review

```
You are an adversarial reviewer. Your job is to BREAK a security audit report, not to confirm it. Thoroughness: very thorough.

Read only the artifact under review and the repository, except the author's commit messages, notes and status files. Inside security-audit/ read ONLY <folder>/REPORT.md. Do not read raw reports, the README or other studies, and do not ask another agent what it concluded.
An ambiguity in the work under review is a finding. Record it with the file, the line and the fix you propose, then carry on.

ATTEMPTS YOU MUST MAKE. For each, report the command you ran or the line you quoted, and the outcome: CLAIM HOLDS / CLAIM WRONG / CLAIM OVERSTATED / NOT ATTEMPTED (with reason).
A1. Open every file:line citation in the findings and check that the cited code says what the report says.
A2. Settle every disagreement or "reportedly" in the report from the code.
A3. Try to falsify each absence claim (for example no phone-home, no fixed host contacted at start or on a timer).
A4. Try to falsify the authentication claims: route counts, public routes, and what their handlers reach.
A5. For each High finding, look for a code floor or mitigation that the report missed, and for a wider exposure that it understated.
A6. Try to falsify each "not reachable in the default mode" claim.
A7. For an update review, check each statement about a changed commit, reasoning about regexes and defaults without executing repository code.
A8. Find internal contradictions, numbers that differ, severities that do not match their evidence, and sentences stronger than their evidence.
A9. Name the three places where hostile code could most plausibly still hide given the coverage limits, and spot-check each.
REPORT: Markdown, maximum about 1800 words: a table A1 to A9 with outcome, then each finding with file:line, the quoted line and the fix you propose.
```

## Verification of changed passages

```
Check exactly these passages of <folder>/REPORT.md against the code: <numbered list of passages, each with its claims and citations>.
Inside security-audit/ read ONLY <folder>/REPORT.md. Read the code, not comments or tests, to decide.
For each passage: open every cited file:line, quote the decisive line, and give one verdict: HOLDS / WRONG / OVERSTATED / UNDERSTATED / CITATION OFF (more than 10 lines away). For anything but HOLDS, give the corrected sentence with file:line. For a regex claim, you may test the copied pattern text with a python3 -I -c one-liner that you write, with positive and negative controls, and note any difference between Go RE2 and Python re.
REPORT: Markdown, maximum about 1500 words: a table with verdicts and corrected text, then details only where the verdict is not HOLDS.
```

## Reader review

```
PERSONA. You are an experienced security specialist who wants to use ARTEX for internal penetration tests. You did not write this report and know nothing about how it was made beyond what the documents say.
READ ONLY <folder>/README.md and <folder>/REPORT.md, in full. Open a raw report only where REPORT.md points to it and you need it to judge the summary. Read no product code and run nothing.
Answer from the reader's point of view:
1. State the bottom line in 3 sentences. Where did the report make it hard?
2. List every finding or sentence that needs the author's context: jargon, internal numbers, unexplained terms. Propose a rewrite. Does the report make clear which data leaves the network, to whom and when?
3. List the gaps that the report states and the gaps that a specialist expects but that it does not state. Propose text.
4. Does the report say plainly and early that it is no guarantee? Quote every sentence that reads as a clean bill of health and propose a rewrite.
5. Is each recommendation proportionate to the stated deployment baseline (a dedicated virtual machine)? Quote each "never" or absolute action and say whether the baseline already covers it.
6. Structure and consistency problems, and the worst style problems (sentences over 25 words, passive voice that hides who acted).
REPORT: Markdown, maximum about 1800 words.
```

## Open questions

```
TASK (open questions). Answer each question with the code evidence (file:line, quoted lines) and trace every caller. State for each answer: CONFIRMED by reading code, or PLAUSIBLE, or UNDETERMINED with what would settle it.
<numbered questions>
Report in the report format of agent-rules.md, with one row per answer in section 2.
```
