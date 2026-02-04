package chapter3

import (
	"io"
	"net"
	"testing"
)

func TestDial(t *testing.T) {

	// * Creating a TCP listener, which clients connect to. 
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	done := make(chan struct{})
	// * Accepting incoming connections for the listener in another goroutine. So we can focus on client
	go func() {
		defer func() { done <- struct{}{} }()
		// Infinite loop inside listener goroutine to accept multiple connections
		for {
			conn, err := listener.Accept()
			if err != nil {
				t.Log(err)
				return
			}
			
			// * For each connection received by the listener, start another goroutine to handle communication with the client. [one listener, multiple connections / handlers]
			go func(c net.Conn) {
				defer func() {
					c.Close()
					done <- struct{}{}
				}()
				// Set up a buffer to read incoming data (up to 1024 bytes at a time, specific for each connection)
				buf := make([]byte, 1024)
				// Connection handler goroutine reads data from the connection in a loop, add data into buffer
				// n is number of bytes read, used for logging
				for {
					n, err := c.Read(buf)
					if err != nil {
						if err != io.EOF {
							t.Error(err)
						}
						return 
					}

					t.Logf("received: %q", buf[:n])
				}
			} (conn)
			// After connection is read completely (io.EOF), loop ends and so does the connection handler goroutine
		}
	}()

	// * Dialing the listener from the main test goroutine to create a client connection.
	// Dial returns a net.Conn representing the client side of the connection to the listener.
	// If dialing fails, the test fails.
	conn, err := net.Dial("tcp", listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}

	conn.Close()
	<-done 
	listener.Close()
	<-done
}