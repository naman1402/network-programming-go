package chapter11

import (
	"crypto/tls"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/net/http2"
)

// TestClientTLS demonstrates TLS client behavior with different configurations.
// It tests three scenarios:
// 1. Using httptest's default TLS client (with proper certificate handling)
// 2. Custom TLS client with strict certificate verification (should fail)
// 3. Custom TLS client with InsecureSkipVerify (bypasses certificate checks)
func TestClientTLS(t *testing.T) {
	// Create a test HTTPS server with automatic TLS setup
	// httptest generates a self-signed certificate for testing
	ts := httptest.NewTLSServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				// If request isn't over TLS, redirect to HTTPS
				if r.TLS == nil {
					u := "https://" + r.Host + r.RequestURI
					http.Redirect(w, r, u, http.StatusMovedPermanently)
					return
				}

				// TLS connection established, return success
				w.WriteHeader(http.StatusOK)
			},
		),
	)

	defer ts.Close()

	// Test 1: Use httptest's built-in client which trusts the test server's certificate
	resp, err := ts.Client().Get(ts.URL)
	if err != nil {
		t.Fatal(err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status %d; actual status %d", http.StatusOK, resp.StatusCode)
	}

	// Test 2: Create a custom HTTP transport with strict TLS configuration
	tp := &http.Transport{
		TLSClientConfig: &tls.Config{
			CurvePreferences: []tls.CurveID{tls.CurveP256}, // Use P-256 elliptic curve
			MinVersion:       tls.VersionTLS12,             // Require TLS 1.2 or higher
		},
	}

	// Enable HTTP/2 support on the transport
	err = http2.ConfigureTransport(tp)
	if err != nil {
		t.Fatal(err)
	}

	// Create a client with the custom transport
	client2 := &http.Client{Transport: tp}

	// This request should FAIL because the test server uses a self-signed certificate
	// that isn't in the system's trusted certificate store
	_, err = client2.Get(ts.URL)
	if err == nil || !strings.Contains(err.Error(), "certificate signed by unknown authority") {
		t.Errorf("expected TLS error; actual error: %v", err)
	}

	// Test 3: Bypass certificate verification (INSECURE - only for testing!)
	// InsecureSkipVerify disables certificate validation
	tp.TLSClientConfig.InsecureSkipVerify = true

	// Now the request should succeed even with the self-signed certificate
	resp, err = client2.Get(ts.URL)
	if err != nil {
		t.Fatal(err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status %d; actual status %d", http.StatusOK, resp.StatusCode)
	}
}

// TestClientTLSGoogle demonstrates making a real TLS connection to Google.
// This test verifies:
// - Establishing a TLS connection with a real-world server
// - Inspecting TLS connection state (version, cipher suite, certificate chain)
// - Working with trusted certificates from the system certificate store
func TestClientTLSGoogle(t *testing.T) {
	// Create a TLS connection to Google with a timeout
	conn, err := tls.DialWithDialer(
		&net.Dialer{Timeout: 30 * time.Second},
		"tcp",
		"www.google.com:443",
		&tls.Config{
			CurvePreferences: []tls.CurveID{tls.CurveP256}, // Prefer P-256 curve
			MinVersion:       tls.VersionTLS12,             // Require TLS 1.2+
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	// Get the TLS connection state to inspect negotiated parameters
	state := conn.ConnectionState()

	// Log TLS version (e.g., "TLS 1.3" if version is 0x0304)
	// VersionTLS10 = 0x0301, so subtract to get the minor version
	t.Logf("TLS 1.%d", state.Version-tls.VersionTLS10)

	// Log the negotiated cipher suite (e.g., "TLS_AES_128_GCM_SHA256")
	t.Logf("Cipher Suite: %s", tls.CipherSuiteName(state.CipherSuite))

	// Log the certificate issuer (e.g., "Google Trust Services")
	// VerifiedChains[0][0] is the leaf certificate (server's certificate)
	t.Logf("Issuer Organization: %s", state.VerifiedChains[0][0].Issuer.Organization[0])

	// Clean up the connection
	_ = conn.Close()
}
