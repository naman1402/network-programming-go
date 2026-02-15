package chapter5

import (
	"context"
	"fmt"
	"net"
)

// echoServerUDP starts a UDP echo server that listens on the given address.
// It reads incoming UDP packets and echoes them back to the sender.
// The server runs in a goroutine and can be stopped by canceling the context.
func echoServerUDP(ctx context.Context, addr string) (net.Addr, error) {
	// net.ListenPacket creates a packet listener for UDP.
	// Returns a net.PacketConn interface (unlike TCP's net.Conn).
	s, err := net.ListenPacket("udp", addr)
	if err != nil {
		return nil, fmt.Errorf("binding to UDP %s: %w", addr, err)
	}

	// Start the echo loop in a goroutine so the server runs concurrently
	go func() {
		// Monitor context cancellation in a separate goroutine
		// When context is canceled, close the connection to stop the echo loop
		go func() {
			<-ctx.Done()
			_ = s.Close()
		}()

		buf := make([]byte, 1024)
		for {
			// ReadFrom: reads a packet and the sender's address
			// n: number of bytes read
			// clientAddr: address of the packet sender
			n, clientAddr, err := s.ReadFrom(buf)
			if err != nil {
				return
			}

			// WriteTo: send the received packet back to the sender
			_, err = s.WriteTo(buf[:n], clientAddr)
			if err != nil {
				return
			}
		}
	}()

	return s.LocalAddr(), nil
}
