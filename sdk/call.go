package sdk

import "errors"

// Call makes one host call: it frames req and body, hands the frame to ArcMD,
// and decodes the reply. The host answers with at most one frame per call.
func Call(req HostRequest, body []byte) (HostReply, []byte, error) {
	var reply HostReply
	frame, err := EncodeFrame(req, body)
	if err != nil {
		return reply, nil, err
	}
	raw, err := platformCall(frame)
	if err != nil {
		return reply, nil, err
	}
	if len(raw) == 0 {
		return reply, nil, &Error{Op: req.Op, Code: CodeInternal, Message: "host returned an empty reply"}
	}
	replyBody, err := DecodeFrame(raw, &reply)
	if err != nil {
		return reply, nil, err
	}
	if !reply.OK {
		msg := reply.Error
		if msg == "" {
			msg = "host call failed"
		}
		return reply, nil, &Error{Op: req.Op, Code: reply.Code, Message: msg}
	}
	return reply, replyBody, nil
}

// callOK is Call for calls whose payload is not needed.
func callOK(req HostRequest, body []byte) (HostReply, error) {
	reply, _, err := Call(req, body)
	return reply, err
}

var errNoHost = errors.New("arcmd: host calls are only available in a wasm build")
