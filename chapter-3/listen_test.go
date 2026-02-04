package chapter3

import (
	"net"
	"testing"
)

// TestListener demonstrates creating a TCP listener that binds to an address.
// The listener is ready to accept incoming client connections.
// Using port 0 lets the OS assign any available port automatically.
func TestListener(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()

	t.Logf("bound to %q", listener.Addr())
}

/**
Accepting incoming TCP connections in a loop:

for {
	conn, err := listener.Accept()  // Blocks until client connects
	if err != nil {
		return err
	}

	// Handle each client in a separate goroutine
	go func(c net.Conn) {
		defer c.Close()

		// Process client connection
	}(conn)
}
*/
