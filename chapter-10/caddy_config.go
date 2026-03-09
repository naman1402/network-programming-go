package chapter10

import (
	"encoding/json"
	"fmt"
)

// CaddyConfig represents a simplified Caddy server configuration.
// In production, you would use Caddy's actual configuration structs.
type CaddyConfig struct {
	Apps CaddyApps `json:"apps"`
}

// CaddyApps defines the applications/modules enabled in Caddy
type CaddyApps struct {
	HTTP HTTPApp `json:"http"`
}

// HTTPApp configures the HTTP server application
type HTTPApp struct {
	Servers map[string]Server `json:"servers"`
}

// Server represents a single HTTP server instance
type Server struct {
	Listen []string `json:"listen"` // Addresses to listen on
	Routes []Route  `json:"routes"` // Request routing rules
}

// Route defines how to handle incoming requests
type Route struct {
	Match    []Match   `json:"match"`              // Conditions to match requests
	Handle   []Handler `json:"handle"`             // Actions to take when matched
	Terminal bool      `json:"terminal,omitempty"` // Stop processing after this route
}

// Match defines request matching criteria
type Match struct {
	Host []string `json:"host,omitempty"` // Match specific hostnames
	Path []string `json:"path,omitempty"` // Match specific paths
}

// Handler defines an action to take on a request
type Handler struct {
	Handler    string `json:"handler"`               // Handler type (e.g., "static_response")
	Body       string `json:"body,omitempty"`        // Response body
	StatusCode int    `json:"status_code,omitempty"` // HTTP status code
}

// ExampleBasicConfig demonstrates creating a basic Caddy configuration in Go
// that serves a simple "Hello, World!" response on port 8080.
func ExampleBasicConfig() {
	// Create a simple server configuration
	config := CaddyConfig{
		Apps: CaddyApps{
			HTTP: HTTPApp{
				Servers: map[string]Server{
					"example": {
						Listen: []string{":8080"},
						Routes: []Route{
							{
								Match: []Match{
									{
										Host: []string{"localhost"},
										Path: []string{"/hello"},
									},
								},
								Handle: []Handler{
									{
										Handler:    "static_response",
										Body:       "Hello, World!",
										StatusCode: 200,
									},
								},
								Terminal: true,
							},
						},
					},
				},
			},
		},
	}

	// Marshal the configuration to JSON
	configJSON, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		fmt.Printf("Error marshaling config: %v\n", err)
		return
	}

	fmt.Println("Caddy JSON Configuration:")
	fmt.Println(string(configJSON))

	// Output:
	// Caddy JSON Configuration:
	// {
	//   "apps": {
	//     "http": {
	//       "servers": {
	//         "example": {
	//           "listen": [
	//             ":8080"
	//           ],
	//           "routes": [
	//             {
	//               "match": [
	//                 {
	//                   "host": [
	//                     "localhost"
	//                   ],
	//                   "path": [
	//                     "/hello"
	//                   ]
	//                 }
	//               ],
	//               "handle": [
	//                 {
	//                   "handler": "static_response",
	//                   "body": "Hello, World!",
	//                   "status_code": 200
	//                 }
	//               ],
	//               "terminal": true
	//             }
	//           ]
	//         }
	//       }
	//     }
	//   }
	// }
}

// CaddyfileExample demonstrates what the equivalent Caddyfile would look like
// for the same configuration. Caddyfile is much more readable than JSON.
func CaddyfileExample() string {
	return `
# Simple Caddyfile example
localhost:8080 {
	# Automatic HTTPS (disabled for localhost)
	# Caddy would automatically get certificates for real domains
	
	# Route for /hello endpoint
	route /hello {
		respond "Hello, World!" 200
	}
	
	# Serve static files from the current directory
	file_server
}

# Example with reverse proxy
example.com {
	# Caddy automatically enables HTTPS and gets certificates
	
	# Proxy API requests to backend
	reverse_proxy /api/* localhost:3000
	
	# Serve static files for everything else
	root * /var/www/html
	file_server
}
`
}
