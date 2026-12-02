# ArcMD-Plugin

English: [README_en.md](README_en.md)

个人自用的 [ArcMD](https://github.com/Ciao1019/ArcMD) 插件合集。目前三个插件：md 语法检查与修复；中英混排补空格；拼写检查（术语 / 重字 / 重词 / 全角 / 英文拼写，只报不改）。另外提供一份配色主题：`style\Chernobyl.json`

| 插件截图 | | |
| --- | --- | --- |
| ![markdownlint](docs/assets/readme/markdownlint.png) | ![md-padding](docs/assets/readme/md-padding.png) | ![spellcheck](docs/assets/readme/spellcheck.png) |

| 主题截图 |
| --- |
| ![Chernobyl 主题](docs/assets/readme/Chernobyl.png) |

| 插件 | 作用 | 权限 |
| --- | --- | --- |
| `markdownlint` 0.1.1 | 32 条规则检查 + 自动修复 | `document:read`、`space:read`、`space:write` |
| `md-padding` 0.1.1 | 中文与英文/数字之间补空格，整文件写回 | `document:read`、`space:read`、`space:write` |
| `spellcheck` 0.1.1 | 术语 / 重字 / 重词 / 全角 / 英文拼写，只报不改，输出可复制的补丁块 | `document:read`、`space:read` |

## 下载

| 文件 | 用途 | 来源 |
| --- | --- | --- |
| [dev.arcmd.markdownlint-0.1.1.zip](https://github.com/H1DDENADM1N/ArcMD-Plugin/releases/download/dev.arcmd.markdownlint-v0.1.1/dev.arcmd.markdownlint-0.1.1.zip) | md 语法检查 + 自动修复 | [dev.arcmd.markdownlint-v0.1.1](https://github.com/H1DDENADM1N/ArcMD-Plugin/releases/tag/dev.arcmd.markdownlint-v0.1.1) |
| [dev.arcmd.md-padding-0.1.1.zip](https://github.com/H1DDENADM1N/ArcMD-Plugin/releases/download/dev.arcmd.md-padding-v0.1.1/dev.arcmd.md-padding-0.1.1.zip) | 中英混排补空格 | [dev.arcmd.md-padding-v0.1.1](https://github.com/H1DDENADM1N/ArcMD-Plugin/releases/tag/dev.arcmd.md-padding-v0.1.1) |
| [dev.arcmd.spellcheck-0.1.1.zip](https://github.com/H1DDENADM1N/ArcMD-Plugin/releases/download/dev.arcmd.spellcheck-v0.1.1/dev.arcmd.spellcheck-0.1.1.zip) | 拼写检查（只报不改） | [dev.arcmd.spellcheck-v0.1.1](https://github.com/H1DDENADM1N/ArcMD-Plugin/releases/tag/dev.arcmd.spellcheck-v0.1.1) |
| [拼写检查词表.md](https://github.com/H1DDENADM1N/ArcMD-Plugin/releases/download/dev.arcmd.spellcheck-v0.1.1/spellcheck-wordlist.md) | 可选词表模板。下载名是 `spellcheck-wordlist.md`（GitHub 不允许中文附件名），拷进空间根后改回 `拼写检查词表.md` | [dev.arcmd.spellcheck-v0.1.1](https://github.com/H1DDENADM1N/ArcMD-Plugin/releases/tag/dev.arcmd.spellcheck-v0.1.1) |
| [Chernobyl.json](https://raw.githubusercontent.com/H1DDENADM1N/ArcMD-Plugin/main/style/Chernobyl.json) | 配色主题 | 仓库 `style/Chernobyl.json`，未作为 release 附件 |

> `dist/*.zip` 是按当前源码在本地重新构建的产物，**可能与 release 附件不是逐字节相同**（manifest 行尾、Go 工具链补丁版本都会改变哈希）。请以 Release 页面公布的 SHA-256 为准；`plugin.wasm` 已包含在 zip 中，不用单独下载。
>
> 当前 release 附件 SHA-256：
>
> | 附件 | SHA-256 |
> | --- | --- |
> | `dev.arcmd.markdownlint-0.1.1.zip` | `4068f1cd17cbd8054856aa0daa353c18a4de9643f2b378c812611521c82d48ad` |
> | `dev.arcmd.md-padding-0.1.1.zip` | `a433a9e42410757e516d03743c83467bc5ffd31371f781c34fd034e735b8970e` |
> | `dev.arcmd.spellcheck-0.1.1.zip` | `ba5dbc5ec6f8befeed6037df662e5c4984aa3678a7e4fcf7fc0793eafff99c4f` |

## 安装

现成的包也在 `dist/`：

1. `⌘⇧L` 打开「资料库」，左侧选「插件」
2. 点右上角 **＋**（提示"从本地安装插件 (.zip)"），选下载表格里的 zip
3. 确认权限弹窗（markdownlint / md-padding 要「读文档 + 读写空间文件」，spellcheck 只要「读文档 + 读空间文件」）
4. 装好后在命令栏 `⌘K` 搜「检查 Markdown 规范」「检查并修复 Markdown」「中英文排版」「拼写检查」

## 插件说明

### markdownlint：检查 + 修复

两条命令：

| 命令 | 行为 | 是否写文件 |
| --- | --- | --- |
| 检查 Markdown 规范 | 输出 Markdown 报告：行号 / 规则 / 说明 + 命中规则图例 | 否 |
| 检查并修复 Markdown | 自动修复可机械修复的问题，写回文件，再列出剩余 | 是（dirty 时拒绝） |

- **32 条规则**，29 条默认开启：MD001 MD003 MD004 MD009 MD010 MD012 MD018 MD019 MD022 MD023 MD024 MD025
  MD026 MD029 MD031 MD032 MD034 MD036 MD037 MD038 MD039 MD040 MD041 MD046 MD047 MD048 MD055 MD056 MD058；
  MD013（行宽）、MD033（内联 HTML）、MD044（专有名词）需配置后开启。
- **自动修复**覆盖 MD003/004/009/010/012/018/019/022/023/026/029/031/032/034/037/038/039/047/058。
  测试文件上实测 **22 处自动修复、剩 8 处**（MD001 补哪级标题、MD024 重名怎么改、MD040 填什么语言、
  MD055/056 那行其实是贴错位置的正文），修复是**幂等**的。
- **写回策略**：`space.read_file` → 带 `expectedSha256` 的 `space.write_file`；dirty 直接拒绝，
  冲突放弃写回。因为宿主不消费 `Edits`，这是唯一的改文档通路，代价是光标会跳、撤销链会断。
- **配置项（6 项）**：`disabled`（逗号分隔规则号）、`maxLineLength`（0 = 不查 MD013）、
  `headingStyle`（consistent/atx/setext）、`tablePipeStyle`（consistent/leading_and_trailing/no_leading_or_trailing）、
  `properNames`（大小写一致性）、`allowHTML`（是否报 MD033）。

### md-padding：中英文排版

两条命令：

| 命令 | 行为 | 是否写文件 |
| --- | --- | --- |
| 中英文排版 | 自动修复中文与英文/数字之间补空格 | 是（dirty 时拒绝） |
| 中英文排版预览 | 预览中文与英文/数字之间补空格 | 否 |

- 只在中文与英文/数字之间补空格：`使用Go语言` → `使用 Go 语言`，`第3章` → `第 3 章`。
- 不动行内代码、`$公式$`、链接地址、HTML、frontmatter、fenced code；支持 `ignoreWords` 白名单。

### spellcheck：拼写检查，只报不改

两条命令：

| 命令 | 行为 | 是否写文件 |
| --- | --- | --- |
| 拼写检查 | 检查整篇，输出表格 + 可选补丁块 | 否 |
| 拼写检查（选区） | 同上，但只报告选区内的条目 | 否 |

- **五类规则**：术语写法（`arcmd` → `ArcMD`）、相邻重字（`的的`）、重词（`the the`）、全角字母数字（`ＡＢＣ１２３`）、英文拼写（`recieve` → 建议 `receive`）。
- 英文词典内嵌 49,568 词（SCOWL en_US，gzip 后 191 KB）。驼峰、全大写缩写、含数字下划线点号的标识符、首字母大写的专有名词都不检查——这条取舍把一份 119 KB 技术文档的误报从 79 条压到 3 条。
- **不写文件**，也不申请 `document:write`：它的产出是一张表加一段补丁块（`arcmd.spellcheck.patch` JSON）。补丁块可以复制给 Agent，或喂给 `arcmd mcp` 的 `doc_edit`（`mode: patch`，文档打开时是可撤销的编辑器事务）。
- **词表**是空间里的一个文档（默认 `拼写检查词表.md`），里面放一个 ```` ```spellcheck ```` 代码块，四个段 `[terms]` 规范写法 / `[allow]` 永不报 / `[deny]` 永远看一眼 / `[fix]` 错词→正确写法。没有这个文档就用内嵌默认词表（术语 135、修正 169、allow 218）；改词表不用重装插件。起始文档在 [`templates/拼写检查词表.md`](templates/拼写检查词表.md)，拷进空间根即用；格式、默认路径与校验命令见 [docs/spellcheck-dict.md](docs/spellcheck-dict.md)。
- **选区**按 UTF-16 码元定位（宿主的 `document.Len`，不是 `sdk.Range` 注释里写的字节）；点进插件界面会失去高亮但范围仍在，真取不到时退化为检查整篇并在标题注明。
- **配置项（2 项）**：`maxRows`（报告与补丁条数上限，默认 200）、`dictionary`（词表文档路径）。
- 规则、补丁块格式、应用协议、25 条验收用例见 [docs/spellcheck-spec.md](docs/spellcheck-spec.md)。

## 配色主题：Chernobyl

`style/Chernobyl.json` 是 ArcMD 的样式配置文件，亮色与暗色两套配色都在同一个文件里。

### 用法

1. 打开 **设置 → 外观 → 工具栏与样式 →「打开样式配置文件」**；也可以在命令栏 `⌘K` 搜同名命令。
2. 把 `style\Chernobyl.json` 内容替换进去。
3. 点击<strong>「重新载入样式配置」。</strong>

### 改色

| 字段 | 作用 |
| --- | --- |
| `paper`、`text`、`muted` | 纸面、正文、次要文字 |
| `headingText`、`boldText`、`accent` | 标题、加粗、强调色 |
| `tableHeader`、`tableHeaderText`、`tableLine`、`tableStripe` | 表格表头、分隔线、斑马纹 |
| `highlight`、`highlights.*` | 默认高亮，以及 yellow / green / blue / red / purple / orange 六色荧光笔 |
| `textColors.*`、`cellFills.*` | 六色文字与对应单元格底色 |
| `boldWeight`、`headingWeight`、`tableAlign`、`tableHeaderAlign` | 字重与表格对齐方式 |

## 构建

```bash
bash tools/build.sh                 # 构建三个插件为 wasip1 wasm
go test ./...                       # 单测 + 真实 wasm 端到端 + 与真 markdownlint 对拍
go run ./tools/pack                 # 打成可安装的 zip，输出到 dist/
go run ./tools/run -plugin plugins/markdownlint -command lint -doc README.md    # 命令行跑一次，看 Response
go run ./tools/run -plugin plugins/spellcheck -command check-selection -doc testdata/spellcheck/issues.md -sel 8:37   # 带选区（UTF-16 码元）
go run ./tools/dictcheck -defaults  # 校验词表（-doc / -dir / -defaults）
```

装好后怎么验：**[docs/testing.md](docs/testing.md)** —— 测试文件、七个用例、29 行逐条期望结果、排障表。

> `plugin.wasm` 与 `dist/*.zip` 是构建产物，不进版本库；克隆后跑上面两条命令即可重新生成。

> <strong>插件显示作者需要 ArcMD 源码改动 </strong>`internal/app/plugins.go`<strong> </strong>。

## 目录

```text
sdk/            插件侧 SDK：ABI 帧编解码、wasmimport 封装、host 调用、协议类型、报告构造
plugins/        插件（每个含 arcmd-plugin.json + main.go + plugin.wasm）
  markdownlint/ 32 条规则；lint 只读，lint-fix 整文件写回
  md-padding/   CJK↔拉丁 空格，整文件写回
  spellcheck/   只报不改，输出补丁块
    checker/    规则（掩膜、合并、唯一化、报告与补丁块）+ 验收测试
    dict/       词表解析（```spellcheck 块）+ 内嵌默认词表
    config/     内嵌 ⊕ 空间词表 → checker.Options
    encheck/    英文词典（gospell + gzip 后的 en_US），data/ 放词典本体
tools/
  harness/      宿主 harness：wazero 跑真 wasm，实现 arcmd.call / read_result
  run/          命令行跑一次插件，看 Response（支持 -sel 选区）
  dictcheck/    校验词表文档，报出全部 file:line 错误
  pack/         打 zip（清单必须在根目录、条目校验、固定时间戳保证可复现）
  manifestcheck/按 internal/plugin/manifest.go 的规则校验清单
  build.sh      GOOS=wasip1 GOARCH=wasm 批量构建
templates/      起始词表文档（由 dictcheck -emit 生成，拷进空间即用）
dist/           可安装的 zip
testdata/       验收样例（lint 埋点版 / 干净版 / 排版前后）+ 真 markdownlint 的基线输出
```

## 约束

- 本目录独立成 Go module，不影响 ArcMD 根 module 的 `go test ./...`。
- 插件不改 ArcMD 内核；唯一例外是「已安装卡片显示作者」这一处 UI 改动（`internal/app/plugins.go`，7 行）。
- 插件运行时仅 `wasm`（wazero / WASI），禁止 cgo。
- 不申请 `document:write`（宿主也不消费 `Response.Edits`）；需要写回的一律走 `space.write_file`，带 dirty 守卫与乐观并发校验。
- 词表只能放在空间**文档**里：`space.read_file` 只放行可同步路径（Markdown / 图片 / 模板），`.tsv`、`.txt` 读不到。

## 许可证

MIT，见 [LICENSE](LICENSE)。Copyright (c) 2026 H1DDENADM1N。
