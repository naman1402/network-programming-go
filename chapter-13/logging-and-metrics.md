# Chapter 13: Logging and Metrics

## Custom Loggers in Go

Beyond Go's standard `log` package, you can create custom logger instances tailored to your needs.

### Creating a Custom Logger

```go
func New(out io.Writer, prefix string, flag int) *Logger
```

**Parameters:**
- `out`: Where to write logs (file, stdout, stderr, network connection)
- `prefix`: String prepended to each log message
- `flag`: Formatting options (date, time, file, line number)

### Log Levels

Production applications typically need multiple log levels:

| Level | Purpose | Example Use Cases |
|-------|---------|-------------------|
| **DEBUG** | Detailed diagnostic info | Variable values, function calls |
| **INFO** | General informational messages | Server started, request completed |
| **WARN** | Warning messages | Deprecated API usage, retrying operation |
| **ERROR** | Error conditions | Failed database connection, invalid input |
| **FATAL** | Critical errors that require shutdown | Cannot bind to port, corrupted data |

### Example: Creating Multiple Log Levels

```go
var (
    DebugLogger = log.New(os.Stdout, "DEBUG: ", log.Ldate|log.Ltime|log.Lshortfile)
    InfoLogger  = log.New(os.Stdout, "INFO: ", log.Ldate|log.Ltime)
    ErrorLogger = log.New(os.Stderr, "ERROR: ", log.Ldate|log.Ltime|log.Lshortfile)
)

// Usage
InfoLogger.Println("Server started on port 8080")
ErrorLogger.Println("Failed to connect to database")
```

## Structured Logging with Zap

**Zap** is a high-performance, structured logger for Go designed for production use.

### Why Zap?

| Feature | Standard `log` | Zap |
|---------|---------------|-----|
| **Performance** | Moderate | Very fast |
| **Structured Fields** | No | Yes |
| **Log Levels** | Manual | Built-in |
| **JSON Output** | Manual | Built-in |
| **Type Safety** | No | Yes |
| **Zero Allocation** | No | Yes (production config) |

### Zap Example

```go
import "go.uber.org/zap"

// Development configuration (human-readable)
logger, _ := zap.NewDevelopment()
defer logger.Sync()

logger.Info("User logged in",
    zap.String("username", "alice"),
    zap.Int("user_id", 123),
    zap.Duration("request_time", 45*time.Millisecond),
)

// Production configuration (JSON output, optimized)
prodLogger, _ := zap.NewProduction()
prodLogger.Error("Database connection failed",
    zap.String("database", "users_db"),
    zap.Error(err),
)
```

### Structured Logging Benefits

- **Machine-parseable**: Easy to query logs with tools like Elasticsearch, Splunk
- **Consistent format**: Structured fields are always in the same format
- **Type-safe**: Compile-time checking of field types
- **Performance**: Faster than string formatting

## Instrumenting Your Code

**Instrumentation** is the process of collecting metrics to make inferences about the current state of your service.

### Common Metrics to Track

- **Duration** of each request-response loop
- **Size** of each request and response
- **Number** of connected clients
- **Latency** between your service and third-party APIs
- **Error rates** and types
- **Resource usage** (CPU, memory, goroutines)

### Purpose

Metrics help you:
- Detect performance bottlenecks
- Identify error patterns
- Predict capacity needs
- Set up alerts for anomalies
- Troubleshoot production issues

## Go Kit Metrics Package

**Go Kit** provides a vendor-agnostic metrics abstraction with support for various backends.

### Installation

```bash
go get github.com/go-kit/kit/metrics
go get github.com/go-kit/kit/metrics/prometheus
```

### Prometheus Adapter

Prometheus is a popular open-source monitoring system. Go Kit provides a Prometheus adapter for easy integration.

## Metric Types

### 1. Counters

**Counters** track values that only **increase** over time.

**Use Cases:**
- Request counts
- Error counts
- Completed task counts
- Total bytes sent/received
- Number of cache hits

**Characteristics:**
- Never decrease (except on reset)
- Monotonically increasing
- Can be reset to zero (e.g., on restart)

**Example:**
```go
// Prometheus counter
requestCounter := prometheus.NewCounterVec(
    prometheus.CounterOpts{
        Name: "http_requests_total",
        Help: "Total number of HTTP requests",
    },
    []string{"method", "endpoint", "status"},
)

// Increment the counter
requestCounter.WithLabelValues("GET", "/api/users", "200").Inc()
```

### 2. Gauges

**Gauges** track values that can **increase or decrease**.

**Use Cases:**
- Current memory usage
- Queue sizes
- Number of active connections
- CPU temperature
- Disk space available
- Number of goroutines

**Characteristics:**
- Can go up or down
- Represents current state
- Snapshot of a value at a point in time

**Example:**
```go
// Prometheus gauge
activeConnections := prometheus.NewGauge(
    prometheus.GaugeOpts{
        Name: "active_connections",
        Help: "Number of currently active connections",
    },
)

// Update the gauge
activeConnections.Set(42)    // Set to specific value
activeConnections.Inc()      // Increment by 1
activeConnections.Dec()      // Decrement by 1
activeConnections.Add(5)     // Add 5
activeConnections.Sub(3)     // Subtract 3
```

### 3. Histograms

**Histograms** sample observations and count them in configurable buckets.

**Use Cases:**
- Request duration distributions
- Response size distributions

**Example:**
```go
requestDuration := prometheus.NewHistogram(
    prometheus.HistogramOpts{
        Name: "http_request_duration_seconds",
        Help: "HTTP request duration in seconds",
        Buckets: []float64{0.1, 0.5, 1.0, 2.0, 5.0},
    },
)

// Record observation
start := time.Now()
// ... handle request ...
requestDuration.Observe(time.Since(start).Seconds())
```

### 4. Summaries

**Summaries** calculate configurable quantiles over a sliding time window.

**Use Cases:**
- Request latency percentiles (p50, p95, p99)
- Response sizes

## Metrics vs. Logs

| Aspect | Logs | Metrics |
|--------|------|---------|
| **Purpose** | Detailed events | Aggregated statistics |
| **Format** | Text or structured | Numeric time series |
| **Volume** | High (per-event) | Low (aggregated) |
| **Querying** | Text search | Mathematical operations |
| **Storage** | Large | Compact |
| **Use Case** | Debugging, auditing | Monitoring, alerting |

### When to Use Each

**Use Logs** when:
- You need detailed context about an event
- Debugging production issues
- Auditing user actions
- Tracking individual requests

**Use Metrics** when:
- You need aggregated statistics
- Setting up alerts for anomalies
- Monitoring system health
- Capacity planning

**Best Practice**: Use both! Logs for details, metrics for trends.

## Multi-Writer Pattern

The `SustainedMultiWriter` (see `writer.go`) allows you to write logs to multiple destinations simultaneously:

```go
// Write logs to both stdout and a file
logFile, _ := os.Create("app.log")
multiWriter := SustainedMultiWriter(os.Stdout, logFile)
logger := log.New(multiWriter, "APP: ", log.LstdFlags)

// Logs go to both stdout and the file
logger.Println("This appears in both places")
```

This is useful for:
- Logging to console **and** file simultaneously
- Sending logs to multiple log aggregation services
- Debugging while maintaining persistent logs

See `log_test.go` and `writer.go` for implementation details. 