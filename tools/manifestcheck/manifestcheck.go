// Package manifestcheck validates an arcmd-plugin.json against the rules
// ArcMD's plugin.ParseManifest enforces, so a plugin can be checked in CI
// without importing ArcMD's internal packages (which Go forbids from outside
// the module).
//
// The rules here are a copy of internal/plugin/manifest.go. When that file
// changes, change this one too.
package manifestcheck

import (
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
)

// Manifest mirrors the fields ArcMD validates.
type Manifest struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Version     string   `json:"version"`
	Description string   `json:"description"`
	Engine      string   `json:"engine"`
	Runtime     string   `json:"runtime"`
	Main        string   `json:"main"`
	Permissions []string `json:"permissions"`
	Contributes struct {
		Commands []struct {
			ID    string `json:"id"`
			Title string `json:"title"`
			When  string `json:"when"`
		} `json:"commands"`
		Panels []struct {
			ID    string `json:"id"`
			Title string `json:"title"`
		} `json:"panels"`
		Settings []struct {
			ID      string `json:"id"`
			Title   string `json:"title"`
			Type    string `json:"type"`
			Options []struct {
				Value string `json:"value"`
				Label string `json:"label"`
			} `json:"options"`
		} `json:"settings"`
	} `json:"contributes"`
}

var (
	idPattern      = regexp.MustCompile(`^[a-z0-9]+(?:[.-][a-z0-9]+)*\.[a-z0-9-]+$`)
	versionPattern = regexp.MustCompile(`^\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?$`)
	localID        = regexp.MustCompile(`^[a-z0-9][a-z0-9-_.]*$`)
	settingID      = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-_.]*$`)
)

// KnownPermissions is ArcMD's permission set.
var KnownPermissions = []string{
	"document:read", "document:write",
	"space:read", "space:write",
	"network", "secrets", "ui:panel",
}

// Parse decodes a manifest.
func Parse(b []byte) (*Manifest, error) {
	var m Manifest
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

// Check returns every problem found, in ArcMD's order of checks.
func Check(m *Manifest) []string {
	var errs []string
	bad := func(format string, args ...any) { errs = append(errs, fmt.Sprintf(format, args...)) }

	if !idPattern.MatchString(m.ID) {
		bad("id %q is not reverse-DNS style", m.ID)
	}
	if strings.TrimSpace(m.Name) == "" {
		bad("name is missing")
	}
	if !versionPattern.MatchString(m.Version) {
		bad("version %q is not a semantic version", m.Version)
	}
	if m.Engine != "" && !versionPattern.MatchString(m.Engine) {
		bad("engine %q is not a semantic version", m.Engine)
	}
	switch m.Runtime {
	case "wasm":
		if path.Ext(m.Main) != ".wasm" {
			bad("main %q of a wasm plugin must be a .wasm file", m.Main)
		}
	case "process":
	default:
		bad("runtime %q is neither \"wasm\" nor \"process\"", m.Runtime)
	}
	if m.Main == "" || path.IsAbs(m.Main) || slices.Contains(strings.Split(m.Main, "/"), "..") {
		bad("main %q must be a path inside the plugin", m.Main)
	}
	for _, p := range m.Permissions {
		if !slices.Contains(KnownPermissions, p) {
			bad("unknown permission %q", p)
		}
	}

	seen := map[string]bool{}
	for _, c := range m.Contributes.Commands {
		if !localID.MatchString(c.ID) || seen["c:"+c.ID] {
			bad("command id %q is invalid or repeated", c.ID)
		}
		seen["c:"+c.ID] = true
		if strings.TrimSpace(c.Title) == "" {
			bad("command %q: title is missing", c.ID)
		}
		switch c.When {
		case "", "document", "selection":
		default:
			bad("command %q: when %q is not \"document\" or \"selection\"", c.ID, c.When)
		}
	}
	for _, p := range m.Contributes.Panels {
		if !localID.MatchString(p.ID) || seen["p:"+p.ID] {
			bad("panel id %q is invalid or repeated", p.ID)
		}
		seen["p:"+p.ID] = true
	}
	if len(m.Contributes.Panels) > 0 && !slices.Contains(m.Permissions, "ui:panel") {
		bad(`panels need the "ui:panel" permission`)
	}
	for _, s := range m.Contributes.Settings {
		if !settingID.MatchString(s.ID) || seen["s:"+s.ID] {
			bad("setting id %q is invalid or repeated", s.ID)
		}
		seen["s:"+s.ID] = true
		if strings.TrimSpace(s.Title) == "" {
			bad("setting %q: title is missing", s.ID)
		}
		switch s.Type {
		case "segmented", "select":
			if len(s.Options) == 0 {
				bad("setting %q: options are required for %s", s.ID, s.Type)
			}
			for _, o := range s.Options {
				if strings.TrimSpace(o.Value) == "" || strings.TrimSpace(o.Label) == "" {
					bad("setting %q: option value and label must be non-empty", s.ID)
				}
			}
		case "string", "bool", "spaces":
		case "secret":
			if !slices.Contains(m.Permissions, "secrets") {
				bad(`secret setting %q needs the "secrets" permission`, s.ID)
			}
		default:
			bad("setting %q: unsupported type %q", s.ID, s.Type)
		}
	}
	return errs
}
