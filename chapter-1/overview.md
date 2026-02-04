# Chapter 1: Network Overview

## Network Topology

A **network** is a connection between nodes (devices) that share data.

**Topology** defines how nodes are organized and connected:

1. **Point-to-point**: Two nodes directly connected. `A ↔ B`
2. **Daisy-chain**: Series of connections in a line. `C - D - E - F` (rarely used in modern networks)
3. **Bus**: All nodes share a common network link
4. **Ring**: Closed loop where data travels in one direction
5. **Star**: All nodes connect to a central switch/hub. The center receives data from origin nodes and retransmits to destination nodes (most common in modern LANs)
6. **Mesh**: Every node connected to every other node. No single point of failure, but higher cost and complexity
7. **Hybrid**: Combination of two or more topologies (e.g., star-bus, star-ring)

## Network Performance Metrics

**Bandwidth**: Data transfer rate of a network, measured in bits per second (bps). Determines maximum throughput.

**Latency**: Time between sending a request and receiving a response, measured in milliseconds (ms). High latency impacts user experience negatively.

**Reducing Latency**:
- Relocate servers geographically closer to users
- Use CDNs (Content Delivery Networks)
- Minimize request and response sizes
- Implement caching strategies
- Leverage Go concurrency for better performance

## OSI Model (7 Layers)

The OSI model is a conceptual framework that describes how network communication works, divided into 7 layers:

| Layer | Name | Function | Examples |
|-------|------|----------|----------|
| 7 | Application | Network applications and protocols | HTTP, HTTPS, FTP, SMTP, DNS |
| 6 | Presentation | Data formatting, encryption/decryption, encoding | SSL/TLS, compression |
| 5 | Session | Connection lifecycle management | Session tokens, authentication |
| 4 | Transport | Data transfer control, error handling, retransmission | TCP, UDP |
| 3 | Network | Routing, addressing, traffic management | IP (IPv4, IPv6), ICMP, routing protocols |
| 2 | Data Link | Frame-to-frame delivery between adjacent nodes | MAC addresses, Ethernet, PPP |
| 1 | Physical | Electrical/radio signal transmission | Cables, wireless radio, bit synchronization |

## Encapsulation

**Encapsulation** is the process where each layer adds its own header information (and sometimes footer) to the data. As data moves down the stack, each layer wraps the previous layer's payload.

When data moves up the stack, each layer strips its header information before passing data to the layer above.

**Visual Example**: See `http-req-path.png` for HTTP request encapsulation path.

## Data Transformation Through Layers

- **Layer 4 (TCP)**: Accepts Layer 5 application data, adds TCP header, creates **segments** (or **datagrams**)
- **Layer 3 (IP)**: Accepts Layer 4 segments, adds IP header, creates **packets**
- **Layer 2 (Data Link)**: Accepts Layer 3 packets, adds header and footer, creates **frames**
  - Header: Translates IP address to MAC address using ARP
  - Footer: Frame Check Sequence (FCS) - checksum for error detection
- **Layer 1 (Physical)**: Receives Layer 2 frames as bits and transmits over physical medium

## TCP/IP Model (4 Layers)

The TCP/IP model is more practical and aligns with how modern networks function:

| Layer | TCP/IP | Corresponds to OSI |
|-------|--------|-------------------|
| 4 | Application | Layers 5-7 (Session, Presentation, Application) |
| 3 | Transport | Layer 4 (Transport) |
| 2 | Internet | Layer 3 (Network) |
| 1 | Link | Layers 1-2 (Physical, Data Link) |

### Layer Functions

**Application Layer**: 
- Interacts with software applications
- Handles high-level protocols: HTTP, HTTPS, FTP, SMTP, DNS

**Transport Layer**:
- Manages data transfer between nodes
- Ensures data integrity and error correction
- Implements flow control and retransmission of lost packets
- Primary protocols: TCP (reliable), UDP (fast, unreliable)

**Internet Layer**:
- Routes packets between source and destination nodes
- Handles logical addressing and traffic control
- Protocols: IPv4, IPv6, Border Gateway Protocol (BGP), ICMP

**Link Layer**:
- Combines OSI's Data Link and Physical layers
- Translates IP addresses to MAC addresses (ARP)
- Handles physical transmission of frames over network medium
- Works with hardware like network interfaces and cables