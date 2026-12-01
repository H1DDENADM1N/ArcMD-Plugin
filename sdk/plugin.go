package sdk

import (
	"encoding/json"
	"errors"
	"io"
	"os"
)

// Handler answers one invocation. Returning an error shows its message as a
// toast; it does not fail the run.
type Handler func(req Request) (Response, error)

// Main is the whole entry point of a plugin: read the Request from stdin, call
// the handler, write the Response to stdout. A plugin's main is one line:
//
//	func main() { sdk.Main(handle) }
//
// Nothing else may be written to stdout — ArcMD parses it as the response.
func Main(h Handler) {
	var resp Response
	raw, err := io.ReadAll(io.LimitReader(os.Stdin, MaxFrameBytes))
	if err == nil && len(raw) == 0 {
		err = errors.New("插件没有收到请求")
	}
	var req Request
	if err == nil {
		err = json.Unmarshal(raw, &req)
	}
	if err != nil {
		resp = Response{Toast: "插件收到无效请求：" + err.Error(), Status: "失败"}
	} else if resp, err = h(req); err != nil {
		resp = Response{Toast: err.Error(), Status: "失败"}
	}
	out, mErr := json.Marshal(resp)
	if mErr != nil {
		_, _ = os.Stdout.WriteString(`{"toast":"插件无法序列化结果","status":"失败"}`)
		return
	}
	_, _ = os.Stdout.Write(out)
}

// OpenDocument returns the open document, or an error fit for a toast when the
// plugin was invoked with none — which happens when the command's manifest
// "when" does not say "document", or the user granted no document:read.
func (r Request) OpenDocument() (*Document, error) {
	if r.Document == nil {
		return nil, errors.New("请先打开一个文档")
	}
	return r.Document, nil
}

// ArgString reads a string argument, as "" when absent.
func (r Request) ArgString(name string) string {
	if r.Args == nil {
		return ""
	}
	if s, ok := r.Args[name].(string); ok {
		return s
	}
	return ""
}

// ArgBool reads a boolean argument.
func (r Request) ArgBool(name string) bool {
	if r.Args == nil {
		return false
	}
	b, _ := r.Args[name].(bool)
	return b
}
