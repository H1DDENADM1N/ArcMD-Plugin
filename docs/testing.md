# 验收测试指南

装好插件后，按下面的用例走一遍，15 分钟内能确认"能用"、"没坏"、以及"修得对不对"。三个插件：markdownlint、md-padding、spellcheck。

## 0. 测试文件

| 文件 | 用途 | 期望 |
| --- | --- | --- |
| `testdata/lint-sample.md` | 埋了 29 个问题的文档 | 报 29 个问题，涉及 21 条规则 |
| `testdata/clean-sample.md` | 完全合规的文档 | 通过，0 个问题 |
| `testdata/pad-sample.md` | 中英文混排，含代码/公式/链接 | 补 9 个空格，2 行变化 |
| `testdata/pad-sample.expected.md` | 排版后的期望结果 | 与执行后的文件逐字节相同 |
| `testdata/reference/*.json` | 真 markdownlint 0.42.2 的输出 | 与插件的诊断逐条一致（`TestParityWithMarkdownlint`） |
| `testdata/spellcheck/issues.md` | 埋了 7 个可修 + 2 个无法定位的问题 | 7 条补丁、2 条「需确认」、总计 9 条 |
| `testdata/spellcheck/issues.expected.json` | 上面那份的期望补丁 | 与插件逐字段一致（`TestFixtureIssues`） |
| `testdata/spellcheck/clean.md` | 干净文档，含代码/路径/URL 诱饵 | 0 条（`TestFixtureClean`） |
| `testdata/spellcheck/spelling.md` | 真词典：`teh`、`recieve`，外加驼峰/缩写/连字符 | 2 条拼写、0 条补丁（`TestFixtureSpelling`） |
| `testdata/spellcheck/wordlist.md` | 空间词表样例，四段齐全 | 术语生效、allow 抑制、deny 只报、fix 给建议（`TestFixtureWordList`） |

> `lint-sample.md` 第 7 行行尾有 1 个空格、第 8 行有 2 个（合法的硬换行），这是 MD009 的考点。
> **用 ArcMD 打开即可，不要保存**——很多编辑器保存时会自动去掉行尾空格，考点就没了。

## 1. 前置检查

0. 把 `testdata/` 里的 `.md` 拷进任一空间（或用侧边栏「在外部空间打开文件」直接打开）——
   插件只对空间里的文档生效，修复与排版都要写回空间文件。
1. 资料库（`⌘⇧L`）→ 插件，能看到「Markdown 检查」「中英文排版」「拼写检查」三张卡片，且为启用状态。
2. 打开任意文档后按 `⌘K`，能搜到「检查 Markdown 规范」「检查并修复 Markdown」「中英文排版」「中英文排版预览」。
   - 搜不到：命令带 `when: document`，**必须先打开一个文档**。
   - 卡片显示"损坏"：检查插件目录里是否有 `arcmd-plugin.json` 与 `plugin.wasm`，且目录名等于 `dev.arcmd.markdownlint` / `dev.arcmd.md-padding` / `dev.arcmd.spellcheck`。

## 2. 用例 A：检查（只读）

**步骤**：打开 `testdata/lint-sample.md` → `⌘K` → 「检查 Markdown 规范」。

**期望**：报告 sheet，首行 `` `<文档路径>` · 共 29 个问题，涉及 21 条规则。``，卡片状态 `29 个问题`，表格 29 行：

| 行 | 规则 | 说明 |
| --- | --- | --- |
| 4 | MD022 | 标题前应有空行 |
| 4 | MD022 | 标题后应有空行 |
| 5 | MD003 | 标题样式是 atx_closed，应为 atx |
| 5 | MD022 | 标题前应有空行 |
| 7 | MD009 | 行尾有 1 个多余空格 |
| 9 | MD001 | 标题层级跳跃：H3 之后直接出现 H5 |
| 9 | MD022 | 标题前应有空行 |
| 11 | MD032 | 列表后应有空行 |
| 12 | MD004 | 同层无序列表标记不一致：应为 "*"，此处是 "-" |
| 12 | MD032 | 列表前应有空行 |
| 15 | MD029 | 有序列表编号不连续：应为 2，此处是 3 |
| 17 | MD037 | 强调符号内有空格 |
| 17 | MD037 | 强调符号内有空格 |
| 19 | MD038 | 行内代码内有空格 |
| 21 | MD039 | 链接文字内有空格 |
| 21 | MD039 | 链接文字内有空格 |
| 23 | MD034 | 裸链接：https://example.com |
| 28 | MD055 | 表格缺少开头的竖线 |
| 28 | MD055 | 表格缺少结尾的竖线 |
| 28 | MD056 | 表格列数偏少：应为 2 列，实际 1 列 |
| 30 | MD019 | 标题的 # 后有 2 个空格 |
| 32 | MD026 | 标题末尾有标点 "。" |
| 36 | MD024 | 与第 34 行的标题重复：重复的标题 |
| 38 | MD010 | 正文中有硬制表符 |
| 40 | MD012 | 连续第 2 个空行 |
| 44 | MD031 | 代码块前应有空行 |
| 49 | MD031 | 代码块前应有空行 |
| 49 | MD040 | 围栏代码块未标注语言 |
| 53 | MD025 | 第二个一级标题（第一个在第 1 行） |

报告末尾还会有「其中 22 处可以自动修复」的提示。

**注意第 28 行**：文件里表格后面紧跟了一行正文，GFM 把这一行当成"只有一列的表格行"，所以报的是
MD055（缺首尾竖线）+ MD056（列数不对），而不是"表格后缺空行"。Typora 版报的也是这三条——两边一致。

## 3. 用例 B：不误报

**步骤**：打开 `testdata/clean-sample.md` → 「检查 Markdown 规范」。

**期望**：`` `<文档路径>` · 未发现问题。``，状态 `通过`，没有表格。
真 markdownlint 对同一文件也是 0 条（`testdata/reference/clean-sample.json` 为空数组）。

## 4. 用例 C：自动修复

**步骤**

1. 复制一份 `lint-sample.md`（别改原件），保存到空间并打开
2. `⌘S` 确认没有未保存圆点
3. `⌘K` → 「检查并修复 Markdown」

**期望**

- Toast「已自动修复 22 处」，状态 `修复 22 处，剩余 8 处`
- 报告列出剩余 8 条（行号是修复后的行号）：

| 行 | 规则 | 为什么不能自动修 |
| --- | --- | --- |
| 12 | MD001 | 补哪一级标题是人的决定 |
| 21 | MD036 | 该改成标题还是普通段落，要人来判断 |
| 32 | MD055 ×2 | 那行是"贴上去的正文"，加竖线等于改内容 |
| 32 | MD056 | 同上 |
| 40 | MD024 | 重名标题需要改写其中一个 |
| 54 | MD040 | 语言标识只能人来填 |
| 58 | MD025 | 第二个 H1 该降级还是删掉，要人来定 |

- 文件内容变化：行尾空格没了、连续空行合并、`*`/`-` 统一、`1./3.` 改成 `1./2.`、`** x **` 变成 `**x**`、
  `` ` x` `` 变成 `` `x` ``、`[ x ]` 变成 `[x]`、裸链接被 `<…>` 包住、标题前后补空行、代码块前补空行
- 副作用（预期内）：光标会跳、撤销链会断——整文件写回 + 宿主重载的必然结果

**再跑一次**同一命令：应提示「没有可以自动修复的问题」，文件不再变化（修复是幂等的）。

## 5. 用例 D：修复的脏文档守卫

**步骤**：打开 `lint-sample.md`，改一个字**不保存** → 「检查并修复 Markdown」。

**期望**：Toast「文档有未保存的修改，请先保存再修复」，文件不变。

## 6. 用例 E：md-padding 预览（不写文件）

**步骤**：打开 `pad-sample.md` → `⌘K` → 「中英文排版预览」。

**期望**：`` 将补上 9 个空格（未写入文件）``，两行变化：

| 行 | 现在 | 调整后 |
| --- | --- | --- |
| 3 | 我们使用Go和WASM写插件，第3章讲ripgrep的用法。 | 我们使用 Go 和 WASM 写插件，第 3 章讲 ripgrep 的用法。 |
| 13 | iPhone15手机不在忽略列表里，会被拆开。 | iPhone15 手机不在忽略列表里，会被拆开。 |

`` `使用Go` ``、`$x+1$`、`(https://example.com/Go入门)`、fenced code 里的 `// 注释里使用Go` 必须原样保留。

## 7. 用例 F：md-padding 执行

**步骤**：`⌘S` 保存 → 「中英文排版」。

**期望**：Toast「已在 9 处补上空格」，文档与 `pad-sample.expected.md` 一致。

## 8. 用例 G：命令行复核（可选）

```bash
bash tools/build.sh
go run ./tools/run -plugin plugins/markdownlint -command lint -doc testdata/lint-sample.md      # 29 个问题
go run ./tools/run -plugin plugins/markdownlint -command lint -doc testdata/clean-sample.md     # 通过
go run ./tools/run -plugin plugins/md-padding -command preview -doc testdata/pad-sample.md -space .
go run ./tools/run -plugin plugins/spellcheck -command check -doc testdata/spellcheck/issues.md   # 6 可应用 + 1 需确认 + 2 需人工
go run ./tools/run -plugin plugins/spellcheck -command check-selection -doc testdata/spellcheck/issues.md -sel 8:37   # 第 3 行
go run ./tools/dictcheck -defaults
go test ./...   # 单测 + 真实 wasm 端到端 + 与真 markdownlint 的逐条对照
```

## 9. 用例 H：拼写检查（只报不改）

**步骤**：打开 `testdata/spellcheck/issues.md` → `⌘K` →「拼写检查」。

期望状态：`6 处可应用 · 1 处需确认 · 2 处需人工`；计数行 `中文 2 处 · 英文 7 处 · 需确认 2 处`。

| 编号 | 行 | 现状 | 建议 | 规则 | 置信 |
| --- | --- | --- | --- | --- | --- |
| p1 | 3 | arcmd | ArcMD | 术语大小写 | 确定 |
| p2 | 3 | webassembly | WebAssembly | 术语大小写 | 确定 |
| p3 | 12 | 的的 | 的 | 重字 | 确定 |
| p4 | 14 | The the | The | 重词 | 确定 |
| p5 | 16 | ＡＢＣ１２３ | ABC123 | 全角字符 | 确定 |
| p6 | 16 | （全角空格） | 半角空格 | 全角字符 | 确定 |
| p7 | 18 | 再接再励 | 再接再厉 | 混淆词 | 需确认后应用 |
| — | 22 | pdf | PDF | 术语大小写 | 需确认（出现 2 次） |
| — | 23 | pdf | PDF | 术语大小写 | 需确认（出现 2 次） |

后两行是同一行的两个 `pdf`，行内扩张到行界仍不唯一，只进报告不进补丁块——这是「宁可少改」那条规则的可视证据。

**四条不该报**：代码块与行内码里的 `json`；`prefs.json` / `egoist/mygo` / `.github/workflows/build.yml` 这类路径；`常常` `渐渐`；`had had`。打开 `testdata/spellcheck/clean.md` 必须是 0 条。

**拼写**：打开 `testdata/spellcheck/spelling.md`，只有 `teh` 与 `recieve` 两条（`ArcMD` 驼峰、`CLI` 缩写、`Toolchain` 首字母大写、`hand-drawn` 连字符都被跳过），建议列显示候选而不是 `—`。

**选区**：选中第 3 行 →「拼写检查（选区）」，标题应带「选区 第 3–3 行」且只剩 p1、p2。点进插件界面后高亮会消失（宿主失焦不画），范围仍在；真取不到时标题写「未取到选区，已检查整篇」。

**词表**：把 `testdata/spellcheck/wordlist.md` 复制成空间根的 `拼写检查词表.md`，检查一份写着 `用 arcmd 打开，mytool 上线，说白了不行，按装完成。` 的文档：

- `arcmd` 不再报（`[allow]` 一票否决）
- `mytool` → `MyTool`（`[terms]`）
- `说白了` 报「禁用词，需人工改写」，没有补丁（`[deny]`）
- `按装` → `安装`，标「需确认后应用」（`[fix]`）

**补丁块**：报告末尾应有 7 条 patch，`old` 都是全文档唯一的串。贴给 Agent，或喂给 `arcmd mcp` 的 `doc_edit(mode:"patch")`；应用后重跑，命中减少且不新增。

## 10. 与 Typora 版的差距（平台边界，不是没做）

| Typora 有 | ArcMD 插件 | 原因 |
| --- | --- | --- |
| 常驻面板、编辑即查、红绿指示器 | ❌ | 没有 `contributes.panels` 渲染、没有 `fileEdited` 事件；插件是一次性请求 |
| 点行跳转、逐条修复按钮 | ❌ | 报告是 Markdown sheet，无交互回调；`Response.Edits` 宿主不消费，只能整文件写回 |
| 一键切换源码模式 | ❌ | 插件不能触发应用命令（`⌘⇧M` 你自己按即可） |
| 每条规则单独开关/参数（60+ 项） | ⚠️ 6 项 | ArcMD 设置是声明式的（string/bool/select/secret/spaces），没有"按规则渲染表单"的通道 |
| 不阻塞编辑 | ❌ | 一次 Invoke 跑完就退出，无法后台常驻 |

能对等的部分已经对等：**同一个文件上，诊断逐条一致**（`TestParityWithMarkdownlint` 用真 markdownlint 0.42.2 的输出做基线）。
32 条规则里 21 条在测试文件上被触发并核对过；未触发的规则（MD013/MD033/MD044/MD046/MD047/MD048/MD058）另有单测覆盖。

## 11. 排障

| 现象 | 原因 | 处理 |
| --- | --- | --- |
| `⌘K` 搜不到命令 | 没打开文档，或插件被禁用 | 先开文档；资料库 → 插件 里启用 |
| 卡片显示"损坏" | 目录名 ≠ 清单 `id`，或缺 `plugin.wasm` | 目录必须叫 `dev.arcmd.markdownlint` / `dev.arcmd.md-padding` |
| 点命令后弹「插件收到无效请求」 | 插件包与 ArcMD 版本不匹配（ABI 变更） | 用本仓库 `tools/build.sh` 重新构建 |
| 修复后提示"剩余 N 处" | 那些规则机器判断不了 | 见用例 C 的说明，手工改 |
| 修复后光标跳走 | 整文件写回 + 重载 | 预期行为；先保存再修 |
| 只报部分规则 | 设置里填了「禁用的规则」 | 清空设置项 `disabled` |
| md-padding 提示"无法确定文档所属的空间" | 文档不在空间里 | 把文件放进空间再打开 |

## 12. 回归：改了规则怎么验

1. 改 `plugins/markdownlint/lint/rules.go`
2. `go test ./plugins/markdownlint/...` —— `TestParityWithMarkdownlint` 会对着真 markdownlint 的输出报差异
3. 如果新行为是**故意的**，同时更新 `testdata/*.md`、`testdata/reference/*.json` 与本文档的期望表，三处必须一致
