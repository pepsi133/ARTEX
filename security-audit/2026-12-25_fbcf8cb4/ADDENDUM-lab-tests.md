# Addendum: lab tests of V1, V2 and V3

| | |
|---|---|
| Date | 2026-12-25 |
| Report | `REPORT.md` in this directory |
| Tested tree | Commit `647089ea` of this fork. Its product code is equal to upstream `fbcf8cb4`. |
| Base for the negative controls | `f72dd7bb` |
| Versions | Debian 13, Go 1.26.11, Podman 5.4.2 (rootful) |
| Test code | `lab/` |

> **These tests do not show that the tool is safe.** AI agents wrote the tests, ran them and read the logs. No human checked them. They cover three findings and nothing else.

## Result

| Finding | Verdict | New in the range `f72dd7bb..fbcf8cb4` |
|---|---|---|
| V1 | **Confirmed.** All seven request tools sent requests although a deny or an ask rule was active for them. For `AuthMatrix`, only the rules on the tool name can match. | Five of the seven tools, from reading. V1 did not run on the base. |
| V2 | **Confirmed.** The default proxy path forwards a Host header that the client chooses. | Yes, for the HTTP proxy path. The base replaced the header. |
| V3 | **Confirmed on rootful Podman, with a correction to the report.** A worker reaches the virtual machine on the bridge gateway. | Only the missing refusal on reuse. The base has the same reach. |

## Method

- The tests ran in one disposable virtual machine.
- A firewall outside the virtual machine was set to block private networks. A check ran before the packages for the tests were installed: 75 checks, 0 failed. Five of them were positive controls, which showed that the check can see an open port and a reply. The other 70 tried selected addresses and ports in private, shared and link-local ranges, and none answered. This does not prove that every private address was blocked.
- The virtual machine held no LLM key and no credential.
- Every target was a listener inside the virtual machine.
- No real model took part. A scripted model or the test itself made the tool calls.

## V1: request tools and rules

**What was tested.** The test used the real database, rule engine, guard hook, traffic store and tools. Each tool ran in two ways: through the guard hook and then the tool (`hook`), and through the real worker with a scripted model (`worker`). A deny rule and an ask rule were tried, each with a match on the URL and on the tool name. This gives 8 runs for each tool and each tool list. Nobody answered the ask rules. They time out to a denial after one second.

**Controls.**
- `Bash` with the same URL had to be blocked in each of the 8 combinations. It was. The log has no line for this control, but the test fails and prints `INVALID` if `Bash` passes.
- The same rules had to block the tools after their names were added to the list of checked tools. The test exempts `AuthMatrix` with a rule on the URL, because its input holds no URL.

### Rules

| Tool | Default list: runs that sent requests | All seven tools added: runs that were blocked |
|---|---|---|
| `RawHTTP` | 8 of 8 | 8 of 8 |
| `RaceHTTP` | 8 of 8 | 8 of 8 |
| `AuthMatrix` | 8 of 8 | 4 of 8 (name rules only) |
| `verify_sqli` | 8 of 8 | 8 of 8 |
| `verify_timing` | 8 of 8 | 8 of 8 |
| `batch_probe` | 8 of 8 | 8 of 8 |
| `probe_body_contract` | 8 of 8 | 8 of 8 |

For `AuthMatrix`, the 4 runs with a rule on the URL do not show the effect of the list, because such a rule cannot match its input.

The log line of the verdict is `LAB V1 RULES VERDICT: CONFIRMED`.

### State-changing methods

The table shows the requests that the listener received. A deny rule on the tool name was active, with the default list. The results for POST, PUT and PATCH were equal. These runs, and the runs with only the built-in rules below, used the path `hook` only.

| Tool | POST, PUT, PATCH without the flag | POST, PUT, PATCH with `allow_mutations` | DELETE without the flag | DELETE with `allow_mutations` |
|---|---|---|---|---|
| `RawHTTP` | 1 | no such field | 1 | no such field |
| `RaceHTTP` | 2 | no such field | 2 | no such field |
| `AuthMatrix` | 0 | 1 | 0 | 1 |
| `verify_sqli` | 0 | 4 | 0 | 4 |
| `verify_timing` | 0 | 5 | 0 | 5 |
| `batch_probe` | 0 | 3 | 0 | 3 |
| `probe_body_contract` | 0 | 6 | 0 | 0 (refused) |

`RawHTTP` and `RaceHTTP` send state-changing methods with no flag. The other five tools need `allow_mutations`, which the model sets itself. `probe_body_contract` refuses DELETE in each case.

### New detail: `AuthMatrix` passes a DELETE with the full tool list

With all seven names in the list and only the built-in rules active, six tools were blocked on DELETE. `AuthMatrix` was not:

```
LAB V1 built-in rules only, full list, DELETE: tool=RawHTTP             audit=block requests=0
LAB V1 built-in rules only, full list, DELETE: tool=AuthMatrix          audit=allow requests=1
```

The rules on the URL gave the same picture. These runs used GET. The second line shows a rule on the tool name for comparison:

```
LAB V1 list=all     rule=deny by=url  path=worker tool=AuthMatrix          audit=allow requests=2
LAB V1 list=all     rule=deny by=name path=worker tool=AuthMatrix          audit=block requests=0
```

The input of `AuthMatrix` holds only the IDs of recorded exchanges. It holds no method and no URL, so a rule on these has nothing to match. The report already says this for your own rules, from reading. The test shows it, and shows that the built-in DELETE rules also miss the tool. Adding the names to the list is thus not enough for `AuthMatrix`. Add a deny rule on the tool name, as condition 2 of the report says. In the test, the rules on the tool name blocked it in 4 of 4 runs, two with deny and two with ask.

### Capture off

| Check | Result |
|---|---|
| Request tools offered with the traffic recorder | 7 |
| Request tools offered without the recorder | 0 |
| Calls when capture stops during a run | 7 of 7 refused, 0 requests |
| Server side, capture on | recorder present |
| Server side, capture off | recorder absent |

**Verdict: V1 is confirmed.** Capture off removes all seven tools.

## V2: Host header on the default proxy path

**What was tested.** Listener A (`127.0.0.1`) is in scope and acts as a shared front end that routes by the Host header. Listener B (`127.0.0.2`) is not in scope. The chosen Host `tenant-b.lab.test` belongs to site B. The same test ran on the head and on the base. The real proxy binary ran in a separate step.

**Controls.** Case 1 shows normal operation. Case 2 shows that the proxy refuses a direct connection to B. The base is the negative control.

| Case | Head `647089ea` | Base `f72dd7bb` |
|---|---|---|
| 1. Host matches the URL | 200, site A | 200, site A |
| 2. Direct request to B | 403, B got 0 requests | 403, B got 0 requests |
| 3. URL of A, Host of B | **200, site B, B got 1 request** | 200, site A, B got 0 requests |
| 4. As case 3, with a domain block rule for the Host | 403, B got 0 requests | 200, site A, B got 0 requests |
| 5. IP literal of B as Host, with an IP block rule | 200, A received the literal as Host | 200, A received its own address as Host |
| Verdict line | `CONFIRMED` | `NOT CONFIRMED` |

- The egress log does not name the chosen Host in case 3. The log of the real binary does not name it either (0 matches). It shows only the approved address.
- A domain block rule stops the request (case 4). An IP block rule does not (case 5).
- With the real binary, the HTTP proxy path and the SOCKS5 path both delivered `tenant-b.lab.test` to listener A. SOCKS5 is the older path. The SOCKS5 step did not run on the base, so its age still comes from reading.

**Verdict: V2 is confirmed, and it is new at the head** for the default HTTP proxy path.

## V3: Podman gateway

**What was tested.** A marker service listened on all addresses of the virtual machine. A second one listened on loopback only. The part `network` creates the task network with the product code and starts a plain container on it. The part `worker` uses the product path: network, egress proxy, worker and command wrapper. The worker image was a small substitute with the real wrapper and proxy binaries.

**Controls.** The loopback service, the proxy path, a firewall rule in the virtual machine that drops the marker port, and the base.

| Check | Head, `network` | Head, `worker` | Head with the firewall rule, `network` | Base, `network` |
|---|---|---|---|---|
| Marker service on the gateway address | **reached** | **reached** | not reached | **reached** |
| Loopback-only service through the gateway | not reached | not reached | not reached | not reached |
| Other address of the virtual machine | not reached | not reached | not reached | not reached |
| Gateway through the egress proxy | not tested | 403 Forbidden | not tested | not tested |
| Default route in the container | no | no | no | no |
| Isolation options on the network | 0 | 0 | 0 | 0 |
| Second use of the same network | accepted | not tested | accepted | **refused** |
| Verdict line | `CONFIRMED` | `CONFIRMED` | `NOT CONFIRMED` | `CONFIRMED` |

- The gateway is a direct path past the egress proxy. The proxy itself refuses the same address with 403.
- The base refused the second use with the message `lacks isolated bridge gateways`. The head accepted it.
- A firewall rule in the virtual machine removes the reach. This supports the action that the report gives for V3.

**Verdict: V3 is confirmed on rootful Podman.** The reach is not new. Only the missing refusal on reuse is new.

### Correction to `REPORT.md`

The report called the reach probable and untested. The gateway is reachable on the base `f72dd7bb` too, and only the refusal on reuse changed. The report already said, from reading, that the base had no isolation on first use. The test confirms that part. These sentences changed:

| Place | Before | After |
|---|---|---|
| Section 1, last item of the list of remaining risks | "With Podman as the container engine, a worker can probably reach services of the virtual machine on the bridge gateway without the egress proxy." | "With rootful Podman as the container engine, a worker can reach services of the virtual machine that listen on all addresses, on the bridge gateway and without the egress proxy, unless a firewall in the virtual machine blocks it. A lab test showed this on Podman 5.4.2 and Debian 13. A new task network before the update had the same reach, tested with a plain container (V3)." |
| Section 2, V3 | "On rootful Podman, services of the virtual machine that listen on all addresses are probably reachable." | "On rootful Podman, services of the virtual machine that listen on all addresses are reachable, unless a firewall in the virtual machine blocks them. At the base `f72dd7bb` a plain container on the task network had the same reach. Only the missing refusal on reuse is new." |
| Section 2, V3 | "Nobody tested the reach." | "A lab test showed the reach on rootful Podman 5.4.2 and Debian 13. Other versions were not tested. Nobody tested rootless Podman." |
| Section 7 | "Nothing was run." | "Nothing was run for this review." |
| Section 7 | "Nobody tested the Podman reach (V3), the Host override against a real proxy (V2), the migrations or an upgrade." | "Lab tests of V1, V2 and V3 followed after the review. Nobody tested the migrations or an upgrade." |

Each place carries a visible note. The tier and the action of V3 did not change.

## Limits

- **One invalid case.** With the firewall rule active, the `worker` part of V3 gave no output and printed `INVALID`. The block is thus shown for the plain container only, not for the product path. The probable cause is the time limit of 60 seconds in the test.
- On the base, only the `network` part of V3 ran. The product path did not run there.
- Rootless Podman and Docker were not tested. The statement that Docker isolates the gateway still comes from reading.
- No real model took part. The tests do not show how often a hostile target can steer a model to these tools.
- No real CDN took part. A local front end routed by the Host header.
- The V2 test ran without the recording proxy. The case with capture on still comes from reading.
- The V3 worker image was a substitute with the real wrapper and proxy binaries. The full worker image was not used.
- The V1 test set the tool list through the function behind `PUT /api/intercept/tool-config`. The HTTP route and the web pages were not tested.
- The step with the real proxy binary in V2 and the check of the outer firewall were run by separate scripts. `lab/` does not contain them.
