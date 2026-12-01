# spellcheck 词表：一份文档 + 一个代码块

## 为什么不是 `.tsv` / `.txt`

最初设计是空间里放 `terms.tsv` 与 `words.txt`，写完才发现行不通：ArcMD 的 `space.read_file` 只放行**可同步路径**（`internal/plugin/spaceio.go` 的 `IsSyncPathIn`），也就是 Markdown/数据库/白板/PDF 这类文档和图片；`.tsv`、`.txt` 一律拒绝，`.arcmd/` 下也只有 `templates/` 可读。

于是词表改成**空间里的一个 Markdown 文档**，里面放一个 ```` ```spellcheck ```` 代码块。好处不止是"能被读到"：

- 在 ArcMD 里直接打开就能改，有 Markdown 高亮；
- 跟着笔记一起进 git，团队术语能随仓库走；
- 不会被别的工具当成数据文件搬走。

## 文档长什么样

文件名默认 `拼写检查词表.md`，可以在插件设置「词表文档」里改成任意路径（如 `配置/词表.md`）。整个文件是普通笔记，插件只认其中**第一个** ```` ```spellcheck ```` 块：

````markdown
# 我的拼写词表

随手记点什么都可以，插件不看这里。

```spellcheck
[terms]
ArcMD	arcmd,ARCMD	产品名
WebAssembly	webassembly	wasm 是另一个术语，别放这里

[allow]
iPhone15
cgo

[deny]
说白了

[fix]
再接再励	再接再厉
```
````

块内四个段，顺序随意，段名大小写不敏感，`#` 开头是注释：

| 段 | 一行是什么 | 行为 | 置信 |
| --- | --- | --- | --- |
| `[terms]` | `规范写法<TAB>变体(逗号或竖线)<TAB>备注` | 变体建议改成规范写法 | 确定 |
| `[allow]` | 一个词 | 任何规则都不再报它（大小写无关，一票否决） | — |
| `[deny]` | 一个词 | 一定报，但**不给替换**，只进报告表 | 确定 |
| `[fix]` | `错词<TAB>正确写法` | 命中即给建议，进补丁块但要你点头 | 需确认 |

制表符是真的制表符，不是空格。`[terms]` 与 `[fix]` 用空格分列会报错——这种表用空格对齐迟早出事。

## 两层：内嵌 + 空间

```
内嵌 defaults（go:embed → plugin.wasm）  ⊕  空间里的词表文档  →  checker.Options
```

- 内嵌部分在 `plugins/spellcheck/dict/defaults/spellcheck.txt`，格式与文档里的块**完全相同**，可以整段复制粘贴。
- 合并语义：同键**覆盖**（空间的赢），其余**并集**。只管写"和默认不一样的那几条"。
- 没有词表文档也完全正常——大多数空间根本不会建它。
- 词表写坏了也照常检查：报告末尾会附「### 词表」小节，写明哪一行错在哪，并说明"报告仍基于内嵌默认词表"。

## 一个必须知道的细节：术语按小写归并

`[terms]` 的键是**小写**的，规则比对的是"实际写法 ≠ 规范写法"。列了 `arcmd` 之后，`ARCMD`、`Arcmd` 会一起被纠正——这正是你要的。反过来也意味着：**同一个词条不能用于两个靠大小写区分的概念**。`Go`（语言）和 `go`（动词）就别进词表。

## 校验

改完词表先跑一遍，别等插件在报告里告诉你：

```bash
go run ./tools/dictcheck -doc "C:/notes/拼写检查词表.md"
go run ./tools/dictcheck -dir C:/notes          # 读默认文件名
go run ./tools/dictcheck -defaults              # 只查内嵌词表
```

输出（故意写坏的两处）：

```
== C:/notes/拼写检查词表.md
   术语 0 · 修正 0 · allow 1 · deny 0
   警告 拼写检查词表.md:7: 变体 "arcmd" 与规范写法相同，已忽略
   错误 拼写检查词表.md:5: 需要两列：规范写法<TAB>变体（逗号或竖线分隔）
   错误 拼写检查词表.md:9: "cgo" 同时出现在 [allow]（第 6 行）与 [deny]
```

**行号是文档行号**，不是块内行号——报错能直接对着编辑器跳。有错误时退出码 1，可以挂进 pre-commit，且一次报出所有问题。

## 常见报错对照

| 报错 | 原因 |
| --- | --- |
| `没有找到 ```spellcheck 代码块` | 语言标记写错，或用了 `~~~` |
| ```` ```spellcheck ```` `代码块没有闭合` | 少了收尾的 ```` ``` ```` |
| `需要两列：规范写法<TAB>变体` | 用空格分列了 |
| `规范写法为空` | 行首就是制表符 |
| `没有变体` | 第二列是空的或只有分隔符 |
| `变体 "x" 已指向 "y"` | 同一个错拼在两个词条下重复声明 |
| `变体 "x" 与规范写法相同，已忽略` | 警告不是错误，例如 `YAML	yaml,YAML` |
| `内容必须写在 [terms] / [allow] / [deny] / [fix] 段里` | 块开头忘了写段名 |
| `未知段名 [x]` | 段名拼错 |
| `[allow] 只接受单个词` | 该段一行只能一个词 |

## 代码位置

| 文件 | 职责 |
| --- | --- |
| `plugins/spellcheck/dict/dict.go` | 取块、分段解析、`Merge`、`Load(fs.FS, name)`，一次报出全部 `文档:行` 错误 |
| `plugins/spellcheck/dict/defaults.go` | `go:embed` 默认词表，`Default()` / `DefaultText()` |
| `plugins/spellcheck/config/config.go` | 内嵌 ⊕ 空间 → `checker.Options`；文档缺失不算错，坏了也返回可用配置 |
| `plugins/spellcheck/checker/` | 规则引擎，只吃 `checker.Options`，不认识文件 |
| `tools/dictcheck/` | 上面那条链的命令行版本 |

插件主体里的接法很短：

```go
listPath := setting("dictionary", dict.DefaultDoc)
var layout fs.FS                      // 只有一份文档可达，见 main.go 的 spaceDoc
if req.ActiveSpace != "" && doc.Path != "" {
    layout = spaceDoc{spaceID: req.ActiveSpace, path: listPath}
}
opt, warnings, listErr := config.Load(checker.DefaultOptions(), layout, listPath)
```

`spaceDoc` 只实现 `Open`、只认那一个路径，其余一律 `fs.ErrNotExist`——宿主不允许遍历空间，也没必要。

## 默认路径与怎么发布

默认路径是**空间根目录**下的 `拼写检查词表.md`（`dict.DefaultDoc`），相对空间根、不是相对当前笔记所在文件夹——在 `日记/2026-12-02.md` 里跑检查，读的也是根目录那一份。

- 设置项 `dictionary` 可以改成任意路径，例如 `配置/词表.md`，同样是相对空间根。
- 必须放在空间**文档**里：`space.read_file` 只放行可同步路径（Markdown / 图片 / 模板），`.tsv`、`.txt` 读不到——这是最初改设计的原因。
- 没有这个文件完全正常：用内嵌默认词表，不报错、不提示。

抽成一份文档发给别人，有三种办法：

1. **用仓库里的模板**（推荐）：`templates/拼写检查词表.md`，拷进空间根、改名即用。它由下面的命令从内嵌词表生成，`go test` 里有一条 `TestShippedTemplateMatchesDefaults` 防止它和默认词表漂移。
2. **现场生成**：`go run ./tools/dictcheck -emit -out "C:/notes/拼写检查词表.md"`；不带 `-out` 就打印到 stdout，方便重定向。
3. **在 ArcMD 里手写**：新建文档，贴入一个 ```` ```spellcheck ```` 代码块。正文随便写，插件只读那个块。

**塞不进插件 zip**：zip 里只有 `arcmd-plugin.json` + `plugin.wasm`，宿主安装时也只读这两样；插件本身没有 `space:write`，无法自己建文档。所以词表只能是"用户拿到这个文件、放进空间"这个形态。


## 英文词典（拼写规则）

除用户词表外，插件还内嵌一份英文词典用于"这个词是不是英语单词"的判断（`spell` 规则，只报不改）。

| 项 | 值 |
| --- | --- |
| 来源 | SCOWL en_US size 60（LibreOffice / Firefox 同款），`wooorm/dictionaries` 打包 |
| 规模 | 49,568 词条，`en_US.aff` 3 KB + `en_US.dic` 552 KB |
| 存储 | **gzip 后 embed**：552 KB → 191 KB |
| 位置 | `plugins/spellcheck/encheck/data/`（`encheck` 只接收字节，测试用三词小词典） |

### 为什么 gzip

不只是体积。明文词表里必然同时出现 `ransom`、`encrypt`、`decrypt`、`bitcoin`、`wallet`、`payload`——这正是杀软"勒索软件"关键词启发式要找的一簇词。实测：未压缩时，任何内嵌该词表的主机 exe 都会被火绒判为 `HEUR:Ransom/LockFile.g` 并删除；压缩后不再触发（wasm 也小了 233 KB，zip 从 1.59 MB 变成 1.95 MB 的那部分涨幅也被抵消了一截）。

### 四条跳过的规则（决定误报率）

`spell` 规则只检查"看起来像普通英文小写词"的 token：

1. 含数字、下划线、点号、斜杠的整段（`build.yml`、`uint32`、`config_value`）——不是词；
2. 驼峰/帕斯卡（`ArcMD`、`MyGo`）——产品名；
3. 全大写（`CLI`、`CSV`、`PNG`）——缩写；
4. **首字母大写**——专有名词。实测这一条最值钱：某 119 KB 文档里 79 条命中，66 条是产品名（`Lucide`、`Cra`、`Esc`）。

再加两条：术语表（`[terms]`）与修正表（`[fix]`）里的词不再重复报；连字符复合词（`Feishu-inspired`）整体跳过。

### 实测

| 文档 | 命中 |
| --- | --- |
| `ArcMD/README.en.md` | 0 |
| `ArcMD-Plugin/README_en.md` | 0 |
| `ArcMD/AGENTS.md`（119 KB，中英混排技术文档） | 3（`lang` / `rect` / `rgb`） |
| 20 个常见错拼（`teh` `recieve` `seperate` …） | 全部认出 |

调参的代价说清楚：首字母大写不查，所以句首的错拼抓不到——但同一个词在别处小写出现时仍会被抓，而专有名词的噪音是每篇几十条级别。这个取舍是有意的。

要补词就写进空间词表的 `[allow]`，不需要重装插件。
