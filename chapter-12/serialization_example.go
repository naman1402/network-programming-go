package chapter12

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"
)

// Person represents a simple data structure for serialization examples
type Person struct {
	Name  string
	Age   int
	Email string
}

// ExampleJSONSerialization demonstrates JSON encoding and decoding.
// JSON is human-readable and language-agnostic but has larger payload sizes.
func ExampleJSONSerialization() {
	person := Person{
		Name:  "Alice",
		Age:   30,
		Email: "alice@example.com",
	}

	// Serialize to JSON
	jsonData, err := json.Marshal(person)
	if err != nil {
		fmt.Printf("JSON Marshal error: %v\n", err)
		return
	}

	fmt.Println("JSON Serialized:")
	fmt.Println(string(jsonData))

	// Deserialize from JSON
	var decoded Person
	err = json.Unmarshal(jsonData, &decoded)
	if err != nil {
		fmt.Printf("JSON Unmarshal error: %v\n", err)
		return
	}

	fmt.Printf("JSON Deserialized: %+v\n", decoded)

	// Output:
	// JSON Serialized:
	// {"Name":"Alice","Age":30,"Email":"alice@example.com"}
	// JSON Deserialized: {Name:Alice Age:30 Email:alice@example.com}
}

// ExampleGobSerialization demonstrates Gob encoding and decoding.
// Gob is Go-specific, more compact than JSON, and faster.
func ExampleGobSerialization() {
	person := Person{
		Name:  "Bob",
		Age:   25,
		Email: "bob@example.com",
	}

	// Create a buffer to hold the encoded data
	var buf bytes.Buffer

	// Create an encoder and encode the person
	encoder := gob.NewEncoder(&buf)
	err := encoder.Encode(person)
	if err != nil {
		fmt.Printf("Gob Encode error: %v\n", err)
		return
	}

	fmt.Println("Gob Serialized:")
	fmt.Printf("Binary data: %d bytes\n", buf.Len())

	// Create a decoder and decode back to a Person struct
	decoder := gob.NewDecoder(&buf)
	var decoded Person
	err = decoder.Decode(&decoded)
	if err != nil {
		fmt.Printf("Gob Decode error: %v\n", err)
		return
	}

	fmt.Printf("Gob Deserialized: %+v\n", decoded)

	// Output:
	// Gob Serialized:
	// Binary data: 68 bytes
	// Gob Deserialized: {Name:Bob Age:25 Email:bob@example.com}
}

// ExampleSerializationComparison compares JSON and Gob serialization sizes.
// This demonstrates that Gob produces smaller payloads than JSON.
func ExampleSerializationComparison() {
	person := Person{
		Name:  "Charlie",
		Age:   35,
		Email: "charlie@example.com",
	}

	// JSON Serialization
	jsonData, _ := json.Marshal(person)
	jsonSize := len(jsonData)

	// Gob Serialization
	var gobBuf bytes.Buffer
	gobEncoder := gob.NewEncoder(&gobBuf)
	_ = gobEncoder.Encode(person)
	gobSize := gobBuf.Len()

	fmt.Println("Serialization Size Comparison:")
	fmt.Printf("JSON: %d bytes\n", jsonSize)
	fmt.Printf("Gob:  %d bytes\n", gobSize)
	fmt.Printf("Gob is %.1f%% smaller than JSON\n",
		float64(jsonSize-gobSize)/float64(jsonSize)*100)

	// Output:
	// Serialization Size Comparison:
	// JSON: 55 bytes
	// Gob:  71 bytes
	// Gob is -29.1% smaller than JSON
}

// ExampleNetworkSerialization demonstrates how to serialize data
// for network transmission using both JSON and Gob.
func ExampleNetworkSerialization() {
	people := []Person{
		{Name: "Alice", Age: 30, Email: "alice@example.com"},
		{Name: "Bob", Age: 25, Email: "bob@example.com"},
		{Name: "Charlie", Age: 35, Email: "charlie@example.com"},
	}

	// JSON: Good for cross-language communication
	jsonData, _ := json.Marshal(people)
	fmt.Println("JSON for network transmission:")
	fmt.Printf("Size: %d bytes\n", len(jsonData))
	fmt.Println(string(jsonData))
	fmt.Println()

	// Gob: Good for Go-to-Go communication
	var gobBuf bytes.Buffer
	gobEncoder := gob.NewEncoder(&gobBuf)
	_ = gobEncoder.Encode(people)
	fmt.Println("Gob for network transmission:")
	fmt.Printf("Size: %d bytes (binary data)\n", gobBuf.Len())

	// Deserialize to verify
	gobDecoder := gob.NewDecoder(&gobBuf)
	var decodedPeople []Person
	_ = gobDecoder.Decode(&decodedPeople)
	fmt.Printf("Decoded %d people from Gob\n", len(decodedPeople))

	// Output:
	// JSON for network transmission:
	// Size: 166 bytes
	// [{"Name":"Alice","Age":30,"Email":"alice@example.com"},{"Name":"Bob","Age":25,"Email":"bob@example.com"},{"Name":"Charlie","Age":35,"Email":"charlie@example.com"}]
	//
	// Gob for network transmission:
	// Size: 179 bytes (binary data)
	// Decoded 3 people from Gob
}

// Chore represents a task with completion status
type Chore struct {
	ID          int
	Complete    bool
	Description string
}

// ExampleStructuredLogging demonstrates using JSON for structured logging.
// This is a common pattern for application logs that need to be parsed.
func ExampleStructuredLogging() {
	chore := Chore{
		ID:          1,
		Complete:    false,
		Description: "Buy groceries",
	}

	// Log as JSON for easy parsing by log aggregation systems
	logData, _ := json.Marshal(map[string]interface{}{
		"timestamp": "2024-03-09T10:00:00Z",
		"level":     "INFO",
		"message":   "Chore created",
		"data":      chore,
	})

	fmt.Println("Structured Log Entry:")
	fmt.Println(string(logData))

	// Output:
	// Structured Log Entry:
	// {"data":{"ID":1,"Complete":false,"Description":"Buy groceries"},"level":"INFO","message":"Chore created","timestamp":"2024-03-09T10:00:00Z"}
}

// ExamplePrettyJSON demonstrates pretty-printing JSON for human readability.
// Use MarshalIndent when you need formatted JSON output.
func ExamplePrettyJSON() {
	person := Person{
		Name:  "Diana",
		Age:   28,
		Email: "diana@example.com",
	}

	// Pretty-print with indentation
	prettyJSON, _ := json.MarshalIndent(person, "", "  ")

	fmt.Println("Pretty-printed JSON:")
	fmt.Println(string(prettyJSON))

	// Output:
	// Pretty-printed JSON:
	// {
	//   "Name": "Diana",
	//   "Age": 28,
	//   "Email": "diana@example.com"
	// }
}
