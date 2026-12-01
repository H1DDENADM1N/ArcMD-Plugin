package sdk

import (
	"encoding/binary"
	"encoding/json"
	"errors"
)

// MaxFrameBytes bounds a framed request or response exchanged across the
// WASM boundary; it mirrors plugin.MaxFrameBytes in ArcMD.
const MaxFrameBytes = 64<<20 + 1<<20

// EncodeFrame packs a JSON header and optional binary payload into a
// length-prefixed frame: 4 big-endian bytes of header length, the header,
// then the body.
func EncodeFrame(header any, body []byte) ([]byte, error) {
	hdr, err := json.Marshal(header)
	if err != nil {
		return nil, err
	}
	total := 4 + len(hdr) + len(body)
	if total > MaxFrameBytes {
		return nil, errors.New("arcmd: frame exceeds limit")
	}
	out := make([]byte, total)
	binary.BigEndian.PutUint32(out[:4], uint32(len(hdr)))
	copy(out[4:], hdr)
	copy(out[4+len(hdr):], body)
	return out, nil
}

// DecodeFrame unpacks a length-prefixed frame into headerOut and the body.
func DecodeFrame(frame []byte, headerOut any) ([]byte, error) {
	if len(frame) < 4 {
		return nil, errors.New("arcmd: truncated frame header")
	}
	hdrLen := int(binary.BigEndian.Uint32(frame[:4]))
	if hdrLen < 0 || 4+hdrLen > len(frame) {
		return nil, errors.New("arcmd: invalid frame header length")
	}
	if err := json.Unmarshal(frame[4:4+hdrLen], headerOut); err != nil {
		return nil, err
	}
	return frame[4+hdrLen:], nil
}
