<!-- Raw report of a read-only verification subagent (Claude Opus 5.5). Scope 26-recalibration-check: checks the tiered actions of ../REPORT.md and the update conditions against the code. The lead applied all fixes. -->

Nine of the 25 locations hold. Sixteen need a fix: nine have a tier that does not follow the tier rule, and the rest have wrong or overstated text. I did not edit anything. All files are read-only, and none of the quoted text is applied.

| Location | Verdict | Proposed text |
|---|---|---|
| §3 tier definitions | FIX | Add to Required: "or engagement data reaches a party that the engagement does not allow." |
| H1, first action | FIX | "**Required** when the scope firewall runs inside the virtual machine. **Recommended** otherwise, to protect the LLM keys, findings and target credentials: keep `ARTEX_SANDBOX` at `required` and leave the three isolation switches unset." |
| H1, gain sentence | FIX | "With the privilege drop off, as in `dev.sh` or the local install, these commands read the keys and the runner token. With it on, they run as uid 10001 outside the sandbox egress policy." |
| H1, shared browser | FIX | "...and the command runs as uid 10001 when the privilege drop is on." |
| H2 | FIX | Make "keep nothing in that machine that you cannot lose" **Required**. |
| H3 | FIX | Use the same condition as the H1 fix. |
| H4 | FIX | "A session can delete every intercept rule and approve on behalf of the operator." |
| H5 | HOLDS | |
| H6 | HOLDS | |
| M1, M2, M3, M4, M7 | HOLDS | |
| M6 | FIX | "**Required:** install the extension only in a separate browser profile, and record only target sites. **Recommended:** use only an `https://` server URL." |
| M8 | FIX | "**Required** outside the disposable virtual machine: run no `npm install` and no `npm ci` without `--ignore-scripts`, and no `scripts/verify.sh`." |
| M9 | FIX | "**Required:** run no test suite outside the disposable virtual machine, and none that can reach an ARTEX database outside it. **Recommended:** inside the virtual machine, set `ARTEX_PG_DSN` to a test database." |
| §4, condition 3 | FIX | Use the same condition as the H1 fix. |
| §4, missing item | FIX | Add a Required condition for the extension, taken from M6. |
| §4, condition 10 | FIX | Change "on a workstation" to "outside the disposable virtual machine". |
| §1, box | FIX | "Use the tool only under the Required conditions in section 4, and the Recommended ones that fit your setup." |
| §1, last remaining-risk line | FIX | "After the update, a Turbo task or an automation chat can widen the egress scope of the tool. The segment firewall still holds the engagement scope." |
| §3.4 | HOLDS | |
| Update, condition 1 | HOLDS | |
| Update, condition 2 | FIX | "**Optional.** The deletions stay inside the virtual machine, but they can remove task files under `/workspace`." |
| Update, condition 3 | FIX | "Traces go to that endpoint." Then cite the new data rule as the reason for Required. |
| Update, condition 4 | FIX | "**Optional:** set `ARTEX_LANDLOCK=required`." |
| Update, conditions 5 and 6 | HOLDS | |
| Style | FIX | No em-dashes, semicolons or contractions. Six sentences run over 25 words (see details). |

## Details for FIX rows

**Tier definitions.** Base condition 6 (the LLM endpoint) and update condition 3 (OpenTelemetry, or OTEL) are Required. Neither lets an attacker leave the virtual machine or the scope, and neither voids the audit. Required needs the added clause. With it, condition 5 should also cover web search, notifications and chat bridges once they are turned on.

**H1, H3 and condition 3.** The tier rule puts LLM keys, findings and target credentials under Recommended. Without the sandbox, the result stays inside the virtual machine while the scope firewall is on the segment. Required applies only when that firewall runs inside the virtual machine.

The gain sentence is overstated. With the sandbox off, the privilege drop still applies. The comments in `server/execpriv.go:12-21` say that Bash, the shell and stdio MCP servers run through a drop shim. `server/isolation.go:10-16` says that the self-test checks the agent cannot read secrets. Without the drop, as in `dev.sh` or the local install, `isolation.go:23-25` says the server starts degraded without any flag. Only then is the sentence fully true.

**H1, shared browser.** The connect call gets `priv` (`server/assembly.go:122`, `server/mcpdiscover.go:62`). The uid 10001 claim holds only when the server runs as root. The other facts hold: the guard checks only a substring (`server/sharedbrowser_guard.go:27-33`), and the copy keeps `m.Command`.

**H2.** Base condition 1 already makes "keep nothing you cannot lose" Required. SSH keys or credentials for other systems would let an attacker leave the virtual machine.

**H4.** `ARTEX_SANDBOX` is read only from the environment (`sandbox/types.go:226`). A session cannot turn off the sandbox, the never-list or the segment firewall.

**M6.** The extension has `debugger` and `<all_urls>` rights (`extension/manifest.json:6-7`). It records headers and bodies of every request in the recorded tab (`extension/background.js:169-183`), so the facts hold. It is repository code running outside the virtual machine, which is the reason M8 gives for Required. If an attacker controls the panel, recorded credentials for sites outside the target let them leave the scope.

**M8 and condition 10.** The hook is real: `prepare` is `cd .. && husky web/.husky`, and `pre-commit` runs `npm run generate:presets` and `lint-staged`. But "Required on any machine where you commit" clashes with "acceptable inside the virtual machine". This also applies to the audit machine, which commits to this checkout.

**M9.** A virtual machine that holds a real ARTEX database is a named asset inside the virtual machine, so that part is Recommended. Running tests outside the virtual machine stays Required.

**§1.** Following condition 7 does not remove the Turbo risk. The update report itself says automation chats are always Turbo on. Any widening also stays inside the segment firewall. The box should name the tiers, because Optional items are not conditions.

**Update condition 2.** `/workspace` is a host bind of the task directory (`sandbox/docker.go:1631`). So "stay inside the containers" is wrong.

**Update condition 3.** The example endpoint `http://otel-collector:4318` (`.env.example:147`) is local. Traces leave the virtual machine only if the collector is outside it.

**Update condition 4.** Landlock is a second layer over the container settings. That is the Optional definition, and base M4 already treats it that way.

**Sentences over 25 words:**
- H1: 34 words ("Required when the virtual machine holds...") and 26 words (the gain sentence)
- H6: 27 words ("Recommended at this commit...")
- §4 condition 3: 32 words
- §4 condition 5: 26 words
- §3 tier intro: 29 words

## Facts that held
- **H6 egress at e9d4217e:** a Turbo approval writes only `target_pins` (`db/target_pins.go:512-562`). Sandbox egress reads approved `task_scope` rows, company egress and task allow rules (`server/sandbox.go:222-288`). `target_pins` appears in no egress code.
- **M7:** the gsc-sast skill tells the operator to use `seccomp=unconfined` and `apparmor=unconfined` (`skills/gsc-sast/SKILL.md:32,53`).
- **Branch:** `origin/feat/turbo-default-off` exists at `950f099b`, based on `9c5069c6` and not merged into HEAD.
- **H4:** a renamed persistence rule acts like a deleted one. This and the other H4 facts come from the finding text. I did not check them again.

## Open question
Does a stdio MCP server started for the shared browser also pass through the drop shim? I saw only the `priv` argument, not the body of `connectPreparedSharedBrowserMCP`.

Reports:
- security-audit/2026-12-17_e9d4217e/REPORT.md
- security-audit/2026-12-17_9c5069c6/REPORT.md
