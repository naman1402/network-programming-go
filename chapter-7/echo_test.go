package chapter7

import (
	"bytes"
	"context"
	"fmt"
	"io/ioutil"
	"net"
	"os"
	"path/filepath"
	"testing"
)

// TestEchoServerUnix tests the echo server using Unix domain sockets.
// Demonstrates creating a socket file, setting permissions, and communicating via filesystem.
func TestEchoServerUnix(t *testing.T) {
	// Create a temporary directory for the socket file
	dir, err := ioutil.TempDir("", "echo_unix")
	if err != nil {
		t.Fatal(err)
	}

	// Clean up: Remove the temporary directory and socket file after test
	defer func() {
		if err := os.RemoveAll(dir); err != nil {
			t.Error(err)
		}
	}()

	// Create a cancellable context to control server lifetime
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Create a unique socket path using process ID to avoid conflicts
	socket := filepath.Join(dir, fmt.Sprintf("%d.sock", os.Getpid()))

	// Start the echo server on the Unix domain socket
	rAddr, err := streamingEchoServer(ctx, "unix", socket)
	if err != nil {
		t.Fatal(err)
	}

	// Set socket file permissions to allow read/write for everyone (0666)
	// os.ModeSocket indicates this is a socket file
	err = os.Chmod(socket, os.ModeSocket|0666)
	if err != nil {
		t.Fatal(err)
	}

	// Connect to the Unix domain socket as a client
	conn, err := net.Dial("unix", rAddr.String())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()

	// Send "ping" message three times
	msg := []byte("ping")
	for i := 0; i < 3; i++ {
		_, err = conn.Write(msg)
		if err != nil {
			t.Fatal(err)
		}
	}

	// Read the echoed response
	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	if err != nil {
		t.Fatal(err)
	}

	// Verify the server echoed all three "ping" messages back
	expected := bytes.Repeat(msg, 3) // "pingpingping"
	if !bytes.Equal(buf[:n], expected) {
		t.Fatalf("expected %q, got %q", expected, buf[:n])
	}

	_ = conn.Close()
	<-ctx.Done()
}
