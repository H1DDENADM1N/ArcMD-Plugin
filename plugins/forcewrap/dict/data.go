package dict

import _ "embed"

// dict.bin is generated from jieba's dict.txt (MIT License,
// https://github.com/fxsjy/jieba) by:
//
//	go run ./tools/jiebadict -in <jieba>/dict.txt -out plugins/forcewrap/dict/dict.bin
//
// It is embedded uncompressed: measurements under wazero showed gzip adds
// about 0.84 s to every invocation while a plain embed loads in ~20 ms.
//
//go:embed dict.bin
var embedded []byte

// Embedded returns the dictionary bytes compiled into the plugin binary.
func Embedded() []byte { return embedded }

// LoadEmbedded decodes the dictionary compiled into the plugin binary.
func LoadEmbedded() (*Dict, error) { return Load(embedded) }
