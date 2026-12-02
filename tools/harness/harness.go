// Package harness runs a plugin's .wasm the way ArcMD does: it instantiates
// the module with WASI, answers the two "arcmd" imports, feeds one JSON
// Request on stdin and reads one JSON Response from stdout.
//
// It exists so plugins can be tested end to end — the real wasm, the real
// frame encoding, the real permission checks — without launching the app.
package harness

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
	wsys "github.com/tetratelabs/wazero/sys"
)

// Manifest is the part of arcmd-plugin.json the harness needs.
type Manifest struct {
	ID          string   `json:"id"`
	Permissions []string `json:"permissions"`
	Contributes struct {
		Settings []struct {
			ID      string `json:"id"`
			Default any    `json:"default"`
		} `json:"settings"`
	} `json:"contributes"`
}

// Space is an in-memory stand-in for a space's files.
type Space struct {
	Files map[string]string
	// Dirty marks files whose open document has unsaved edits; the host
	// refuses to write those.
	Dirty map[string]bool
	// ModTime is per file, in UnixNano; 0 means unset.
	ModTime map[string]int64
}

// NewSpace makes an empty space.
func NewSpace() *Space {
	return &Space{Files: map[string]string{}, Dirty: map[string]bool{}, ModTime: map[string]int64{}}
}

// Host is the state the harness answers calls with.
type Host struct {
	Config map[string]any
	Space  *Space
	// SpaceID is the id of Space; defaults to "main".
	SpaceID string
	// State backs state.get/set.
	State map[string][]byte
	// Secrets backs secrets.get, keyed by the setting id the plugin asks for.
	Secrets map[string]string
}

// Write records a successful space.write_file.
type Write struct {
	SpaceID string
	Path    string
	Data    string
}

// Result is what one invocation produced.
type Result struct {
	// Raw is the response JSON the plugin wrote to stdout.
	Raw string
	// Response is Raw decoded; empty when the plugin wrote nothing.
	Response map[string]any
	// Writes lists the files the plugin wrote, in order.
	Writes []Write
	// Calls lists the host operations the plugin made, in order.
	Calls []string
}

// Markdown returns the response's markdown field.
func (r *Result) Markdown() string { s, _ := r.Response["markdown"].(string); return s }

// Toast returns the response's toast field.
func (r *Result) Toast() string { s, _ := r.Response["toast"].(string); return s }

// Status returns the response's status field.
func (r *Result) Status() string { s, _ := r.Response["status"].(string); return s }

// Build compiles a plugin directory for wasip1 and returns the wasm bytes.
// It uses $ARCMD_GO when set, else "go" from PATH.
func Build(dir string) ([]byte, error) {
	goBin := os.Getenv("ARCMD_GO")
	if goBin == "" {
		var err error
		if goBin, err = exec.LookPath("go"); err != nil {
			return nil, errors.New("harness: no Go toolchain found (set ARCMD_GO or put go on PATH)")
		}
	}
	tmp, err := os.MkdirTemp("", "arcmd-plugin-build-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	out := filepath.Join(tmp, "plugin.wasm")

	cmd := exec.Command(goBin, "build", "-trimpath", "-ldflags=-s -w", "-o", out, ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm", "CGO_ENABLED=0", "GOFLAGS=-mod=mod")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("harness: build %s: %v\n%s", dir, err, stderr.String())
	}
	return os.ReadFile(out)
}

var (
	buildMu    sync.Mutex
	buildCache = map[string][]byte{}
)

// BuildCached is Build, memoised per directory for the life of the test binary.
func BuildCached(dir string) ([]byte, error) {
	buildMu.Lock()
	defer buildMu.Unlock()
	if b, ok := buildCache[dir]; ok {
		return b, nil
	}
	b, err := Build(dir)
	if err != nil {
		return nil, err
	}
	buildCache[dir] = b
	return b, nil
}

// Run invokes the plugin once. request is marshalled as the JSON Request.
func Run(wasm []byte, manifest Manifest, h *Host, request any) (*Result, error) {
	if h.Space == nil {
		h.Space = NewSpace()
	}
	if h.SpaceID == "" {
		h.SpaceID = "main"
	}
	if h.State == nil {
		h.State = map[string][]byte{}
	}
	reqJSON, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}

	ctx := context.Background()
	rt := wazero.NewRuntimeWithConfig(ctx, wazero.NewRuntimeConfig().
		WithMemoryLimitPages(4096).
		WithCloseOnContextDone(true))
	defer rt.Close(ctx)

	if _, err := wasi_snapshot_preview1.Instantiate(ctx, rt); err != nil {
		return nil, err
	}

	inv := &invocation{manifest: manifest, host: h}
	_, err = rt.NewHostModuleBuilder("arcmd").
		NewFunctionBuilder().
		WithFunc(func(_ context.Context, m api.Module, ptr, n uint32) uint32 { return inv.call(m, ptr, n) }).
		Export("call").
		NewFunctionBuilder().
		WithFunc(func(_ context.Context, m api.Module, ptr, n uint32) uint32 { return inv.readResult(m, ptr, n) }).
		Export("read_result").
		Instantiate(ctx)
	if err != nil {
		return nil, fmt.Errorf("harness: host module: %w", err)
	}

	compiled, err := rt.CompileModule(ctx, wasm)
	if err != nil {
		return nil, fmt.Errorf("harness: compile: %w", err)
	}
	defer compiled.Close(ctx)

	var stdout, stderr bytes.Buffer
	cfg := wazero.NewModuleConfig().
		WithName("").
		WithStdin(bytes.NewReader(reqJSON)).
		WithStdout(&stdout).
		WithStderr(&stderr).
		WithSysWalltime().
		WithSysNanotime()

	_, runErr := rt.InstantiateModule(ctx, compiled, cfg)
	if runErr != nil {
		var exit *wsys.ExitError
		if !errors.As(runErr, &exit) || exit.ExitCode() != 0 {
			return nil, fmt.Errorf("harness: run: %v (stderr: %s)", runErr, strings.TrimSpace(stderr.String()))
		}
	}

	res := &Result{Raw: strings.TrimSpace(stdout.String()), Writes: inv.writes, Calls: inv.calls}
	if res.Raw != "" {
		if err := json.Unmarshal([]byte(res.Raw), &res.Response); err != nil {
			return res, fmt.Errorf("harness: plugin wrote invalid JSON: %v (%q)", err, res.Raw)
		}
	}
	return res, nil
}

type invocation struct {
	manifest Manifest
	host     *Host
	pending  []byte
	writes   []Write
	calls    []string
}

func (i *invocation) hasPerm(p string) bool {
	for _, got := range i.manifest.Permissions {
		if got == p {
			return true
		}
	}
	return false
}

func (i *invocation) call(m api.Module, ptr, n uint32) uint32 {
	if m == nil || m.Memory() == nil || n == 0 || n > 64<<20 {
		return 0
	}
	raw, ok := m.Memory().Read(ptr, n)
	if !ok {
		return 0
	}
	var req hostRequest
	body, err := decodeFrame(raw, &req)
	if err != nil {
		i.pending = nil
		return 0
	}
	i.calls = append(i.calls, req.Op)
	reply, replyBody := i.dispatch(req, body)
	frame, err := encodeFrame(reply, replyBody)
	if err != nil {
		return 0
	}
	i.pending = frame
	return uint32(len(frame))
}

func (i *invocation) readResult(m api.Module, ptr, n uint32) uint32 {
	data := i.pending
	i.pending = nil
	if len(data) == 0 || n < uint32(len(data)) {
		return 0
	}
	if !m.Memory().Write(ptr, data) {
		return 0
	}
	return uint32(len(data))
}

type hostRequest struct {
	Op              string            `json:"op"`
	Key             string            `json:"key,omitempty"`
	SpaceID         string            `json:"spaceId,omitempty"`
	Path            string            `json:"path,omitempty"`
	ExpectedSHA256  string            `json:"expectedSha256,omitempty"`
	ModTimeUnixNano int64             `json:"modTimeUnixNano,omitempty"`
	Method          string            `json:"method,omitempty"`
	URL             string            `json:"url,omitempty"`
	Headers         map[string]string `json:"headers,omitempty"`
}

type hostReply struct {
	OK      bool              `json:"ok"`
	Error   string            `json:"error,omitempty"`
	Code    string            `json:"code,omitempty"`
	Value   string            `json:"value,omitempty"`
	Config  map[string]any    `json:"config,omitempty"`
	Spaces  []spaceInfo       `json:"spaces,omitempty"`
	Files   []spaceFile       `json:"files,omitempty"`
	File    *spaceFile        `json:"file,omitempty"`
	Deleted bool              `json:"deleted,omitempty"`
	Status  int               `json:"status,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
}

type spaceInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type spaceFile struct {
	Path            string `json:"path"`
	Size            int64  `json:"size"`
	ModTimeUnixNano int64  `json:"modTimeUnixNano"`
	SHA256          string `json:"sha256,omitempty"`
	Dirty           bool   `json:"dirty,omitempty"`
}

func fail(code, msg string) (hostReply, []byte) {
	return hostReply{OK: false, Code: code, Error: msg}, nil
}

func (i *invocation) dispatch(req hostRequest, body []byte) (hostReply, []byte) {
	switch req.Op {
	case "config.get":
		return hostReply{OK: true, Config: i.config()}, nil

	case "secrets.get":
		if !i.hasPerm("secrets") {
			return fail("permission_denied", `missing "secrets" permission`)
		}
		return hostReply{OK: true, Value: i.host.Secrets[req.Key]}, nil

	case "state.get":
		if v, ok := i.host.State[req.Key]; ok {
			return hostReply{OK: true}, v
		}
		return hostReply{OK: true}, nil

	case "state.set":
		i.host.State[req.Key] = append([]byte(nil), body...)
		return hostReply{OK: true}, nil

	case "state.delete":
		delete(i.host.State, req.Key)
		return hostReply{OK: true, Deleted: true}, nil

	case "spaces.list":
		if !i.hasPerm("space:read") {
			return fail("permission_denied", `missing "space:read" permission`)
		}
		return hostReply{OK: true, Spaces: []spaceInfo{{ID: i.host.SpaceID, Name: "Test"}}}, nil

	case "space.list_files":
		if !i.hasPerm("space:read") {
			return fail("permission_denied", `missing "space:read" permission`)
		}
		if req.SpaceID != i.host.SpaceID {
			return fail("not_found", "unknown space")
		}
		paths := make([]string, 0, len(i.host.Space.Files))
		for p := range i.host.Space.Files {
			paths = append(paths, p)
		}
		sort.Strings(paths)
		files := make([]spaceFile, 0, len(paths))
		for _, p := range paths {
			files = append(files, i.meta(p))
		}
		return hostReply{OK: true, Files: files}, nil

	case "space.read_file":
		if !i.hasPerm("space:read") {
			return fail("permission_denied", `missing "space:read" permission`)
		}
		content, ok := i.host.Space.Files[req.Path]
		if !ok {
			return fail("not_found", "no such file: "+req.Path)
		}
		m := i.meta(req.Path)
		return hostReply{OK: true, File: &m}, []byte(content)

	case "space.write_file":
		if !i.hasPerm("space:write") {
			return fail("permission_denied", `missing "space:write" permission`)
		}
		if i.host.Space.Dirty[req.Path] {
			return fail("dirty", "the open document has unsaved changes")
		}
		cur, ok := i.host.Space.Files[req.Path]
		if !ok {
			return fail("not_found", "no such file: "+req.Path)
		}
		if req.ExpectedSHA256 != "" && req.ExpectedSHA256 != sha256Hex(cur) {
			return fail("conflict", "file changed since it was read")
		}
		i.host.Space.Files[req.Path] = string(body)
		i.host.Space.ModTime[req.Path]++
		i.writes = append(i.writes, Write{SpaceID: req.SpaceID, Path: req.Path, Data: string(body)})
		m := i.meta(req.Path)
		return hostReply{OK: true, File: &m}, nil
	}
	return fail("invalid_argument", "unknown host operation: "+req.Op)
}

// config is the manifest's setting defaults, as ArcMD's ConfigStore returns.
func (i *invocation) config() map[string]any {
	out := map[string]any{}
	for k, v := range i.host.Config {
		out[k] = v
	}
	for _, s := range i.manifest.Contributes.Settings {
		if _, ok := out[s.ID]; !ok && s.Default != nil {
			out[s.ID] = s.Default
		}
	}
	return out
}

func (i *invocation) meta(path string) spaceFile {
	content := i.host.Space.Files[path]
	return spaceFile{
		Path:            path,
		Size:            int64(len(content)),
		ModTimeUnixNano: i.host.Space.ModTime[path],
		SHA256:          sha256Hex(content),
		Dirty:           i.host.Space.Dirty[path],
	}
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func encodeFrame(header any, body []byte) ([]byte, error) {
	hdr, err := json.Marshal(header)
	if err != nil {
		return nil, err
	}
	out := make([]byte, 4+len(hdr)+len(body))
	binary.BigEndian.PutUint32(out[:4], uint32(len(hdr)))
	copy(out[4:], hdr)
	copy(out[4+len(hdr):], body)
	return out, nil
}

func decodeFrame(frame []byte, headerOut any) ([]byte, error) {
	if len(frame) < 4 {
		return nil, errors.New("truncated frame")
	}
	n := int(binary.BigEndian.Uint32(frame[:4]))
	if 4+n > len(frame) {
		return nil, errors.New("bad frame header length")
	}
	if err := json.Unmarshal(frame[4:4+n], headerOut); err != nil {
		return nil, err
	}
	return frame[4+n:], nil
}
