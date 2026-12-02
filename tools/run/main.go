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
	"strconv"
	"strings"

	"arcmdplugin/tools/harness"
)

func main() {
	pluginDir := flag.String("plugin", "", "plugin directory, as plugins/markdownlint")
	command := flag.String("command", "", "command to invoke")
	docPath := flag.String("doc", "", "file to pass as the open document")
	spaceDir := flag.String("space", "", "directory to load into the space")
	argsJSON := flag.String("args", "", "arguments as JSON, as {\"dryRun\":true}")
	configJSON := flag.String("config", "", "plugin settings as JSON, as {\"watermark\":\"版权所有\"}")
	secretsJSON := flag.String("secrets", "", "secrets as JSON, as {\"password\":\"p@ssw0rd\"}")
	sel := flag.String("sel", "", "selection as start:end in UTF-16 units, as in ArcMD")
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
	if *configJSON != "" {
		check(json.Unmarshal([]byte(*configJSON), &host.Config))
	}
	if *secretsJSON != "" {
		check(json.Unmarshal([]byte(*secretsJSON), &host.Secrets))
	}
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
		selStart, selEnd := 0, 0
		if *sel != "" {
			parts := strings.SplitN(*sel, ":", 2)
			if len(parts) != 2 {
				check(fmt.Errorf("-sel wants start:end, got %q", *sel))
			}
			selStart, _ = strconv.Atoi(parts[0])
			selEnd, _ = strconv.Atoi(parts[1])
		}
		req["document"] = map[string]any{
			"path":      rel,
			"text":      string(text),
			"selection": map[string]any{"start": selStart, "end": selEnd},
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
