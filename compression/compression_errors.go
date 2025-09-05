// Package compression error definitions for comprehensive error handling during
// archive processing operations.
//
// This file defines custom error types specifically for compression and
// decompression operations, providing detailed context about failures during
// archive extraction, creation, and processing.
package compression

import (
	"fmt"
)

// CompressionError represents a failure during compression or decompression
// operations, including archive extraction, creation, and processing. This error
// type provides detailed context about what operation failed and why.
//
// Common scenarios that generate CompressionErrors:
// - Corrupted or invalid archive files
// - Insufficient permissions to create directories or files during extraction
// - Disk space exhaustion during extraction or compression
// - Unsupported archive formats or entry types
// - I/O errors during file operations
type CompressionError struct {
	// message contains the detailed error description including context about
	// the failed compression/decompression operation, file paths, and system errors.
	message string
}

// Error returns the formatted error message for compression and decompression
// operation failures. The message follows the standard format 
// "compression error: [detailed description]" to provide clear identification
// of the error type and specific failure details.
//
// Returns:
//   - string: A formatted error message suitable for logging and display
func (compressionError *CompressionError) Error() string {
	return fmt.Sprintf("compression error: %v", compressionError.message)
}

