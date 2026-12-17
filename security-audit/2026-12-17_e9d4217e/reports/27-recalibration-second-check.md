<!-- Raw report of a read-only verification subagent (Claude Opus 5.5). Scope 27-recalibration-second-check: checks the passages changed after report 26. The lead applied the H1 and M6 fixes and option (a) for condition 3. -->

I recommend **FIX FIRST**. Passages 2, 3 (M8, M9), 4, 6 and 7 hold. Two passages have factual errors and one tier needs a decision from you: H1, M6, and condition 3.

| # | Passage | Verdict | Decisive code |
|---|---|---|---|
| 1a | H1, the self-test sentence and its citation | FIX | `isolation_unix.go:65-86,402-451` checks the key files, the config, the CA key, `/proc/<pid>/environ`, the environment allowlist and a database login without a password. `isolation.go:85-86`: `if !allowUnisolated { return ... fmt.Errorf("agent isolation self-test failed ...` |
| 1b | H1, "drop off as in `dev.sh` or the local install mode" | FIX | `isolation_unix.go:66-67`: `if !p.Enabled { return errors.New(... "the privilege drop is off ...")`. So with the drop off, the panel does not start without one of the two switches. `install.sh:346-347` asks for sudo, and as root the drop is on. |
| 1c | H1, the shared browser runs as uid 10001 | HOLDS | `mcpdiscover.go:66` `return connectLocalStdioMCP(ctx, m, priv)` leads to `:77` `execDropCommand(priv, m.Command, ...)`. Then `execpriv.go:130` adds the drop shim (`execDropArg`, uid, gid) |
| 2 | H2, H3, H4 | HOLDS | `docker-compose.yml:151` `/var/run/docker.sock`. `env_scrub.go:22-31` has no `ARTEX_RUNNER_TOKEN`. The sandbox mode is read only from the environment (`sandbox/types.go:225-226`, set once at `server/sandbox.go:52`). No API route changes it. |
| 3a | M6 | FIX | `extension/popup.html:22` `placeholder="http://localhost:8787"`. I found no TLS listener in `cmd/artex/*.go` or `server/server.go`. |
| 3b | M8, M9 | HOLDS | `web/package.json:14` `"prepare": "cd .. && husky web/.husky"`. `scripts/verify.sh:170` `web_step npm ci`. `db/db.go:122-124`: `if v == "" { return }` (no test suffix) |
| 4 | Box sentence, last remaining-risk bullet | HOLDS | HEAD `conversations.go:904` `CreateConversationGated(...)` leads to `db/conversation.go:101` `..., targetGate, true)`. `orchestration.go:355-358` copies the Turbo setting of the caller. The trigger chat runs at once, so you cannot switch Turbo off before the run. |
| 5 | Tier definitions, conditions 5, 10, 11 | HOLDS | Each matches its definition. |
| 5 | Condition 3 | FIX (open question) | See below |
| 6 | Update conditions 2, 3, 4 | HOLDS | `sandbox/docker.go:1631` `b.hostTaskDir(ctx, taskID) + ":/workspace:rw"`. `telemetry/telemetry.go:87-88` exports only when an endpoint variable is set. Compose `:105-106` `${OTEL_EXPORTER_OTLP_ENDPOINT:-}` takes it from the shell or `.env`. `landlock_policy.go:17,21` (`enforce` is the default, `required` fails closed). Optional matches "a second layer". |
| 7 | Style | HOLDS | A script checked every passage: no em or en dashes, no semicolons outside code spans, no contractions, no sentence over 25 words. |

## Details of the FIX rows

**1a and 1b (H1).** Replace the four sentences from "With the sandbox off and the privilege drop on" to "they read the keys and the runner token." with:

> With the sandbox off and the privilege drop on (the default), commands run as uid 10001 outside the sandbox egress policy. A start-up self-test checks that uid 10001 cannot read the key files, the config, the server environment or the database. If a check fails, the panel does not start (`server/isolation_unix.go:65-86,402-451`). The drop is off when the panel does not run as root, as with `dev.sh`, or with `-exec-uid=-1`. The panel then starts only with `ARTEX_ALLOW_UNISOLATED=1` or `-dev-insecure-no-isolation`. Commands then read the keys and any runner token in its environment.

Keep the sentence "The token gives root in the virtual machine (H2)." after it. `dev.sh:14-17` still says that a start as your own user is degraded. The code at `isolation.go:85-86` stops that start instead. That comment is stale, so the report should not rely on it.

**3a (M6).** Replace "**Recommended:** use only an `https://` server URL." with:

> **Recommended:** set the server URL only to the SSH tunnel address (`http://localhost:8787`) or to an `https://` address. The panel serves no TLS itself.

The current text conflicts with condition 4. That condition puts the panel behind an SSH tunnel, which is plain `http` on localhost.

**5 (condition 3, and the same tier in H1 and H3).** The "Recommended otherwise" tier holds only if the segment firewall also limits outbound traffic. With the sandbox off, commands run outside the per-task egress policy (`server/engine.go:981`: `"sandbox=off: task running without container sandbox"`). If the firewall lets the virtual machine reach the internet, a steered command can send engagement data anywhere. Under the definitions, that makes condition 3 Required. The report does not say what the firewall allows, so this is your call. Pick one:
- **(a)** Add to condition 8 and to the baseline sentence in section 3: "The firewall lets the virtual machine reach only the engagement scope and the LLM endpoint."
- **(b)** Make condition 3 Required in all cases.

## Notes that need no fix
- **H4:** "It cannot turn off the sandbox" is accurate. With `ARTEX_SHARED_BROWSER` set, a session can still run a command in the panel. H1 already says so.
- **M8:** "no `npm install`, no `npm ci` without `--ignore-scripts`" is stricter than needed, but not wrong.
- **Update condition 2:** Optional is defensible. A deny rule cannot fully protect `/workspace`, because the agent can write there.
