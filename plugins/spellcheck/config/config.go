// Package config assembles the options one check runs with: the list compiled
// into the plugin, then the document the space keeps, then the user's settings.
package config

import (
	"errors"
	"io/fs"

	"arcmdplugin/plugins/spellcheck/checker"
	"arcmdplugin/plugins/spellcheck/dict"
)

// Load layers the lists and returns the options plus the warnings the lists
// produced.
//
// A nil fsys means "defaults only" — the state when the user granted no
// space:read, or the document lives outside a space. A missing document is
// fine too: most spaces never write one. A broken document is not fatal
// either; the error comes back alongside usable options built from whatever
// did parse, so the plugin can still check and say what is wrong.
func Load(opt checker.Options, fsys fs.FS, name string) (checker.Options, []string, error) {
	set, err := dict.Default()
	if set == nil {
		set = dict.NewSet()
	}
	if err != nil {
		return opt, nil, err
	}

	if fsys != nil {
		if name == "" {
			name = dict.DefaultDoc
		}
		space, spaceErr := dict.Load(fsys, name)
		if spaceErr != nil && !errors.Is(spaceErr, fs.ErrNotExist) {
			err = spaceErr
		}
		set.Merge(space)
	}

	if len(set.Terms) > 0 {
		if opt.Terms == nil {
			opt.Terms = make(map[string]string, len(set.Terms))
		}
		for k, v := range set.Terms {
			opt.Terms[k] = v
		}
	}
	if len(set.Glossary) > 0 {
		if opt.Glossary == nil {
			opt.Glossary = make(map[string]string, len(set.Glossary))
		}
		for k, v := range set.Glossary {
			opt.Glossary[k] = v
		}
	}
	opt.Allow = append(opt.Allow, set.Allow...)
	opt.Deny = append(opt.Deny, set.Deny...)
	return opt, set.Warnings, err
}
