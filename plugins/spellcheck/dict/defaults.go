package dict

import (
	_ "embed"
	"strings"
)

// The list the plugin ships with. It is compiled into the wasm module, so
// installing the plugin already gives a usable vocabulary with no space access
// at all; the space's document is layered on top at run time.
//
//go:embed defaults/spellcheck.txt
var defaultList string

// Default parses the embedded list.
func Default() (*Set, error) {
	return Parse("defaults/spellcheck.txt", strings.NewReader(defaultList))
}

// DefaultText exposes the embedded list, for the validator and for seeding a
// starter document into a space.
func DefaultText() string { return defaultList }
