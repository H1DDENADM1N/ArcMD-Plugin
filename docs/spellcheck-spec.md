# spellcheck v0.1：报告与补丁块规格

> 状态：**已实现并可安装**。`plugins/spellcheck/` 是这份规格的可执行版本，验收用例就是它的 `go test`：
>
> ```
> go test ./plugins/spellcheck/...
> ```
>
> 定位：spellcheck **只报不改**。"改"由外部完成——用户把补丁块复制给 Agent/模型，或交给 `arcmd mcp` 的 `doc_edit`（`mode: patch`，文档打开时是可撤销的编辑器事务）。

## 1. 为什么要有补丁块

只给一张「第 12 行 arcmd 应为 ArcMD」的表，人和模型都得回去找位置；而 `doc_edit` 要的是 `oldText → newText`。补丁块把报告变成**可直接执行的最小编辑指令**，并把三件容易出错的判断在插件侧一次做对：

1. **定位**——靠上下文把 `old` 扩到唯一，而不是靠行号；
2. **边界**——代码、行内码、URL、HTML、路径与扩展名永不产出；
3. **冲突**——候选之间要么合并、要么按优先级丢弃，不留歧义。

行号只是给人看的提示，**应用时一律按 `old` 匹配**。

## 1.1 插件形态

| 项 | 值 |
| --- | --- |
| id | `dev.arcmd.spellcheck` |
| 权限 | `document:read`、`space:read`（**不申请** `document:write`，只报不改） |
| 命令 | `check`（`when: document`，卡片主按钮）、`check-selection`（`when: selection`） |
| 设置 | `maxRows`（最多列出，默认 200）、`dictionary`（词表文档路径，默认 `拼写检查词表.md`） |

选区命令**不是**只把选区喂给检查：检查始终在整篇上跑（`old` 只有在全文唯一才是安全的定位），跑完再用 `Report.Restrict` 把报告收窄到选区，并重新编号。

两个必须知道的细节（都踩过）：

1. **`Selection` 是 UTF-16 码元，不是字节。** ArcMD 的 `document.Len` / `ByteOffset` 用的是"native UTF-16 ranges"，而 `sdk.Range` 的注释写的是 bytes——按字节比对，中文文档里选区会全部落空（一个汉字 3 字节，码元偏移远小于字节偏移），表现为"选区功能无效"。插件用 `checker.UTF16ToByte` 转换。
2. **取消选区不算错误。** 点进插件界面时编辑器失焦，选区高亮不再绘制（`view.go` 里 `e.focused` 才画），看起来"选区消失了"；`Anchor/Caret` 其实还在。若真取不到（`start >= end`），命令退化为检查整篇，并在标题注明「未取到选区，已检查整篇」。

## 2. 报告结构（sheet 里的 Markdown）

```
## 拼写检查：笔记/Go 并发.md

`中文 2 处 · 英文 3 处 · 需确认 1 处`

| 编号 | 行 | 现状 | 建议 | 规则 | 置信 |
| --- | --- | --- | --- | --- | --- |
| p1 | 12 | arcmd | ArcMD | 术语大小写 | 确定 |
| p2 | 31 | 的的 | 的 | 重字 | 确定 |
| p3 | 47 | arcmd | ArcMD | 术语大小写 | 需确认（出现 2 次） |

> 代码块、行内代码、链接与 HTML 已跳过；行号仅供定位，补丁按原文匹配。

## 可应用补丁（spellcheck/v1）
```json
{ … }
```
```

- **没有问题时不出补丁块**，只留一句「未发现可确定修复的问题」。
- 文档未保存到空间（`Document.Path == ""`）或没有 `space`：只出报告表，**不出补丁块**。
- 报告表最多 200 行、补丁最多 200 条；超出时 `truncated: true` 并在表格上方写明总数。

## 3. 补丁块格式

围栏语言固定 `json`，块前一行标题固定 `## 可应用补丁（spellcheck/v1）`——解析方按此标题找块，不依赖位置。

### 3.1 顶层

```json
{
  "format": "arcmd.spellcheck.patch",
  "version": 1,
  "space": "sp_8f2c1a",
  "path": "笔记/Go 并发.md",
  "sha256": "3f9a…",
  "checkedAt": "2026-12-02T05:40:00Z",
  "total": 3,
  "truncated": false,
  "patches": []
}
```

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `format` | string | 固定 `arcmd.spellcheck.patch` |
| `version` | int | 当前 `1`；后续只增字段，不改语义 |
| `space` | string | `Request.ActiveSpace`；外部文档或未授权时为空串 |
| `path` | string | `Request.Document.Path`，相对空间根；为空则不产出补丁块 |
| `sha256` | string | **插件检查所依据的那份文本**（`Document.Text`）的 sha256，小写十六进制 |
| `checkedAt` | string | RFC 3339，UTC |
| `total` | int | 本次命中总数（含被丢弃/需确认的，即报告表行数） |
| `truncated` | bool | 是否因 200 条上限截断 |
| `patches` | array | 仅含**可应用**的补丁，见下 |

> `sha256` 是**软校验**：`Document.Text` 可能是未保存内容，与空间里磁盘文件的 sha 不同。应用方只拿它提示「报告可能过期」，不硬拒绝。

### 3.2 patch 字段

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `id` | string | 是 | `p1`、`p2`…，与报告表「编号」一致 |
| `rule` | enum | 是 | `term-case` / `glossary` / `dup-char` / `dup-word` / `fullwidth` / `banned` / `spell` |
| `line` | int | 是 | 1-based 行号，**仅提示** |
| `col` | int | 是 | 1-based **rune** 列（中文算 1），**仅提示** |
| `old` | string | 是 | 文档中的精确子串，不含换行，≤ 200 runes |
| `new` | string | 是 | 替换结果，`new != old`，不含换行 |
| `unique` | bool | 是 | `old` 在整篇文档中是否只出现一次 |
| `occurrences` | int | 是 | `old` 的实际出现次数（`unique:true` 时恒为 1） |
| `confidence` | enum | 是 | `certain` / `likely`；`likely` 只出现在 `glossary` |
| `note` | string | 是 | 一句中文理由，如「术语大小写：arcmd → ArcMD」 |

硬约束：
- `old`、`new` 不含 `\n`、`\r`、`\t`；跨行修复在 v0.1 **不生成补丁**，只进报告表。
- 任意两条 patch 的 `[start, start+len(old))` **不得重叠**（rune 口径）。
- **`patches[]` 只装 `unique:true` 的条目**；无法唯一定位的候选只进报告表（见 3.4）。
- `id` 按 `line` 升序、同 `line` 按 `col` 升序分配，保证可复现。

### 3.3 生成算法（按此实现，才有确定输出）

**第一步：收集候选**（每条候选 = rule + start + end + new）。术语取自 `terms.tsv`（示例：`ArcMD` / `WebAssembly` / `GitHub` / `YAML`）；`terms.tsv` 由用户维护，插件只按表判断。

**第二步：同行相邻合并。** 同一行、同一 `rule`、且**两个候选之间只含空白或标点**（`^[\s，。、；：！？·—　]*$`）时，合并为一条：

```
yaml yaml   → 一条 term-case：old="yaml yaml", new="YAML YAML"
```

合并后 `new` 由逐段替换得到。**这一步是为了避免两条互相重叠的补丁**——相邻重复词如果各自扩张，必然重叠。

间隔里有任何字母或汉字（如 `ＡＢＣ 与　空格` 里的 ` 与`）**不合并**。

**第三步：唯一化扩张**（右优先，再左，限本行）。

```
lo, hi = start, end
while count(text[lo:hi]) > 1:      // count 必须是重叠计数
    if hi < 行尾: hi += 1          // 先向右
    elif lo > 行首: lo -= 1        // 再向左
    else: break                    // 到行界
    if hi-lo > 200: break
```

- `count` 按**重叠**统计。`strings.Count` 那种不重叠计数会让长窗口假装唯一——两份拷贝放不进同一个窗口，就只数到 1 次。
- `count` 统计的是**整篇原文**，包含代码块与行内码。这看起来和"掩膜跳过"矛盾，其实是必要的：补丁最终作用在原文上，若某串在代码里也出现一次，`old` 就不唯一，应用时会改错位置。所以 `arcmd 打` 这种带上下文的 `old` 是正确行为，不是 bug。
- 英文规则（`term-case`/`glossary`/`dup-word`）额外加 **ASCII 词边界保护**：`lo` 不得落在字母中间（`text[lo-1]` 与 `text[lo]` 不能同为字母数字），`hi` 同理；不满足就继续扩。
- 到行界仍不唯一 → `unique:false`，记录 `occurrences`，`confidence:"likely"`，**不写入 `patches`**，报告表标「需确认（出现 N 次）」。
- 扩张超过 200 runes → 同样放弃，**即使它恰好只在全文出现一次**：超过上限的窗口是猜出来的位置，不是定位。

**第四步：规则间去冲突（安全网）。** 优先级 `fullwidth` > `term-case` > `glossary` > `dup-char` > `dup-word`。低优先级候选若与已接受补丁的区间重叠，**丢弃**，报告表标「与 pN 重叠，修复后需重跑」。

> 第二步的合并已经消掉了最常见的重叠（相邻同规则），第四步是兜底，正常输入不应触发。保留它的原因是：宁可丢一条，也不要输出两条会互相破坏的补丁。

### 3.4 什么进 `patches`，什么不进

| 情况 | 进 patches | 报告表 |
| --- | --- | --- |
| 唯一 + `certain` | ✅ | 列出 |
| 唯一 + `glossary`（`likely`） | ✅（应用需用户同意） | 列出 |
| `unique:false` | ❌ | 列出，标「需确认」 |
| 被高优先级覆盖而丢弃 | ❌ | 列出，标「与 pN 重叠」 |
| 跨行 / 超长 / 无可定位上下文 | ❌ | 列出，标「需人工」 |
| `banned`（words.txt `[deny]`） | ❌ | 列出，标「禁用词，需人工改写」，建议列显示 `—` |
| `spell`（英文词典不认识） | ❌ | 列出，建议列显示候选词；报告型规则**不做唯一化扩张** |
| 代码、路径、URL 内命中 | — | **不列出**（不是问题，不制造噪音） |

## 4. 应用协议（给 Agent / 脚本 / 人）

1. 读 `format`/`version`，不认识就停。
2. `truncated` 为真 → 先只应用当前块，应用后**重新检查**一次。
3. `sha256` 与当前正文不一致 → 警告「报告可能过期」，**仍继续**（`old` 匹配才是权威）。
4. 逐条，**从文档末尾向前**应用（避免偏移失效）：
   - 全文找不到 `old` → 跳过，记 `skipped: not-found`。
   - `count(old) != 1` → 跳过，记 `skipped: ambiguous`（正常不该出现，出现说明报告被手改过）。
   - `confidence == "likely"` → 仅当用户显式同意才应用。
   - 用 `doc_edit(mode:"patch", oldText, newText)` 或等价替换；**不要整文件覆盖**。
5. 回报每条结果；未应用的必须逐条说明原因。

## 5. 验收用例

### 5.1 判据表

| 编号 | 场景 | patches | 关键断言 |
| --- | --- | --- | --- |
| C1 | 正文里的术语小写 | 2 | `old` 分别就是 `arcmd` / `webassembly`（已唯一，不需扩张），`certain` |
| C2 | 行内码 / 围栏块内同样文本 | 0 | 一个补丁都不出，报告表也为空 |
| C3 | 路径、扩展名、包名 | 0 | `prefs.json`、`egoist/mygo`、`.github/workflows/build.yml` 全不触发 |
| C4 | 同一词隔句出现两次 | 2 | 两条 `old` 经扩张后互不相同、各自唯一（`arcmd 启` / `arcmd 也`） |
| C5 | 整行完全重复（两行同文） | 0 | 行内扩张到行界仍不唯一 → `unique:false`，不进 patches，报告标「需确认」 |
| C6 | 重字 vs 合法叠词 | 1 | 只改 `的的`；`常常`/`渐渐`/`刚刚` 不动 |
| C7 | 重词 vs 合法重复（含首字母大写） | 1 | 只改 `The the`→`The`（大小写不敏感匹配）；`had had` 不动 |
| C8 | 全角字母数字与全角空格 | 2 | `ＡＢＣ１２３→ABC123`、`\u3000→ ` |
| C9 | 围栏块内的全角 | 0 | 代码块不参与任何规则 |
| C10 | 唯一化超过 200 runes | 0 | 即使恰好唯一也放弃，只进报告表 |
| C11 | 行号漂移 | — | 报告 `line:1`，实际在第 3 行，仍按 `old` 应用成功 |
| C12 | 陈旧报告 | — | `sha256` 不符 → 警告后仍应用；`old` 找不到 → 跳过并回报 |
| C13 | 相邻同规则候选 | 1 | `yaml yaml` 合并为一条 `term-case`（`YAML YAML`），而不是两条重叠补丁 |
| C14 | 文档干净 | 0 | 无补丁块，只有「未发现可确定修复的问题」 |
| C15 | 未保存 / 无空间 | 0 | 有报告表，无补丁块 |
| C16 | 命中超过 200 | 200 | `truncated:true`，`total` 为真实总数 |
| C17 | 修复的幂等性 | — | 应用后重跑：命中减少，且**不新增**；同一份报告再应用一次全部 `not-found` |
| C18 | 用户混淆词表命中 | 1 | `rule:"glossary"`、`confidence:"likely"`，进 patches 但需人点头 |
| C19 | `[allow]` 里的词 | 0 | 任何规则都不再报，大小写无关 |
| C20 | `[deny]` 里的词 | 0 | 报一行 `banned`、`new` 为空、不进 patches |
| C21 | 英文词典不认识的词 | 0 | 报一行 `spell`，`new` 为空，note 带候选 |
| C22 | 产品名 / 缩写 / 标识符 | 0 | 驼峰、全大写、含数字下划线点号、术语表内的词都不进拼写规则 |
| C23 | `[allow]` 覆盖拼写 | 0 | allow 对 `spell` 同样一票否决 |
| C24 | 选区是 UTF-16 码元 | — | 中文文档选中第 2 行 → 标题「选区 第 2–2 行」，只剩该行条目 |
| C25 | 没有选区 | — | 退化检查整篇，标题注明「未取到选区，已检查整篇」 |

### 5.2 fixtures

**C1**

```markdown
用 arcmd 打开，再用 webassembly 编译。
```

```json
[{"id":"p1","rule":"term-case","line":1,"col":3,"old":"arcmd","new":"ArcMD","unique":true,"occurrences":1,"confidence":"certain","note":"术语大小写：arcmd → ArcMD"},
 {"id":"p2","rule":"term-case","line":1,"col":15,"old":"webassembly","new":"WebAssembly","unique":true,"occurrences":1,"confidence":"certain","note":"术语大小写：webassembly → WebAssembly"}]
```

**C2**

````markdown
用 `arcmd` 打开。

```bash
webassembly
```
````

期望 `patches: []`，报告表为空。

**C3**

```markdown
配置在 prefs.json，源码在 egoist/mygo，CI 在 .github/workflows/build.yml。
```

期望 `patches: []`。**回归红线**：第一版实现报出 14 处，全是这类误报。

**C4**

```markdown
arcmd 启动快。arcmd 也很稳。
```

```json
[{"id":"p1","rule":"term-case","line":1,"col":1,"old":"arcmd 启","new":"ArcMD 启","unique":true,"occurrences":1,"confidence":"certain","note":"术语大小写：arcmd → ArcMD"},
 {"id":"p2","rule":"term-case","line":1,"col":11,"old":"arcmd 也","new":"ArcMD 也","unique":true,"occurrences":1,"confidence":"certain","note":"术语大小写：arcmd → ArcMD"}]
```

**C5**

```markdown
arcmd
arcmd
```

期望：`patches: []`；报告表两行，均为「需确认（同句出现 2 次）」。

**C6**

```markdown
我们的的确确认真，常常检查，渐渐变好。
```

期望 1 条：`rule:"dup-char"`、`old:"的的"`、`new:"的"`、`col:3`。

**C7**

```markdown
The the end. He had had enough.
```

期望 1 条：`rule:"dup-word"`、`old:"The the"`、`new:"The"`。`had had` 属白名单，不报。

**C8**

```markdown
ＡＢＣ１２３ 与　空格
```

期望 2 条 `fullwidth`：`old:"ＡＢＣ１２３"` → `"ABC123"`（col 1）；`old:"\u3000"` → `" "`（col 9）。两条**不得合并**——间隔里的 ` 与` 含汉字。

**C13**

```markdown
yaml yaml 很常见。
```

期望 1 条：`rule:"term-case"`、`old:"yaml yaml"`、`new:"YAML YAML"`、`col:1`、`unique:true`。
**不得**输出两条 `old:"yaml"` 的补丁——那样它们必然重叠，应用时会互相破坏。

**C18**

```markdown
他再接再励，终于成功。
```

配 `Glossary{"再接再励": "再接再厉"}`。

期望 1 条：`rule:"glossary"`、`old:"再接再励"`、`new:"再接再厉"`、`col:2`、`confidence:"likely"`；进 `patches`，但应用前要人点头。

### 5.3 必须跑的端到端序列

1. 对 fixture 跑 `check`，存下补丁块。
2. 用补丁块生成「应用后文本」，再跑 `check`。
3. 断言：命中数减少，且**没有新增命中**。
4. 用同一份报告再应用一次 → 断言全部 `skipped: not-found`（不重复改）。

这三步在 `checker_test.go` 里是 `TestC17Idempotent`；行号漂移是 `TestC11LineDrift`，陈旧报告是 `TestC12StaleBlock`。

### 5.3 必须跑的端到端序列

1. 对 fixture 跑 `check`，存下补丁块。
2. 用补丁块生成「应用后文本」，再跑 `check`。
3. 断言：命中数减少，且**没有新增命中**。
4. 用同一份报告再应用一次 → 断言全部 `skipped: not-found`（不重复改）。

## 6. 范围红线（掩膜与白名单）

词表格式（`terms.tsv` / `words.txt`）、合并语义与校验命令见 [spellcheck-dict.md](spellcheck-dict.md)。

**永不参与任何规则的区域**：围栏代码块（``` / ~~~）、行内代码（`` ` ``）、链接目标与 `](…)`、自动链接、裸 URL、HTML 标签与属性、YAML frontmatter。

**永不触发术语规则的 token**：含 `.` `/` `\` `@` `_` `-` 的整段（如 `prefs.json`、`egoist/mygo`、`arcmd-tok-*`）。判定次序必须是：先按 `[A-Za-z0-9_.@/\-]+` 切出整段，**只有纯字母段**才做术语比较。

**叠词白名单**（不报重字）：常 仅 渐 刚 明 偏 微 稍 多 生 星 妈 爸 哥 姐 弟 妹 爷 奶 谢 处 样 种 件 条 好 偷 默 匆 缓 轻 慢 远 深 高 大 小 人 个 一 每 汪 悄 隐。

**英文合法重复**（不报重词）：`had had`、`that that`；比较时大小写不敏感。

**只报不修的类别**（进报告表、不进 patches）：中英之间缺空格（归 md-padding）、全角标点紧邻英文（中文排版本就如此）、`markdown` 小写（需人判）。

## 7. 七条不可退让的红线

1. 代码块、行内码、URL、HTML、链接目标内**永不**产出补丁（C2/C9）。
2. 文件扩展名、路径、包名、模块名**永不**触发术语规则（C3）。
3. 每条补丁的 `old` 必须唯一，否则不进 `patches`（C4/C5）。
4. 叠词白名单与英文合法重复不报（C6/C7）。
5. 补丁之间不重叠：相邻同规则先合并，跨规则按优先级丢弃并写原因（C13）。
6. 未保存到空间的文档不出补丁块（C15）。
7. 报告表与补丁块按 `id` 一一对应，能对上号（`total` 可大于 `len(patches)`）。

> 取舍与 `markdownlint` 一致：宁可少改，不可改错。这个"少改"是字面意义的——在两个仓库 690 行中文语料上，必改规则的真实命中是 0，收益全在「需人工」那一层。
