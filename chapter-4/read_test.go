package chapter4

import (
	"crypto/rand"
	"io"
	"net"
	"testing"
)

// TestReadIntoBuffer demonstrates reading large payloads into a fixed-size buffer.
// When the payload is larger than the buffer, Read() fills the buffer and returns.
// Multiple Read() calls in a loop are needed to retrieve all data.
func TestReadIntoBuffer(t *testing.T) {
	// Create a 16 MB payload (1 << 24 = 16,777,216 bytes)
	payload := make([]byte, 1<<24)
	// Fill payload with random data
	_, err := rand.Read(payload)
	if err != nil {
		t.Fatal(err)
	}

	listener, err := net.Listen("tcp", "127.0.0.1:")
	if err != nil {
		t.Fatal(err)
	}

	// Goroutine: Accept connection and send the entire payload
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			t.Error(err)
			return
		}

		defer conn.Close()

		// Send all payload bytes to the client
		_, err = conn.Write(payload)
		if err != nil {
			t.Error(err)
		}
	}()

	conn, err := net.Dial("tcp", listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}

	// Create a 512 KB read buffer (1 << 19 bytes) - smaller than payload
	// This demonstrates that multiple Read() calls are needed for large data
	buf := make([]byte, 1<<19)
	// Read data in a loop until all payload is received
	for {
		n, err := conn.Read(buf)
		if err != nil {
			if err != io.EOF {
				t.Error(err)
			}
			break
		}

		t.Logf("read %d bytes ", n)
	}
	conn.Close()
}
