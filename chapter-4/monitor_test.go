package chapter4

import (
	"io"
	"log"
	"net"
	"os"
)

// Monitor wraps a Logger to implement io.Writer interface for monitoring network traffic.
type Monitor struct {
	*log.Logger
}

// Write logs the data written to it, returning length written and nil error.
// This allows Monitor to act as an io.Writer that logs all data passing through.
func (m *Monitor) Write(p []byte) (int, error) {
	return len(p), m.Output(2, string(p))
}

// ExampleMonitor demonstrates monitoring network data using io.TeeReader and io.MultiWriter.
// io.TeeReader: Reads from connection and writes (copies) data to monitor
// io.MultiWriter: Writes to both connection and monitor simultaneously
func ExampleMonitor() {
	monitor := &Monitor{Logger: log.New(os.Stdout, "monitor: ", 0)}
	listener, err := net.Listen("tcp", "127.0.0.1:")
	if err != nil {
		monitor.Fatal(err)
	}

	done := make(chan struct{})

	go func() {
		defer close(done)

		conn, err := listener.Accept()
		if err != nil {
			monitor.Println("accept error:", err)
			return
		}
		defer conn.Close()

		b := make([]byte, 1024)
		// io.TeeReader: Reads from conn and simultaneously writes to monitor
		// Useful for logging/inspecting incoming data without modifying it
		r := io.TeeReader(conn, monitor)
		n, err := r.Read(b)
		if err != nil && err != io.EOF {
			monitor.Println(err)
			return
		}

		// io.MultiWriter: Writes the same data to multiple destinations (conn and monitor)
		// Useful for logging/inspecting outgoing data
		w := io.MultiWriter(conn, monitor)
		_, err = w.Write(b[:n])
		if err != nil && err != io.EOF {
			monitor.Println(err)
			return
		}
	}()

	conn, err := net.Dial("tcp", listener.Addr().String())
	if err != nil {
		monitor.Fatal(err)
	}

	_, err = conn.Write([]byte("Test\n"))
	if err != nil {
		monitor.Fatal(err)
	}

	_ = conn.Close()
	<-done
}
