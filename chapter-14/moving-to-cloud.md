# Chapter 14: Moving to the Cloud

## Overview

Cloud platforms enable you to deploy and scale Go applications without managing infrastructure. This chapter covers **serverless computing** - where you write code and the cloud provider handles deployment, scaling, and infrastructure management.

## Serverless Computing

**Serverless** doesn't mean "no servers" - it means you don't manage servers. The cloud provider:
- Provisions compute resources automatically
- Scales based on demand (including to zero)
- Charges only for actual usage (pay-per-execution)
- Handles availability and fault tolerance

### Benefits

| Benefit | Description |
|---------|-------------|
| **No Infrastructure Management** | No servers to provision, patch, or maintain |
| **Automatic Scaling** | Scales from 0 to millions of requests |
| **Cost Efficient** | Pay only for execution time |
| **High Availability** | Built-in redundancy and failover |
| **Fast Deployment** | Deploy code in seconds |

### Trade-offs

| Consideration | Impact |
|--------------|--------|
| **Cold Starts** | First invocation may be slower |
| **Execution Limits** | Timeouts (typically 15 minutes max) |
| **Statelessness** | No persistent state between invocations |
| **Vendor Lock-in** | Platform-specific APIs |

## AWS Lambda

**AWS Lambda** is Amazon's serverless platform with first-class Go support.

### Key Features

- **Event-driven**: Triggered by HTTP requests, S3 uploads, DynamoDB changes, etc.
- **Auto-scaling**: Handles 1 to millions of concurrent executions
- **Pay-per-use**: Billed per 100ms of execution time
- **Integrated**: Works with 200+ AWS services

### Setup Process

#### 1. Install and Configure AWS CLI

```bash
# Install AWS CLI
curl "https://awscli.amazonaws.com/awscli-exe-linux-x86_64.zip" -o "awscliv2.zip"
unzip awscliv2.zip
sudo ./aws/install

# Configure with your credentials
aws configure
# Enter: Access Key ID, Secret Access Key, Default region, Output format
```

#### 2. Create IAM Role for Lambda

Lambda needs permissions to execute and access AWS services:

```bash
aws iam create-role \
  --role-name lambda-execution-role \
  --assume-role-policy-document '{
    "Version": "2012-10-17",
    "Statement": [{
      "Effect": "Allow",
      "Principal": {"Service": "lambda.amazonaws.com"},
      "Action": "sts:AssumeRole"
    }]
  }'

# Attach basic execution policy
aws iam attach-role-policy \
  --role-name lambda-execution-role \
  --policy-arn arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole
```

#### 3. Write Lambda Function

Lambda functions must match this signature:

```go
package main

import (
    "context"
    "github.com/aws/aws-lambda-go/lambda"
)

type Request struct {
    Name string `json:"name"`
}

type Response struct {
    Message string `json:"message"`
}

func handler(ctx context.Context, req Request) (Response, error) {
    return Response{
        Message: "Hello, " + req.Name + "!",
    }, nil
}

func main() {
    lambda.Start(handler)
}
```

#### 4. Build and Deploy

```bash
# Build for Linux (Lambda runs on Linux)
GOOS=linux GOARCH=amd64 go build -o main main.go

# Create deployment package
zip function.zip main

# Deploy to Lambda
aws lambda create-function \
  --function-name my-go-function \
  --runtime go1.x \
  --role arn:aws:iam::ACCOUNT_ID:role/lambda-execution-role \
  --handler main \
  --zip-file fileb://function.zip
```

#### 5. Test the Function

```bash
# Invoke with JSON payload
aws lambda invoke \
  --function-name my-go-function \
  --payload '{"name": "Alice"}' \
  response.json

# View response
cat response.json
# Output: {"message":"Hello, Alice!"}
```

### Lambda Function Patterns

See `lambda_example.go` for complete examples of:
- HTTP API handlers
- Event processing (S3, DynamoDB)
- Error handling
- Context usage

## Google Cloud Functions

**Google Cloud Functions** is Google's serverless platform with Go support.

### Key Features

- **HTTP and Event Triggers**: Respond to HTTP requests or Pub/Sub messages
- **Auto-scaling**: From zero to millions of requests
- **Integrated with GCP**: Works with Cloud Storage, Firestore, etc.
- **Simple Deployment**: Deploy directly from source code

### Setup Process

#### 1. Install Google Cloud SDK

```bash
# Download and install
curl https://sdk.cloud.google.com | bash

# Initialize and authenticate
gcloud init
gcloud auth login
```

#### 2. Create a Project

```bash
# Create a new project
gcloud projects create my-project-id

# Set as default
gcloud config set project my-project-id

# Enable Cloud Functions API
gcloud services enable cloudfunctions.googleapis.com

# Enable billing (required for deployment)
# Visit: https://console.cloud.google.com/billing
```

#### 3. Write Cloud Function

```go
package myfunction

import (
    "encoding/json"
    "fmt"
    "net/http"
)

type Request struct {
    Name string `json:"name"`
}

// HTTP Cloud Function
func HelloHTTP(w http.ResponseWriter, r *http.Request) {
    var req Request
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "Invalid request", http.StatusBadRequest)
        return
    }
    
    response := map[string]string{
        "message": fmt.Sprintf("Hello, %s!", req.Name),
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(response)
}
```

#### 4. Deploy Function

```bash
# Deploy HTTP function
gcloud functions deploy hello-function \
  --runtime go121 \
  --trigger-http \
  --entry-point HelloHTTP \
  --allow-unauthenticated

# Output includes the function URL
```

#### 5. Test the Function

```bash
# Get the function URL
FUNCTION_URL=$(gcloud functions describe hello-function --format='value(httpsTrigger.url)')

# Test with curl
curl -X POST $FUNCTION_URL \
  -H "Content-Type: application/json" \
  -d '{"name":"Bob"}'

# Output: {"message":"Hello, Bob!"}
```

### Google Cloud Functions vs AWS Lambda

| Feature | AWS Lambda | Google Cloud Functions |
|---------|-----------|----------------------|
| **Go Support** | Native (compiled) | Native (compiled) |
| **Max Execution Time** | 15 minutes | 9 minutes |
| **Cold Start** | ~100ms | ~200ms |
| **Pricing Model** | Per 100ms | Per 100ms |
| **Free Tier** | 1M requests/month | 2M requests/month |
| **Deployment** | Zip upload | Direct from source |

## Choosing a Platform

### AWS Lambda: Choose if...
- Already using AWS services (S3, DynamoDB, etc.)
- Need longer execution times (up to 15 min)
- Want mature ecosystem with extensive integrations
- Require advanced networking (VPC support)

### Google Cloud Functions: Choose if...
- Already using Google Cloud services
- Want simpler deployment (source-based)
- Need generous free tier (2M requests)
- Prefer Google's developer experience

### Azure Functions: (Alternative)
- Best for Microsoft/.NET ecosystem integration
- Strong hybrid cloud capabilities

## Best Practices for Serverless Go

1. **Minimize Cold Starts**
   - Keep dependencies small
   - Use Go's fast startup time advantage
   - Consider provisioned concurrency for critical functions

2. **Design for Statelessness**
   - Store state in databases (DynamoDB, Firestore)
   - Use cloud storage for files
   - Don't rely on local filesystem

3. **Handle Errors Gracefully**
   - Return appropriate HTTP status codes
   - Log errors for debugging
   - Implement retries for transient failures

4. **Monitor and Log**
   - Use structured logging (JSON)
   - Integrate with CloudWatch (AWS) or Cloud Logging (GCP)
   - Set up alerts for errors and latency

5. **Secure Your Functions**
   - Use IAM roles with minimal permissions
   - Validate all inputs
   - Don't hardcode secrets (use environment variables or secret managers)

See `lambda_example.go` and `gcf_example.go` for complete working examples.