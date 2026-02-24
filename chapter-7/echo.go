package chapter7

import (
	"context"
	"net"
)

// streamingEchoServer creates a generic echo server that works with any network type.
// It supports both network sockets (tcp, tcp4, tcp6) and Unix domain sockets (unix).
// The server echoes back any data it receives from clients.
//
// Parameters:
//   - network: "tcp", "tcp4", "tcp6", or "unix" for Unix domain sockets
//   - addr: For TCP: "host:port" (e.g., "127.0.0.1:8080")
//     For Unix: filesystem path (e.g., "/tmp/echo.sock")
//
// The server runs in a goroutine and can be stopped by canceling the context.
func streamingEchoServer(ctx context.Context, network string, addr string) (net.Addr, error) {
	// Create a listener for the specified network type and address
	s, err := net.Listen(network, addr)
	if err != nil {
		return nil, err
	}

	// Start the server in a goroutine
	go func() {
		// Monitor context cancellation in a separate goroutine
		// When context is canceled, close the listener to stop accepting connections
		go func() {
			<-ctx.Done()
			_ = s.Close()
		}()

		// Accept incoming connections in a loop
		for {
			conn, err := s.Accept()
			if err != nil {
				// Listener closed or error occurred, stop accepting
				return
			}

			// Handle each client connection in its own goroutine
			go func() {
				defer func() { _ = conn.Close() }()

				// Echo loop: read data and write it back
				for {
					buf := make([]byte, 1024)
					n, err := conn.Read(buf)
					if err != nil {
						// Connection closed or error, exit handler
						return
					}

					// Echo the received data back to the client
					_, err = conn.Write(buf[:n])
					if err != nil {
						// Error writing, exit handler
						return
					}
				}
			}()
		}
	}()

	// Return the server's address (local socket path for Unix, host:port for TCP)
	return s.Addr(), nil
}
