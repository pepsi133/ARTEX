# ARTEX MCP Stdio Server (`artex-mcp-server`)

`cmd/artex-mcp-server` exposes a running ARTEX instance over the Model Context Protocol (MCP) JSON-RPC 2.0 stdio transport so external MCP clients and IDEs can inspect tasks, coverage, findings, egress posture, and reports, or start tasks and finding retests via ARTEX's authenticated HTTP API.

## Build

```bash
go build -trimpath -o artex-mcp-server ./cmd/artex-mcp-server
```

## Configuration

| Environment variable | Required | Description |
| --- | --- | --- |
| `ARTEX_URL` | Yes | Base `http://` or `https://` URL of the ARTEX server (for example `http://127.0.0.1:8787`). Credentials embedded in the URL are rejected. |
| `ARTEX_TOKEN` | Recommended | Operator Bearer JWT sent in `Authorization: Bearer <token>`. Never logged or echoed in errors. |
| `ARTEX_MCP_SERVER_TURBO` | No | Operator opt-in for Turbo on created tasks. Unset, empty or a false value (`0`, `f`, `F`, `false`, `False`, `FALSE`): `artex_create_task` sends `"turbo": false`, so the task starts with Turbo off. Each approval request waits for an operator in the ARTEX Web UI, or ends at its timeout if it has one. A true value (`1`, `t`, `T`, `true`, `True`, `TRUE`): it sends `"turbo": true`, and the server prints one notice line to stderr at start. White space around the value is ignored. Any other value stops the start with an error. |

## Security Boundaries

- **No approval tools**: target-gate and command-intercept approvals are not exposed as MCP tools. The model that calls the tools cannot switch Turbo on through a tool call: `turbo` is not a tool argument and a `turbo` key in the tool arguments is ignored.
- **Turbo is an operator opt-in**: whoever controls the environment of the server process sets `ARTEX_MCP_SERVER_TURBO`. For a stdio server that is the configuration of the MCP host (the `env` block of the server entry). Keep that configuration out of the write access of the connected model. With the variable on, each task that `artex_create_task` creates starts with Turbo on: ARTEX accepts the approval requests of the task (target approvals and interception approvals) without a human, and `ask_operator` does not pause for an operator answer. The scope of the task does not limit these acceptances. Block and deny rules stay in force, and Turbo never accepts some requests. A task that such a task starts with `spawn_task` inherits Turbo. Turbo has more effects than this list. For the approval and scope rules, see "Turbo mode" in the [README](../README.md). Set the variable only where no human approval is intended. Finding retests always start with Turbo off.
- **The goal text sets the task scope**: a task that this server creates has no linked company. ARTEX seeds its initial operator-approved scope from the first target in the goal text. If ARTEX refuses that target, it seeds no scope. The connected model writes the goal text, so it chooses that scope, with Turbo on or off, and no human approves it. With Turbo on, ARTEX also records agent-requested scope entries that lie inside that scope as approved. The target gate is off for such a task unless an operator switches it on.
- **No redirect following**: HTTP redirects are refused so Bearer tokens cannot leak to another origin.
- **Strict ID validation**: `task_id` and `finding_id` must be positive integers before constructing API paths.
- **Bounded payloads**: JSON-RPC input lines are capped at 1 MiB and HTTP responses at 512 KiB.

## Available Tools

- Read-only: `artex_health`, `artex_list_tasks`, `artex_get_task`, `artex_list_findings`, `artex_get_task_coverage`, `artex_get_task_frontier`, `artex_get_task_egress`, `artex_get_task_report`
- Operator actions: `artex_create_task`, `artex_start_finding_retest`
