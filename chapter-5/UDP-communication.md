# Chapter 5: UDP Communication

## Why UDP?

**UDP (User Datagram Protocol)** is an alternative to TCP that prioritizes **speed and simplicity** over **reliability**.

UDP is **unreliable** because it lacks the mechanisms that make TCP trustworthy:
- No acknowledgment of received packets
- No retransmission of lost packets
- No guaranteed order of delivery
- Minimal error checking

## When to Use UDP

UDP is ideal for:
- **Multicasting**: Broadcasting a single message to a group of nodes
- **Broadcasting**: Delivering messages to all nodes in a subnet
- **Small data transfers**: Applications sending small amounts of data where TCP overhead isn't justified
- **Speed-critical applications**: Video streaming, online gaming, VoIP where slight data loss is acceptable

**Trade-off Decision**: For most applications, TCP is the right choice. But if your use case needs **speed and simplicity** more than guaranteed delivery, UDP is worth considering.

## UDP Header and Datagram Structure

Each UDP datagram consists of:
- **8-byte header**:
  - 2 bytes: Source port
  - 2 bytes: Destination port
  - 2 bytes: Packet length (header + payload)
  - 2 bytes: Checksum (error detection)
- **Variable-size payload**: Actual data being sent

## TCP vs. UDP Communication

| Aspect | TCP | UDP |
|--------|-----|-----|
| **Connection** | Requires 3-way handshake | No connection setup |
| **Reliability** | Guaranteed delivery | No guarantee |
| **Ordering** | Packets arrive in order | Packets may arrive out of order |
| **Acknowledgment** | Acknowledges received data | No acknowledgments |
| **Error Checking** | Comprehensive error detection | Basic checksum only |
| **Speed** | Slower (more overhead) | Faster (minimal overhead) |
| **Use Cases** | File transfer, HTTP, Email | Gaming, Video, DNS queries |

**UDP sends data without**:
- Checking if destination is reachable
- Verifying receipt by destination
- Maintaining packet order
- Detecting/handling errors beyond basic checksum

## Go's PacketConn Interface

UDP communication uses the **packet-oriented `net.PacketConn` interface** (unlike TCP which uses `net.Conn`).

**Key Methods**:
- `ReadFrom(p []byte)`: Read a packet and the sender's address
- `WriteTo(b []byte, addr net.Addr)`: Send a packet to a specific address
- `Close()`: Close the connection

**Advantages**: More efficient for connectionless, datagram-based communication where multiple peers communicate with a single endpoint.
