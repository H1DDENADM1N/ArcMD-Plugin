# ArcMD-Plugin

English: [README_en.md](README_en.md)

个人自用的 [ArcMD](https://github.com/Ciao1019/ArcMD) 插件合集。目前五个插件：md 语法检查与修复；中英混排补空格；拼写检查（术语 / 重字 / 重词 / 全角 / 英文拼写，只报不改）；强制换行（按词级把超长正文行断行，中文走词典分词）；文字盲水印（用不可见字符添加、解析、修改、删除水印）。另外提供四份配色主题：`style\` 下的 `Chernobyl.json`、`Blackout.json`、`BlackoutGamer.json`、`ChernobylBlue.json`

| 插件截图 | | | | |
| --- | --- | --- | --- | --- |
| markdownlint | md-padding | spellcheck | force-wrap | blind-watermark |
| ![markdownlint](docs/assets/readme/markdownlint.png) | ![md-padding](docs/assets/readme/md-padding.png) | ![spellcheck](docs/assets/readme/spellcheck.png) | ![force-wrap](docs/assets/readme/force-wrap.png) | ![blind-watermark](docs/assets/readme/blind-watermark.png) |

| 主题截图 | | | |
| --- | --- | --- | --- |
| Chernobyl | Blackout | BlackoutGamer | ChernobylBlue |
| ![Chernobyl 主题](docs/assets/readme/Chernobyl.png) | ![Blackout 主题](docs/assets/readme/Blackout.png) | ![BlackoutGamer 主题](docs/assets/readme/BlackoutGamer.png) | ![ChernobylBlue 主题](docs/assets/readme/ChernobylBlue.png) |

| 插件 | 作用 | 权限 |
| --- | --- | --- |
| `markdownlint` 0.1.1 | 32 条规则检查 + 自动修复 | `document:read`、`space:read`、`space:write` |
| `md-padding` 0.1.1 | 中文与英文/数字之间补空格，整文件写回 | `document:read`、`space:read`、`space:write` |
| `spellcheck` 0.1.1 | 术语 / 重字 / 重词 / 全角 / 英文拼写，只报不改，输出可复制的补丁块 | `document:read`、`space:read` |
| `force-wrap` 0.1.0 | 按词级把超过设定宽度的正文行强制换行，中文词典分词，整文件写回 | `document:read`、`space:read`、`space:write` |
| `blind-watermark` 0.1.0 | 用不可见字符添加 / 解析 / 修改 / 删除文字水印，整文件写回 | `document:read`、`space:read`、`space:write`、`secrets` |

## 下载

| 文件 | 用途 | 来源 |
| --- | --- | --- |
| [dev.arcmd.markdownlint-0.1.1.zip](https://github.com/H1DDENADM1N/ArcMD-Plugin/releases/download/dev.arcmd.markdownlint-v0.1.1/dev.arcmd.markdownlint-0.1.1.zip) | md 语法检查 + 自动修复 | [dev.arcmd.markdownlint-v0.1.1](https://github.com/H1DDENADM1N/ArcMD-Plugin/releases/tag/dev.arcmd.markdownlint-v0.1.1) |
| [dev.arcmd.md-padding-0.1.1.zip](https://github.com/H1DDENADM1N/ArcMD-Plugin/releases/download/dev.arcmd.md-padding-v0.1.1/dev.arcmd.md-padding-0.1.1.zip) | 中英混排补空格 | [dev.arcmd.md-padding-v0.1.1](https://github.com/H1DDENADM1N/ArcMD-Plugin/releases/tag/dev.arcmd.md-padding-v0.1.1) |
| [dev.arcmd.spellcheck-0.1.1.zip](https://github.com/H1DDENADM1N/ArcMD-Plugin/releases/download/dev.arcmd.spellcheck-v0.1.1/dev.arcmd.spellcheck-0.1.1.zip) | 拼写检查（只报不改） | [dev.arcmd.spellcheck-v0.1.1](https://github.com/H1DDENADM1N/ArcMD-Plugin/releases/tag/dev.arcmd.spellcheck-v0.1.1) |
| [拼写检查词表.md](https://github.com/H1DDENADM1N/ArcMD-Plugin/releases/download/dev.arcmd.spellcheck-v0.1.1/spellcheck-wordlist.md) | 可选词表模板。下载名是 `spellcheck-wordlist.md`（GitHub 不允许中文附件名），拷进空间根后改回 `拼写检查词表.md` | [dev.arcmd.spellcheck-v0.1.1](https://github.com/H1DDENADM1N/ArcMD-Plugin/releases/tag/dev.arcmd.spellcheck-v0.1.1) |
| [dev.arcmd.force-wrap-0.1.0.zip](https://github.com/H1DDENADM1N/ArcMD-Plugin/releases/download/dev.arcmd.force-wrap-v0.1.0/dev.arcmd.force-wrap-0.1.0.zip) | 按词级强制换行 | [dev.arcmd.force-wrap-v0.1.0](https://github.com/H1DDENADM1N/ArcMD-Plugin/releases/tag/dev.arcmd.force-wrap-v0.1.0) |
| [强制换行词表.md](https://github.com/H1DDENADM1N/ArcMD-Plugin/releases/download/dev.arcmd.force-wrap-v0.1.0/force-wrap-wordlist.md) | 可选外置词表模板。下载名是 `force-wrap-wordlist.md`（GitHub 不允许中文附件名），拷进空间根后改回 `强制换行词表.md` | [dev.arcmd.force-wrap-v0.1.0](https://github.com/H1DDENADM1N/ArcMD-Plugin/releases/tag/dev.arcmd.force-wrap-v0.1.0) |
| [dev.arcmd.blind-watermark-0.1.0.zip](https://github.com/H1DDENADM1N/ArcMD-Plugin/releases/download/dev.arcmd.blind-watermark-v0.1.0/dev.arcmd.blind-watermark-0.1.0.zip) | 文字盲水印（添加 / 解析 / 修改 / 删除） | [dev.arcmd.blind-watermark-v0.1.0](https://github.com/H1DDENADM1N/ArcMD-Plugin/releases/tag/dev.arcmd.blind-watermark-v0.1.0) |
| [Chernobyl.json](https://raw.githubusercontent.com/H1DDENADM1N/ArcMD-Plugin/main/style/Chernobyl.json) | 配色主题（墨绿，原 Chernobyl） | 仓库 `style/Chernobyl.json`，未作为 release 附件 |
| [Blackout.json](https://raw.githubusercontent.com/H1DDENADM1N/ArcMD-Plugin/main/style/Blackout.json) | 配色主题（橙，原 Blackout） | 仓库 `style/Blackout.json`，未作为 release 附件 |
| [BlackoutGamer.json](https://raw.githubusercontent.com/H1DDENADM1N/ArcMD-Plugin/main/style/BlackoutGamer.json) | 配色主题（紫，原 blackout-gamer） | 仓库 `style/BlackoutGamer.json`，未作为 release 附件 |
| [ChernobylBlue.json](https://raw.githubusercontent.com/H1DDENADM1N/ArcMD-Plugin/main/style/ChernobylBlue.json) | 配色主题（蓝，原 chernobyl-blue） | 仓库 `style/ChernobylBlue.json`，未作为 release 附件 |

> `dist/*.zip` 是按当前源码在本地重新构建的产物，**可能与 release 附件不是逐字节相同**（manifest 行尾、Go 工具链补丁版本都会改变哈希）。请以 Release 页面公布的 SHA-256 为准；`plugin.wasm` 已包含在 zip 中，不用单独下载。
>
> 当前 release 附件 SHA-256：
>
> | 附件 | SHA-256 |
> | --- | --- |
> | `dev.arcmd.markdownlint-0.1.1.zip` | `4068f1cd17cbd8054856aa0daa353c18a4de9643f2b378c812611521c82d48ad` |
> | `dev.arcmd.md-padding-0.1.1.zip` | `a433a9e42410757e516d03743c83467bc5ffd31371f781c34fd034e735b8970e` |
> | `dev.arcmd.spellcheck-0.1.1.zip` | `ba5dbc5ec6f8befeed6037df662e5c4984aa3678a7e4fcf7fc0793eafff99c4f` |
> | `dev.arcmd.force-wrap-0.1.0.zip` | `f8c84a8f7312678e79b06b639a328018e7840eea6bf63ff160d52fb8355c1121` |
> | `dev.arcmd.blind-watermark-0.1.0.zip` | `f851582781e8c1353ecb5400d1ca6969051f385f62c501bc14900f29be27a310` |
>

## 安装

现成的包也在 `dist/`：

1. `⌘⇧L` 打开「资料库」，左侧选「插件」
2. 点右上角 **＋**（提示"从本地安装插件 (.zip)"），选下载表格里的 zip
3. 确认权限弹窗（markdownlint / md-padding / force-wrap 要「读文档 + 读写空间文件」，spellcheck 只要「读文档 + 读空间文件」，blind-watermark 还要「本机凭据」用于保存密码）
4. 装好后在命令栏 `⌘K` 搜「检查 Markdown 规范」「检查并修复 Markdown」「中英文排版」「拼写检查」「强制换行」「强制换行预览」「添加盲水印」「解析盲水印」「修改水印」「删除盲水印」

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

### force-wrap：强制换行

两条命令：

| 命令 | 行为 | 是否写文件 |
| --- | --- | --- |
| 强制换行 | 按词级把超过设定宽度的正文行断行，整文件写回 | 是（dirty 时拒绝） |
| 强制换行预览 | 预览将插入的换行（前后对比表，最多 10 行），不写文件 | 否 |

- **只在词边界断行**：中文用内嵌 jieba 词典（预编译索引 34.9 万词，冷加载约 20 ms）做 unigram DAG 分词，英文按空白切词；行内代码、`$公式$`、链接与图片、自动链接整体保留。结构行（frontmatter、代码围栏、`$$` 数学块、标题、表格、引用、列表、HTML、缩进代码）默认跳过。单个超长且不可拆的词整块保留并计入统计。
- **计数与换行**：默认按显示宽度（中文/全角算 2 列、英文算 1 列），每行上限 80 列 ≈ 40 个汉字；换行默认写 Markdown 硬换行（行尾两空格 + 回车），也可选 `\\\n` 或纯 `\n`。行首禁则标点黏在前一词上，不会落到行首；换行结果**幂等**，重复执行不再变化，CRLF 原样保留。
- **写回策略**：读磁盘原文（不是归一化的文档文本），`space.write_file` 带 SHA-256 / ModTime 守卫；dirty 拒绝、冲突放弃。光标会跳、撤销链会断，所以是「保存后手动执行一次」的命令，不是实时自动换行。
- **外置词表**：通用词典缺词时会按单字切分（如「断行」断成「断|行」）。像 spellcheck 一样，空间里放一份 Markdown 文档（默认 `强制换行词表.md`）补缺词，只认其中第一个 ```` ```force-wrap ```` 块的 `[words]` 段，一行一词；改词表不用重装插件。没有文档就用内嵌词典，文档写坏也能用能解析的部分并给告警。起始模板在 [`templates/强制换行词表.md`](templates/强制换行词表.md)，格式与校验见 [docs/force-wrap-dict.md](docs/force-wrap-dict.md)。
- **配置项（5 项）**：`maxChars`（每行上限，默认 80）、`countBy`（`displayWidth` / `codePoints`）、`breakMode`（`hard` / `backslash` / `soft`）、`skipStructural`（是否跳过结构行，默认开）、`dictionary`（词表文档路径）。按码点计数时建议把上限降到 50–60。
- 验收夹具在 `testdata/forcewrap/`，逐字节固定输出见 `plugins/forcewrap/golden_test.go`。

### blind-watermark：文字盲水印

四条命令：

| 命令 | 行为 | 是否写文件 |
| --- | --- | --- |
| 添加盲水印 | 把设置中的明文按密码编码成 U+2060/U+FEFF 零宽串，插到文末或随机位置，整文件写回 | 是（dirty 时拒绝） |
| 解析盲水印 | 扫描连续零宽串并解码，表格展示起始位置 / bit 数 / 明文；可在插件设置里先输入「解析密码」再点按钮执行 | 否 |
| 修改水印 | 用旧密码解出旧水印，删除后用新明文和新密码重嵌；填「旧密码」即可同时换密码 | 是（解不出旧水印时默认终止） |
| 删除盲水印 | 默认只删当前密码能解出的水印段；「强制操作」则清理全文零宽字符并保留开头 BOM | 是（未找到时不写） |

- **与 Python 版互通**：算法照搬 `text_blind_watermark` 0.4.2 + `crypt_tool` 0.1.3（口令种子 LCG → 逐字节 XOR → MSB-first bit → U+2060/U+FEFF）；Go 单测用 Python 生成的固定向量逐字符比对。明文按 UTF-8 字节编码，一个字节 = 8 个不可见字符（汉字通常 3 字节）。开头 U+FEFF 会按 BOM 兼容处理。
- **密码规则**：添加和修改**必须填非空密码**；解析和删除**允许空密码**，以兼容历史空密码水印。密码是 `secret` 设置，存在本机凭据目录、不随设置文件明文落盘；「旧密码」留空时默认等于当前密码。解析别人的水印时，先在插件设置里输入「解析密码」再点「解析盲水印」按钮（按钮会先保存刚输入的密码）：它只用于本次解析，不会覆盖「水印密码」；留空则回退到水印密码。修改时解不出旧水印会直接报错，勾选「强制操作」才强行覆盖。
- **可靠性边界**：算法只有混淆、没有完整性校验，解出内容不代表来源可信。解析会拒绝非法 UTF-8 / 控制字符，但错误密码仍可能碰巧解出可打印文本；可开启「解析时校验明文」要求结果与设置中的明文完全一致。响应和日志里不会出现密码或明文（解析结果除外）。
- **写回策略**：读磁盘原文（不是归一化的文档文本），`space.write_file` 带 SHA-256 / ModTime 守卫；dirty 拒绝、冲突放弃。水印不可见但真实进入文档字节，复制 / 导出会带上；写回会跳光标、断撤销链，请先保存再执行。
- **配置项（7 项）**：`watermark`（水印明文）、`password`（密码，secret）、`oldPassword`（旧密码，secret）、`parsePassword`（解析密码，secret）、`position`（`end` / `random`，默认文末）、`verifyPlain`（解析时校验明文）、`force`（强制覆盖 / 清理）。「添加盲水印」「解析盲水印」「修改水印」在插件设置面板里有按钮，填完设置直接点即可；「删除盲水印」从命令栏调用。
- 命令行试跑：`go run ./tools/run -plugin plugins/blind_watermark -command add -doc <file> -config '{"watermark":"版权所有"}' -secrets '{"password":"p@ssw0rd"}' -args '{"dryRun":true}'`（`dryRun` 不写文件）；解析别人的水印用 `-secrets '{"parsePassword":"对方的密码"}'`。
- 验收夹具在 `testdata/blind_watermark/`：干净样例、Python 参考实现产出的带水印文件、空密码 / 异密码样例、固定向量与元数据；逐字节对齐见 `plugins/blind_watermark/golden_test.go`。

## 配色主题

`style\` 目录下提供四份 ArcMD 样式配置文件，均移植自 Typora 的 obscurefreeman 系列主题。每份文件里亮色与暗色两套配色都在同一个文件中。

| 文件 | 暗色主色 | 来源主题 |
| --- | --- | --- |
| `Chernobyl.json` | 墨绿 `#91FFC8` | `chernobyl.css` |
| `Blackout.json` | 橙 `#FF9100` | `blackout.css` |
| `BlackoutGamer.json` | 紫 `#A391FF` | `blackout-gamer.css` |
| `ChernobylBlue.json` | 蓝 `#4A89DC` | `chernobyl-blue.css` |

四份主题的亮色配色相同（ArcMD 默认亮色），区别在于暗色配色；加粗与标题字重、表格对齐等全局项也一致。

### 用法

1. 打开 **设置 → 外观 → 工具栏与样式 →「打开样式配置文件」**；也可以在命令栏 `⌘K` 搜同名命令。
2. 把所选主题文件（如 `style\Blackout.json`）内容替换进去。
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
bash tools/build.sh                 # 构建五个插件为 wasip1 wasm
go test ./...                       # 单测 + 真实 wasm 端到端 + 与真 markdownlint 对拍
go run ./tools/pack                 # 打成可安装的 zip，输出到 dist/
go run ./tools/run -plugin plugins/markdownlint -command lint -doc README.md    # 命令行跑一次，看 Response
go run ./tools/run -plugin plugins/spellcheck -command check-selection -doc testdata/spellcheck/issues.md -sel 8:37   # 带选区（UTF-16 码元）
go run ./tools/run -plugin plugins/forcewrap -command preview -doc testdata/forcewrap/sample.md   # 强制换行预览，不写文件
go run ./tools/run -plugin plugins/blind_watermark -command parse -doc README.md -secrets '{"password":"p@ssw0rd"}'   # 解析盲水印
go run ./tools/dictcheck -defaults  # 校验词表（-doc / -dir / -defaults）
go run ./tools/jiebadict -in <jieba>/dict.txt -out plugins/forcewrap/dict/dict.bin   # 重新生成预编译词典（可选）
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
  forcewrap/    按词级强制换行，整文件写回
    wrap/       词法切分 + 结构行保护 + 贪心装箱（Transform 引擎）
    dict/       预编译 jieba 二进制索引 + unigram DAG 分词，data.go embed dict.bin
    words/      解析空间词表的 ```force-wrap 块（[words] 段）
    config/     内嵌索引 ⊕ 空间词表 → dict.Dict
  blind_watermark/ 零宽字符盲水印：添加 / 解析 / 修改 / 删除，整文件写回
    wm/         LCG+XOR 位流、U+2060/U+FEFF 编解码、BOM 与多段处理
tools/
  harness/      宿主 harness：wazero 跑真 wasm，实现 arcmd.call / read_result
  run/          命令行跑一次插件，看 Response（支持 -sel 选区、-config 设置、-secrets 密码）
  dictcheck/    校验词表文档，报出全部 file:line 错误
  jiebadict/    构建期把 jieba dict.txt 预编译成二进制索引（运行时零解析）
  pack/         打 zip（清单必须在根目录、条目校验、固定时间戳保证可复现）
  manifestcheck/按 internal/plugin/manifest.go 的规则校验清单
  build.sh      GOOS=wasip1 GOARCH=wasm 批量构建
templates/      起始词表文档（拷进空间即用）
dist/           可安装的 zip
testdata/       验收样例（lint 埋点版 / 干净版 / 排版前后 / 强制换行与盲水印 golden）+ 真 markdownlint 的基线输出
```

## 约束

- 本目录独立成 Go module，不影响 ArcMD 根 module 的 `go test ./...`。
- 插件不改 ArcMD 内核；唯一例外是「已安装卡片显示作者」这一处 UI 改动（`internal/app/plugins.go`，7 行）。
- 插件运行时仅 `wasm`（wazero / WASI），禁止 cgo。
- 不申请 `document:write`（宿主也不消费 `Response.Edits`）；需要写回的一律走 `space.write_file`，带 dirty 守卫与乐观并发校验。
- 词表只能放在空间**文档**里：`space.read_file` 只放行可同步路径（Markdown / 图片 / 模板），`.tsv`、`.txt` 读不到。

## 许可证

MIT，见 [LICENSE](LICENSE)。Copyright (c) 2026 H1DDENADM1N。
