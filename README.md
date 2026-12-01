# ArcMD-Plugin

English: [README_en.md](README_en.md)

个人自用的 [ArcMD](https://github.com/Ciao1019/ArcMD) 插件合集。目前仅两个插件：md 语法检查与修复；中英混排补空格。另外提供一份配色主题：`style\Chernobyl.json`

![](docs/assets/readme/markdownlint.png)
![](docs/assets/readme/md-padding.png)
![](docs/assets/readme/Chernobyl.png)
| 插件 | 作用 | 权限 |
| --- | --- | --- |
| `markdownlint` 0.1.0 | 32 条规则检查 + 自动修复 | `document:read`、`space:read`、`space:write` |
| `md-padding` 0.1.0 | 中文与英文/数字之间补空格，整文件写回 | `document:read`、`space:read`、`space:write` |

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

## 安装

现成的包在 `dist/`：

| 文件 |
| --- |
| `dev.arcmd.markdownlint-0.1.0.zip` |
| `dev.arcmd.md-padding-0.1.0.zip` |

1. `⌘⇧L` 打开「资料库」，左侧选「插件」
2. 点右上角 **＋**（提示"从本地安装插件 (.zip)"），选上面的 zip
3. 确认权限弹窗（两个插件都要「读文档 + 读写空间文件」）
4. 装好后在命令栏 `⌘K` 搜「检查 Markdown 规范」「检查并修复 Markdown」「中英文排版」

## 构建

```bash
bash tools/build.sh                 # 构建两个插件为 wasip1 wasm
go test ./...                       # 单测 + 真实 wasm 端到端 + 与真 markdownlint 对拍
go run ./tools/pack                 # 打成可安装的 zip，输出到 dist/
go run ./tools/run -plugin plugins/markdownlint -command lint -doc README.md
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
tools/
  harness/      宿主 harness：wazero 跑真 wasm，实现 arcmd.call / read_result
  run/          命令行跑一次插件，看 Response
  pack/         打 zip（清单必须在根目录、条目校验、固定时间戳保证可复现）
  manifestcheck/按 internal/plugin/manifest.go 的规则校验清单
  build.sh      GOOS=wasip1 GOARCH=wasm 批量构建
dist/           可安装的 zip
testdata/       验收样例（lint 埋点版 / 干净版 / 排版前后）+ 真 markdownlint 的基线输出
```

## 约束

- 本目录独立成 Go module，不影响 ArcMD 根 module 的 `go test ./...`。
- 插件不改 ArcMD 内核；唯一例外是「已安装卡片显示作者」这一处 UI 改动（`internal/app/plugins.go`，7 行）。
- 插件运行时仅 `wasm`（wazero / WASI），禁止 cgo。
- 不申请 `document:write`（宿主也不消费 `Response.Edits`）；写回一律走 `space.write_file`，带 dirty 守卫与乐观并发校验。

## 许可证

MIT，见 [LICENSE](LICENSE)。Copyright (c) 2026 H1DDENADM1N。
