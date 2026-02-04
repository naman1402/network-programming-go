# Chapter 4: Sending TCP Data

## Reading Data from Connections

### Fixed Buffer Approach

**net.Conn Interface**: Use `Read()` and `Write()` methods for data transmission, and `Close()` to terminate.

**Fixed-size buffer**: Provide a buffer to the connection's `Read()` method. The method fills the buffer with available data from the connection.

**Multiple reads**: If payload size exceeds buffer size, call `Read()` in a loop until `io.EOF` is returned.

Example: See `read_test.go` - demonstrates reading 16 MB payload into 512 KB buffer.

### bufio.Scanner

Useful for reading line-delimited data (text protocols like HTTP, SMTP).

### Dynamic Buffer Allocation

**Type-Length-Value (TLV) Encoding**:
- Fixed bytes for data type identifier
- Fixed bytes for value size
- Variable bytes for actual value

Allows receiving arbitrary-sized data without knowing size in advance.

## Error Handling

Handle errors during read/write operations carefully:
- Check for `io.EOF` (connection closed gracefully)
- Distinguish timeout errors using `net.Error` interface
- Handle temporary vs. permanent errors

## Proxying Data

**io.Copy()**: Reads from an `io.Reader` and writes to an `io.Writer`.

Creates a proxy (intermediary) between two nodes by:
1. Establish connection to source
2. Establish connection to destination
3. Run `io.Copy(destination, source)` in a goroutine (copy replies back)
4. Run `io.Copy(source, destination)` in main flow (copy requests forward)

When either connection closes, `io.Copy()` returns and the proxy terminates.

See `proxy_test.go` for complete proxy implementation.

## Monitoring Network Connections

**io.TeeReader**: Reads from a connection while simultaneously copying data to a monitor for inspection.

**io.MultiWriter**: Writes a single payload to multiple destinations simultaneously (e.g., connection and monitor).

Use cases:
- Logging/debugging network traffic
- Monitoring data flow without modifying it
- Duplicating data to multiple outputs

Example: See `monitor_test.go` using Monitor that implements `io.Writer`.

## Go's TCPConn Object

For most use cases, the `net.Conn` interface is sufficient. However, `net.TCPConn` provides finer-grained control:

```go
tcpConn, ok := conn.(*net.TCPConn)
if !ok {
    // Not a TCP connection
}
```

**Server side**: Use `AcceptTCP()` method on `net.TCPListener` instead of generic `Accept()`.

## Common Patterns

1. **Process data blocks sequentially**: Handle each read's data completely before reading the next block
2. **Always close connections**: Use `defer conn.Close()` to ensure cleanup
3. **Error handling in loops**: Check for `io.EOF` vs. actual errors when reading
4. **Graceful shutdown**: Close listener before closing individual connections to stop accepting new clients