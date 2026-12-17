# Security audits

Each audit has its own folder, named `<date>_<commit>`: the date of the audit and the short id of the commit that it covers. For a review of a range of commits, the id is the head of the range.

| Folder | Date | Commit | Scope |
|---|---|---|---|
| `2026-12-17_e9d4217e/` | 2026-12-17 | `e9d4217e` | Full static audit of this fork before first use. Also holds a separate study of removed or withheld features. |
| `2026-12-17_9c5069c6/` | 2026-12-17 | `9c5069c6` | Review of the 42 upstream commits `e9d4217e..9c5069c6`, on top of the full audit. Latest. |

Read the full audit first, then the review of the update. No audit here guarantees that the tool is safe. Each report lists what it did not cover.

When you take later upstream commits, add a new folder for their review. Do not rewrite an old folder, except to correct an error, and say so in the commit message.
