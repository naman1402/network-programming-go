package chapter13

import (
	"bytes"
	"fmt"
	"log"
	"os"
)

// Example_logMutliWriter demonstrates using SustainedMultiWriter to write logs
// to multiple destinations simultaneously (stdout and a buffer/file).
// This is useful for:
// - Displaying logs to console while saving them to a file
// - Sending logs to multiple log aggregation services
// - Debugging while maintaining persistent logs
func Example_logMutliWriter() {
	// Create a buffer to simulate a log file
	logFile := new(bytes.Buffer)

	// Create a multi-writer that writes to both stdout and the log file
	w := SustainedMultiWriter(os.Stdout, logFile)

	// Create a logger that writes to the multi-writer
	// Lshortfile: include file:line information
	// Lmsgprefix: move prefix to start of message (after time/file info)
	l := log.New(w, "example: ", log.Lshortfile|log.Lmsgprefix)

	// Show what's going to standard output
	fmt.Println("standard output:")

	// This log message goes to BOTH stdout and the logFile buffer
	l.Print("canada is south of Detroit")

	// Display the contents of the log file buffer
	fmt.Print("\nlog file contents:\n", logFile.String())

	// Output:
	// standard output:
	// log_test.go:26: example: canada is south of Detroit
	//
	// log file contents:
	// log_test.go:26: example: canada is south of Detroit
}
