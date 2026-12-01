//go:build wasip1

package sdk

import (
	"errors"
	"runtime"
	"unsafe"
)

// The host module "arcmd" exports exactly two functions, both taking pointers
// into the guest's linear memory (which is where Go's heap lives):
//
//	call(reqPtr, reqLen) -> replyLen
//	read_result(dstPtr, dstLen) -> copiedLen
//
// See internal/plugin/wasm.go in ArcMD for the host side.
//
//go:wasmimport arcmd call
func hostCall(reqPtr unsafe.Pointer, reqLen uint32) uint32

//go:wasmimport arcmd read_result
func hostReadResult(dstPtr unsafe.Pointer, dstLen uint32) uint32

var (
	errEmptyFrame = errors.New("arcmd: empty call frame")
	errNoReply    = errors.New("arcmd: host accepted the call but returned no reply")
	errShortRead  = errors.New("arcmd: host reply could not be read back")
)

func platformCall(frame []byte) ([]byte, error) {
	if len(frame) == 0 {
		return nil, errEmptyFrame
	}
	n := hostCall(unsafe.Pointer(&frame[0]), uint32(len(frame)))
	runtime.KeepAlive(frame)
	if n == 0 {
		return nil, errNoReply
	}
	out := make([]byte, n)
	got := hostReadResult(unsafe.Pointer(&out[0]), n)
	runtime.KeepAlive(out)
	if got == 0 || got > n {
		return nil, errShortRead
	}
	return out[:got], nil
}
