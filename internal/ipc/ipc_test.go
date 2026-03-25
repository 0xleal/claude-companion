package ipc

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestClientServerRoundTrip(t *testing.T) {
	sockPath := filepath.Join(os.TempDir(), "claude-eye-test.sock")
	os.Remove(sockPath)
	defer os.Remove(sockPath)

	received := make(chan []byte, 1)
	srv, err := NewServer(sockPath, func(data []byte) {
		received <- data
	})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	go srv.Listen()

	time.Sleep(50 * time.Millisecond)

	msg := []byte(`{"tool_name":"Read","tool_input":{"file_path":"/test"}}`)
	err = Send(sockPath, "tool-use", msg)
	if err != nil {
		t.Fatal(err)
	}

	select {
	case data := <-received:
		expected := "tool-use\t" + string(msg)
		if string(data) != expected {
			t.Fatalf("expected %s, got %s", expected, data)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for message")
	}
}

func TestSend_NoServer(t *testing.T) {
	sockPath := filepath.Join(os.TempDir(), "claude-eye-noexist.sock")
	err := Send(sockPath, "tool-use", []byte("test"))
	if err == nil {
		t.Fatal("expected error when no server running")
	}
}
