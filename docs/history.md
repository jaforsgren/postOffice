# Request history and timing

## History

Every execution started from the TUI (HTTP, gRPC, Service Bus and AMQP, including replays) is recorded with its resolved URL/target, headers and body, collection, environment name, status, duration, timing phases, test results (passed/failed counts), timestamp and response size. Workflow runs are not recorded.

- `ctrl+y` on a request shows that request's history. On a folder or in another view it shows every request.
- `:history` (`:hist`, `:hi`) shows every request, also from a single request's history.
- Rows show when (`just now`, `2m ago`, `14:03`, `yesterday 14:03`, then the date) · status · protocol · request · duration · size · environment, and the URL when the terminal is wide enough. Narrow terminals drop environment, size, protocol and duration in that order. Days are separated by `── Today ──`, `── Dec 21 ──` rows, which the cursor skips.
- A duration is amber at 1.5× and red at 3× that request's median duration, once the request has at least 3 runs.
- Markers: `⚑` pinned, `◆` marked for diffing, `↻` recorded by a replay.
- `enter` opens the recorded entry in the response view without sending anything; timing (`t`), `o`, the `y…` yanks and `s` work there, and `esc` returns to the history.
- `ctrl+e` replays the entry with exactly the recorded resolved inputs. Variables are not re-resolved and pre-request/test scripts do not run.
- `tab` shows the selected entry's details beside the list: request, status, duration, environment, collection, tests, headers and body (`]` / `[` scroll).
- `/` searches request names, URLs and environment names. `f` cycles the filter: all → failed → success → each protocol → each environment present. Failed means an error, a non-2xx status or a failed test; entries without an environment are only reachable through all, failed and success. The heading shows the scope, filter and search; `esc` clears the search first.
- `J` jumps to the entry's request in the requests view; `S` saves the entry as a saved response of its request. Both report when the request no longer exists.
- `space` marks an entry. `=` on another entry then diffs the marked entry (`-`) against the selected one (`+`); without a mark it diffs the entry against the current response. In the diff, `s` switches between the response side (status, sorted headers, pretty-printed body) and the request side (method and URL, sorted headers, pretty-printed body), and `n` / `N` jump between changes.
- `p` pins an entry: pinned entries are never dropped to stay within the cap, nor cleared by `D`.
- `Z` groups the history by request: one row per request with its run count, latest status, pass rate and a sparkline of its latest 16 durations. `z` (or `enter`) lists a group's entries; `z` on one of them folds the group again.
- `d` deletes the selected entry and `D` the listed entries (scope, filter and search applied) except pinned ones, each after a `y`/`n` confirmation.

History is persisted to `~/.postoffice/history.json`, capped at the 200 most recent entries; pinned entries are kept on top of that. Files written by earlier versions load unchanged. Because entries contain resolved secrets such as auth headers and connection strings, the file is written with owner-only permissions (`0600`).

## Timing breakdown

Press `t` (or run `:timing`) in the response view (also on a history entry opened with `enter`) to open a waterfall popup of the request's phases:

- **HTTP**: DNS lookup, TCP connect, TLS handshake, TTFB and content download. On a reused connection, DNS/TCP/TLS show as `reused`; phases that don't apply (DNS for an IP address, TLS for plain HTTP) show as `n/a`.
- **gRPC** (workflow steps): connect + reflection, invoke.
- **AMQP**: dial (DNS + TCP), handshake (TLS + AMQP), open channel, publish.
- **Azure Service Bus** (sends and peeks): total only.

Phases the request never reached because it failed are left out. Press `t`, `q` or `esc` to close.
