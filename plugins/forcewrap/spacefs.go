package main

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"time"

	"arcmdplugin/sdk"
)

// spaceDoc is an fs.FS exposing exactly one list document through
// space.read_file. The host refuses to list .arcmd or read non-document
// paths, so the plugin asks for the one path it knows instead of walking a
// tree. This mirrors spellcheck's spaceDoc.
type spaceDoc struct {
	spaceID string
	path    string
}

func (s spaceDoc) Open(name string) (fs.File, error) {
	if name != s.path {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}
	data, _, err := sdk.SpaceRead(s.spaceID, name)
	if err != nil {
		if sdk.Is(err, sdk.CodeNotFound) {
			return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
		}
		if sdk.Is(err, sdk.CodePermissionDenied) {
			return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrPermission}
		}
		return nil, &fs.PathError{Op: "open", Path: name, Err: err}
	}
	return &memFile{name: name, r: bytes.NewReader(data), size: int64(len(data))}, nil
}

// memFile is the minimal fs.File over a byte slice.
type memFile struct {
	name string
	r    *bytes.Reader
	size int64
}

func (f *memFile) Read(p []byte) (int, error) {
	n, err := f.r.Read(p)
	if errors.Is(err, io.EOF) && n > 0 {
		return n, nil
	}
	return n, err
}

func (f *memFile) Close() error { return nil }

func (f *memFile) Stat() (fs.FileInfo, error) { return fileInfo{f}, nil }

type fileInfo struct{ f *memFile }

func (i fileInfo) Name() string       { return i.f.name }
func (i fileInfo) Size() int64        { return i.f.size }
func (i fileInfo) Mode() fs.FileMode  { return 0o444 }
func (i fileInfo) ModTime() time.Time { return time.Time{} }
func (i fileInfo) IsDir() bool        { return false }
func (i fileInfo) Sys() any           { return nil }
