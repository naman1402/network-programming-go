package chapter8

import (
	"bytes"
	"encoding/json"
	"io"
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"testing"
)

// User represents a simple user data structure for testing JSON encoding/decoding.
type User struct {
	First string
	Last  string
}

// handlePostUser creates an HTTP handler that accepts POST requests with JSON user data.
// It validates the HTTP method, decodes the JSON payload, and returns appropriate status codes.
func handlePostUser(t *testing.T) func(http.ResponseWriter, *http.Request) {
	// Return a handler function
	return func(w http.ResponseWriter, r *http.Request) {
		// Always close and drain the request body to enable HTTP keep-alive and connection reuse
		// This is a best practice for HTTP handlers
		defer func(r io.ReadCloser) {
			_, _ = io.Copy(ioutil.Discard, r)
			_ = r.Close()
		}(r.Body)

		// Validate HTTP method: only POST is allowed
		if r.Method != http.MethodPost {
			http.Error(w, "", http.StatusMethodNotAllowed)
			return
		}

		// Decode JSON body into User struct
		var u User
		err := json.NewDecoder(r.Body).Decode(&u)
		if err != nil {
			t.Error(err)
			http.Error(w, "decode failed", http.StatusBadRequest)
			return
		}

		// Respond with 202 Accepted to indicate successful receipt
		// 202 means request accepted but processing may not be complete
		w.WriteHeader(http.StatusAccepted)
	}
}

// TestPostUser tests the POST user handler with different HTTP methods.
// Demonstrates:
// - Creating a test HTTP server with httptest
// - Sending GET request (should fail with 405 Method Not Allowed)
// - Encoding JSON payload with json.Encoder
// - Sending POST request with JSON body (should succeed with 202 Accepted)
func TestPostUser(t *testing.T) {
	// Create a test HTTP server with the handler function
	ts := httptest.NewServer(http.HandlerFunc(handlePostUser(t)))
	defer ts.Close() // Ensure server is closed after test

	// Test 1: Send GET request (should be rejected with 405 Method Not Allowed)
	resp, err := http.Get(ts.URL)
	if err != nil {
		t.Fatal(err)
	}

	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("expected status %d; actual status %d", http.StatusMethodNotAllowed, resp.StatusCode)
	}

	// Test 2: Send POST request with JSON user data
	// Create a buffer to hold the JSON-encoded user data
	buf := new(bytes.Buffer)
	u := User{First: "Jane", Last: "Smith"}

	// Encode User struct into JSON and write to buffer
	err = json.NewEncoder(buf).Encode(&u)
	if err != nil {
		t.Fatal(err)
	}

	// Send POST request with JSON payload and Content-Type header
	resp, err = http.Post(ts.URL, "application/json", buf)
	if err != nil {
		t.Fatal(err)
	}

	// Verify response status is 202 Accepted
	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf("expected status %d; actual status %d", http.StatusAccepted, resp.StatusCode)
	}

	_ = resp.Body.Close()
}
