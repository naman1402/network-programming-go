package chapter14

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// Google Cloud Functions Examples

// GCFRequest represents an incoming request to a Cloud Function
type GCFRequest struct {
	Name    string `json:"name"`
	Message string `json:"message,omitempty"`
}

// GCFResponse represents the response from a Cloud Function
type GCFResponse struct {
	Result string `json:"result"`
	Status string `json:"status"`
}

// HelloHTTP is a simple HTTP Cloud Function.
// Google Cloud Functions for HTTP use the standard http.HandlerFunc signature.
// This makes them compatible with any Go HTTP middleware and tooling.
//
// Function signature: func(w http.ResponseWriter, r *http.Request)
func HelloHTTP(w http.ResponseWriter, r *http.Request) {
	// Set response headers
	w.Header().Set("Content-Type", "application/json")

	// Only accept POST requests
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Only POST method is allowed",
		})
		return
	}

	// Parse request body
	var req GCFRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Invalid JSON in request body",
		})
		return
	}

	// Validate input
	if req.Name == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Name field is required",
		})
		return
	}

	// Process the request
	response := GCFResponse{
		Result: fmt.Sprintf("Hello, %s! Your message was received.", req.Name),
		Status: "success",
	}

	// Send response
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// ProcessData demonstrates a more complex Cloud Function with business logic
func ProcessData(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// CORS support for browser clients
	if r.Method == http.MethodOptions {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.WriteHeader(http.StatusNoContent)
		return
	}

	// Enable CORS
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// Parse request
	var req struct {
		Items []string `json:"items"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Invalid request format",
		})
		return
	}

	// Validate
	if len(req.Items) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Items array cannot be empty",
		})
		return
	}

	// Process items (example: count and return summary)
	result := map[string]interface{}{
		"count":     len(req.Items),
		"processed": true,
		"items":     req.Items,
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(result)
}

// PubSubMessage represents a Pub/Sub message
type PubSubMessage struct {
	Data       []byte            `json:"data"`
	Attributes map[string]string `json:"attributes"`
}

// MessagePublishedData represents the Pub/Sub event data
type MessagePublishedData struct {
	Message PubSubMessage `json:"message"`
}

// ProcessPubSubMessage demonstrates handling Pub/Sub events.
// This function is triggered automatically when messages are published to a topic.
//
// Note: This uses HTTP endpoint for Pub/Sub, which is the recommended approach
// for newer Cloud Functions.
func ProcessPubSubMessage(w http.ResponseWriter, r *http.Request) {
	// Parse Pub/Sub message
	var event MessagePublishedData
	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		http.Error(w, "Invalid Pub/Sub message", http.StatusBadRequest)
		return
	}

	// Decode the message data (base64 encoded)
	messageData := string(event.Message.Data)
	attributes := event.Message.Attributes

	// Log the message (in Cloud Functions, logs go to Cloud Logging)
	fmt.Printf("Received message: %s\n", messageData)
	fmt.Printf("Attributes: %v\n", attributes)

	// Process the message
	// Example use cases:
	// - Process background jobs
	// - Handle async tasks
	// - Trigger workflows
	// - Update databases

	// Acknowledge the message
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "Message processed successfully")
}

// HealthCheck provides a health check endpoint for monitoring
func HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "healthy",
		"service": "cloud-function",
		"version": "1.0.0",
	})
}

// ExampleGCFDeployment demonstrates the complete Cloud Functions deployment workflow
func ExampleGCFDeployment() {
	fmt.Println("Google Cloud Functions Deployment Steps:")
	fmt.Println()
	fmt.Println("1. Initialize gcloud:")
	fmt.Println("   gcloud init")
	fmt.Println("   gcloud auth login")
	fmt.Println()
	fmt.Println("2. Create a project:")
	fmt.Println("   gcloud projects create my-project-id")
	fmt.Println("   gcloud config set project my-project-id")
	fmt.Println()
	fmt.Println("3. Enable required APIs:")
	fmt.Println("   gcloud services enable cloudfunctions.googleapis.com")
	fmt.Println("   gcloud services enable cloudbuild.googleapis.com")
	fmt.Println()
	fmt.Println("4. Deploy the function:")
	fmt.Println("   gcloud functions deploy hello-function \\")
	fmt.Println("     --runtime go121 \\")
	fmt.Println("     --trigger-http \\")
	fmt.Println("     --entry-point HelloHTTP \\")
	fmt.Println("     --allow-unauthenticated")
	fmt.Println()
	fmt.Println("5. Test the function:")
	fmt.Println("   FUNCTION_URL=$(gcloud functions describe hello-function --format='value(httpsTrigger.url)')")
	fmt.Println("   curl -X POST $FUNCTION_URL \\")
	fmt.Println("     -H 'Content-Type: application/json' \\")
	fmt.Println("     -d '{\"name\":\"Alice\"}'")
	fmt.Println()
	fmt.Println("6. View logs:")
	fmt.Println("   gcloud functions logs read hello-function --limit 50")

	// Output:
	// Google Cloud Functions Deployment Steps:
	//
	// 1. Initialize gcloud:
	//    gcloud init
	//    gcloud auth login
	//
	// 2. Create a project:
	//    gcloud projects create my-project-id
	//    gcloud config set project my-project-id
	//
	// 3. Enable required APIs:
	//    gcloud services enable cloudfunctions.googleapis.com
	//    gcloud services enable cloudbuild.googleapis.com
	//
	// 4. Deploy the function:
	//    gcloud functions deploy hello-function \
	//      --runtime go121 \
	//      --trigger-http \
	//      --entry-point HelloHTTP \
	//      --allow-unauthenticated
	//
	// 5. Test the function:
	//    FUNCTION_URL=$(gcloud functions describe hello-function --format='value(httpsTrigger.url)')
	//    curl -X POST $FUNCTION_URL \
	//      -H 'Content-Type: application/json' \
	//      -d '{"name":"Alice"}'
	//
	// 6. View logs:
	//    gcloud functions logs read hello-function --limit 50
}

// ExampleCloudComparison shows a comparison between cloud platforms
func ExampleCloudComparison() {
	fmt.Println("Serverless Platform Comparison:")
	fmt.Println()
	fmt.Println("AWS Lambda:")
	fmt.Println("  - Max Execution: 15 minutes")
	fmt.Println("  - Free Tier: 1M requests/month")
	fmt.Println("  - Cold Start: ~100ms")
	fmt.Println("  - Best For: AWS ecosystem integration")
	fmt.Println()
	fmt.Println("Google Cloud Functions:")
	fmt.Println("  - Max Execution: 9 minutes")
	fmt.Println("  - Free Tier: 2M requests/month")
	fmt.Println("  - Cold Start: ~200ms")
	fmt.Println("  - Best For: Simpler deployment, GCP integration")
	fmt.Println()
	fmt.Println("Azure Functions:")
	fmt.Println("  - Max Execution: 10 minutes")
	fmt.Println("  - Free Tier: 1M requests/month")
	fmt.Println("  - Cold Start: ~150ms")
	fmt.Println("  - Best For: Microsoft ecosystem")

	// Output:
	// Serverless Platform Comparison:
	//
	// AWS Lambda:
	//   - Max Execution: 15 minutes
	//   - Free Tier: 1M requests/month
	//   - Cold Start: ~100ms
	//   - Best For: AWS ecosystem integration
	//
	// Google Cloud Functions:
	//   - Max Execution: 9 minutes
	//   - Free Tier: 2M requests/month
	//   - Cold Start: ~200ms
	//   - Best For: Simpler deployment, GCP integration
	//
	// Azure Functions:
	//   - Max Execution: 10 minutes
	//   - Free Tier: 1M requests/month
	//   - Cold Start: ~150ms
	//   - Best For: Microsoft ecosystem
}
