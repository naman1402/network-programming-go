# Chapter 2: Resource Location and Traffic Routing

## IP Addresses

**IP (Internet Protocol)** is a set of rules that dictate the format of data sent over the internet. IP addresses uniquely identify nodes on a network at the internet layer.

### IPv4

- **Size**: 32 bits (4 octets of 8 bits each)
- **Format**: Decimal notation (0-255 per octet), written as `a.b.c.d` (e.g., `192.168.1.1`)
- **Components**: 
  - **Network ID** (like a zip code): Identifies the group/subnet
  - **Host ID** (like a street address): Identifies specific device within that network
  
**Example**: For addresses `10.0.1.1`, `10.0.1.2`, `10.0.1.3` — all share network ID `10.0.0.0`

**Network Prefix**: In a `/8` network (8-bit prefix), first 8 bits are network ID, last 24 bits are host ID.

### Subnetting

**Subnets** divide large networks into smaller subnetworks. Allows logical grouping:
- Separate public-facing servers from private services
- Better organization and security
- Same network ID, different ranges

### CIDR (Classless Inter-Domain Routing)

CIDR notation specifies network prefix length after a slash.

**Example**: `192.168.0.0/16`
- First 16 bits (`192.168`) = Network ID
- `192.168.0.0` = Network address
- `192.168.255.255` = Broadcast address (last address in subnet)
- Remaining 16 bits available for host addresses

## Ports and Sockets

**Ports** multiplex multiple data transmissions on TCP/UDP, allowing multiple applications to communicate simultaneously.

**Multiplexing** (outgoing): Directs multiple application data streams onto the network
**Demultiplexing** (incoming): Separates incoming network data to correct applications

**Socket Address** = IP Address + Port Number (e.g., `192.168.1.1:8080`)

## Network Address Translation (NAT)

**NAT** allows multiple nodes to share a single public IPv4 address, reducing address consumption.

**Components**: Firewalls, load balancers, routers track incoming and outgoing traffic, routing responses back to correct internal device.

**Use cases**: 
- Private networks behind a router
- Server load balancing
- Traffic filtering

## Communication Types

**Unicasting**: Send packets from one IP address to another (one-to-one)

**Multicasting**: Send single message to a group of nodes (one-to-many) — efficient for streaming

**Broadcasting**: Concurrently deliver message to all IP addresses in a network. Send packet to broadcast address (one-to-all)

## IPv6

Developed to overcome IPv4 address shortage.

- **Size**: 128 bits (2^128 addresses — far more than IPv4)
- **Format**: Hexadecimal notation (e.g., `2001:0db8:85a3::8a2e:0370:7334`)
- **Components**:
  - First 48 bits: **Global Routing Prefix** (identifies network provider)
  - Next 16 bits: **Subnet ID** (local network identifier)
  - Last 64 bits: **Interface ID** (unique device identifier)

### Advantages over IPv4

- **Simplified header format**: More efficient routing
- **Stateless Address Autoconfiguration (SLAAC)**: Nodes can automatically configure IPv6 addresses without DHCP, reducing administrative overhead
- **Built-in security**: IPSec integrated
- **Better multicast support**

## ICMP (Internet Control Message Protocol)

**ICMP** is used by network devices (routers, hosts) to send error messages and operational information about success/failure of communication.

- **ICMPv4**: Works with IPv4
- **ICMPv6**: Works with IPv6

**Common uses**:
- `ping`: Check host reachability
- `traceroute`: Display path to destination
- Report unreachable hosts/networks
- Signal packet fragmentation issues

## Internet Traffic Routing

**Routing** determines the path packets take from source to destination.

**Intermediate nodes** (routers, firewalls) forward packets based on:
- Destination IP address
- Routing tables (predefined paths)
- Network policies

**Routing Protocols**: BGP, OSPF, RIP determine optimal paths dynamically.

## Name and Address Resolution (DNS)

**DNS (Domain Name System)** translates human-readable domain names into IP addresses.

**Purpose**: 
- Humans remember names (google.com) better than IP addresses (142.251.41.14)
- Allows services to move without users noticing (IP changes, domain stays same)

**Process**:
1. User requests domain name (e.g., example.com)
2. DNS resolver queries DNS servers
3. Returns corresponding IP address
4. Connection established to IP address 