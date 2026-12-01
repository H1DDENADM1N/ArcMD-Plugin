package sdk

// Typed wrappers over the host operations. Each returns the host's *Error on
// failure, so a caller can branch on CodeDirty or CodeConflict instead of
// matching strings.

// Config returns the plugin's settings, with the manifest's defaults filled in
// by ArcMD.
func Config() (map[string]any, error) {
	reply, err := callOK(HostRequest{Op: "config.get"}, nil)
	if err != nil {
		return nil, err
	}
	return reply.Config, nil
}

// StateGet reads a value the plugin stored earlier; nil means never set.
func StateGet(key string) ([]byte, error) {
	reply, body, err := Call(HostRequest{Op: "state.get", Key: key}, nil)
	if err != nil {
		return nil, err
	}
	_ = reply
	return body, nil
}

// StateSet writes a value, at most 16 MiB.
func StateSet(key string, value []byte) error {
	_, err := callOK(HostRequest{Op: "state.set", Key: key}, value)
	return err
}

// StateDelete removes a value.
func StateDelete(key string) error {
	_, err := callOK(HostRequest{Op: "state.delete", Key: key}, nil)
	return err
}

// Spaces lists the spaces the user granted to this plugin.
func Spaces() ([]SpaceInfo, error) {
	reply, err := callOK(HostRequest{Op: "spaces.list"}, nil)
	if err != nil {
		return nil, err
	}
	return reply.Spaces, nil
}

// SpaceFiles lists a space's files.
func SpaceFiles(spaceID string) ([]SpaceFileEntry, error) {
	reply, err := callOK(HostRequest{Op: "space.list_files", SpaceID: spaceID}, nil)
	if err != nil {
		return nil, err
	}
	return reply.Files, nil
}

// SpaceRead reads a file of a space, with the metadata needed for an
// optimistic-concurrency write.
func SpaceRead(spaceID, path string) ([]byte, SpaceFileMeta, error) {
	reply, body, err := Call(HostRequest{Op: "space.read_file", SpaceID: spaceID, Path: path}, nil)
	if err != nil {
		return nil, SpaceFileMeta{}, err
	}
	meta := SpaceFileMeta{Path: path}
	if reply.File != nil {
		meta = *reply.File
	}
	return body, meta, nil
}

// SpaceWrite replaces a file of a space. expectedSHA256 is the sha256 of the
// content the plugin read; the host refuses the write with CodeConflict when
// the file changed meanwhile, and with CodeDirty when the open document has
// unsaved edits.
func SpaceWrite(spaceID, path string, data []byte, expectedSHA256 string, modTimeUnixNano int64) (SpaceFileMeta, error) {
	req := HostRequest{
		Op:              "space.write_file",
		SpaceID:         spaceID,
		Path:            path,
		ExpectedSHA256:  expectedSHA256,
		ModTimeUnixNano: modTimeUnixNano,
	}
	reply, err := callOK(req, data)
	if err != nil {
		return SpaceFileMeta{}, err
	}
	if reply.File == nil {
		return SpaceFileMeta{Path: path}, nil
	}
	return *reply.File, nil
}
