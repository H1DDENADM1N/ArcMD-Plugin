package dict

import (
	"os"
	"reflect"
	"testing"
)

// The template shipped in templates/ is what a user copies into a space. It is
// generated with `go run ./tools/dictcheck -emit`, so this test only guards
// that it has not drifted from the embedded list.
func TestShippedTemplateMatchesDefaults(t *testing.T) {
	const path = "../../../templates/拼写检查词表.md"

	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("template is missing: %v", err)
	}
	defer func() { _ = f.Close() }()

	got, err := Parse(DefaultDoc, f)
	if err != nil {
		t.Fatalf("template does not parse: %v", err)
	}
	want, err := Default()
	if err != nil {
		t.Fatalf("defaults do not parse: %v", err)
	}

	if !reflect.DeepEqual(got.Terms, want.Terms) {
		t.Fatalf("terms drifted\n got: %v\nwant: %v", got.Terms, want.Terms)
	}
	if !reflect.DeepEqual(got.Glossary, want.Glossary) {
		t.Fatalf("fixes drifted\n got: %v\nwant: %v", got.Glossary, want.Glossary)
	}
	if !reflect.DeepEqual(got.Allow, want.Allow) {
		t.Fatalf("allow drifted\n got: %v\nwant: %v", got.Allow, want.Allow)
	}
	if !reflect.DeepEqual(got.Deny, want.Deny) {
		t.Fatalf("deny drifted\n got: %v\nwant: %v", got.Deny, want.Deny)
	}
}
