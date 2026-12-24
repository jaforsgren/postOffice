# Configuration

PostOffice keeps its state in JSON files in `~/.postoffice/` (or `$POSTOFFICE_CONFIG_DIR`). `:config` opens `collections.json` in `$EDITOR` and reloads it when the editor exits. Every file is owner-only (`0600`): history, workflow runs and saved responses hold resolved secrets.

| File | Contents |
|---|---|
| `collections.json` | Paths of loaded collections and environments, reloaded on startup |
| `session.json` | The last view and the selected row in it (`view`, `selections`, restored on start and with `:session`), the hidden top bar (`top_bar_hidden`) and the CLI selection (`postOffice use`). Owner-only. Sessions saved with the older `mode`/`cursor` are read once and rewritten |
| `history.json` | [Request history](history.md), the 200 most recent entries plus pinned ones |
| `workflow_runs.json` | The latest finished run of each workflow (steps, logs, responses, timing), shown again when the workflow is opened |
| `saved_responses.json` | Responses saved with `s` |
| `favorites.json` | Favorite requests (`f`) |
| `aliases.json` | [CLI aliases](cli.md#aliases) |

Older versions kept these files directly in your home directory as `~/.postoffice_<name>.json`. On startup they are moved into `~/.postoffice/` once (logged in `:logs`); a file whose new path already exists is left alone. Any of the files, or the directory itself, may be a symlink (for example into a dotfiles repository): a symlink is moved as a link, and saving writes through it to the file it points at, so it stays a link.

Next to each collection:

| File | Contents |
|---|---|
| `<collection>.dependencies.yaml` | [Request dependencies](dependencies.md) |
| `workflows/<collection>/*.yaml` | [Workflows](workflows.md) |

## Environment variables

| Variable | Used for |
|---|---|
| `VISUAL`, `EDITOR` | Editing requests, scripts and dependency files, and opening reports (falls back to `nvim`, then `vim`) |
| `NO_COLOR` | Disables colors in headless text reports |

`GRPC_PROTOSET`, set as a collection or environment variable, points [gRPC](grpc.md) at a descriptor set when server reflection is unavailable.

## Debug logging

```bash
postOffice --log debug.log
```

Logs file reads, writes, and errors.
