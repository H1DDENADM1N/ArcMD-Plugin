// Command run executes a plugin the way ArcMD would, from the terminal: it
// builds the plugin for wasip1, feeds it one Request and prints the Response.
//
//	go run ./tools/run -plugin plugins/markdownlint -command lint -doc README.md
//	go run ./tools/run -plugin plugins/md-padding -command preview -doc README.md
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"arcmdplugin/tools/harness"
)

func main() {
	pluginDir := flag.String("plugin", "", "plugin directory, as plugins/markdownlint")
	command := flag.String("command", "", "command to invoke")
	docPath := flag.String("doc", "", "file to pass as the open document")
	spaceDir := flag.String("space", "", "directory to load into the space")
	argsJSON := flag.String("args", "", "arguments as JSON, as {\"dryRun\":true}")
	raw := flag.Bool("raw", false, "print the raw response JSON only")
	flag.Parse()

	if *pluginDir == "" {
		fmt.Fprintln(os.Stderr, "run: -plugin is required")
		os.Exit(2)
	}

	manBytes, err := os.ReadFile(filepath.Join(*pluginDir, "arcmd-plugin.json"))
	check(err)
	var man harness.Manifest
	check(json.Unmarshal(manBytes, &man))

	wasm, err := harness.Build(*pluginDir)
	check(err)

	host := &harness.Host{Space: harness.NewSpace(), SpaceID: "main"}
	if *spaceDir != "" {
		check(loadSpace(host, *spaceDir))
	}

	req := map[string]any{"command": *command}
	if *docPath != "" {
		text, err := os.ReadFile(*docPath)
		check(err)
		rel := filepath.ToSlash(*docPath)
		if *spaceDir != "" {
			if r, err := filepath.Rel(*spaceDir, *docPath); err == nil {
				rel = filepath.ToSlash(r)
			}
		}
		host.Space.Files[rel] = string(text)
		req["document"] = map[string]any{
			"path":      rel,
			"text":      string(text),
			"selection": map[string]any{"start": 0, "end": 0},
		}
		req["activeSpace"] = "main"
	}
	if *argsJSON != "" {
		var args map[string]any
		check(json.Unmarshal([]byte(*argsJSON), &args))
		req["args"] = args
	}

	res, err := harness.Run(wasm, man, host, req)
	check(err)

	if *raw {
		fmt.Println(res.Raw)
		return
	}
	pretty, _ := json.MarshalIndent(res.Response, "", "  ")
	fmt.Println(string(pretty))
	fmt.Printf("\n--- host calls: %s\n", strings.Join(res.Calls, ", "))
	for _, w := range res.Writes {
		fmt.Printf("--- wrote %s (%d bytes)\n", w.Path, len(w.Data))
	}
}

func loadSpace(h *harness.Host, dir string) error {
	return filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		name := info.Name()
		if info.IsDir() {
			if name == ".git" || name == "node_modules" || name == ".workbuddy-ai" {
				return filepath.SkipDir
			}
			return nil
		}
		if info.Size() > 2<<20 {
			return nil
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		h.Space.Files[filepath.ToSlash(rel)] = string(b)
		return nil
	})
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "run:", err)
		os.Exit(1)
	}
}
