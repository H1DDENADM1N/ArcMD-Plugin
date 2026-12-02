# ArcMD-Plugin

中文: [README.md](README.md)

A personal collection of [ArcMD](https://github.com/Ciao1019/ArcMD) plugins. Currently five plugins: a Markdown linter/fixer, a CJK–Latin spacing helper, a spell checker (terms / repeated characters / repeated words / full-width letters / English spelling, report-only), a forced line wrapper (breaks over-long body lines at word boundaries, with dictionary-based Chinese segmentation), and a zero-width text watermark tool (add / parse / update / remove invisible watermarks). Four color themes are also included in `style/`: `Chernobyl.json`, `Blackout.json`, `BlackoutGamer.json`, and `ChernobylBlue.json`.

| Plugin screenshots | | | | |
| --- | --- | --- | --- | --- |
| markdownlint | md-padding | spellcheck | force-wrap | blind-watermark |
| ![markdownlint](docs/assets/readme/markdownlint.png) | ![md-padding](docs/assets/readme/md-padding.png) | ![spellcheck](docs/assets/readme/spellcheck.png) | ![force-wrap](docs/assets/readme/force-wrap.png) | ![blind-watermark](docs/assets/readme/blind-watermark.png) |

| Theme screenshots | | | |
| --- | --- | --- | --- |
| Chernobyl | Blackout | BlackoutGamer | ChernobylBlue |
| ![Chernobyl theme](docs/assets/readme/Chernobyl.png) | ![Blackout theme](docs/assets/readme/Blackout.png) | ![BlackoutGamer theme](docs/assets/readme/BlackoutGamer.png) | ![ChernobylBlue theme](docs/assets/readme/ChernobylBlue.png) |

| Plugin | What it does | Permissions |
| --- | --- | --- |
| `markdownlint` 0.1.1 | 32 rule checks + automatic fixes | `document:read`, `space:read`, `space:write` |
| `md-padding` 0.1.1 | Adds spaces between CJK and Latin text/digits, rewriting the whole file | `document:read`, `space:read`, `space:write` |
| `spellcheck` 0.1.1 | Terms, repeated chars/words, full-width letters, English spelling — report-only, with a copyable patch block | `document:read`, `space:read` |
| `force-wrap` 0.1.0 | Hard-wraps body lines that exceed a set width at word boundaries, dictionary-based Chinese segmentation, rewrites the whole file | `document:read`, `space:read`, `space:write` |
| `blind-watermark` 0.1.0 | Adds / parses / updates / removes an invisible text watermark, rewriting the whole file | `document:read`, `space:read`, `space:write`, `secrets` |

## Download

| File | What it is | Source |
| --- | --- | --- |
| [dev.arcmd.markdownlint-0.1.1.zip](https://github.com/H1DDENADM1N/ArcMD-Plugin/releases/download/dev.arcmd.markdownlint-v0.1.1/dev.arcmd.markdownlint-0.1.1.zip) | Markdown lint + automatic fixes | [dev.arcmd.markdownlint-v0.1.1](https://github.com/H1DDENADM1N/ArcMD-Plugin/releases/tag/dev.arcmd.markdownlint-v0.1.1) |
| [dev.arcmd.md-padding-0.1.1.zip](https://github.com/H1DDENADM1N/ArcMD-Plugin/releases/download/dev.arcmd.md-padding-v0.1.1/dev.arcmd.md-padding-0.1.1.zip) | CJK–Latin spacing | [dev.arcmd.md-padding-v0.1.1](https://github.com/H1DDENADM1N/ArcMD-Plugin/releases/tag/dev.arcmd.md-padding-v0.1.1) |
| [dev.arcmd.spellcheck-0.1.1.zip](https://github.com/H1DDENADM1N/ArcMD-Plugin/releases/download/dev.arcmd.spellcheck-v0.1.1/dev.arcmd.spellcheck-0.1.1.zip) | Spell check (report-only) | [dev.arcmd.spellcheck-v0.1.1](https://github.com/H1DDENADM1N/ArcMD-Plugin/releases/tag/dev.arcmd.spellcheck-v0.1.1) |
| [拼写检查词表.md](https://github.com/H1DDENADM1N/ArcMD-Plugin/releases/download/dev.arcmd.spellcheck-v0.1.1/spellcheck-wordlist.md) | Optional starter word list. Downloads as `spellcheck-wordlist.md` (GitHub rejects non-ASCII asset names); rename it to `拼写检查词表.md` when you copy it into the space root | [dev.arcmd.spellcheck-v0.1.1](https://github.com/H1DDENADM1N/ArcMD-Plugin/releases/tag/dev.arcmd.spellcheck-v0.1.1) |
| [dev.arcmd.force-wrap-0.1.0.zip](https://github.com/H1DDENADM1N/ArcMD-Plugin/releases/download/dev.arcmd.force-wrap-v0.1.0/dev.arcmd.force-wrap-0.1.0.zip) | Word-boundary forced line wrapping | [dev.arcmd.force-wrap-v0.1.0](https://github.com/H1DDENADM1N/ArcMD-Plugin/releases/tag/dev.arcmd.force-wrap-v0.1.0) |
| [强制换行词表.md](https://github.com/H1DDENADM1N/ArcMD-Plugin/releases/download/dev.arcmd.force-wrap-v0.1.0/force-wrap-wordlist.md) | Optional starter word list. Downloads as `force-wrap-wordlist.md` (GitHub rejects non-ASCII asset names); rename it to `强制换行词表.md` when you copy it into the space root | [dev.arcmd.force-wrap-v0.1.0](https://github.com/H1DDENADM1N/ArcMD-Plugin/releases/tag/dev.arcmd.force-wrap-v0.1.0) |
| [dev.arcmd.blind-watermark-0.1.0.zip](https://github.com/H1DDENADM1N/ArcMD-Plugin/releases/download/dev.arcmd.blind-watermark-v0.1.0/dev.arcmd.blind-watermark-0.1.0.zip) | Zero-width text watermark (add / parse / update / remove) | [dev.arcmd.blind-watermark-v0.1.0](https://github.com/H1DDENADM1N/ArcMD-Plugin/releases/tag/dev.arcmd.blind-watermark-v0.1.0) |
| [Chernobyl.json](https://raw.githubusercontent.com/H1DDENADM1N/ArcMD-Plugin/main/style/Chernobyl.json) | Color theme (dark green, from Chernobyl) | Repo file `style/Chernobyl.json`; not attached to a release |
| [Blackout.json](https://raw.githubusercontent.com/H1DDENADM1N/ArcMD-Plugin/main/style/Blackout.json) | Color theme (orange, from blackout) | Repo file `style/Blackout.json`; not attached to a release |
| [BlackoutGamer.json](https://raw.githubusercontent.com/H1DDENADM1N/ArcMD-Plugin/main/style/BlackoutGamer.json) | Color theme (purple, from blackout-gamer) | Repo file `style/BlackoutGamer.json`; not attached to a release |
| [ChernobylBlue.json](https://raw.githubusercontent.com/H1DDENADM1N/ArcMD-Plugin/main/style/ChernobylBlue.json) | Color theme (blue, from chernobyl-blue) | Repo file `style/ChernobylBlue.json`; not attached to a release |

> The zips in `dist/` are rebuilt from the current source and **may not be byte-identical to the release assets** (manifest line endings and Go toolchain patch releases both change the digest). Treat the SHA-256 values published on the Release page as authoritative. `plugin.wasm` is already inside each zip; there is no separate download.
>
> Current release asset SHA-256:
>
> | Asset | SHA-256 |
> | --- | --- |
> | `dev.arcmd.markdownlint-0.1.1.zip` | `4068f1cd17cbd8054856aa0daa353c18a4de9643f2b378c812611521c82d48ad` |
> | `dev.arcmd.md-padding-0.1.1.zip` | `a433a9e42410757e516d03743c83467bc5ffd31371f781c34fd034e735b8970e` |
> | `dev.arcmd.spellcheck-0.1.1.zip` | `ba5dbc5ec6f8befeed6037df662e5c4984aa3678a7e4fcf7fc0793eafff99c4f` |
> | `dev.arcmd.force-wrap-0.1.0.zip` | `f8c84a8f7312678e79b06b639a328018e7840eea6bf63ff160d52fb8355c1121` |
> | `dev.arcmd.blind-watermark-0.1.0.zip` | `f851582781e8c1353ecb5400d1ca6969051f385f62c501bc14900f29be27a310` |
>

## Installation

Ready-made packages are also in `dist/`:

1. Press `⌘⇧L` to open the library, then select **Plugins** on the left.
2. Click the **+** button in the upper-right corner (tooltip: "Install plugin from local .zip") and pick one of the
   zips from the download table.
3. Confirm the permission dialog (markdownlint, md-padding and force-wrap need "read document + read/write space files";
   spellcheck only needs "read document + read space files"; blind-watermark also needs access to local credentials
   for its password).
4. After installation, search the command palette (`⌘K`) for 检查 Markdown 规范, 检查并修复 Markdown, 中英文排版,
   拼写检查, 强制换行, 强制换行预览, 添加盲水印, 解析盲水印, 修改水印, or 删除盲水印.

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

### spellcheck: spell check, report-only

Two commands:

| Command | Behavior | Writes to file? |
| --- | --- | --- |
| 拼写检查 (Spell check) | Checks the whole document, outputs a table plus an optional patch block | No |
| 拼写检查（选区） (Spell check in selection) | Same, but reports only findings inside the selection | No |

- **Five rule kinds**: term casing (`arcmd` → `ArcMD`), doubled characters (`的的`), doubled words (`the the`),
  full-width letters and digits (`ＡＢＣ１２３`), and English spelling (`recieve` → suggests `receive`).
- The English dictionary is embedded — 49,568 entries (SCOWL en_US, 191 KB after gzip). camelCase, ALL-CAPS
  acronyms, tokens containing digits/underscores/dots, and capitalized proper nouns are all skipped; that single
  trade-off took a 119 KB technical document from 79 findings down to 3.
- **It never writes**: no `document:write` is requested. Its output is a table plus a patch block
  (`arcmd.spellcheck.patch` JSON) that you can copy to an agent, or feed to `arcmd mcp`'s `doc_edit`
  (`mode: patch`, applied as an undoable editor transaction when the document is open).
- **The word list** is a document in your space (default `拼写检查词表.md`) holding one ```` ```spellcheck ````
  fenced block with four sections: `[terms]` canonical spellings, `[allow]` never report, `[deny]` always worth a
  look, `[fix]` wrong → right. Without that document the embedded defaults apply (135 terms, 169 fixes, 218 allowed
  words), and editing the list does not require reinstalling the plugin. A ready-to-copy starter lives at
  [`templates/拼写检查词表.md`](templates/拼写检查词表.md); format, default path and validation: see
  [docs/spellcheck-dict.md](docs/spellcheck-dict.md) (Chinese).
- **The selection** is measured in UTF-16 code units (the host's `document.Len`, not the bytes the `sdk.Range` comment
  claims); clicking into the plugin UI drops the highlight but keeps the range, and when no range survives the command
  falls back to checking the whole document and says so in the title.
- **Configuration (2 items)**: `maxRows` (cap on report rows and patches, default 200), `dictionary` (path to the list
  document).
- Rules, patch-block format, the apply protocol, and 25 acceptance cases: [docs/spellcheck-spec.md](docs/spellcheck-spec.md) (Chinese).

### force-wrap: forced line wrapping

Two commands:

| Command | Behavior | Writes to file? |
| --- | --- | --- |
| 强制换行 (Force wrap) | Breaks over-long body lines at word boundaries, rewriting the whole file | Yes (refuses when dirty) |
| 强制换行预览 (Force wrap preview) | Previews the breaks to be inserted (before/after table, up to 10 rows), no write | No |

- **Word-boundary breaks only**: Chinese is segmented with an embedded jieba dictionary (precompiled index of 349k words, ~20 ms cold load) using a unigram DAG; Latin runs are split on whitespace. Inline code, `$formulas$`, links and images, and autolinks are kept whole. Structural lines (frontmatter, fenced code, `$$` math blocks, headings, tables, blockquotes, lists, HTML, indented code) are skipped by default. A single unbreakable over-long token is kept whole and counted.
- **Counting and breaks**: by default display width (CJK / full-width = 2 columns, Latin = 1) with an 80-column limit ≈ 40 Chinese characters; breaks default to Markdown hard breaks (two spaces + newline), with `\\\n` or bare `\n` as options. Punctuation that may not start a line sticks to the preceding word; the result is **idempotent** (re-running changes nothing) and CRLF is preserved.
- **Write-back strategy**: reads the bytes on disk (not the normalized document text), then `space.write_file` guarded by SHA-256 / ModTime; refuses on dirty and aborts on conflict. The cursor jumps and the undo chain breaks, so this is a "save, then run once" command — not live auto-wrapping.
- **External word list**: the general dictionary sometimes splits on single characters (e.g. 「断行」becomes 「断|行」). As with spellcheck, a Markdown document in your space (default `强制换行词表.md`) supplies the missing words; only the first ```` ```force-wrap ```` block's `[words]` section is read, one word per line. Editing the list needs no reinstall. Without the document the embedded dictionary is used; a broken document still contributes its parseable lines plus a warning. Starter template: [`templates/强制换行词表.md`](templates/强制换行词表.md); format and validation: [docs/force-wrap-dict.md](docs/force-wrap-dict.md) (Chinese).
- **Configuration (5 items)**: `maxChars` (line limit, default 80), `countBy` (`displayWidth` / `codePoints`), `breakMode` (`hard` / `backslash` / `soft`), `skipStructural` (skip structural lines, on by default), `dictionary` (word-list document path). With code-point counting, consider lowering the limit to 50–60.
- Acceptance fixtures live in `testdata/forcewrap/`; the byte-exact expected output is pinned in `plugins/forcewrap/golden_test.go`.

### blind-watermark: zero-width text watermark

Four commands:

| Command | Behavior | Writes to file? |
| --- | --- | --- |
| 添加盲水印 (Add) | Encodes the configured plaintext under the password as U+2060/U+FEFF and inserts it at the end or a random position | Yes (refuses when dirty) |
| 解析盲水印 (Parse) | Scans continuous zero-width runs and reports position / bit count / plaintext; enter a "parse password" in the settings panel first, then click the button | No |
| 修改水印 (Update) | Decodes the old watermark, then re-embeds new plaintext with the new password; set "old password" to change the password too | Yes (stops if the old watermark cannot be decoded) |
| 删除盲水印 (Delete) | Removes only runs that decode with the current password; "force" clears every zero-width character while keeping a leading BOM | Yes (no write when nothing is found) |

- **Python interoperability**: the algorithm mirrors `text_blind_watermark` 0.4.2 + `crypt_tool` 0.1.3 (password-seeded LCG → per-byte XOR → MSB-first bits → U+2060/U+FEFF). Go vectors are compared character-for-character with vectors generated by Python. Plaintext is UTF-8 bytes: one byte = eight invisible characters (a Chinese character is usually three bytes). A leading U+FEFF is handled as a possible BOM.
- **Password rules**: adding and updating **require a non-empty password**; parsing and deleting **accept an empty password** for legacy watermarks. The password is a `secret` setting stored in the local credential store, not in the plain settings file. To parse someone else's watermark, type their password into the new "parse password" field and click the "解析盲水印" button (the button saves pending secrets first): that value is used only for parsing and never replaces your watermark password. Leaving it empty falls back to the watermark password. An empty "old password" falls back to the current one. If the old watermark cannot be decoded, update stops unless "force" is enabled.
- **Limits**: the cipher only obscures data; there is no integrity check, so a decoded result does not prove origin. Parsing rejects invalid UTF-8 and control characters, but a wrong password may still produce printable text by chance. Enable "verify plaintext" to require an exact match with the configured watermark. Passwords and plaintext are never written to responses or logs (except the parse result itself).
- **Write-back strategy**: reads the bytes on disk (not the normalized document text), then `space.write_file` guarded by SHA-256 / ModTime; refuses on dirty and aborts on conflict. The watermark is invisible but really enters the file bytes and travels with copies/exports. The cursor jumps and the undo chain breaks, so save first.
- **Configuration (7 items)**: `watermark` (plaintext), `password` (secret), `oldPassword` (secret), `parsePassword` (secret), `position` (`end` / `random`, default end), `verifyPlain` (require exact plaintext match), `force` (overwrite or clear). Add, Parse and Update have buttons in the plugin settings panel, so editing settings then clicking the button is enough; Delete lives in the command palette.
- CLI dry run: `go run ./tools/run -plugin plugins/blind_watermark -command add -doc <file> -config '{"watermark":"版权所有"}' -secrets '{"password":"p@ssw0rd"}' -args '{"dryRun":true}'`. To parse someone else's watermark, pass `-secrets '{"parsePassword":"their-password"}'`.
- Acceptance fixtures live in `testdata/blind_watermark/`: a clean sample, files watermarked by the Python reference, empty/foreign password samples, pinned vectors and metadata; byte-exact alignment is checked in `plugins/blind_watermark/golden_test.go`.

## Color themes

Four ArcMD style configuration files are provided in `style/`, all ported from Typora's obscurefreeman themes. Each file contains both the light and dark palettes.

| File | Dark accent | Source theme |
| --- | --- | --- |
| `Chernobyl.json` | dark green `#91FFC8` | `chernobyl.css` |
| `Blackout.json` | orange `#FF9100` | `blackout.css` |
| `BlackoutGamer.json` | purple `#A391FF` | `blackout-gamer.css` |
| `ChernobylBlue.json` | blue `#4A89DC` | `chernobyl-blue.css` |

All four share the same light palette (ArcMD's default light colors); only the dark palettes differ. Global settings such as bold/heading weights and table alignment are also identical.

### Usage

1. Open **Settings → Appearance → Toolbar & Style → "Open style configuration file"**. You can also search for the
   same command in the command palette with `⌘K`.
2. Replace the contents with your chosen file (e.g. `style/Blackout.json`).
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

## Building

```bash
bash tools/build.sh                 # Build all five plugins as wasip1 wasm
go test ./...                       # Unit tests + real-wasm end-to-end tests + parity checks against real markdownlint
go run ./tools/pack                 # Build installable zips into dist/
go run ./tools/run -plugin plugins/markdownlint -command lint -doc README.md                  # run once, print the Response
go run ./tools/run -plugin plugins/spellcheck -command check-selection -doc testdata/spellcheck/issues.md -sel 8:37   # with a selection (UTF-16 units)
go run ./tools/run -plugin plugins/forcewrap -command preview -doc testdata/forcewrap/sample.md   # preview wrapping, no write
go run ./tools/run -plugin plugins/blind_watermark -command parse -doc README.md -secrets '{"password":"p@ssw0rd"}'   # parse a watermark
go run ./tools/dictcheck -defaults  # validate word lists (-doc / -dir / -defaults)
go run ./tools/jiebadict -in <jieba>/dict.txt -out plugins/forcewrap/dict/dict.bin   # regenerate the precompiled dictionary (optional)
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
  spellcheck/   Report-only, emits a patch block
    checker/    Rules (masking, merging, uniqueness, report and patch block) + acceptance tests
    dict/       Word-list parsing (```spellcheck block) + embedded default list
    config/     Embedded ⊕ space list → checker.Options
    encheck/    English dictionary (gospell + gzipped en_US); data/ holds the blob
  forcewrap/    Word-boundary forced line wrapping, rewrites the whole file
    wrap/       Lexer + structural-line protection + greedy packing (Transform engine)
    dict/       Precompiled jieba binary index + unigram DAG segmentation; data.go embeds dict.bin
    words/      Parses the ```force-wrap block ([words] section) from the space word list
    config/     Embedded index ⊕ space word list → dict.Dict
  blind_watermark/ Zero-width text watermark: add / parse / update / remove, rewrites the whole file
    wm/         LCG+XOR bit stream, U+2060/U+FEFF codec, BOM and multi-run handling
tools/
  harness/      Host harness: runs real wasm with wazero, implements arcmd.call / read_result
  run/          Runs a plugin once from the CLI and prints the Response (supports -sel, -config and -secrets)
  dictcheck/    Validates a word-list document, reporting every file:line error
  jiebadict/    Build-time compiler from jieba dict.txt to a binary index (zero parsing at runtime)
  pack/         Builds zips (manifest at archive root, entry validation, fixed timestamps for reproducibility)
  manifestcheck/Validates manifests using the rules from internal/plugin/manifest.go
  build.sh      Batch build with GOOS=wasip1 GOARCH=wasm
templates/      Starter word-list documents (copy one into a space)
dist/           Installable zips
testdata/       Acceptance samples (lint with markers / clean version / before-and-after spacing / force-wrap and blind-watermark golden) + baseline output from real markdownlint
```

## Constraints

- This directory is a standalone Go module and does not affect `go test ./...` in the ArcMD root module.
- The plugins do not modify the ArcMD core; the only exception is a UI change to show the author on installed cards
  (`internal/app/plugins.go`, 7 lines).
- Plugins run only as `wasm` (wazero / WASI); cgo is forbidden.
- No plugin requests `document:write` (the host does not consume `Response.Edits` either). Anything that needs to
  change a file goes through `space.write_file` with a dirty guard and an optimistic concurrency check; spellcheck
  does not write at all.
- A word list can only live in a space **document**: `space.read_file` accepts sync-eligible paths only (Markdown,
  images, templates) — `.tsv` and `.txt` are unreadable.

## License

MIT, see [LICENSE](LICENSE). Copyright (c) 2026 H1DDENADM1N.
