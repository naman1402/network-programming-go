package chapter13

import (
	"io"

	"go.uber.org/multierr"
)

// sustainedMultiWriter is a custom multi-writer that continues writing
// to all writers even if some of them fail. This differs from io.MultiWriter
// which stops at the first error.
type sustainedMultiWriter struct {
	writers []io.Writer
}

// Write implements the io.Writer interface.
// It writes data to all writers in the list, collecting any errors that occur.
// Unlike io.MultiWriter, it doesn't stop at the first error - it attempts
// to write to ALL writers and accumulates all errors using multierr.
//
// Returns:
// - n: Total number of bytes written across all writers (sum of all writes)
// - err: Combined error from all failed writes (nil if all succeeded)
func (s *sustainedMultiWriter) Write(p []byte) (n int, err error) {
	// Iterate through all writers
	for _, w := range s.writers {
		// Attempt to write to this writer
		i, wErr := w.Write(p)

		// Accumulate bytes written (even from failed writes)
		n += i

		// Collect errors using multierr.Append (combines multiple errors)
		err = multierr.Append(err, wErr)
	}

	return n, err
}

// SustainedMultiWriter creates an io.Writer that duplicates its writes to
// all provided writers, similar to Unix's tee(1) command.
//
// Unlike io.MultiWriter, this implementation:
// - Continues writing to remaining writers even if one fails
// - Collects and returns all errors that occur
// - Flattens nested sustainedMultiWriter instances for efficiency
//
// Use cases:
// - Write logs to both stdout and a file simultaneously
// - Send metrics to multiple monitoring services
// - Duplicate data streams for redundancy
//
// Example:
//
//	logFile, _ := os.Create("app.log")
//	multiWriter := SustainedMultiWriter(os.Stdout, logFile)
//	logger := log.New(multiWriter, "APP: ", log.LstdFlags)
func SustainedMultiWriter(writers ...io.Writer) io.Writer {
	// Initialize with capacity to avoid reallocation
	mw := &sustainedMultiWriter{writers: make([]io.Writer, 0, len(writers))}

	// Flatten nested sustainedMultiWriter instances
	for _, w := range writers {
		// Check if this writer is itself a sustainedMultiWriter
		if m, ok := w.(*sustainedMultiWriter); ok {
			// If so, add its writers directly (flatten the structure)
			mw.writers = append(mw.writers, m.writers...)
			continue
		}

		// Otherwise, add the writer as-is
		mw.writers = append(mw.writers, w)
	}

	return mw
}
