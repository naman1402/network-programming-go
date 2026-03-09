# Chapter 11: Securing Communications with TLS

## Overview

**Transport Layer Security (TLS)** is a cryptographic protocol that provides secure communication between a client and server over a network. It ensures:

- **Confidentiality**: Data is encrypted and cannot be read by third parties
- **Integrity**: Data cannot be tampered with during transmission
- **Authentication**: Verify the identity of communicating parties

TLS prevents third-party interception and manipulation of network traffic, making it essential for secure web applications.

## The TLS Handshake Process

When a client connects to a server using TLS, they perform a **handshake** to:

1. **Negotiate Protocol Version**: Agree on TLS version (1.2, 1.3)
2. **Exchange Cipher Suites**: Select encryption algorithms both parties support
3. **Authenticate Server**: Server presents certificate to prove identity
4. **Establish Session Keys**: Create symmetric encryption keys for the session

### Handshake Flow (Simplified)

```
Client                                Server
  |                                      |
  |------ ClientHello ------------------>|
  |       (supported versions, ciphers)  |
  |                                      |
  |<----- ServerHello -------------------|
  |       (chosen version, cipher)       |
  |<----- Certificate -------------------|
  |       (server's public key)          |
  |<----- ServerHelloDone ---------------|
  |                                      |
  |------ ClientKeyExchange ------------>|
  |       (encrypted pre-master secret)  |
  |------ ChangeCipherSpec ------------->|
  |------ Finished --------------------->|
  |                                      |
  |<----- ChangeCipherSpec --------------|
  |<----- Finished ----------------------|
  |                                      |
  |====== Encrypted Application Data ====|
```

## Forward Secrecy

**Forward secrecy** (also called Perfect Forward Secrecy) ensures that even if a server's private key is compromised in the future, past communication sessions remain secure.

### Diffie-Hellman Key Exchange

TLS 1.3 uses the **Diffie-Hellman (DH)** key exchange algorithm to achieve forward secrecy:

- Creates **new client and server key pairs** for each session
- Generates a unique **symmetric session key** that exists only for the session duration
- **Discards all session keys** after the session ends

This means:
- Each session has unique encryption keys
- Compromising one session doesn't affect other sessions
- Past sessions cannot be decrypted even with the server's private key

### Key Lifecycle

```
Session Start → Generate Key Pair → Exchange Keys → Encrypt Data → Session End → Discard Keys
```

## TLS Over TCP

TLS operates on top of TCP, providing an encrypted layer between the transport and application layers.

### Stateful Protocol

TLS is **stateful** - the client and server:
- Negotiate session parameters **once** during the initial handshake
- Exchange encrypted **TLS records** for the entire session duration
- Maintain session state until the connection closes

This is more efficient than renegotiating encryption for every message.

## Server-Side TLS

Implementing TLS on the server side requires:

1. **TLS Certificate**: Proves server identity to clients
2. **Private Key**: Used for encryption and decryption
3. **TLS Configuration**: Cipher suites, protocol versions, etc.

### Certificate Sources

| Environment | Certificate Source |
|-------------|-------------------|
| **Development** | Self-signed certificates (for testing only) |
| **Production** | Let's Encrypt (free, automated) |
| **Enterprise** | Commercial CAs (DigiCert, GlobalSign, etc.) |

### The Handshake from Server Perspective

The main difference for servers is they must **present a certificate** to the client during the handshake:

1. Client initiates connection
2. Server sends its **certificate** (contains public key)
3. Client verifies certificate is valid and trusted
4. Keys are exchanged and encrypted communication begins

### Production Best Practices

- **Use Let's Encrypt** for free, automated certificate management
- **Enable TLS 1.2+** (disable older versions for security)
- **Choose Strong Cipher Suites** (e.g., AES-GCM, ChaCha20-Poly1305)
- **Enable HSTS** (HTTP Strict Transport Security)
- **Implement Certificate Pinning** for mobile apps (optional)
- **Monitor Certificate Expiration** to prevent outages

## TLS in Go

Go's `crypto/tls` package provides comprehensive TLS support:

```go
// Client-side TLS
conn, err := tls.Dial("tcp", "example.com:443", &tls.Config{
    MinVersion: tls.VersionTLS12,
})

// Server-side TLS
cert, err := tls.LoadX509KeyPair("server.crt", "server.key")
config := &tls.Config{
    Certificates: []tls.Certificate{cert},
    MinVersion: tls.VersionTLS12,
}
listener, err := tls.Listen("tcp", ":443", config)
```

See `tls_client_test.go` for practical examples of TLS client implementation and testing.

## Common TLS Versions

| Version | Status | Notes |
|---------|--------|-------|
| **TLS 1.0** | Deprecated | Insecure, should not be used |
| **TLS 1.1** | Deprecated | Insecure, should not be used |
| **TLS 1.2** | Current | Widely supported, secure |
| **TLS 1.3** | Latest | Faster handshake, improved security |

Modern applications should support **TLS 1.2 and 1.3** only.
