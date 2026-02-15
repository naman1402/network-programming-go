package chapter6

import (
	"bytes"
	"errors"
	"io"
	"log"
	"net"
	"time"
)

// Server implements a trivial file transfer protocol (TFTP) server.
// It handles read requests from clients and sends file data in blocks with retransmission support.
type Server struct {
	Payload []byte      
	Retries uint8       
	Timeout time.Duration 
}

// ListenAndServe starts the TFTP server listening on the given address.
func (s Server) ListenAndServe(addr string) error {
	conn, err := net.ListenPacket("udp", addr)
	if err != nil {
		return err
	}

	defer func() { _ = conn.Close() }()
	log.Printf("listening on %s\n", conn.LocalAddr())
	return s.Serve(conn)
}

// Serve processes incoming packets on the given PacketConn.
// It validates server configuration, reads incoming read requests, and handles them in goroutines.
func (s *Server) Serve(conn net.PacketConn) error {
	if conn == nil {
		return errors.New("connection cannot be nil")
	}

	if s.Payload == nil {
		return errors.New("payload is required")
	}

	if s.Retries == 0 {
		s.Retries = 10
	}

	if s.Timeout == 0 {
		s.Timeout = 6 * time.Second
	}

	var rrq ReadRequest

	for {
		buf := make([]byte, DatagramSize)
		_, addr, err := conn.ReadFrom(buf)
		if err != nil {
			return err
		}

		err = rrq.UnmarshalBinary(buf)
		if err != nil {
			log.Printf("[%s] bad request: %v", addr, err)
			continue
		}

		// Handle the read request in a separate goroutine
		// This allows the server to handle multiple clients concurrently
		go s.handle(conn, addr, rrq)
	}
}

// handle processes a single read request from a client.
// It sends the payload data in blocks with acknowledgment-based flow control and retransmission.
func (s *Server) handle(conn net.PacketConn, addr net.Addr, rrq ReadRequest) {
	payloadReader := io.NopCloser(bytes.NewReader(s.Payload))
	blockNum := uint16(0)

	for {
		d := &Data{
			Block:   blockNum,
			Payload: payloadReader,
		}

		data, err := d.MarshalBinary()
		if err != nil {
			log.Printf("[%s] error marshaling data block %d: %v", addr, blockNum, err)
			return
		}

		// Send the data block with retransmission on timeout
		for attempt := uint8(0); attempt <= s.Retries; attempt++ {
			// Send the data block to the client
			_, err = conn.WriteTo(data, addr)
			if err != nil {
				log.Printf("[%s] error sending block %d: %v", addr, blockNum, err)
				return
			}

			// Set read deadline for acknowledgment
			conn.SetReadDeadline(time.Now().Add(s.Timeout))

			// Buffer to receive acknowledgment
			buf := make([]byte, DatagramSize)
			n, ackAddr, err := conn.ReadFrom(buf)

			// Check for timeout
			if err != nil {
				netErr, ok := err.(net.Error)
				if ok && netErr.Timeout() {
					continue
				}
				log.Printf("[%s] error reading acknowledgment: %v", addr, err)
				return
			}

			if ackAddr.String() != addr.String() {
				log.Printf("[%s] ignoring ack from wrong address: %s", addr, ackAddr)
				continue
			}

			// Parse the acknowledgment
			var ack Ack
			err = ack.UnmarshalBinary(buf[:n])
			if err != nil {
				log.Printf("[%s] error parsing ack: %v", addr, err)
				continue
			}

			if ack != Ack(blockNum) {
				log.Printf("[%s] ignoring ack for wrong block: expected %d, got %d", addr, blockNum, ack)
				continue
			}

			blockNum++
			break
		}

		// Check if we've sent all data (data block size was less than BlockSize)
		if len(data)-4 < BlockSize { // -4 for opcode and block number
			// Last block sent successfully, transfer complete
			return
		}
	}
}
