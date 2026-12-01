package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"arcmdplugin/plugins/markdownlint/lint"
)

// referenceDiagnostic is one entry of testdata/reference/*.json, which is the
// output of the real markdownlint (0.42.2) on the same file.
type referenceDiagnostic struct {
	Line int    `json:"line"`
	Rule string `json:"rule"`
}

// TestParityWithMarkdownlint compares this plugin against the reference linter
// on the fixture. Only rules implemented here are compared, so adding a rule
// to the reference does not break the build — but changing the line a rule
// reports, or its count, does.
func TestParityWithMarkdownlint(t *testing.T) {
	cases := []string{"lint-sample.md", "clean-sample.md"}
	for _, name := range cases {
		t.Run(name, func(t *testing.T) {
			refBytes, err := os.ReadFile(filepath.Join("..", "..", "testdata", "reference", strings.TrimSuffix(name, ".md")+".json"))
			if err != nil {
				t.Skipf("no reference for %s: %v", name, err)
			}
			var ref []referenceDiagnostic
			if err := json.Unmarshal(refBytes, &ref); err != nil {
				t.Fatal(err)
			}
			src, err := os.ReadFile(filepath.Join("..", "..", "testdata", name))
			if err != nil {
				t.Fatal(err)
			}

			var want []string
			for _, r := range ref {
				if lint.Implemented(r.Rule) {
					want = append(want, fmt.Sprintf("%d:%s", r.Line, r.Rule))
				}
			}
			var got []string
			for _, d := range lint.Run(string(src), lint.Config{}) {
				got = append(got, fmt.Sprintf("%d:%s", d.Line, d.Rule))
			}
			sort.Strings(want)
			sort.Strings(got)
			if strings.Join(got, ",") != strings.Join(want, ",") {
				t.Fatalf("differs from markdownlint\n got: %v\nwant: %v", got, want)
			}
		})
	}
}
