package chapter5

import (
	"bytes"
	"context"
	"net"
	"testing"
)

// TestEchoServerUDP tests the UDP echo server.
// It verifies that the server echoes back the exact message it receives.
func TestEchoServerUDP(t *testing.T) {
	// Create a cancellable context to control server lifetime
	ctx, cancel := context.WithCancel(context.Background())
	serverAddr, err := echoServerUDP(ctx, "127.0.0.1:")
	if err != nil {
		t.Fatal(err)
	}
	defer cancel() // Stop the server after test completes

	// Create a UDP client (also a PacketConn)
	client, err := net.ListenPacket("udp", "127.0.0.1:")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = client.Close() }()

	// Send a "ping" message to the echo server
	msg := []byte("ping")
	_, err = client.WriteTo(msg, serverAddr)
	if err != nil {
		t.Fatal(err)
	}

	// Create buffer to receive the echo response
	buf := make([]byte, 1024)
	n, addr, err := client.ReadFrom(buf)
	if err != nil {
		t.Fatal(err)
	}

	// Verify the response came from the server
	if addr.String() != serverAddr.String() {
		t.Fatalf("expected address %s, got %s", serverAddr.String(), addr.String())
	}

	// Verify the echo response matches the original message
	if !bytes.Equal(msg, buf[:n]) {
		t.Errorf("expected reply: %q, actual reply %q", msg, buf[:n])
	}
}
