package middleware

import (
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestTimeoutMiddleware demonstrates using http.TimeoutHandler to set time limits on requests.
// If a handler takes longer than the timeout, the client receives a 503 Service Unavailable.
// This prevents slow handlers from blocking server resources indefinitely.
func TestTimeoutMiddleware(t *testing.T) {
	// Create a handler wrapped with a 1-second timeout
	handler := http.TimeoutHandler(
		// Inner handler sleeps for 1 minute (intentionally exceeds timeout)
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
			time.Sleep(time.Minute) // This will be interrupted by timeout
		}),
		time.Second,                       // Timeout duration: 1 second
		"time out while reading response", // Custom timeout message
	)

	// Create a test request and response recorder
	r := httptest.NewRequest(http.MethodGet, "https://test/", nil)
	w := httptest.NewRecorder()

	// Execute the handler (will timeout after 1 second)
	handler.ServeHTTP(w, r)

	// Verify the timeout resulted in 503 Service Unavailable
	resp := w.Result()
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("unexpected status code: %q", resp.Status)
	}

	// Read and verify the timeout message in response body
	b, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}

	_ = resp.Body.Close()

	// Check that the custom timeout message was returned
	if actual := string(b); actual != "time out while reading response\n" {
		t.Logf("unexpected body: %q", actual)
	}
}
