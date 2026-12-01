// Command dictcheck validates a spellcheck word list the way the plugin will
// parse it, so a typo shows up here instead of silently in the report.
//
//	go run ./tools/dictcheck -doc "C:/notes/拼写检查词表.md"
//	go run ./tools/dictcheck -dir C:/notes
//	go run ./tools/dictcheck -defaults
//	go run ./tools/dictcheck -emit -out "C:/notes/拼写检查词表.md"
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"arcmdplugin/plugins/spellcheck/dict"
)

func main() {
	doc := flag.String("doc", "", "词表文档路径（.md，含 ```spellcheck 块）")
	dir := flag.String("dir", "", "空间根目录，读其中的 拼写检查词表.md")
	defaults := flag.Bool("defaults", false, "检查编译进插件的默认词表")
	emit := flag.Bool("emit", false, "把内嵌默认词表输出成一份可直接放进空间的起始文档")
	out := flag.String("out", "", "配合 -emit：写到这个路径，而不是打印到 stdout")
	sample := flag.Int("sample", 6, "每部分打印几条")
	flag.Parse()

	if *emit {
		doc := starterDoc()
		if *out == "" {
			fmt.Print(doc)
			return
		}
		if err := os.WriteFile(*out, []byte(doc), 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "dictcheck: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("已写出 %s（%d 字节）\n", *out, len(doc))
		return
	}

	status := 0
	if *defaults {
		set, err := dict.Default()
		report("defaults（内嵌词表）", set, err)
		printSample(set, *sample)
		if err != nil {
			status = 1
		}
	}

	switch {
	case *doc != "":
		set, err := parseFile(*doc)
		report(*doc, set, err)
		printSample(set, *sample)
		if err != nil {
			status = 1
		}
	case *dir != "":
		path := filepath.Join(*dir, dict.DefaultDoc)
		set, err := parseFile(path)
		report(path, set, err)
		printSample(set, *sample)
		if err != nil {
			status = 1
		}
	case !*defaults:
		fmt.Fprintln(os.Stderr, "dictcheck: 需要 -doc、-dir 或 -defaults 之一")
		os.Exit(2)
	}

	if status == 0 {
		fmt.Println("\n通过。")
	}
	os.Exit(status)
}

// starterDoc wraps the embedded list in a document a user can drop into a
// space as-is. The parser only reads the fenced block; the rest is for humans,
// which is why the file can live next to notes without interfering.
func starterDoc() string {
	var b strings.Builder
	b.WriteString("# 拼写检查词表\n\n")
	b.WriteString("spellcheck 插件只读这个文件里的 ```spellcheck 代码块；没有这个文件时用内嵌默认词表。\n")
	b.WriteString("这段正文插件不看，可以随便写自己的笔记。\n\n")
	b.WriteString("四个段：`[terms]` 规范写法 / `[allow]` 永不报 / `[deny]` 永远看一眼 / `[fix]` 错词 → 正确写法。\n\n")
	b.WriteString("```spellcheck\n")
	b.WriteString(strings.TrimRight(dict.DefaultText(), "\n"))
	b.WriteString("\n```\n")
	return b.String()
}

func parseFile(path string) (*dict.Set, error) {
	f, err := os.Open(path)
	if err != nil {
		return dict.NewSet(), err
	}
	defer func() { _ = f.Close() }()
	return dict.Parse(path, f)
}

func report(label string, set *dict.Set, err error) {
	fmt.Printf("\n== %s\n", label)
	if set != nil {
		terms, glossary, allow, deny := set.Counts()
		fmt.Printf("   术语 %d · 修正 %d · allow %d · deny %d\n", terms, glossary, allow, deny)
		if ws := set.Warnings; len(ws) > 0 {
			sorted := append([]string(nil), ws...)
			sort.Strings(sorted)
			for _, w := range sorted {
				fmt.Printf("   警告 %s\n", w)
			}
		}
	}
	if err != nil {
		for _, line := range strings.Split(err.Error(), "\n") {
			fmt.Printf("   错误 %s\n", line)
		}
		return
	}
	fmt.Println("   没有错误")
}

func printSample(set *dict.Set, n int) {
	if set == nil || n <= 0 {
		return
	}
	printPairs("术语示例", set.Terms, n)
	printPairs("修正示例", set.Glossary, n)
}

func printPairs(title string, m map[string]string, n int) {
	if len(m) == 0 {
		return
	}
	pairs := make([]string, 0, len(m))
	for k, v := range m {
		pairs = append(pairs, k+" → "+v)
	}
	sort.Strings(pairs)
	fmt.Printf("\n   %s（%d 条）：\n", title, len(pairs))
	for i, s := range pairs {
		if i == n {
			fmt.Println("   …")
			break
		}
		fmt.Printf("   %s\n", s)
	}
}
