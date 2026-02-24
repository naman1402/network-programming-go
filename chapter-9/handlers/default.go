package handlers

import (
	"html/template"
	"io"
	"io/ioutil"
	"net/http"
)

// t is a pre-compiled HTML template that renders "Hello, {{.}}!"
// template.Must panics if template parsing fails, ensuring errors are caught at startup
var t = template.Must(template.New("hello").Parse("Hello, {{.}}!"))

// DefaultHandler returns an HTTP handler that responds with personalized greetings.
// - GET requests: Returns "Hello, friend!"
// - POST requests: Returns "Hello, <request_body>!" (HTML-escaped for safety)
// - Other methods: Returns 405 Method Not Allowed
func DefaultHandler() http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			// Always close and drain request body to enable HTTP connection reuse
			// This is critical for HTTP keep-alive and connection pooling
			defer func(r io.ReadCloser) {
				_, _ = io.Copy(ioutil.Discard, r)
				_ = r.Close()
			}(r.Body)

			var b []byte

			// Handle different HTTP methods
			switch r.Method {
			case http.MethodGet:
				// GET: Use default greeting "friend"
				b = []byte("friend")

			case http.MethodPost:
				// POST: Read body and use it as the name in the greeting
				var err error
				b, err = ioutil.ReadAll(r.Body)
				if err != nil {
					http.Error(w, "Internal server error", http.StatusInternalServerError)
					return
				}

			default:
				// All other methods are not supported
				http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
				return
			}

			// Execute template with the name (automatically HTML-escapes to prevent XSS)
			// For example, "<world>" becomes "&lt;world&gt;"
			_ = t.Execute(w, string(b))
		},
	)
}
