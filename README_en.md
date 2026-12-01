# ArcMD-Plugin

中文: [README.md](README.md)

A personal collection of [ArcMD](https://github.com/Ciao1019/ArcMD) plugins. Currently there are two plugins: a Markdown linter/fixer and a CJK–Latin spacing helper. A color theme is also included: `style/Chernobyl.json`.

![](docs/assets/readme/markdownlint.png)
![](docs/assets/readme/md-padding.png)
![](docs/assets/readme/Chernobyl.png)

| Plugin | What it does | Permissions |
| --- | --- | --- |
| `markdownlint` 0.1.0 | 32 rule checks + automatic fixes | `document:read`, `space:read`, `space:write` |
| `md-padding` 0.1.0 | Adds spaces between CJK and Latin text/digits, rewriting the whole file | `document:read`, `space:read`, `space:write` |

## Plugin details

### markdownlint: check + fix

Two commands:

| Command | Behavior | Writes to file? |
| --- | --- | --- |
| 检查 Markdown 规范 (Check Markdown style) | Outputs a Markdown report: line number / rule / description, plus a legend of matched rules | No |
| 检查并修复 Markdown (Check and fix Markdown) | Automatically fixes mechanically fixable issues, writes the file back, then lists what remains | Yes (refuses when dirty) |

- **32 rules**, 29 enabled by default: MD001 MD003 MD004 MD009 MD010 MD012 MD018 MD019 MD022 MD023 MD024 MD025
  MD026 MD029 MD031 MD032 MD034 MD036 MD037 MD038 MD039 MD040 MD041 MD046 MD047 MD048 MD055 MD056 MD058;
  MD013 (line length), MD033 (inline HTML), and MD044 (proper names) require configuration before enabling.
- **Automatic fixes** cover MD003/004/009/010/012/018/019/022/023/026/029/031/032/034/037/038/039/047/058.
  On the test file, **22 issues were auto-fixed and 8 remain** (MD001: which heading level to use; MD024: how to rename
  duplicate headings; MD040: which language to specify; MD055/056: the line is body text placed in the wrong spot).
  Fixes are **idempotent**.
- **Write-back strategy**: `space.read_file` → `space.write_file` with `expectedSha256`; refuses on dirty files and
  aborts on conflicts. Since the host does not consume `Edits`, this is the only path for changing a document — the
  trade-off is that the cursor jumps and the undo chain is broken.
- **Configuration (6 items)**: `disabled` (comma-separated rule IDs), `maxLineLength` (`0` = skip MD013),
  `headingStyle` (`consistent`/`atx`/`setext`), `tablePipeStyle` (`consistent`/`leading_and_trailing`/
  `no_leading_or_trailing`), `properNames` (capitalization consistency), `allowHTML` (whether to report MD033).

### md-padding: CJK/Latin typography

Two commands:

| Command | Behavior | Writes to file? |
| --- | --- | --- |
| 中英文排版 (CJK/Latin spacing) | Automatically adds spaces between CJK and Latin text/digits | Yes (refuses when dirty) |
| 中英文排版预览 (CJK/Latin spacing preview) | Previews the spaces that would be added | No |

- Adds spaces only between CJK and Latin text/digits: `使用Go语言` → `使用 Go 语言`, `第3章` → `第 3 章`.
- Leaves inline code, `$formulas$`, link URLs, HTML, frontmatter, and fenced code blocks alone; supports an
  `ignoreWords` allowlist.

## Color theme: Chernobyl

`style/Chernobyl.json` is an ArcMD style configuration file; both light and dark palettes live in the same file.

### Usage

1. Open **Settings → Appearance → Toolbar & Style → "Open style configuration file"**. You can also search for the
   same command in the command palette with `⌘K`.
2. Replace the contents with `style/Chernobyl.json`.
3. Click **"Reload style configuration"**.

### Colors

| Field | Purpose |
| --- | --- |
| `paper`, `text`, `muted` | Paper background, body text, secondary text |
| `headingText`, `boldText`, `accent` | Headings, bold text, accent color |
| `tableHeader`, `tableHeaderText`, `tableLine`, `tableStripe` | Table header, header text, divider lines, zebra striping |
| `highlight`, `highlights.*` | Default highlight, plus the six highlighter colors: yellow / green / blue / red / purple / orange |
| `textColors.*`, `cellFills.*` | The six text colors and matching cell background colors |
| `boldWeight`, `headingWeight`, `tableAlign`, `tableHeaderAlign` | Font weights and table alignment |

## Installation

Ready-made packages are in `dist/`:

| File |
| --- |
| `dev.arcmd.markdownlint-0.1.0.zip` |
| `dev.arcmd.md-padding-0.1.0.zip` |

1. Press `⌘⇧L` to open the library, then select **Plugins** on the left.
2. Click the **+** button in the upper-right corner (tooltip: "Install plugin from local .zip") and pick one of the
   zips above.
3. Confirm the permission dialog (both plugins need "read document + read/write space files").
4. After installation, search the command palette (`⌘K`) for 检查 Markdown 规范, 检查并修复 Markdown, or 中英文排版.

## Building

```bash
bash tools/build.sh                 # Build both plugins as wasip1 wasm
go test ./...                       # Unit tests + real-wasm end-to-end tests + parity checks against real markdownlint
go run ./tools/pack                 # Build installable zips into dist/
go run ./tools/run -plugin plugins/markdownlint -command lint -doc README.md
```

For post-install verification, see **[docs/testing.md](docs/testing.md)** — test files, seven cases, 29 lines of
line-by-line expectations, and a troubleshooting table. (The document is currently in Chinese.)

> `plugin.wasm` and `dist/*.zip` are build artifacts and are not tracked in the repository; run the first two
> commands after cloning to regenerate them.

> <strong>Showing the plugin author requires a change to the ArcMD source </strong>`internal/app/plugins.go`<strong>.</strong>

## Layout

```text
sdk/            Plugin-side SDK: ABI frame encoding/decoding, wasmimport wrappers, host calls, protocol types, report builders
plugins/        Plugins (each with arcmd-plugin.json + main.go + plugin.wasm)
  markdownlint/ 32 rules; lint is read-only, lint-fix rewrites the whole file
  md-padding/   CJK↔Latin spacing, rewrites the whole file
tools/
  harness/      Host harness: runs real wasm with wazero, implements arcmd.call / read_result
  run/          Runs a plugin once from the CLI and prints the Response
  pack/         Builds zips (manifest at archive root, entry validation, fixed timestamps for reproducibility)
  manifestcheck/Validates manifests using the rules from internal/plugin/manifest.go
  build.sh      Batch build with GOOS=wasip1 GOARCH=wasm
dist/           Installable zips
testdata/       Acceptance samples (lint with markers / clean version / before-and-after spacing) + baseline output from real markdownlint
```

## Constraints

- This directory is a standalone Go module and does not affect `go test ./...` in the ArcMD root module.
- The plugins do not modify the ArcMD core; the only exception is a UI change to show the author on installed cards
  (`internal/app/plugins.go`, 7 lines).
- Plugins run only as `wasm` (wazero / WASI); cgo is forbidden.
- No `document:write` is requested (the host does not consume `Response.Edits` either); all write-backs go through
  `space.write_file` with a dirty guard and optimistic concurrency check.

## License

MIT, see [LICENSE](LICENSE). Copyright (c) 2026 H1DDENADM1N.
