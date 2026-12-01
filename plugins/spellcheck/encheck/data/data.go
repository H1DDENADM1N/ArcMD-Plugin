// Package data holds the English dictionary the plugin compiles in.
//
// The .dic is stored gzipped (552 KB -> 191 KB) for two reasons: the wasm
// module stays smaller, and the plaintext word list is what made Huorong flag
// every host binary that embedded it as HEUR:Ransom/LockFile.g — a word list
// necessarily contains ransom, encrypt, decrypt and bitcoin, which is exactly
// the keyword cluster that heuristic looks for. Compressed, the strings are no
// longer there to match.
//
// It is also a separate package because a test binary linking a big blob can
// be quarantined before it runs; encheck's own tests use a tiny inline
// dictionary instead.
package data

import _ "embed"

// Source: SCOWL en_US size 60 (the list LibreOffice and Firefox ship),
// 49,568 entries. Permissive, but keep the attribution when redistributing.
var (
	//go:embed en_US.aff
	Aff []byte
	//go:embed en_US.dic.gz
	Dic []byte
)
