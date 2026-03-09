# Chapter 12: Data Serialization

## Overview

Network services must communicate by exchanging bytes of data in a way that is meaningful to both sender and receiver, regardless of the programming languages they use.

**Data Serialization**: The process of transforming structured data (objects, structs) into a sequence of bytes for transmission or storage.

**Deserialization**: The reverse process of transforming bytes back into structured data.

## Why Serialization Matters

You cannot directly pass objects to `net.Conn`'s `Write` method - it only accepts byte slices:

```go
type Conn interface {
    Write(b []byte) (n int, err error)  // Only accepts []byte
    // ...
}
```

Therefore, you must serialize your data structures into bytes before sending them over the network.

## Go's Encoding Package

Go provides multiple serialization formats in the `encoding` package:

| Package | Format | Use Case |
|---------|--------|----------|
| `encoding/binary` | Binary | Serialize numbers into byte sequences |
| `encoding/json` | JSON | Human-readable, widely supported |
| `encoding/xml` | XML | Legacy systems, web services |
| `encoding/gob` | Gob | Go-specific binary format |
| `encoding/pem` | PEM | TLS certificates and private keys |

## Serialization Formats Comparison

### JSON (JavaScript Object Notation)

**Advantages:**
- Human-readable and easy to debug
- Language-agnostic (works with any language)
- Widely supported across platforms
- Self-describing format

**Disadvantages:**
- Larger payload size (verbose)
- Slower encoding/decoding than binary formats
- No schema enforcement (flexible but less type-safe)

**Example:**
```json
{
  "name": "Alice",
  "age": 30,
  "email": "alice@example.com"
}
```

### Gob (Go Binary)

**Gob** is a binary serialization format native to Go that combines the efficiency of binary formats with JSON's ease of use.

**Advantages:**
- More compact than JSON (uses less data)
- Faster encoding/decoding than JSON
- Type-safe (preserves Go types)
- Easy to use (similar to JSON encoder/decoder)

**Disadvantages:**
- Go-specific (other languages cannot easily decode)
- Less human-readable (binary format)

**Use Cases:**
- Communication between Go services
- Caching Go objects
- Internal microservice communication

**Example:**
```go
type Person struct {
    Name  string
    Age   int
    Email string
}

// Encoding
var buf bytes.Buffer
enc := gob.NewEncoder(&buf)
err := enc.Encode(person)

// Decoding
dec := gob.NewDecoder(&buf)
var p Person
err := dec.Decode(&p)
```

### Protocol Buffers (protobuf)

**Protocol Buffers** is a language-neutral, platform-neutral binary encoding format developed by Google.

**Advantages:**
- Very fast encoding/decoding (faster than JSON)
- Compact binary format (smaller than JSON and Gob)
- Language-neutral (works with Java, Python, C++, Go, etc.)
- Schema enforcement via `.proto` files
- Forward and backward compatibility

**Disadvantages:**
- Requires code generation step
- Not human-readable (binary format)
- Steeper learning curve

**Use Cases:**
- Microservices communication
- High-performance APIs
- Cross-language data exchange
- Long-term data storage

### Protocol Buffers Workflow

1. **Define the schema** in a `.proto` file:

```protobuf
syntax = "proto3";

message Chore {
    bool complete = 1;
    string description = 2;
}
```

2. **Compile the `.proto` file** to generate Go code:

```bash
protoc --go_out=. chore.proto
```

3. **Use the generated code** in your application:

```go
chore := &pb.Chore{
    Complete:    false,
    Description: "Buy groceries",
}

// Serialize
data, err := proto.Marshal(chore)

// Deserialize
var c pb.Chore
err := proto.Unmarshal(data, &c)
```

4. **Share the `.proto` file** with other teams who can generate code in their own language (Python, Java, etc.) and exchange data using the same format.

## Format Comparison Table

| Feature | JSON | Gob | Protocol Buffers |
|---------|------|-----|------------------|
| **Human-readable** | ✓ Yes | ✗ No | ✗ No |
| **Language-neutral** | ✓ Yes | ✗ Go-only | ✓ Yes |
| **Speed** | Slow | Fast | Fastest |
| **Size** | Large | Medium | Smallest |
| **Schema** | Optional | No | Required |
| **Versioning** | Flexible | Limited | Excellent |

## gRPC: Remote Procedure Calls with Protocol Buffers

**gRPC** is a modern RPC (Remote Procedure Call) framework that uses Protocol Buffers for serialization.

### Key Features

- **Built on HTTP/2**: Supports multiplexing, streaming, and bidirectional communication
- **Protocol Buffers**: Fast, efficient binary serialization
- **Code Generation**: Automatically generates client and server code
- **Multi-language**: Works across different programming languages
- **Streaming Support**: Client streaming, server streaming, bidirectional streaming

### Installation

```bash
go get -u google.golang.org/grpc
go get -u google.golang.org/protobuf/cmd/protoc-gen-go
go get -u google.golang.org/grpc/cmd/protoc-gen-go-grpc
```

### gRPC Service Definition

```protobuf
syntax = "proto3";

service ChoreService {
    rpc GetChore(ChoreRequest) returns (Chore);
    rpc ListChores(Empty) returns (stream Chore);
}

message ChoreRequest {
    int32 id = 1;
}

message Chore {
    int32 id = 1;
    bool complete = 2;
    string description = 3;
}

message Empty {}
```

gRPC abstracts many RPC implementation details, making it easy to build distributed systems.

## Serialization for Long-Term Storage

Serialization isn't just for network communication - you can also serialize data for **persistent storage**:

- **Save application state** to disk
- **Cache expensive computations**
- **Store session data**
- **Create backups** of in-memory structures

Later, you can retrieve and deserialize the data to pick up where you left off.

### Example Use Cases

1. **Checkpoint Systems**: Save game state or application progress
2. **Distributed Caching**: Store serialized objects in Redis/Memcached
3. **Message Queues**: Persist messages in systems like RabbitMQ, Kafka
4. **Database Alternatives**: Store structured data in files

## Choosing a Serialization Format

Consider these factors:

1. **Interoperability**: Do other languages need to read the data?
   - Yes → JSON or Protocol Buffers
   - No → Gob is fine

2. **Performance**: Is speed critical?
   - Yes → Protocol Buffers or Gob
   - No → JSON is acceptable

3. **Human-readability**: Do humans need to read/edit the data?
   - Yes → JSON
   - No → Binary formats (Gob, Protocol Buffers)

4. **Schema Evolution**: Will the data format change over time?
   - Yes → Protocol Buffers (excellent versioning)
   - No → Any format works

See `serialization_example.go` for practical examples of different serialization formats.
