package ipc

import (
	"fmt"
	"net"
)

// Send connects to the unix socket, writes "eventType\tjson\n", and disconnects.
func Send(socketPath string, eventType string, data []byte) error {
	conn, err := net.Dial("unix", socketPath)
	if err != nil {
		return fmt.Errorf("connect to claude-eye: %w", err)
	}
	defer conn.Close()

	msg := append([]byte(eventType+"\t"), data...)
	msg = append(msg, '\n')
	_, err = conn.Write(msg)
	return err
}
