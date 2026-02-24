# Chapter 9: Building HTTP Services

## HTTP Server Architecture

An HTTP server consists of three main components:

1. **Handlers**: Process requests and generate responses
2. **Middleware**: Modify requests/responses or perform auxiliary tasks
3. **Multiplexer (Mux)**: Routes requests to appropriate handlers

### Request Flow

```
Client Request → Multiplexer → Middleware Chain → Handler → Response
```

The multiplexer receives the client's request and determines which handler should process it. Before reaching the handler, the request may pass through one or more middleware layers for logging, authentication, access control, etc.

## HTTPS vs HTTP

**HTTP traffic is plaintext by default** - anyone can intercept and read it.

**HTTPS = HTTP + TLS encryption** - Encrypts traffic to protect sensitive data.

### Enabling HTTPS in Go

```go
// Start HTTPS server with TLS certificate and key
go func() {
    err := srv.ServeTLS(l, "cert.pem", "key.pem")
    if err != http.ErrServerClosed {
        t.Error(err)
    }
}()
```

**Requirements**:
- `cert.pem`: TLS certificate (public key)
- `key.pem`: Private key

**Production**: Use certificates from trusted Certificate Authorities (Let's Encrypt, etc.)
**Development**: Can use self-signed certificates for testing

## Handlers

**Handlers** are objects that implement the `http.Handler` interface. They read client requests and write responses.

### http.Handler Interface

```go
type Handler interface {
    ServeHTTP(http.ResponseWriter, *http.Request)
}
```

Any type that implements `ServeHTTP` can be used as a handler.

### Creating a Handler with HandlerFunc

```go
handler := http.HandlerFunc(
    func(w http.ResponseWriter, r *http.Request) {
        _, _ = w.Write([]byte("hello world!"))
    },
)
```

**http.HandlerFunc** is a type adapter that converts a function into a Handler.

### Handler Responsibilities

1. **Read the request**: Parse method, URL, headers, body
2. **Process the request**: Business logic, database queries, etc.
3. **Write the response**: Status code, headers, body
4. **Close request body**: Drain and close to enable connection reuse

## Middleware

**Middleware** are reusable functions that wrap handlers to modify behavior or add functionality.

### Middleware Signature

```go
func(http.Handler) http.Handler
```

Middleware accepts a handler and returns a new handler that wraps the original.

### Middleware Pattern

```go
func Middleware(next http.Handler) http.Handler {
    return http.HandlerFunc(
        func(w http.ResponseWriter, r *http.Request) {
            // Pre-processing: runs BEFORE next handler
            if r.Method == http.MethodTrace {
                http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
                return
            }

            w.Header().Set("X-Content-Type-Options", "nosniff")
            start := time.Now()
            
            // Call the next handler in the chain
            next.ServeHTTP(w, r)
            
            // Post-processing: runs AFTER next handler
            log.Printf("Next handler duration: %v", time.Now().Sub(start))
        },
    )
}
```

### Common Middleware Use Cases

- **Logging**: Record request/response details
- **Authentication**: Verify user identity
- **Authorization**: Check user permissions
- **Rate limiting**: Prevent abuse
- **Compression**: Gzip response bodies
- **CORS**: Handle cross-origin requests
- **Timeout**: Set time limits on request processing
- **Metrics**: Collect performance data

### Chaining Middleware

Apply multiple middleware in order:

```go
handler = loggingMiddleware(
    authMiddleware(
        rateLimitMiddleware(
            actualHandler,
        ),
    ),
)
```

Execution order: Logging → Auth → Rate Limit → Handler

## Multiplexer (Router)

The **multiplexer** (or router) routes requests to different handlers based on the request's **URL path** and **HTTP method**.

### Default ServeMux

```go
http.HandleFunc("/", homeHandler)
http.HandleFunc("/api/users", usersHandler)
http.ListenAndServe(":8080", nil) // Uses default ServeMux
```

### Custom ServeMux

```go
mux := http.NewServeMux()
mux.HandleFunc("/", homeHandler)
mux.HandleFunc("/api/users", usersHandler)
http.ListenAndServe(":8080", mux)
```

### Third-Party Routers

Popular alternatives with more features:
- **gorilla/mux**: Path parameters, regex matching
- **chi**: Lightweight, composable
- **httprouter**: High performance, minimal allocations
- **gin**: Full-featured web framework

## Server Configuration

Configure timeouts and limits for production:

```go
server := &http.Server{
    Addr:              "127.0.0.1:8080",
    Handler:           handler,
    ReadTimeout:       10 * time.Second,   // Time to read request
    ReadHeaderTimeout: 5 * time.Second,    // Time to read headers
    WriteTimeout:      10 * time.Second,   // Time to write response
    IdleTimeout:       60 * time.Second,   // Keep-alive timeout
    MaxHeaderBytes:    1 << 20,            // 1 MB max header size
}
```

**Why set timeouts?**
- Prevent slow clients from exhausting server resources
- Protect against slowloris attacks
- Free up connections for other clients

## Best Practices

1. **Always drain and close request body**: Enables connection reuse
   ```go
   defer func(r io.ReadCloser) {
       _, _ = io.Copy(ioutil.Discard, r)
       _ = r.Close()
   }(r.Body)
   ```

2. **Set appropriate timeouts**: Prevent resource exhaustion

3. **Use middleware for cross-cutting concerns**: Keep handlers focused

4. **Return proper status codes**: Make debugging easier

5. **Handle errors gracefully**: Don't leak internal details

6. **Use context for cancellation**: Propagate request cancellation

7. **Log important events**: But avoid logging sensitive data

