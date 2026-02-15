package chapter6

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"strings"
)

const (
	DatagramSize = 516              
	BlockSize    = DatagramSize - 4 // - Header size (2 bytes opcode + 2 bytes block number)
)

// OpCode represents a TFTP operation code (sent at start of each packet)
type OpCode uint16

// TFTP operation codes
const (
	OpRRQ   OpCode = iota + 1 // Read request
	_                         // (OpWRQ: Write request, not implemented)
	OpData                    // Data packet
	OpAck                     // Acknowledgment
	OpError                   // Error message
)

type ErrCode uint16

const (
	ErrUnknown         ErrCode = iota // 0: Not defined
	ErrNotFound                       // 1: File not found
	ErrAccessViolation                // 2: Access violation
	ErrDiskFull                       // 3: Disk full or allocation exceeded
	ErrIllegalOp                      // 4: Illegal TFTP operation
	ErrUnknownTID                     // 5: Unknown transfer ID
	ErrFileExists                     // 6: File already exists
	ErrNoSuchUser                     // 7: No such user
)

// Sent by client to request a file from the server.
type ReadRequest struct {
	Filename string 
	Mode     string 
}

// MarshalBinary encodes a ReadRequest into binary TFTP format.
// Format: [2-byte opcode][filename][null-byte][mode][null-byte]
func (q ReadRequest) MarshalBinary() ([]byte, error) {
	// Use "octet" (binary) mode as default
	mode := "octet"
	if q.Mode != "" {
		mode = q.Mode
	}

	// Calculate buffer capacity: opcode(2) + filename + null + mode + null
	cap := 2 + 2 + len(q.Filename) + 1 + len(q.Mode) + 1
	b := new(bytes.Buffer)
	b.Grow(cap)

	// Write the operation code (OpRRQ = 1) in big-endian format
	err := binary.Write(b, binary.BigEndian, OpRRQ)
	if err != nil {
		return nil, err
	}

	// Write the filename as a null-terminated string
	_, err = b.WriteString(q.Filename)
	if err != nil {
		return nil, err
	}

	err = b.WriteByte(0) // Null terminator
	if err != nil {
		return nil, err
	}

	// Write the mode as a null-terminated string
	_, err = b.WriteString(mode)
	if err != nil {
		return nil, err
	}

	err = b.WriteByte(0) // Null terminator
	if err != nil {
		return nil, err
	}

	return b.Bytes(), nil
}

// UnmarshalBinary decodes binary TFTP data into a ReadRequest.
// Validates that the packet is a valid RRQ with proper format.
func (q *ReadRequest) UnmarshalBinary(p []byte) error {
	r := bytes.NewBuffer(p)

	// Read and verify the operation code
	var code OpCode
	err := binary.Read(r, binary.BigEndian, &code)
	if err != nil {
		return err
	}

	if code != OpRRQ {
		return errors.New("invalid RRQ")
	}

	// Read the filename (null-terminated string)
	q.Filename, err = r.ReadString(0)
	if err != nil {
		return errors.New("invalid RRQ")
	}
	q.Filename = strings.TrimRight(q.Filename, "\x00") // Remove null terminator
	if len(q.Filename) == 0 {
		return errors.New("invalid RRQ")
	}

	// Read the mode (null-terminated string)
	q.Mode, err = r.ReadString(0)
	if err != nil {
		return errors.New("invalid RRQ")
	}

	q.Mode = strings.TrimRight(q.Mode, "\x00") // Remove null terminator
	if len(q.Mode) == 0 {
		return errors.New("invalid RRQ")
	}

	// Validate mode is "octet" (binary transfers only)
	actual := strings.ToLower(q.Mode)
	if actual != "octet" {
		return errors.New("only binary transfers supported")
	}

	return nil
}

type Data struct {
	Block   uint16     
	Payload io.Reader 
}

// MarshalBinary encodes a Data packet into binary TFTP format.
// Format: [2-byte opcode][2-byte block#][up to 512 bytes of data]
func (d *Data) MarshalBinary() ([]byte, error) {
	b := new(bytes.Buffer)
	b.Grow(DatagramSize)
	d.Block++ // Increment block number (TFTP blocks are 1-indexed)

	// Write operation code (OpData = 3) in big-endian format
	err := binary.Write(b, binary.BigEndian, OpData)
	if err != nil {
		return nil, err
	}

	// Write the block number in big-endian format
	err = binary.Write(b, binary.BigEndian, d.Block)
	if err != nil {
		return nil, err
	}

	// Copy up to BlockSize bytes from the payload reader into the buffer
	_, err = io.CopyN(b, d.Payload, BlockSize)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}

	return b.Bytes(), nil
}

// UnmarshalBinary decodes binary TFTP data into a Data packet.
// Validates packet size and operation code.
func (d *Data) UnmarshalBinary(p []byte) error {
	// Validate packet size (minimum 4 bytes for header, max DatagramSize)
	if l := len(p); l < 4 || l > DatagramSize {
		return errors.New("invalid data packet")
	}

	// Read and verify the operation code
	var opcode OpCode
	err := binary.Read(bytes.NewReader(p[:2]), binary.BigEndian, &opcode)
	if err != nil {
		return err
	}

	if opcode != OpData {
		return errors.New("invalid data packet")
	}

	// Read the block number
	err = binary.Read(bytes.NewReader(p[2:4]), binary.BigEndian, &d.Block)
	if err != nil {
		return err
	}

	// Store the payload (data after header) as a reader
	d.Payload = bytes.NewBuffer(p[4:])
	return nil
}

// Ack represents a TFTP acknowledgment packet.
// Acknowledges receipt of a data block with a specific block number.
type Ack uint16

// MarshalBinary encodes an Ack packet into binary TFTP format.
// Format: [2-byte opcode][2-byte block#]
func (a Ack) MarshalBinary() ([]byte, error) {
	cap := 2 + 2 // opcode + block number
	b := new(bytes.Buffer)
	b.Grow(cap)

	// Write operation code (OpAck = 4) in big-endian format
	err := binary.Write(b, binary.BigEndian, OpAck)
	if err != nil {
		return nil, err
	}

	// Write the acknowledged block number in big-endian format
	err = binary.Write(b, binary.BigEndian, a)
	if err != nil {
		return nil, err
	}

	return b.Bytes(), nil
}

// UnmarshalBinary decodes binary TFTP data into an Ack packet.
// Verifies the operation code and extracts the acknowledged block number.
func (a *Ack) UnmarshalBinary(p []byte) error {
	var code OpCode
	r := bytes.NewReader(p)

	// Read and verify operation code
	err := binary.Read(r, binary.BigEndian, &code)
	if err != nil {
		return err
	}

	if code != OpAck {
		return errors.New("invalid ACK")
	}

	// Read the block number being acknowledged
	return binary.Read(r, binary.BigEndian, a)
}
