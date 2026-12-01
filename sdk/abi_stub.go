//go:build !wasip1

package sdk

// platformCall is the non-wasm build: host calls are impossible, so every
// call fails. It exists so unit tests can import this package natively.
func platformCall(frame []byte) ([]byte, error) {
	return nil, errNoHost
}
