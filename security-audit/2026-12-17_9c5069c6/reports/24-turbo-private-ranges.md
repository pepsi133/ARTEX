<!-- Raw report of a read-only subagent (Claude Opus 5.5). Scope 24-turbo-private-ranges: answers to operator questions on Turbo and private ranges after the 42 upstream commits, e9d4217e to 9c5069c6. "The note" is the operator's question file, which is not part of the repository. No second agent checked this report. See ../REPORT.md section 2. -->

# Answers on Turbo and private ranges (upstream/main 9c5069c6 compared with HEAD e9d4217e)

The operator's note is mostly right, with one wrong suggestion and three gaps. Turbo can approve 10/8, 172.16/12 and 192.168/16 for egress with no human. Three global CIDR block rules stop that without any code change, but they also block your own internal testing. You can skip 884a7726, but if you do, keep its migration file 0040 exactly as it is or later pulls will fail.

Everything below comes from reading code with git show, grep and diff. Nothing was built, run or tested, so I could not confirm how the system behaves at runtime. I found no text in the files I read that addresses an AI agent or a reviewer.

## 1. The note's points

**1. Turbo promotes private ranges: VALID. CONFIRMED.**
- The agent tool `add_task_scope` calls `AddAgentScope` (`agent/tools_insert.go:577`). On a Turbo task, the row is promoted to approved, with `source='turbo'` (`db/task_scope.go:376-381`).
- The check `taskScopeAllowedForTurbo` refuses only these (`db/turbo.go:245-289`):
  - the fixed never-list (`sandbox/never.go:15-22`), which has no RFC1918 entry;
  - CIDR or exact-IP block rules that overlap the request.
- Your "unverified" point is also VALID. Private ranges are denied by default (`sandbox/policy.go:25-47`). An approved scope CIDR opens them (`policy.go:599-616`, `720-734`, `770`).
- The approved rows feed the proxy (`server/sandbox.go:222`, `242-247`). The Docker proxy is rebuilt when the scope changes (`sandbox/docker.go:1381`, `1461`).
- Three more paths do the same thing:
  - Every asset a worker records goes through `AddAutoScope` (`db/task_scope.go:202-212`).
  - `network_access` now answers `in_scope` (`agent/network_access.go:138-147`).
  - Turbo-accepted target requests are promoted too (`db/target_pins.go:494`, `db/turbo.go:356-417`).
- Two side effects:
  - Turning Turbo on for a running task promotes every pending row at once (`db/tasks.go:657-661`).
  - Turning it off removes nothing that was already promoted.
- Whether this is intended: the code comment says Turbo "can never widen egress into hard-denied space" (`sandbox/policy.go:190-193`). Private ranges are only default-denied, not hard-denied, so it looks deliberate. Only the maintainers can confirm.
- Three texts now contradict the code:
  - the task form says "sandbox egress … still apply" (`web/…/tasks/page.tsx:3718`);
  - the API comment says Turbo "does not change … sandbox egress" (`server/server.go:2012`);
  - the tool help says `add_task_scope` "does not grant network access" (`agent/tools_insert.go:534`).

**2a. Tasks are Turbo-on by default at HEAD, and "Off by default" is wrong: VALID. CONFIRMED.** See HEAD `server/server.go:2095`, `create-task-sheet.reducer.ts:123` and `page.tsx:3718`. Upstream is the same (`server.go:2100`). `api.ts:448` also says "omitted = off", which is also wrong.

**2b. Migration 0040 turns every existing chat Turbo-on: VALID. CONFIRMED.**
- `ADD COLUMN … NOT NULL DEFAULT true` fills every existing row (`0040_conversation_turbo.sql:4`).
- New chats are on too:
  - the API treats a missing value as on (`server/conversations.go:121`);
  - the web UI never sends the field (`web/src/lib/api.ts:1462`);
  - chats started by automation triggers are always on (`server/conversations.go:904` → `db/conversation.go:101`). The note missed this one.

**2c. No global default setting: VALID. CONFIRMED.** A grep found no environment variable or setting for Turbo. I cannot tell whether one is planned.

**3. Three CIDR block rules as a mitigation: VALID, but incomplete. CONFIRMED.**
- Where the rules apply:
  - They are rows in `asset_intercept_rules`.
  - The seed runs once behind a flag and never deletes your rows (`db/db.go:409-432`).
  - Turbo promotion reads both global and per-task rules (`db/turbo.go:165-211`).
- What a `cidr` rule covers:
  - **IP and CIDR scope rows**: refused when they overlap the rule (`db/turbo.go:269-288`). A wide request such as 8.0.0.0/5 also overlaps 10/8, so it is refused.
  - **Turbo target requests**: refused when a resolved address falls inside the rule (`db/turbo.go:218-231`).
  - **Recorded assets**: `insert_assets` refuses them before they reach scope (`agent/tools_insert.go:283-301`).
  - **The egress proxy**: global rules become proxy deny rules (`server/sandbox.go:295-305`). A deny wins over any scope, including one you approved yourself (`sandbox/policy.go:728-733`, `754-758`).
- What it does not cover:
  - Domain scope rows are checked against domain rules only (`db/turbo.go:232-244`). A name that resolves to 10.x is still denied when used, by the rule or by the default deny (`policy.go:754-787`).
  - Rule kinds `fuzzy_ip` and URL do not reach the proxy (`server/sandbox.go:206-211`).
  - Company rows are promoted with no check (`db/turbo.go:290-291`). The agent can link any existing company whose company-scope entries you approved earlier (`db/task_scope_egress.go:25-42`). The proxy deny rule still blocks the address at connection time.
- `AddAutoScope` does respect the block rules, through `shouldTurboPromote` (`db/turbo.go:297-307`).
- **Chats, your open gap:** global rules do reach the chat target gate (`intercept/target_gate.go:60-64`). But that gate is off by default in a chat. Chat Turbo never writes task scope (`target_pins.go:494` runs only when `scope.TaskID > 0`). In the default sandbox mode a chat cannot run Bash (`agent/sandbox.go:259-262`). The real chat risk is `spawn_task`: child tasks copy the chat's Turbo setting (`server/orchestration.go:355-359`), and global rules apply to those children.
- **Cost:** a global rule blocks every internal engagement, even scope you approved. A firewall outside the repository is still the stronger control, and it also covers `ARTEX_SANDBOX=off`, where no proxy runs at all.

**4. Not tested: VALID.** This answer did not test anything either.

## 2. Controls available after taking all 42 commits, with no code change

### a. Turbo off

**Per task**
- Create it with `"turbo": false`, or switch it off in the form.
- Later, use `PATCH /api/tasks/{id}` (`server/server.go:920`, `task_metadata.go:59-64`) or the toggle in the task overview (`overview-tab.tsx:1749-1755`).
- This updates the database and the in-memory flag (`server/manager.go:1347`). It survives a restart (`manager.go:1261`).

**Per chat**
- `PATCH /api/conversations/{id}` with `{"turbo":false}` (`server/conversations.go:186-207`), or the chat header toggle (`chat/page.tsx:788-805`).
- The new setting applies at once, because each decision reads it from the database (`conversations.go:617`).
- A chat cannot be created already off from the web UI.

**Global default**
- No such setting exists.
- Changing the column `DEFAULT` with SQL does nothing. The app always passes the value (`db/tasks.go:322-324`, `db/conversation.go:116-118`).

**SQL `UPDATE` of existing rows**
- Works for chats.
- For tasks, also restart the panel. Until then the in-memory flag stays on. That flag drives `spawn_task` and the worker behaviour (`manager.go:1278`, `engine.go:1719`). The automatic approvals themselves re-read the database (`db/turbo.go:81`, `91`, `157`).

**Spawned tasks**
- They copy the caller's flag (`orchestration.go:355-359`). If the parent is off, the children are off.
- With no caller context they start on. Chats from automation triggers are always on, so their children are on too.

**Who can undo these**
- Any signed-in session. There are no roles.
- I found no agent tool that changes Turbo (grep of `agent/`).

**PLAUSIBLE, not tested:** a Postgres trigger that forces `turbo=false` on insert and update of `tasks` and `conversations`. It would survive restarts and reseeds. A new task would still be on in memory until a restart (`db/tasks.go:327`).

### b. Keeping private ranges out of approved egress

**Global CIDR block rules**
- See point 3 above.
- They survive restarts, reseeds and pulls.
- Any signed-in session can delete them (`server/server.go:1209-1213`). The agent can only read them.

**Per-task block rules**
- The same effect for one task (`db/turbo.go:189-209`).
- They are set when the task is created.
- `spawn_task` copies them only when the target gate is on (`orchestration.go:363-375`).

**Never-list**
- Docker: you cannot add to it. It is built from code and the Docker networks (`sandbox/docker.go:529-590`).
- Kubernetes: `ARTEX_KUBE_CLUSTER_CIDRS` adds ranges that no scope can open (`sandbox/kube.go:239-246`, `320-321`).
  - The Turbo check does not read that list, so rows would still be marked approved, but the proxy would refuse the addresses.
  - PLAUSIBLE, not tested.

**PLAUSIBLE, not tested:** a Postgres trigger on `task_scope`. It would set `approved_by_operator=false` on any non-`manual` row whose `net` overlaps RFC1918. This keeps your own manual approvals working.
- Clean-up hint: at HEAD, auto rows are never approved. So `source='auto' AND approved_by_operator` marks auto rows that Turbo approved, and `source='turbo'` marks rows the agent requested.

### c. Other settings the note asks about

None exist: no global Turbo default and no setting for private ranges.

## 3. Taking the commits without 884a7726

Commits that touch the same files (`git log --oneline HEAD..upstream/main -- <files>`):

```
e08bdb61  web/src/lib/types.ts
067f2bb1  db/db.go, intercept/intercept.go, intercept/turbo_pg_test.go
cda45cf4  web/src/lib/api.ts
786b6af0  db/schema.sql (and adds migration 0041)
4a7d04d1  db/db.go
884a7726  itself
```

- **Code dependencies:** none. Every symbol that 884a7726 adds appears in no other commit (`git log -S`). Examples are `ConversationTurbo`, `IsNeverAllowedPrefix`, `promoteTaskScopeForTurboTx` and `deleteCriticalDirsPattern`.
- **Overlapping changes:** the shared edits sit in separate places in those files. The test helpers that 067f2bb1 uses already exist at HEAD. A clean apply is PLAUSIBLE, but I could not verify it without writing.
- **ee276d07 (Landlock):** it shares no files with 884a7726. It shares files with 30cd47b0, b2c5a4c6, 96b7b5d9 and 90401284, so take those first.
- **Migration trap: CONFIRMED.**
  - 0041 (from 786b6af0) does not depend on 0040.
  - But once 0041 is applied, any later build that contains 0040 refuses to start, because migrations "must be appended, never inserted" (`db/migrate.go:156-165`).
  - Editing 0040 later also breaks startup through the checksum check (`migrate.go:151-152`).
  - So if you skip 884a7726, still take `0040_conversation_turbo.sql` byte for byte, plus its `schema.sql` lines. Without the Go code it only adds an unused column and allows `'turbo'` as a source value.
  - Never add local migration files. Their numbers would collide with upstream's (`migrate.go:80-81`, `145-146`).
- **What skipping costs:** the safer `rm` deny rule (`db/db.go:546-560`, seed v8). The other hardening in 884a7726 (lock order, company inheritance) only matters once Turbo promotion exists.

## 4. Proposal only (not written): the smallest local code change

**Stop private-range promotion**
- In `sandbox/policy.go`, add an exported `OverlapsDefaultDenied(pfx)` next to `IsNeverAllowedPrefix`, built on `defaultDeniedPrefixes`.
- In `db/turbo.go`, use it in `taskScopeAllowedForTurbo` at line 257 and in the resolved-address loop at lines 219-227.
- Optionally, return `false` for `company` at line 290.

**Turbo default off**
- Change `req.Turbo == nil || *req.Turbo` to `req.Turbo != nil && *req.Turbo` at `server/server.go:2100` and `server/conversations.go:121`.
- Pass `false` at `db/conversation.go:101`.
- Set `turbo := false` at `orchestration.go:355`.
- Set `turbo: false` at `create-task-sheet.reducer.ts:123`.

Each change is a few lines that later pulls may conflict with.

## 5. Recommendation

Take all 42 commits; do not skip 884a7726. Skipping it gains little and makes future pulls fragile because of the migration order. Before the first start after the pull:
- create global CIDR block rules for 10.0.0.0/8, 172.16.0.0/12 and 192.168.0.0/16;
- check that no other ranges you care about, such as 100.64.0.0/10 or fc00::/7, need rules too.

After the migration:
- set Turbo off on every chat with SQL or the API;
- create every task with Turbo off;
- review `task_scope` rows with `source IN ('turbo','auto') AND approved_by_operator`.

For internal engagements, disable those rules only for that run and rely on a firewall outside the tool. If you need private ranges allowed and Turbo on at the same time, apply the section 4 patch locally, or wait for an upstream fix.

Open question for the maintainers: is Turbo promotion of RFC1918 ranges intended?
