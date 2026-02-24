# Chapter 7: Unix Domain Sockets

## What are Unix Domain Sockets?

**Unix domain sockets** are a communication method that uses the **filesystem** to determine packet destination addresses. They enable services running on the **same node** to exchange data with one another—a process known as **Inter-Process Communication (IPC)**.

Unlike network sockets that use IP addresses and port numbers, Unix domain sockets use **file paths** on the filesystem as addresses.

## How Unix Domain Sockets Work

Unix domain sockets apply the socket-addressing principle to the filesystem:

- **Socket file**: Each Unix domain socket has an associated file on the filesystem
- **Address mapping**: The socket file corresponds to a network socket's IP address and port number
- **Communication**: You communicate with a service listening on the socket by reading from and writing to this file

**Example**: Instead of connecting to `127.0.0.1:8080`, you connect to `/tmp/myapp.sock`

## Creating Unix Domain Sockets in Go

You can bind to a Unix domain socket using standard Go networking functions:

- `net.Listen("unix", "/path/to/socket")` - For stream sockets (TCP-like)
- `net.ListenUnix("unix", addr)` - For more control with UnixAddr
- `net.ListenPacket("unixgram", "/path/to/socket")` - For datagram sockets (UDP-like)

The same familiar `net.Listener` and `net.Conn` interfaces work with Unix domain sockets.

## File Permissions and Ownership

Use Go's `os` package to manage socket file ownership and permissions:

**os.Chmod()**: Set read/write permissions on the socket file
```go
os.Chmod(socket, os.ModeSocket|0666) // Everyone can read/write
os.Chmod(socket, os.ModeSocket|0600) // Only owner can access
```

**os.Chown()**: Modify the user and group that owns the socket file
```go
os.Chown(socket, uid, gid) // Change owner to specified user/group
```

**Important**: Set permissions carefully to control which processes can communicate through the socket.

## Unix Domain Socket Types

Unix domain sockets come in three types:

### 1. Streaming Sockets (`"unix"`)
- **Behavior**: Operates like TCP
- **Characteristics**: 
  - Connection-oriented
  - Reliable, ordered, bidirectional byte stream
  - Use `net.Listen()` and `net.Dial()`
- **Use cases**: Most general-purpose IPC needs

### 2. Datagram Sockets (`"unixgram"`)
- **Behavior**: Operates like UDP
- **Characteristics**:
  - Connectionless
  - Message boundaries preserved
  - Unreliable (packets can be lost or reordered)
  - Use `net.ListenPacket()` and `net.DialUnix()`
- **Use cases**: When message boundaries matter and reliability isn't critical

### 3. Sequenced Packet Sockets (`"unixpacket"`)
- **Behavior**: Combines elements of both streaming and datagram sockets
- **Characteristics**:
  - Connection-oriented (like TCP)
  - Message boundaries preserved (like UDP)
  - Reliable and ordered delivery
- **Use cases**: When you need both reliable delivery and message boundaries

## Advantages of Unix Domain Sockets

- **Performance**: Faster than TCP/IP because no network stack overhead
- **Security**: Communication limited to processes on the same machine
- **Access control**: Filesystem permissions control who can connect
- **No port conflicts**: Uses filesystem paths instead of port numbers

## Use Cases

**Good for**:
- Communication between local microservices
- Docker daemon communication (uses `/var/run/docker.sock`)
- Database connections (PostgreSQL, MySQL support Unix sockets)
- Process control and monitoring

**Not suitable for**:
- Communication across different machines
- Scenarios requiring network transparency
- When you need to easily switch between local and remote connections

## Cleanup

**Important**: Unix domain sockets create files on the filesystem. Always clean up socket files when done:

```go
defer os.Remove(socketPath) // Remove socket file when server stops
```

If a socket file already exists, `net.Listen()` will fail. Either remove old socket files before binding, or handle the error appropriately.