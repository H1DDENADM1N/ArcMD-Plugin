package sdk

import "testing"

func TestFrameRoundTrip(t *testing.T) {
	body := []byte("二进制 payload")
	frame, err := EncodeFrame(HostRequest{Op: "space.write_file", Path: "a.md"}, body)
	if err != nil {
		t.Fatal(err)
	}
	var got HostRequest
	gotBody, err := DecodeFrame(frame, &got)
	if err != nil {
		t.Fatal(err)
	}
	if got.Op != "space.write_file" || got.Path != "a.md" {
		t.Errorf("header = %+v", got)
	}
	if string(gotBody) != string(body) {
		t.Errorf("body = %q, want %q", gotBody, body)
	}
}

func TestDecodeRejectsTruncatedFrame(t *testing.T) {
	if _, err := DecodeFrame([]byte{0, 0}, &HostRequest{}); err == nil {
		t.Fatal("expected an error for a truncated frame")
	}
	frame, _ := EncodeFrame(HostRequest{Op: "x"}, nil)
	if _, err := DecodeFrame(frame[:len(frame)-1], &HostRequest{}); err == nil {
		t.Fatal("expected an error for a short frame")
	}
}

func TestTableEscapesPipes(t *testing.T) {
	got := Table([]string{"a", "b"}, [][]string{{"x|y", "z\nw"}})
	want := "| a | b |\n| --- | --- |\n| x\\|y | z w |\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
