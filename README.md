# meta7-tui

Terminal UI for the `.harness/` directory that meta7 writes. It lists every `.impl` and `.state.graph` file, pairs them by name, and draws the selected state graph as a diagram on the console.

Run it with no arguments from anywhere inside a repo that has a `.harness/` directory:

```
meta7-tui
```

## Views

The list shows every entry. `◆` means the impl and its state graph both exist, `I` means impl only, `S` means state graph only. Entries from `done/`, `impl_done/` and `archive/` are tagged with their folder.

The detail pane has four tabs:

| Key | Tab | Shows |
|-----|-----|-------|
| `1` | Diagram | the state graph drawn with box-drawing characters, colored by status; open items and violations below it |
| `2` | Impl | the paired `.impl` file rendered as markdown |
| `3` | Mermaid | the same graph as `flowchart TD` source |
| `4` | Raw | the state graph file as written |

## Keys

Focus is either the list or the detail pane. The focused pane is highlighted.

| Focus | Key | Action |
|-------|-----|--------|
| list | `↑ ↓` `j k` `g G` | select entry |
| list | `Enter` `→` | focus the detail pane |
| detail | `↑ ↓` `j k` | scroll lines |
| detail | `← →` `h l` | scroll columns |
| detail | `g G` `Home End` | top / bottom |
| detail | `Esc` | back to the list |
| any | `PgUp PgDn` `b` `Space` `Ctrl+u Ctrl+d` | page scroll |
| any | `1`-`4`, `Tab`, `Shift+Tab` | switch tab |
| any | `/` | filter by name (`Enter` keep, `Esc` clear) |
| any | `a` | ASCII-only glyphs |
| any | `R` | rescan now, re-reading every file |
| any | `p` | pause or resume auto refresh |
| any | `q` | quit |

## Auto refresh

The list and the open views refresh every 30 seconds. Only files whose modification time or size changed are re-read, and the selected entry, tab, focus and scroll position stay where they are. The title bar shows the interval and the time of the last refresh. A failed rescan keeps the last good data and says so in the footer.

```
meta7-tui --refresh 10s   # change the interval
meta7-tui --refresh 0     # turn it off
```

## Small terminals

The layout follows the pane size, so it works in narrow multiplexer panes.

- 80 columns or more: list and detail side by side.
- 40 to 79 columns: one pane at a time. `Enter` opens the detail, `Esc` returns to the list.
- Under 40 columns or 12 rows: compact. The title bar and the detail header drop away and the tabs shorten to `1:Graph 2:Impl 3:Mmd 4:Raw`.
- Under 10 columns or 4 rows: a `terminal too small` message.

## State graph formats

Four layouts exist in practice and all are read: the node-and-arrow DSL (`W1 = impl.subgraph(...)`, `A -> B`, appended `W1.status = "done"` lines where the last entry wins), pipe tables (`id|status|evidence`, drawn as a chain), plain arrow lists, and prose-only files, which show as raw text.

## Development

Tools are pinned in `mise.toml`.

```
mise run dev      # run from source
mise run build    # production binary at bin/meta7-tui
mise run check    # gofumpt, go vet, golangci-lint, cyclomatic complexity (max 15), tests
```

`mise run fmt` rewrites files with gofumpt. To run the smoke test against a real harness:

```
META7_TUI_HARNESS_REPO=/path/to/repo go test ./internal/tui -run RealHarness -v
```
