// Package sdk is the plugin-side half of ArcMD's WebAssembly plugin ABI.
//
// A plugin is a normal Go program built for GOOS=wasip1 GOARCH=wasm. ArcMD
// writes one JSON Request to its stdin, the program writes one JSON Response
// to its stdout, and the process ends. Anything the plugin needs from ArcMD
// beyond that request — settings, state, space files, the network — goes
// through the two imports the host module "arcmd" exports: call and
// read_result.
//
// The types here mirror internal/plugin of the ArcMD repository. They are a
// copy on purpose: importing that package would pull wazero and the whole app
// into the plugin, which cannot build for wasip1.
package sdk

// Request is what ArcMD tells a plugin when invoking it. Fields the plugin's
// permissions do not cover arrive empty.
type Request struct {
	Command     string         `json:"command,omitempty"`
	Panel       string         `json:"panel,omitempty"`
	Args        map[string]any `json:"args,omitempty"`
	ActiveSpace string         `json:"activeSpace,omitempty"`
	Document    *Document      `json:"document,omitempty"`
}

// Document is the open document as a plugin sees it.
type Document struct {
	Path string `json:"path"`
	Text string `json:"text"`
	// Selection is in bytes of Text; Start == End is the caret.
	Selection Range `json:"selection"`
}

// Range is a range of bytes of a text.
type Range struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

// Response is what a plugin asks ArcMD to do.
type Response struct {
	// Edits change the open document (document:write), as one undo step.
	// ArcMD currently ignores them; kept so a plugin compiles against the
	// documented contract and needs no change when the host lands it.
	Edits []Edit `json:"edits,omitempty"`
	// Markdown is shown in the panel invoked, or in a sheet for a command.
	Markdown string `json:"markdown,omitempty"`
	// Toast is a short message to show.
	Toast string `json:"toast,omitempty"`
	// Status is an optional short status line surfaced on the plugin card.
	Status string `json:"status,omitempty"`
	// Data carries an optional structured payload returned to command callers.
	Data map[string]any `json:"data,omitempty"`
}

// Edit replaces Range of the open document with Text.
type Edit struct {
	Range Range  `json:"range"`
	Text  string `json:"text"`
}

// SpaceInfo describes a space exposed to plugins with space:read.
type SpaceInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// SpaceFileEntry describes a syncable file in a space.
type SpaceFileEntry struct {
	Path            string `json:"path"`
	Size            int64  `json:"size"`
	ModTimeUnixNano int64  `json:"modTimeUnixNano"`
	Dirty           bool   `json:"dirty,omitempty"`
}

// SpaceFileMeta describes a space file read or written through the host.
type SpaceFileMeta struct {
	Path            string `json:"path"`
	Size            int64  `json:"size"`
	ModTimeUnixNano int64  `json:"modTimeUnixNano"`
	SHA256          string `json:"sha256,omitempty"`
	Dirty           bool   `json:"dirty,omitempty"`
}

// HostRequest is the JSON header of a guest-to-host ABI call.
type HostRequest struct {
	Op                string            `json:"op"`
	Key               string            `json:"key,omitempty"`
	SpaceID           string            `json:"spaceId,omitempty"`
	Path              string            `json:"path,omitempty"`
	ExpectedSHA256    string            `json:"expectedSha256,omitempty"`
	ModTimeUnixNano   int64             `json:"modTimeUnixNano,omitempty"`
	Method            string            `json:"method,omitempty"`
	URL               string            `json:"url,omitempty"`
	Headers           map[string]string `json:"headers,omitempty"`
	AllowInsecureHTTP bool              `json:"allowInsecureHttp,omitempty"`
}

// HostReply is the JSON header of a host-to-guest ABI response.
type HostReply struct {
	OK      bool              `json:"ok"`
	Error   string            `json:"error,omitempty"`
	Code    string            `json:"code,omitempty"`
	Status  int               `json:"status,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
	Value   string            `json:"value,omitempty"`
	Config  map[string]any    `json:"config,omitempty"`
	Spaces  []SpaceInfo       `json:"spaces,omitempty"`
	Files   []SpaceFileEntry  `json:"files,omitempty"`
	File    *SpaceFileMeta    `json:"file,omitempty"`
	Deleted bool              `json:"deleted,omitempty"`
}

// HostReply error codes returned to plugins.
const (
	CodePermissionDenied = "permission_denied"
	CodeNotFound         = "not_found"
	CodeConflict         = "conflict"
	CodeDirty            = "dirty"
	CodeInvalidArgument  = "invalid_argument"
	CodeNetworkError     = "network_error"
	CodeInternal         = "internal"
)

// Error is a failed host call, keeping the host's code so callers can tell a
// conflict from a missing file.
type Error struct {
	Op      string
	Code    string
	Message string
}

func (e *Error) Error() string {
	if e.Code == "" {
		return "arcmd: " + e.Op + ": " + e.Message
	}
	return "arcmd: " + e.Op + " (" + e.Code + "): " + e.Message
}

// Is reports whether err is a host error with one of the given codes.
func Is(err error, code string) bool {
	he, ok := err.(*Error)
	return ok && he.Code == code
}
