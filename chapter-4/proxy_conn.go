package chapter4

import (
	"io"
	"net"
)

// proxyConn establishes bidirectional data flow between two network connections.
// It creates a tunnel where data flows in both directions simultaneously:
// - source → destination (in main goroutine)
// - destination → source (in background goroutine)
//
// This is useful for implementing proxies, tunnels, or any intermediary between two endpoints.
// io.Copy reads from one io.Reader and writes to another io.Writer.
// When either connection closes, io.Copy returns, terminating both data flows.
func proxyConn(source, destination string) error {
	// Connect to the source endpoint
	connSource, err := net.Dial("tcp", source)
	if err != nil {
		return err
	}
	defer connSource.Close()

	// Connect to the destination endpoint
	connDestination, err := net.Dial("tcp", destination)
	if err != nil {
		return err
	}
	defer connDestination.Close()

	// Goroutine: Copy data from destination back to source (replies/responses)
	go func() { _, _ = io.Copy(connSource, connDestination) }()

	// Main: Copy data from source to destination (requests/outgoing)
	// When source closes, this returns and function ends, closing both connections.
	_, err = io.Copy(connDestination, connSource)
	return err
}
