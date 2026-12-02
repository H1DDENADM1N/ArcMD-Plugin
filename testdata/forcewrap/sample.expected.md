---
title: 强制换行样例
tags: [wrap, demo]
---

# 强制换行样例

这是一段需要被断行的中文正文它刻意写得足够长以便超过默认的每行八十列上限从而  
触发强制换行并且每个断点都必须落在词边界上不能把任何一个词从中间拆开。

An English paragraph that is deliberately written long enough to exceed the   
configured column limit so that the wrapper has to break it at word boundaries   
without ever cutting a word in half.

这是一段包含行内代码 `code span with spaces` 和链接   
[链接文字与很长的说明](https://example.com/a/very/long/path/that-stays-whole)   
的正文，保护区域要整体保留不能被拆开也不能被当作断行点。

短行不动。

> 引用块内的长文本即使超过上限也不应被改写，因为它属于结构行，应当整体保留原文不做任何断行处理。

- 列表项里的长文本同样属于结构行不应被改写保持原样即可不需要在这里讨论它是否需要断行。

| 列一 | 列二 |
| --- | --- |
| 表格单元格里的内容很长很长很长很长也不该被断行处理 | 另一列 |

```go
// 这是一行代码，即使它非常非常非常非常非常非常长也不应该被强制换行
func demo() {}
```

$$
这是数学块里的内容，很长很长很长很长，也不应该被强制换行处理。
$$

最后一行的超长标记   
https://example.com/this/is/an/extremely/long/url/that/must/not/be/broken/across/lines   
需要整块保留并计入超长词统计。
