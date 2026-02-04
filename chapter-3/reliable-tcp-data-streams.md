# Chapter 3: Reliable TCP Data Streams

## Reliability and Error Handling

### Packet Loss

**Packet Loss** occurs when data fails to reach its destination due to:
- Network congestion: Nodes attempt to send more data than the connection can handle, causing excess packets to be discarded
- Data transmission errors: Corruption or signal loss

**TCP's Solution**: TCP keeps track of received packets and retransmits unacknowledged packets after a timeout period, ensuring reliable delivery.

### TCP Connection Establishment

**Three-Way Handshake**: TCP establishes a connection between client and server:
1. **SYN**: Client sends a synchronization packet with a sequence number
2. **SYN-ACK**: Server responds with its own sequence number and acknowledges client's
3. **ACK**: Client acknowledges server's sequence number

This handshake introduces client to server and server to client, establishing a reliable bidirectional connection.

### TCP Sequence Numbers

TCP packets contain **sequence numbers** that:
- Identify packet position in the data stream
- Allow receiver to order packets correctly
- Enable detection of missing packets for retransmission

### Receive Buffer

A **receive buffer** is a block of memory reserved on the receiving end for incoming data on a network connection. It temporarily holds data until the application processes it.

## net.Error Interface

Go's `net.Error` interface provides methods for error handling:

- **Timeout()**: Indicates if the error is due to timeout (resource unavailable due to deadline exceeded)
- **Temporary()**: Indicates if error is temporary (e.g., OS resource limit temporarily exceeded)

These methods allow applications to distinguish between recoverable and non-recoverable errors for appropriate handling.