// Package config assembles the dictionary one run uses: the embedded jieba
// index, then the small word list a space keeps.
package config

import (
	"errors"
	"io/fs"

	"arcmdplugin/plugins/forcewrap/dict"
	"arcmdplugin/plugins/forcewrap/words"
)

// Load layers the space's list on top of the embedded dictionary.
//
// A nil fsys means "defaults only" — the user granted no space:read, or the
// document lives outside a space. A missing list document is fine too; most
// spaces never write one. A broken list is not fatal: the error comes back
// alongside a usable dictionary built from whatever did parse, so the plugin
// can still wrap and say what is wrong.
func Load(fsys fs.FS, name string) (*dict.Dict, []string, error) {
	base, err := dict.LoadEmbedded()
	if err != nil {
		return nil, nil, err
	}
	if fsys == nil {
		return base, nil, nil
	}
	if name == "" {
		name = words.DefaultDoc
	}

	set, listErr := words.Load(fsys, name)
	if listErr != nil {
		if errors.Is(listErr, fs.ErrNotExist) {
			listErr = nil
		} else {
			err = listErr
		}
	}
	if set != nil {
		base.AddWords(set.Words)
		return base, set.Warnings, err
	}
	return base, nil, err
}
