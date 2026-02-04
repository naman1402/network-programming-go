package chapter4

import (
	"io"
	"net"
	"sync"
	"testing"
)

func proxy(from io.Reader, to io.Writer) error {
	fromWriter, fromIsWriter := from.(io.Writer)
	toReader, toIsReader := to.(io.Reader)

	if fromIsWriter && toIsReader {
		go func() { _, _ = io.Copy(fromWriter, toReader) }()
	}
	_, err := io.Copy(to, from)
	return err
}

func TestProxy(t *testing.T) {
	var wg sync.WaitGroup
	// server listens for 'ping' message and responds with a 'pong' message
	// all other are echoed back to the client
	server, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	// start server
	wg.Add(1)

	go func() {
		// signal when server is done
		defer wg.Done()
		// Create loop to accept incoming connections
		for {
			conn, err := server.Accept()
			if err != nil {
				return
			}
			// Create a goroutine to handle each connection
			go func(c net.Conn) {
				defer c.Close()
				// Close connection when function returns
				// Read data from connection in a loop and respond accordingly
				for {
					buf := make([]byte, 1024)
					n, err := c.Read(buf)
					if err != nil {
						if err != io.EOF {
							t.Error(err)
						}
						return
					}

					switch msg := string(buf[:n]); msg {
					case "ping": 
						_, err = c.Write([]byte("pong"))
					default:
						_, err = c.Write(buf[:n])
					}

					if err != nil {
						if err != io.EOF {
							t.Error(err)
						}
						return 
					}
				}
			}(conn)
		}
	}()

	// proxyServer proxies message from client connections to the destinationServer
	proxyServer, err := net.Listen("tcp", "127.0.0.1:")
	if err != nil {
		t.Fatal(err)
	}

	wg.Add(1)

	go func() {
		defer wg.Done()

		for {
			// Client connection accepts the proxy establishes connection to the destination server
			conn, err := proxyServer.Accept()
			if err != nil {
				return
			}

			go func(from net.Conn) {
				defer from.Close()
				// once client accepts, proxy establishes connection to the destination server
				to, err := net.Dial("tcp", server.Addr().String())
				if err != nil {
					t.Error(err)
					return
				}
				defer to.Close()
				// start proxying data between client and destination server
				err = proxy(from, to)
				if err != nil && err != io.EOF {
					t.Error(err)
				}
			} (conn)
		}
	}()

	// == client portion of the test ==
	conn, err := net.Dial("tcp", proxyServer.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	// messages to server and expected replies from server
	msgs := []struct {Message, Reply string} {
		{"ping", "pong"},
		{"ping", "pong"},
		{"abc", "abc"},
		{"ping", "pong"},
	}

	for i, m := range msgs {
		// send message to server through proxy
		_, err = conn.Write([]byte(m.Message))
		if err != nil {
			t.Fatal(err)
		}
		// read reply from server through proxy
		buf := make([]byte, 1024)
		n, err := conn.Read(buf)
		if err != nil {
			t.Fatal(err)
		}
		// log the message sent and the reply received, and check if the reply matches the expected reply
		actual := string(buf[:n])
		t.Logf("%q -> proxy -> %q", m.Message, actual)
		if actual != m.Reply {
			t.Errorf("test %d: expected %q, got %q", i, m.Reply, actual)
		}
	}

	_ = conn.Close()
	_ = proxyServer.Close()
	_ = server.Close()
	wg.Wait()
}