# Chapter 6: Building Reliable UDP with TFTP

## The Challenge: Making UDP Reliable

UDP is inherently unreliable, but for some applications, we need **reliable data transfer without TCP's overhead**. This chapter implements a simplified Trivial File Transfer Protocol (TFTP) to demonstrate how to build reliability on top of UDP.

## TFTP: Reliable File Transfer Over UDP

**TFTP (Trivial File Transfer Protocol)** is a lightweight protocol that adds reliability mechanisms to UDP:
- **Ordered packet delivery**: Blocks are numbered and received in order
- **Acknowledgments**: Server waits for client acknowledgment before sending next block
- **Retransmission**: If acknowledgment timeout occurs, block is resent
- **No authentication or encryption**: Kept intentionally simple for demonstration

## How TFTP Works

### Basic Communication Flow

1. **Client sends read request**: Client sends RRQ (Read Request) with filename
2. **Server responds with data block**: Server sends Data packet containing block #1
3. **Client acknowledges**: Client sends ACK confirming block #1 received
4. **Server sends next block**: Server sends block #2 after receiving ACK
5. **Repeat**: Continue until all file data is transferred

### Handling Packet Loss

When the server doesn't receive an acknowledgment within a timeout period:
- **Timeout triggers**: Server detects missing ACK
- **Retransmission**: Server resends the same block number
- **Client receives duplicate**: Client recognizes same block number and discards duplicate
- **Eventually succeeds**: Either ACK arrives or retries exhausted

**Example**: Server sends block 2, client ACK is lost, server times out and retransmits block 2, client acknowledges the retransmission, transfer continues.

## TFTP Packet Structure

### Datagram Size

- **Maximum**: 516 bytes (4-byte header + 512-byte payload)
  - 2 bytes: Operation code (opcode)
  - 2 bytes: Block number (for data/ack) or error code
  - 0-512 bytes: Payload data

### Packet Types

**Read Request (RRQ)**:
- Opcode: 1
- Format: `[OpRRQ][filename][null][mode][null]`
- Example: Request file "document.txt" in "octet" (binary) mode

**Data Packet**:
- Opcode: 3
- Format: `[OpData][block#][payload]`
- Last block contains < 512 bytes of data, signaling end of transfer

**Acknowledgment (ACK)**:
- Opcode: 4
- Format: `[OpAck][block#]`
- Confirms receipt of specific block number

**Error Packet**:
- Opcode: 5
- Contains error code and message (not implemented in basic version)

## Implementation Details

### Server Behavior

1. **Listen for requests**: Server reads incoming UDP packets (RRQ)
2. **Validate request**: Check filename, mode, etc.
3. **Start transfer goroutine**: Handle each client in separate goroutine
4. **Send blocks with retry**: Send block, wait for ACK with timeout
5. **Handle retransmission**: Resend block if ACK timeout occurs
6. **Complete transfer**: Stop when final block (< BlockSize) is acknowledged

### Key Variables

- **Block number**: Unique identifier for each data block (1-indexed in TFTP)
- **Retries**: Maximum retransmission attempts per block (default: 10)
- **Timeout**: Duration to wait for acknowledgment (default: 6 seconds)

## Advantages and Limitations

### Advantages

- **Simple and lightweight**: Much less overhead than TCP
- **Stateless**: No connection state to maintain
- **Fast**: Direct datagram transmission without handshake
- **Useful for specific scenarios**: Boot servers, network testing, embedded devices

### Limitations

- **No congestion control**: Doesn't slow down with network congestion
- **No flow control**: Server can overwhelm slow clients
- **Limited security**: No authentication, encryption, or integrity checking
- **Manual reliability**: Developers must implement acknowledgments and retransmission
- **Not suitable for high-speed transfers**: Better to use TCP with optimization techniques

## When to Use TFTP

Good use cases:
- Bootstrapping network devices
- Simple configuration file distribution
- Small file transfers in controlled networks
- Testing network connectivity

Bad use cases:
- Large file transfers over the internet
- Transferring sensitive data
- Scenarios requiring flow control or congestion awareness
- Applications needing strong reliability guarantees
