# meta7-tui

Terminal UI for the `.harness/` directory that meta7 writes. It lists every `.impl` and `.state.graph` file, pairs them by name, and draws the selected state graph as a diagram on the console.

Run it with no arguments from anywhere inside a repo that has a `.harness/` directory:

```
meta7-tui
```

## Views

The left pane lists entries. `◆` means the impl and its state graph both exist, `I` means impl only, `S` means state graph only. Entries from `done/`, `impl_done/` and `archive/` are tagged with their folder.

The right pane has four tabs:

| Key | Tab | Shows |
|-----|-----|-------|
| `1` | Diagram | the state graph drawn with box-drawing characters, colored by status; open items and violations below it |
| `2` | Impl | the paired `.impl` file |
| `3` | Mermaid | the same graph as `flowchart TD` source |
| `4` | Raw | the state graph file as written |

## Keys

`↑ ↓` select · `← →` scroll sideways · `PgUp PgDn` scroll · `1`-`4` or `Tab` switch view · `/` filter by name · `a` ASCII-only glyphs · `R` rescan · `q` quit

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
