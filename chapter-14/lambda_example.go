package chapter14

import (
	"context"
	"encoding/json"
	"fmt"
)

// AWS Lambda Example

// LambdaRequest represents an incoming request to a Lambda function.
// Lambda automatically deserializes JSON payloads into this struct.
type LambdaRequest struct {
	Name   string `json:"name"`
	Action string `json:"action,omitempty"`
}

// LambdaResponse represents the response from a Lambda function.
// Lambda automatically serializes this struct to JSON.
type LambdaResponse struct {
	Message    string `json:"message"`
	StatusCode int    `json:"statusCode"`
}

// LambdaError represents an error response
type LambdaError struct {
	Error string `json:"error"`
}

// SimpleLambdaHandler demonstrates a basic Lambda function signature.
// Lambda functions in Go use this pattern:
// func handler(ctx context.Context, event EventType) (ResponseType, error)
//
// The context provides:
// - Request ID for tracing
// - Remaining execution time
// - Cognito identity (for authenticated requests)
func SimpleLambdaHandler(ctx context.Context, request LambdaRequest) (LambdaResponse, error) {
	// The context contains metadata about the Lambda invocation
	// You can use it for logging, tracing, and checking timeouts

	// Simple validation
	if request.Name == "" {
		return LambdaResponse{
			Message:    "Name is required",
			StatusCode: 400,
		}, fmt.Errorf("validation failed: name is empty")
	}

	// Process the request
	message := fmt.Sprintf("Hello, %s! Lambda processed your request.", request.Name)

	// Return success response
	return LambdaResponse{
		Message:    message,
		StatusCode: 200,
	}, nil
}

// HTTPLambdaHandler demonstrates handling API Gateway proxy events.
// When Lambda is behind API Gateway, it receives an APIGatewayProxyRequest
// and must return an APIGatewayProxyResponse.
type APIGatewayProxyRequest struct {
	HTTPMethod string            `json:"httpMethod"`
	Path       string            `json:"path"`
	Headers    map[string]string `json:"headers"`
	Body       string            `json:"body"`
}

type APIGatewayProxyResponse struct {
	StatusCode int               `json:"statusCode"`
	Headers    map[string]string `json:"headers"`
	Body       string            `json:"body"`
}

// HTTPLambdaHandler handles HTTP requests from API Gateway
func HTTPLambdaHandler(ctx context.Context, request APIGatewayProxyRequest) (APIGatewayProxyResponse, error) {
	// Set CORS headers for browser clients
	headers := map[string]string{
		"Content-Type":                "application/json",
		"Access-Control-Allow-Origin": "*",
	}

	// Only accept POST requests
	if request.HTTPMethod != "POST" {
		return APIGatewayProxyResponse{
			StatusCode: 405,
			Headers:    headers,
			Body:       `{"error":"Method not allowed"}`,
		}, nil
	}

	// Parse request body
	var req LambdaRequest
	if err := json.Unmarshal([]byte(request.Body), &req); err != nil {
		return APIGatewayProxyResponse{
			StatusCode: 400,
			Headers:    headers,
			Body:       `{"error":"Invalid JSON"}`,
		}, nil
	}

	// Process request
	response := LambdaResponse{
		Message:    fmt.Sprintf("Hello, %s!", req.Name),
		StatusCode: 200,
	}

	// Serialize response
	responseBody, _ := json.Marshal(response)

	return APIGatewayProxyResponse{
		StatusCode: 200,
		Headers:    headers,
		Body:       string(responseBody),
	}, nil
}

// S3Event represents an S3 event notification
type S3Event struct {
	Records []S3EventRecord `json:"Records"`
}

type S3EventRecord struct {
	EventName string   `json:"eventName"`
	S3        S3Entity `json:"s3"`
}

type S3Entity struct {
	Bucket S3Bucket `json:"bucket"`
	Object S3Object `json:"object"`
}

type S3Bucket struct {
	Name string `json:"name"`
}

type S3Object struct {
	Key  string `json:"key"`
	Size int64  `json:"size"`
}

// S3EventHandler demonstrates processing S3 events (file uploads, deletions).
// This Lambda is triggered automatically when files are added to S3.
func S3EventHandler(ctx context.Context, event S3Event) error {
	// Process each S3 event record
	for _, record := range event.Records {
		bucket := record.S3.Bucket.Name
		key := record.S3.Object.Key
		size := record.S3.Object.Size
		eventName := record.EventName

		// Log the event (in Lambda, logs go to CloudWatch)
		fmt.Printf("Event: %s, Bucket: %s, Key: %s, Size: %d bytes\n",
			eventName, bucket, key, size)

		// Example processing:
		// - Generate thumbnail for images
		// - Extract text from PDFs
		// - Validate file format
		// - Update database with file metadata

		// In real implementation, you would:
		// 1. Download file from S3
		// 2. Process it
		// 3. Upload results back to S3 or database
	}

	return nil
}

// ExampleLambdaDeployment demonstrates the complete Lambda deployment workflow
func ExampleLambdaDeployment() {
	fmt.Println("AWS Lambda Deployment Steps:")
	fmt.Println()
	fmt.Println("1. Build for Linux:")
	fmt.Println("   GOOS=linux GOARCH=amd64 go build -o main main.go")
	fmt.Println()
	fmt.Println("2. Create deployment package:")
	fmt.Println("   zip function.zip main")
	fmt.Println()
	fmt.Println("3. Deploy to Lambda:")
	fmt.Println("   aws lambda create-function \\")
	fmt.Println("     --function-name my-function \\")
	fmt.Println("     --runtime go1.x \\")
	fmt.Println("     --role arn:aws:iam::ACCOUNT_ID:role/lambda-role \\")
	fmt.Println("     --handler main \\")
	fmt.Println("     --zip-file fileb://function.zip")
	fmt.Println()
	fmt.Println("4. Test the function:")
	fmt.Println("   aws lambda invoke \\")
	fmt.Println("     --function-name my-function \\")
	fmt.Println("     --payload '{\"name\":\"Alice\"}' \\")
	fmt.Println("     response.json")
	fmt.Println()
	fmt.Println("5. View logs:")
	fmt.Println("   aws logs tail /aws/lambda/my-function --follow")

	// Output:
	// AWS Lambda Deployment Steps:
	//
	// 1. Build for Linux:
	//    GOOS=linux GOARCH=amd64 go build -o main main.go
	//
	// 2. Create deployment package:
	//    zip function.zip main
	//
	// 3. Deploy to Lambda:
	//    aws lambda create-function \
	//      --function-name my-function \
	//      --runtime go1.x \
	//      --role arn:aws:iam::ACCOUNT_ID:role/lambda-role \
	//      --handler main \
	//      --zip-file fileb://function.zip
	//
	// 4. Test the function:
	//    aws lambda invoke \
	//      --function-name my-function \
	//      --payload '{"name":"Alice"}' \
	//      response.json
	//
	// 5. View logs:
	//    aws logs tail /aws/lambda/my-function --follow
}
