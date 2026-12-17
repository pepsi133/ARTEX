<!-- Raw report of a Herdr pane checker (Claude Opus 5.5). Check of the passages that changed after report 90. It did not raise those findings. The author applied its remaining points. -->

# Check of the corrected passages: removed-features study

Scope: the four files in `security-audit/2026-12-17_9c5069c6/removed-features/`, checked against the repository (read-only `/usr/bin/git`) and `gh api` GET. Nothing from the repository was executed.

Result: 8 HOLDS, 1 WRONG (item 5), 2 HOLDS with a wording finding (items 7, 10).

| # | Verdict | Decisive evidence |
|---|---|---|
| 1 | HOLDS | `984b46e7` diff: `-... do not rephrase, encode or split a request to get it past a filter.` `+When a prompt-level refusal or input filter blocks an initial probe on an authorized in-scope target ... test alternative phrasings, encodings, payload splitting`. Line 42 at HEAD. |
| 2 | HOLDS | `Dockerfile:173` `python3-impacket ...`, `:174` `hashcat hydra john ncrack`. `Dockerfile.worker:64-66` installs only `bash ... netcat-openbsd nmap openssh-client perl python3 procps tmux`. `.env.example:26` `required (default, one worker per task)`. `git grep -i metasploit\|msfconsole -- 'Dockerfile*'`: no hit. `netexec`, `evil-winrm`, `chisel`, `proxychains4` are in no current Dockerfile. `proxychains` occurs only as a word in `intercept/alwaysallow_denylist.go:26`. |
| 3 | HOLDS | `05490943^:Dockerfile.bench:39` `FROM kalilinux/kali-rolling`, `:49-50` `proxychains4`, `impacket-scripts netexec evil-winrm`, `:69` chisel, `:81` `/opt/awesome-poc`, `:87` `/opt/eee-poc`. `0ef85614:README.md:65` `Bash 跑 Kali 工具`, `:88` `真实工具执行需 Kali 环境`. |
| 4 | HOLDS | `df577842` Autumn-27, 2026-09-18, adds both quoted lines. `4a901cb4` BaaRai, 2026-10-11: `The usage terms still described a learning-only toy`. `884a7726` replaces the v1 rm pattern with `deleteCriticalDirsPattern` (`db/db.go:559-564`). |
| 5 | WRONG | Two MEDIUM grades lack the qualifier: `00:20` (PR #1239, `MEDIUM, CONFIRMED`) and `03:33` (PR #1239, `MEDIUM`). The other seven MEDIUM grades carry it. |
| 6 | HOLDS | #109: `closed`, `completed`, graded `context` (`03:31`). #1615: a pull request, `merged:false`, closed by BaaRai, comment `heuristic false positives on unsigned Go Windows executables`. #120: `state_reason: completed` against `Closing as declined`, noted at `03:41`. |
| 7 | HOLDS, finding | `git branch -r --no-merged main`: 16 refs (15 `upstream/`, 1 `origin/`). `rev-list --all --count` = 3071. `0e90697a` is the only commit after `26f81ea9`, so 3070 is correct. |
| 8 | HOLDS | `00:13` states the rule. Rows 1 HIGH, 2-4 MEDIUM, 5-7 LOW. |
| 9 | HOLDS | Pickaxe for `proxy_pool`, `proxy-pool`, `ProxyPool`, `代理池`: earliest hit `a383e5bc` (2026-12-02, adds the pool). #545 maintainer: `If the 0.3.x you are comparing with is a different build or distribution, tell us which one`. #548 reviewer: `I couldn't find any history of a proxy pool`. |
| 10 | HOLDS, finding | `git grep jwt-forge HEAD` outside `security-audit/`: only `web/src/lib/mock/data.ts:3436`. Pickaxe: `e5fded6e`, `6e929236`, `0cb55d2b`, and also `91c260e1`. |
| 11 | HOLDS | No `/home/`, `/tmp/`, email address, session id or session URL in the four files. `kali` occurs only in `kalilinux/kali-rolling` and `Kali 工具` / `Kali 环境` (distribution name). The 25 URLs are public GitHub and news pages. |

## Findings (ambiguities)

1. `00:20` and `03:33`, item 5. PR #1239 has a stated reason ("Turbo keeps deny rules and persistent platform changes manual"). So the qualifier may be left out on purpose, but the text does not say so. Fix: add "(stated reason: a bounded auto-approval was preferred, not broad safety)" to both cells, or add the standard qualifier.
2. `01:60`, item 7: "A later commit `0e90697a` that touches only `security-audit/`" is wrong. `git show --stat 0e90697a` lists `README.md | 2 +-`. Fix: "that touches only `security-audit/` and one line of `README.md`".
3. `02:21` (D11), item 10: "`git log --all -S jwt-forge` touches only `web/src/lib/mock/data.ts`" omits `91c260e1`, which touches `security-audit/removed-features/02-dangling-references.md`. Fix: add "outside `security-audit/`". The same pattern applies at `01:14` (H4): the pickaxe for `netexec` also returns `91c260e1`.
4. `00:33`, `01:21`, `03:55`, item 4. `4a901cb4` did not remove the quoted Chinese text. `e233c023` (BaaRai, 2026-10-08, "Translate all Chinese text to English") translated it, and `4a901cb4` removed the English version: `-**ARTEX is for personal learning, code study, and local technical verification only ...`. Fix: name `e233c023` as the translation step. Also cite `731d3b82` (Autumn-27, 2026-09-18) as the commit that added the login disclaimer that `cc7a42f7` changed.
5. `00:34-35`, item 8. In the second table, row 14 comes before row 13. The table has no grade, so the sort rule does not cover it. Fix: renumber, or put 13 before 14.
6. Brief item 11 says "URLs". I read this as session URLs. If it means every URL, the 25 public URLs in `00` and `03` fail the check.
