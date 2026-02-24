# Chapter 8: HTTP Clients

## What is HTTP?

**HTTP (HyperText Transfer Protocol)** is an **application layer protocol** used by the World Wide Web for communication between clients and servers.

### Key Characteristics

- **Sessionless**: Each request is independent; server doesn't maintain state between requests
- **Client-Server Protocol**: Client initiates requests, server responds
- **Transport**: Uses **TCP** as its transport layer protocol
- **Text-based**: Human-readable protocol (though modern versions support binary)

## HTTP Request Structure

An **HTTP request** is a message sent from a client to a web server asking for a specific resource.

### Components

1. **Method**: The action to perform (GET, POST, PUT, DELETE, etc.)
2. **Target Resource**: The URL or path to the resource
3. **Headers**: Metadata about the request (content type, authentication, etc.)
4. **Body**: Optional payload containing data (for POST, PUT, PATCH)

### Creating Requests in Go

Go's `net/http` package makes it simple to create requests:

```go
// Simple GET request
resp, err := http.Get("https://example.com")

// Custom request with method and URL
req, err := http.NewRequest("GET", "https://example.com", nil)
```

## HTTP Methods

| Method | Purpose | Changes Server State? | Has Body? |
|--------|---------|----------------------|-----------|
| **GET** | Fetch data from server | No | No |
| **HEAD** | Get headers only (no body in response) | No | No |
| **POST** | Submit data to server | Yes | Yes |
| **PUT** | Replace entire resource | Yes | Yes |
| **PATCH** | Partial update to resource | Yes | Yes |
| **DELETE** | Remove resource from server | Yes | Optional |
| **OPTIONS** | Query what methods a resource supports | No | No |
| **CONNECT** | Establish tunnel for HTTPS | Yes | No |
| **TRACE** | Echo request back (debugging) | No | No |

### Method Details

**GET**: 
- Retrieve data without modifying server state
- Should be idempotent (repeatable without side effects)
- Most common HTTP method

**HEAD**: 
- Like GET, but server excludes the response body
- Useful for checking if resource exists or getting metadata
- Example: Check file size before downloading

**POST**: 
- Submit data to be processed (form submissions, file uploads)
- Data included in request body
- May create new resources or trigger actions

**PUT**: 
- Replace an entire resource
- If resource doesn't exist, may create it
- Idempotent (repeating same PUT has same effect)

**PATCH**: 
- Apply partial modifications to a resource
- Only sends changed fields, leaving rest unchanged
- More efficient than PUT for small updates

**DELETE**: 
- Remove the target resource from the server
- Should be idempotent

**OPTIONS**: 
- Ask server what HTTP methods are supported for a resource
- Response includes `Allow` header with permitted methods

**CONNECT**: 
- Establish a TCP tunnel to the destination
- Used for HTTPS proxying
- Proxies data between client and destination

**TRACE**: 
- Echo the request back to the client
- Debugging tool to see what intermediaries modify
- Often disabled for security reasons

## HTTP Response Status Codes

Status codes indicate the result of the request:

### 2xx Success
- **200 OK**: Request succeeded, resource returned
- **201 Created**: New resource successfully created
- **204 No Content**: Success, but no content in response body

### 3xx Redirection
- **304 Not Modified**: Resource hasn't changed since last request (caching)

### 4xx Client Errors
- **400 Bad Request**: Malformed request syntax
- **401 Unauthorized**: Authentication required
- **403 Forbidden**: Server refuses to authorize (even with auth)
- **404 Not Found**: Resource doesn't exist
- **405 Method Not Allowed**: HTTP method not supported for resource
- **429 Too Many Requests**: Rate limit exceeded

### 5xx Server Errors
- **500 Internal Server Error**: Generic server-side error
- **502 Bad Gateway**: Invalid response from upstream server
- **503 Service Unavailable**: Server temporarily can't handle request
- **504 Gateway Timeout**: Upstream server didn't respond in time

## Request Headers

Headers provide metadata about the request:

**Common Request Headers**:
- `Content-Type`: Format of request body (e.g., `application/json`)
- `Accept`: Formats client can handle in response
- `Authorization`: Credentials for authentication
- `User-Agent`: Information about client software
- `Content-Length`: Size of request body in bytes

**Example**:
```
Content-Type: application/json
Authorization: Bearer token123
User-Agent: MyApp/1.0
```

## Request Body

The **request body** contains the payload for methods like POST, PUT, and PATCH:

- JSON data for APIs
- Form data for web forms
- File uploads
- Binary data

GET and HEAD requests typically don't have a body.
