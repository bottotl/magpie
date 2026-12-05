package gateway

import (
	"testing"

	"github.com/yetone/magpie/internal/provider"
)

func TestNativeTerminalFrameBoundary(t *testing.T) {
	for _, tc := range []struct {
		proto       provider.Protocol
		event, data string
	}{
		{provider.Chat, "", "[DONE]"},
		{provider.Responses, "response.completed", `{"type":"response.completed"}`},
		{provider.Responses, "response.failed", `{"type":"response.failed","response":{"error":{"message":"failed"}}}`},
		{provider.Responses, "response.incomplete", `{"type":"response.incomplete"}`},
	} {
		t.Run(tc.data, func(t *testing.T) {
			s := newSniffer(tc.proto, "text/event-stream")
			if tc.event != "" {
				s.write([]byte("event: " + tc.event + "\r\n"))
			}
			s.write([]byte("data: " + tc.data + "\r\n"))
			if s.terminalFrame {
				t.Fatal("reader finished before the blank event separator")
			}
			s.write([]byte("\r"))
			if s.terminalFrame {
				t.Fatal("reader finished on a partial separator")
			}
			s.write([]byte("\n"))
			if !s.terminalFrame {
				t.Fatal("reader would wait beyond a terminal frame")
			}
		})
	}
	s := newSniffer(provider.Responses, "text/event-stream")
	s.write([]byte("event: response.output_text.done\ndata: {\"type\":\"response.output_text.done\"}\n\n"))
	if s.terminalFrame {
		t.Fatal("an item end cannot finish the response")
	}
}
