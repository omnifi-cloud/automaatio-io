// Package io error definitions for comprehensive error handling and reporting.
//
// This file defines custom error types that provide detailed context and
// categorization for different types of input/output failures. These error
// types help applications distinguish between different failure modes and
// implement appropriate recovery strategies.
package io

import (
	"fmt"
)

// IOError represents a general input/output operation failure. This error type
// is used for file system operations, directory creation, file reading/writing,
// and other general I/O related failures that don't fall into more specific
// categories like temporary file operations or checksum validation.
//
// The error includes a descriptive message that provides context about what
// operation failed and why, enabling better debugging and error reporting.
type IOError struct {
	// message contains the detailed error description including context about
	// the failed operation, file paths involved, and the underlying system error.
	message string
}

// Error returns the formatted error message for input/output operation failures.
// The message follows the standard format "IO error: [detailed description]"
// to provide clear identification of the error type and specific failure details.
//
// Returns:
//   - string: A formatted error message suitable for logging and display
func (inputOutputError *IOError) Error() string {
	return fmt.Sprintf("IO error: %v", inputOutputError.message)
}

// TemporaryIOError creates a specialized IOError for temporary file operation
// failures. This function is used when operations involving temporary files
// fail, such as creation, writing, reading, or cleanup of temporary files.
//
// Temporary file operations can fail for various reasons:
// - Insufficient disk space in the temporary directory
// - Permission issues accessing the temporary directory
// - File system errors during creation or writing
// - Resource exhaustion (too many open files)
//
// Parameters:
//   - detailedMessage: A specific description of what temporary file operation failed
//
// Returns:
//   - *IOError: A properly formatted error for temporary file operation failures
//
// Example usage:
//   return TemporaryIOError("failed to create temporary file for configuration backup")
func TemporaryIOError(detailedMessage string) *IOError {
	return &IOError{
		message: fmt.Sprintf("temporary file operation error: %s", detailedMessage),
	}
}

// ChecksumError creates a specialized IOError for checksum verification failures.
// This function is used when file integrity verification fails, indicating that
// a file may have been corrupted, modified, or the expected checksum is incorrect.
//
// Checksum errors typically occur in these scenarios:
// - File corruption due to disk errors or network transmission issues
// - Intentional or accidental file modifications
// - Incorrect expected checksum values
// - Issues reading the file during checksum calculation
//
// Parameters:
//   - detailedMessage: A specific description of the checksum verification failure
//
// Returns:
//   - *IOError: A properly formatted error for checksum verification failures
//
// Example usage:
//   return ChecksumError("SHA256 mismatch: expected abc123, got def456")
func ChecksumError(detailedMessage string) *IOError {
	return &IOError{
		message: fmt.Sprintf("checksum verification error: %s", detailedMessage),
	}
}
