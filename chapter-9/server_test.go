package chapter9

import (
	"bytes"
	"fmt"
	"io"
	"io/ioutil"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/awoodbeck/gnp/ch09/handlers"
)

// TestSimpleHTTPServer demonstrates how to test an HTTP server by:
// 1. Creating a configured server with timeouts and middleware
// 2. Starting the server in a goroutine
// 3. Sending various HTTP requests and validating responses
// 4. Testing different HTTP methods and their expected behaviors
func TestSimpleHTTPServer(t *testing.T) {
	// Configure the HTTP server with appropriate timeouts
	server := &http.Server{
		Addr: "127.0.0.1:8081",
		// Wrap handler with timeout middleware (2 minute timeout)
		Handler: http.TimeoutHandler(
			handlers.DefaultHandler(), 2*time.Minute, ""),
		IdleTimeout:       5 * time.Minute, // Keep-alive connections timeout
		ReadHeaderTimeout: time.Minute,     // Prevent slow-read attacks
	}

	// Create a TCP listener on the specified address
	l, err := net.Listen("tcp", server.Addr)
	if err != nil {
		t.Fatal(err)
	}

	// Start the HTTP server in a background goroutine
	go func() {
		err := server.Serve(l)
		// Only report errors that aren't from normal server closure
		if err != http.ErrServerClosed {
			t.Error(err)
		}
	}()

	// Define test cases for different HTTP methods and expected responses
	testCases := []struct {
		method   string
		body     io.Reader
		code     int    // Expected HTTP status code
		response string // Expected response body
	}{
		// GET request should return a friendly greeting
		{http.MethodGet, nil, http.StatusOK, "Hello, friend!"},
		// POST request should echo the sanitized (HTML-escaped) input
		{http.MethodPost, bytes.NewBufferString("<world>"), http.StatusOK, "hello, &lt;world&gt;!"},
		// HEAD request should be rejected (method not allowed)
		{http.MethodHead, nil, http.StatusMethodNotAllowed, ""},
	}

	// Create an HTTP client for testing
	client := new(http.Client)
	path := fmt.Sprintf("http://%s/", server.Addr)

	// Execute each test case
	for i, c := range testCases {
		// Create a new HTTP request with the specified method and body
		r, err := http.NewRequest(c.method, path, c.body)
		if err != nil {
			t.Errorf("%d: %v", i, err)
			continue
		}

		// Send the request and get the response
		resp, err := client.Do(r)
		if err != nil {
			t.Errorf("%d: %v", i, err)
			continue
		}

		// Verify the response status code matches expectation
		if resp.StatusCode != c.code {
			t.Errorf("%d: unexpected status code %q", i, resp.Status)
		}

		// Read the response body
		b, err := ioutil.ReadAll(resp.Body)
		if err != nil {
			t.Errorf("%d: %v", i, err)
			continue
		}

		// Always close the response body
		_ = resp.Body.Close()

		// Verify the response body matches expectation
		if c.response != string(b) {
			t.Errorf("%d: expected %q, actual %q", i, c.response, b)
		}

		// Shut down the server after each test iteration
		if err := server.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
