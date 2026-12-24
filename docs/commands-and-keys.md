# Commands and keys

Press `?` (or `:h`) in any view for the keys that work there.

## Opening things

cmdban, postOffice and LGTMFaster use the same keys to open an item outside the TUI:

| Key | Action |
|---|---|
| `ctrl+g` | Edit in `$EDITOR`; the change is saved back |
| `o` | View read-only in `$EDITOR` (markdown, report) |
| `ctrl+o` | Open in the browser |
| `O` | Open what the item lives in: the board in the browser, the file in Finder, the repository folder |

postOffice has no browser, so `ctrl+o` is jump back there (with `ctrl+]` forward), as in Vim. This is the one documented exception to the shared keys.

## Commands

Press `:` to enter command mode. `esc` leaves it, `enter` runs the command.

| Command | Action |
|---|---|
| `:l <path>` | Load a collection |
| `:le <path>` | Load an environment |
| `:c` | Collections |
| `:r` | Requests |
| `:env` | Environments |
| `:var` | Variables |
| `:cv` | Edit the collection's own variables |
| `:edit` | Edit the selected request |
| `:wf` | Workflows |
| `:wf new <id>` | Create a workflow |
| `:wf run <id>` | Run a workflow |
| `:ro` | [Run options](workflows.md#run-options) |
| `:repeat <n>` / `:rep <n>` | Run the selected request (Requests) or workflow (Workflows) `n` times in a row, 1-1000 |
| `:changes` | Unsaved changes |
| `:session` | Restore the last session |
| `:hist` | History of all requests |
| `:lis` | [Listeners](servicebus.md#watching): messages seen by watched PEEK requests |
| `:deps` | Dependency graph of the selected request |
| `:t` | Timing breakdown (response view) |
| `:config` | Edit the main config (loaded collections and environments) in `$EDITOR`; reloaded on exit |
| `:logs` | Session logs, errors in red |
| `:w` | Save |
| `:wq` | Save and quit |
| `:q` | Quit |
| `:h` | Help |

Paths support `~/` expansion, e.g. `:load ~/postman/api.json`. Loaded collections and environments are restored on startup.

## Every view

| Key | Action |
|---|---|
| `ctrl+e` | Run: send the request, run the folder, resend, run the workflow |
| `1`–`4` | Collections / Requests / Environments / Variables |
| `T` | Toggle the top bar |
| `?` | Help |
| `:` | Command mode |
| `q` | Back; quits from Collections |
| `ctrl+c` | Quit |

## Lists

| Key | Action |
|---|---|
| `j` / `k` | Move up/down |
| `gg` / `G` | First/last item |
| `ctrl+u` / `ctrl+d` | Half a page up/down |
| `enter` | Open or execute |
| `h` / `esc` | Go back |
| `/` | Search (collections, requests, environments, variables, workflows) |
| `i` | Info (also on a collection) |
| `tab` | Toggle split view (info pane leads with a folder's documentation, or a collection's in the combined view, and lists the collection and folder variables in scope) |
| `ctrl+o` / `ctrl+]` | Jump back/forward (previous folder or collection, also from other lists) |
| `ctrl+g` | Edit the selected request, folder, collection, environment or workflow in `$EDITOR` |
| `O` | Reveal the collection/environment file (Finder/Explorer) |
| `r` | Refresh |
| `ctrl+n` | Next environment |
| `ctrl+y` | History of the selected request (all requests when none is selected) |

## Requests

| Key | Action |
|---|---|
| `e` / `E` | Edit request / all scripts in `$EDITOR` (one tab each) |
| `d` / `D` | Delete / duplicate |
| `f` | Toggle favorite |
| `i` | Request info + response |
| `J` | Raw JSON |
| `H` | Saved responses |
| `V` | Edit used variables (on a folder: the folder's own variables) |
| `ctrl+e` | Execute request / run folder |
| `P` | Run stale prerequisites, then the request |
| `#` | Repeat run: asks for a count (`:repeat `) and sends the request that many times in a row. The row shows `▶ 3/10`; `ctrl+x` cancels the iteration in flight and ends the run. Each send is recorded in history; the summary (passed/failed, min/avg/max duration) shows in the status bar and heads the last response |
| `L` | Edit request dependencies |
| `M` | Dependency graph |
| `ctrl+x` | Cancel the request being sent; in the workflow views, stop the running workflow |
| `w` | Watch the selected [PEEK request](servicebus.md#peeking) in the background, or every one in the selected folder (again: stop) |
| `W` | Listeners view |
| `z` / `Z` | Expand/collapse the folder in place / all folders |
| `shift+↑` / `shift+↓` | Jump to the previous/next folder |
| `.` | Repeat the last action (execute, delete, duplicate, favorite, expand) |
| `u` / `ctrl+r` | Undo / redo the last saved change |

## Responses

| Key | Action |
|---|---|
| `j` / `k` | Scroll |
| `gg` / `G` | Top/bottom |
| `ctrl+u` / `ctrl+d` (or `u` / `d`) | Half-page scroll |

Info, JSON, logs, help, history diffs, listener messages and the workflow run view scroll the same way.
| `ctrl+e` | Resend request |
| `t` | Timing breakdown |
| `s` | Save response |
| `ya` | Copy request + response |
| `yb` | Copy response body |
| `yr` | Copy as curl/grpcurl |
| `yy` | Copy resolved URL |
| `o` | Open Markdown report |

## Request editor

| Key | Action |
|---|---|
| `j` / `k` | Select field |
| `enter` | Edit / save a single-line field |
| `ctrl+s` | Save a multi-line field |
| `tab` | Insert the selected suggestion, again for the next one |
| `V` | Edit the request's variables |
| `ctrl+g` | Open in `$EDITOR` |
| `esc` | Cancel / exit |
| `:w` | Write changes to file |

The gRPC editor adds `enter` to toggle TLS and `ctrl+f` to browse server reflection.

## Dependency graph

| Key | Action |
|---|---|
| `j` / `k` | Select a request |
| `enter` / `r` / `P` / `ctrl+e` | Run the selected request after its stale prerequisites |
| `l` / `→` | Jump to the request in the requests view |
| `esc` / `q` | Back |

## Request history

| Key | Action |
|---|---|
| `j` / `k` | Navigate entries (newest first, under a separator per day) |
| `enter` | Open the recorded entry in the response view without sending (`t`, `o`, `y…`, `s` work there; `ctrl+e` replays it); on a request group, list or fold its entries |
| `ctrl+e` | Replay the entry |
| `tab` | Toggle the details pane (request, status, duration, environment, tests, headers, body); `]` / `[` scroll it |
| `/` | Search request names, URLs and environments |
| `f` | Filter: all → failed → success → each protocol → each environment |
| `J` | Jump to the entry's request in the requests view |
| `S` | Save the entry as a saved response of its request |
| `yr` / `yb` / `yy` / `ya` | Copy as curl / response body / URL / request and response |
| `o` | Open the entry's report in `$EDITOR` |
| `space` | Mark the entry (again: unmark) |
| `=` | Diff the marked entry against the selected one; without a mark, the entry against the current response |
| `p` | Pin / unpin the entry |
| `Z` / `z` | Group by request / list or fold a group's entries |
| `d` | Delete the entry |
| `D` | Clear the listed entries, except pinned ones |
| `esc` / `q` | Clear the search, then close the history |

In a history diff, `s` switches between the request and the response side, `n` / `N` jump to the next / previous change and `esc` / `q` closes it.

## Listeners

| Key | Action |
|---|---|
| `j` / `k` | Navigate messages (newest enqueued first); below the newest, the selection stays put and new arrivals are counted |
| `gg` / `G` | Newest message, following new arrivals again / oldest message |
| `enter` | Show the message's properties and body |
| `n` / `N` | Next / previous message (message view) |
| `ctrl+e` | Send the message again to its queue or topic |
| `S` | Save the message as an `ASB` request next to its PEEK request |
| `y` | Copy the message body |
| `o` | Open the message (message view) or every listed message as JSON in `$EDITOR` |
| `/` | Search subjects, properties and bodies (`esc` clears) |
| `f` | Show one listener's messages; again for the next, then all |
| `p` | Pause: hold new messages back until `p` again |
| `c` | Clear the messages seen so far |
| `ctrl+x` | Stop every listener |
| `esc` / `q` | Close the message, then the listeners |

## Workflows

| Key | Action |
|---|---|
| `a` | Add step |
| `e` / `E` | Edit request/scripts |
| `<` / `>` | Run up to / from the step |
| `x` | Run the step |
| `R`, `ctrl+e` | Run all |
| `#` | Repeat run: asks for a count (`:repeat `) and runs the workflow that many times, as one run of that many iterations (overrides `:ro iterations` for that run). `ctrl+x` cancels; the summary (iterations passed/failed, min/avg/max duration) shows in the status bar, the run report and the side pane |
| `.` | Repeat the last partial run |
| `r` | Reload workflows from disk |
| `enter` | Step response |
| `tab` | Step panel (`[` / `]` scroll it) |
| `z` / `Z` | Expand/collapse the folder step / all folder steps |
| `X` | Abort the running step: the selected one, else the innermost. The run carries on |
| `i` | Step info: request, logs, last request sent and response |
| `d` | Delete step |
| `/` | Search workflows and steps; `n` / `N` jump to the next/previous match |
| `o` | Open the run report |

An expanded folder step lists its sub-workflow's steps under it, with the run's results. Sub-steps can be inspected (`enter`, `i`, `tab`, `e`) and run alone with `x`. Deleting them, editing their scripts and `<`/`>` need the folder's own workflow.

A partial run (`x`, `<`, `>`) keeps the previous run's results and logs for the steps it doesn't run.
