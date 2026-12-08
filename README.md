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
| `5` | Waves | one row per wave: progress bar, done count, gate status, commit sha, node ids. `Enter` on a row opens that wave's first node in the diagram |

When nodes have a `wave`, the diagram labels each rank with its wave in a left gutter (`w1`, `w1-3` when a rank mixes waves, `FINAL`), and the Mermaid export groups nodes into one subgraph per wave.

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
| any | `1`-`6`, `Tab`, `Shift+Tab` | switch tab |
| any | `/` | filter by name (`Enter` keep, `Esc` clear) |
| any | `a` | ASCII-only glyphs |
| any | `R` | rescan now, re-reading every file |
| any | `p` | pause or resume auto refresh |
| any | `q` | quit |

## Inspecting a node

On the Diagram tab, with focus in the detail pane, press `Enter` to select a box (it gets a double frame). Arrow keys move between boxes: up and down change rank, left and right move within a rank. The view follows the selection.

Press `Enter` on a box to open its detail: kind, wave, status and commit, what it comes after and what it unblocks, its `work_dirs`, evidence, the full status history, and its contract. The contract is the section of the paired impl file that describes the node. It is found by, in order: a heading that names the node, an envelope titled with the node, an unindented unit block that starts with the node, a gate or commit section for the node's wave, and finally every line that mentions the node. The panel names the rule that matched, so a wrong match is visible.

`Esc` steps back one level: inspect, then select, then browse, then the list.

## Section-style state graphs

Graphs written as indented sections are parsed too: `WAVE n:` and `WAVE n GATES:` headings with `ID: status (note)` entries underneath, `FINAL:`, `RETRY_COUNTS:`, and other named sections such as `GATES:`. Edges are inferred from wave order (units, then gates, then the commit, then the next wave) and the summary line says so.

Inline declarations work too: `WAVE n : A, B`, `GATE WAVE n : G` and `FINAL : C` define nodes (spaces before the colon are fine). Such nodes start as pending. A `STATUS : wave_N_dispatched` header marks wave N running, and a `STATUS` of a done word marks everything done. `STATUS` and the `NOTES:` block are never nodes.

## Incomplete work

Each list row starts with a marker computed from the state graph: `●` still has pending, running or open work, `✗` has a failed node, `✓` is complete, and a blank means there is no state graph to measure (impl-only entries are never guessed). At 30 columns or more the row ends with counts: `3p` pending or running nodes, `1f` failed, `2o` open items. The detail header says `incomplete: ...` or `complete`. Type `/!` to list only incomplete entries; add text after `!` to also match names. Long header lines wrap to the pane width instead of being cut.

## Open items and paths

Tab `6` lists the graph's `OPEN.n` and `violation.n` items: violations, then open items, then closed ones dimmed, each wrapped to the width with its closing evidence. A line like `OPEN.3.status = "closed"` closes item 3 and never adds an item. The Diagram tab only shows a one-line pointer to this tab. The header shows the impl and state graph paths relative to the directory the tool was started in, shortened from the left when the pane is narrow.

When a graph has edges but also two or more nodes with none (a queue of units written after a decision node), those nodes are chained in file order after the last node that has no outgoing edge. The summary line says `queue chained after <node> (file order)`.

## Sparse state graphs

Some state graphs have only status lines: nodes but no edges. The tool then reads `(depends on a, b)` and `depends on all` from the paired impl's unit bullets (a gate with no stated dependency follows every earlier unit). With no impl, or nothing found, it chains the nodes in file order, leaving the run node (kind `impl`) out. The summary line says `edges from impl` or `edges inferred (file order)`. Graphs that declare their own edges are never touched.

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
mise run build    # production binary at bin/meta7-tui (version stamped from git describe)
mise run install  # build, then install to $HOME/.local/bin/meta7-tui (replaces any existing copy)
mise run check    # gofumpt, go vet, golangci-lint, cyclomatic complexity (max 15), tests
```

`mise run fmt` rewrites files with gofumpt. To run the smoke test against a real harness:

```
META7_TUI_HARNESS_REPO=/path/to/repo go test ./internal/tui -run RealHarness -v
```
