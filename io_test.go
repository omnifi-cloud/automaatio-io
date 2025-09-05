// Package io tests provide comprehensive test coverage for all input/output
// operations, temporary file management, checksum verification, and data
// writing functionality.
//
// These tests ensure that all file operations work correctly across different
// scenarios including success cases, error conditions, and edge cases.
package io

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestCreateTemporaryFile verifies that temporary files are created correctly
// with proper prefixes and secure permissions.
func TestCreateTemporaryFile(t *testing.T) {
	testCases := []struct {
		name           string
		prefix         string
		expectedPrefix string
		description    string
	}{
		{
			name:           "EmptyPrefix",
			prefix:         "",
			expectedPrefix: "",
			description:    "Should create temporary file with no prefix",
		},
		{
			name:           "WithPrefix",
			prefix:         "test-",
			expectedPrefix: "test-",
			description:    "Should create temporary file with specified prefix",
		},
		{
			name:           "LongPrefix",
			prefix:         "very-long-prefix-name-",
			expectedPrefix: "very-long-prefix-name-",
			description:    "Should handle long prefixes correctly",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			// Create temporary file using our function
			temporaryFile, err := CreateTemporaryFile(testCase.prefix)

			// Verify no error occurred
			if err != nil {
				t.Errorf("CreateTemporaryFile failed: %v", err)
				return
			}

			// Ensure cleanup
			defer func() {
				if closeError := temporaryFile.Close(); closeError != nil {
					t.Logf("Warning: failed to close temporary file: %v", closeError)
				}
				if removeError := os.Remove(temporaryFile.Name()); removeError != nil {
					t.Logf("Warning: failed to remove temporary file: %v", removeError)
				}
			}()

			// Verify file was created
			fileName := temporaryFile.Name()
			if fileName == "" {
				t.Error("Temporary file name is empty")
			}

			// Verify prefix is included in filename if specified
			if testCase.prefix != "" {
				baseName := filepath.Base(fileName)
				if !strings.HasPrefix(baseName, testCase.prefix) {
					t.Errorf("Expected filename to start with prefix '%s', got '%s'", testCase.prefix, baseName)
				}
			}

			// Verify file exists and is writable
			fileInfo, statError := temporaryFile.Stat()
			if statError != nil {
				t.Errorf("Failed to stat temporary file: %v", statError)
				return
			}

			// Verify file permissions (should be readable/writable by owner only)
			expectedMode := os.FileMode(0600)
			if fileInfo.Mode().Perm() != expectedMode {
				t.Errorf("Expected file permissions %v, got %v", expectedMode, fileInfo.Mode().Perm())
			}
		})
	}
}

// TestCreateTemporaryFileWithContent verifies that temporary files are created
// with the specified content and proper cleanup.
func TestCreateTemporaryFileWithContent(t *testing.T) {
	testCases := []struct {
		name        string
		content     string
		description string
	}{
		{
			name:        "EmptyContent",
			content:     "",
			description: "Should create file with empty content",
		},
		{
			name:        "SimpleText",
			content:     "Hello, World!",
			description: "Should create file with simple text content",
		},
		{
			name:        "MultilineContent",
			content:     "Line 1\nLine 2\nLine 3",
			description: "Should handle multiline content correctly",
		},
		{
			name:        "BinaryContent",
			content:     "\x00\x01\x02\x03\xFF",
			description: "Should handle binary content correctly",
		},
		{
			name:        "LargeContent",
			content:     strings.Repeat("A", 10000),
			description: "Should handle large content correctly",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			// Create temporary file with content
			filePath, err := CreateTemporaryFileWithContent(testCase.content)

			// Verify no error occurred
			if err != nil {
				t.Errorf("CreateTemporaryFileWithContent failed: %v", err)
				return
			}

			// Ensure cleanup
			defer func() {
				if removeError := os.Remove(filePath); removeError != nil {
					t.Logf("Warning: failed to remove temporary file: %v", removeError)
				}
			}()

			// Verify file exists
			if filePath == "" {
				t.Error("File path is empty")
				return
			}

			// Read the file content and verify it matches
			readContent, readError := os.ReadFile(filePath)
			if readError != nil {
				t.Errorf("Failed to read temporary file: %v", readError)
				return
			}

			if string(readContent) != testCase.content {
				t.Errorf("Content mismatch. Expected '%s', got '%s'", testCase.content, string(readContent))
			}

			// Verify file permissions
			fileInfo, statError := os.Stat(filePath)
			if statError != nil {
				t.Errorf("Failed to stat temporary file: %v", statError)
				return
			}

			expectedMode := os.FileMode(0600)
			if fileInfo.Mode().Perm() != expectedMode {
				t.Errorf("Expected file permissions %v, got %v", expectedMode, fileInfo.Mode().Perm())
			}
		})
	}
}

// TestVerifyFileSHA256Checksum verifies that checksum validation works correctly
// for various scenarios including valid and invalid checksums.
func TestVerifyFileSHA256Checksum(t *testing.T) {
	// Create a temporary file with known content for testing
	testContent := "Hello, World!"
	testFile, createError := CreateTemporaryFileWithContent(testContent)
	if createError != nil {
		t.Fatalf("Failed to create test file: %v", createError)
	}

	defer func() {
		if removeError := os.Remove(testFile); removeError != nil {
			t.Logf("Warning: failed to remove test file: %v", removeError)
		}
	}()

	// Calculate the expected SHA256 checksum
	hasher := sha256.New()
	hasher.Write([]byte(testContent))
	expectedChecksum := hex.EncodeToString(hasher.Sum(nil))

	testCases := []struct {
		name             string
		filePath         string
		providedChecksum string
		expectedResult   bool
		expectError      bool
		description      string
	}{
		{
			name:             "ValidChecksum",
			filePath:         testFile,
			providedChecksum: expectedChecksum,
			expectedResult:   true,
			expectError:      false,
			description:      "Should return true for correct checksum",
		},
		{
			name:             "InvalidChecksum",
			filePath:         testFile,
			providedChecksum: "deadbeefcafebabe1234567890abcdef1234567890abcdef1234567890abcdef",
			expectedResult:   false,
			expectError:      false,
			description:      "Should return false for incorrect checksum",
		},
		{
			name:             "NonexistentFile",
			filePath:         "/path/that/does/not/exist.txt",
			providedChecksum: expectedChecksum,
			expectedResult:   false,
			expectError:      true,
			description:      "Should return error for nonexistent file",
		},
		{
			name:             "EmptyChecksum",
			filePath:         testFile,
			providedChecksum: "",
			expectedResult:   false,
			expectError:      false,
			description:      "Should return false for empty checksum",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			// Test the checksum verification
			result, err := VerifyFileSHA256Checksum(testCase.filePath, testCase.providedChecksum)

			// Check error expectation
			if testCase.expectError && err == nil {
				t.Error("Expected an error but got none")
				return
			}
			if !testCase.expectError && err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			// Check result expectation (only if no error was expected)
			if !testCase.expectError {
				if result != testCase.expectedResult {
					t.Errorf("Expected result %v, got %v", testCase.expectedResult, result)
				}
			}
		})
	}
}

// TestWriteDataToFile verifies that data writing to files works correctly
// with proper directory creation and permissions.
func TestWriteDataToFile(t *testing.T) {
	// Create a temporary directory for testing
	tempDir, tempDirError := os.MkdirTemp("", "writetest-")
	if tempDirError != nil {
		t.Fatalf("Failed to create temporary directory: %v", tempDirError)
	}

	defer func() {
		if removeError := os.RemoveAll(tempDir); removeError != nil {
			t.Logf("Warning: failed to remove temporary directory: %v", removeError)
		}
	}()

	testCases := []struct {
		name         string
		data         []byte
		relativePath string
		description  string
	}{
		{
			name:         "SimpleTextData",
			data:         []byte("Hello, World!"),
			relativePath: "simple.txt",
			description:  "Should write simple text data correctly",
		},
		{
			name:         "EmptyData",
			data:         []byte(""),
			relativePath: "empty.txt",
			description:  "Should handle empty data correctly",
		},
		{
			name:         "BinaryData",
			data:         []byte{0x00, 0x01, 0x02, 0xFF, 0xFE, 0xFD},
			relativePath: "binary.dat",
			description:  "Should handle binary data correctly",
		},
		{
			name:         "NestedPath",
			data:         []byte("nested content"),
			relativePath: "nested/deep/file.txt",
			description:  "Should create nested directories and write file",
		},
		{
			name:         "LargeData",
			data:         []byte(strings.Repeat("X", 50000)),
			relativePath: "large.txt",
			description:  "Should handle large data correctly",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			// Construct full path
			fullPath := filepath.Join(tempDir, testCase.relativePath)

			// Write data to file
			err := WriteDataToFile(testCase.data, fullPath)
			if err != nil {
				t.Errorf("WriteDataToFile failed: %v", err)
				return
			}

			// Verify file was created
			if _, statError := os.Stat(fullPath); statError != nil {
				t.Errorf("File was not created: %v", statError)
				return
			}

			// Read back the data and verify it matches
			readData, readError := os.ReadFile(fullPath)
			if readError != nil {
				t.Errorf("Failed to read back written data: %v", readError)
				return
			}

			if len(readData) != len(testCase.data) {
				t.Errorf("Data length mismatch. Expected %d bytes, got %d bytes", len(testCase.data), len(readData))
				return
			}

			for i, expectedByte := range testCase.data {
				if readData[i] != expectedByte {
					t.Errorf("Data mismatch at byte %d. Expected 0x%02x, got 0x%02x", i, expectedByte, readData[i])
					break
				}
			}

			// Verify file permissions
			fileInfo, statError := os.Stat(fullPath)
			if statError != nil {
				t.Errorf("Failed to stat written file: %v", statError)
				return
			}

			expectedMode := os.FileMode(0600)
			if fileInfo.Mode().Perm() != expectedMode {
				t.Errorf("Expected file permissions %v, got %v", expectedMode, fileInfo.Mode().Perm())
			}

			// If nested path, verify parent directories were created
			if strings.Contains(testCase.relativePath, "/") {
				parentDir := filepath.Dir(fullPath)
				parentInfo, parentStatError := os.Stat(parentDir)
				if parentStatError != nil {
					t.Errorf("Parent directory was not created: %v", parentStatError)
					return
				}

				if !parentInfo.IsDir() {
					t.Error("Parent path is not a directory")
				}
			}
		})
	}
}

// TestErrorConditions verifies that appropriate errors are returned for
// various failure scenarios.
func TestErrorConditions(t *testing.T) {
	t.Run("WriteToInvalidPath", func(t *testing.T) {
		// Try to write to a path that cannot be created (e.g., invalid characters)
		invalidPath := "/dev/null/cannot/create/this/path.txt"
		testData := []byte("test data")

		err := WriteDataToFile(testData, invalidPath)
		if err == nil {
			t.Error("Expected error when writing to invalid path, but got none")
		}

		// Verify it's our custom IOError type
		if _, ok := err.(*IOError); !ok {
			t.Errorf("Expected IOError, got %T", err)
		}
	})

	t.Run("ChecksumNonexistentFile", func(t *testing.T) {
		// Try to verify checksum of non-existent file
		result, err := VerifyFileSHA256Checksum("/path/that/does/not/exist", "deadbeef")

		if err == nil {
			t.Error("Expected error when checking non-existent file, but got none")
		}

		if result == true {
			t.Error("Expected false result for non-existent file")
		}

		// Verify it's our custom ChecksumError
		if _, ok := err.(*IOError); !ok {
			t.Errorf("Expected IOError, got %T", err)
		}
	})
}

// Benchmark functions to measure performance of core IO operations

// BenchmarkCreateTemporaryFile measures the performance of temporary file creation.
func BenchmarkCreateTemporaryFile(b *testing.B) {
	for iterationIndex := range b.N {
		temporaryFile, err := CreateTemporaryFile("benchmark-")
		if err != nil {
			b.Errorf("CreateTemporaryFile failed in iteration %d: %v", iterationIndex, err)
			continue
		}

		// Clean up
		fileName := temporaryFile.Name()
		temporaryFile.Close()
		os.Remove(fileName)
	}
}

// BenchmarkCreateTemporaryFileWithContent measures the performance of temporary file creation with content.
func BenchmarkCreateTemporaryFileWithContent(b *testing.B) {
	testContent := strings.Repeat("Benchmark content for temporary file creation. ", 100)

	b.ResetTimer()
	for iterationIndex := range b.N {
		filePath, err := CreateTemporaryFileWithContent(testContent)
		if err != nil {
			b.Errorf("CreateTemporaryFileWithContent failed in iteration %d: %v", iterationIndex, err)
			continue
		}

		// Clean up
		os.Remove(filePath)
	}
}

// BenchmarkVerifyFileSHA256Checksum measures the performance of checksum verification for different file sizes.
func BenchmarkVerifyFileSHA256Checksum(b *testing.B) {
	testSizes := []struct {
		name string
		size int
	}{
		{"Small_1KB", 1024},
		{"Medium_100KB", 100 * 1024},
		{"Large_1MB", 1024 * 1024},
		{"ExtraLarge_10MB", 10 * 1024 * 1024},
	}

	for _, testSize := range testSizes {
		b.Run(testSize.name, func(b *testing.B) {
			// Create test file with known content
			testContent := strings.Repeat("A", testSize.size)
			testFilePath, createError := CreateTemporaryFileWithContent(testContent)
			if createError != nil {
				b.Fatalf("Failed to create test file: %v", createError)
			}
			defer os.Remove(testFilePath)

			// Calculate expected checksum
			hasher := sha256.New()
			hasher.Write([]byte(testContent))
			expectedChecksum := hex.EncodeToString(hasher.Sum(nil))

			b.ResetTimer()
			for iterationIndex := range b.N {
				result, err := VerifyFileSHA256Checksum(testFilePath, expectedChecksum)
				if err != nil {
					b.Errorf("Checksum verification failed in iteration %d: %v", iterationIndex, err)
					continue
				}
				if !result {
					b.Errorf("Checksum verification returned false in iteration %d", iterationIndex)
				}
			}
		})
	}
}

// BenchmarkWriteDataToFile measures the performance of data writing operations for different file sizes.
func BenchmarkWriteDataToFile(b *testing.B) {
	// Create temporary directory for benchmark files
	tempDirectory, tempDirectoryError := os.MkdirTemp("", "write-benchmark-")
	if tempDirectoryError != nil {
		b.Fatalf("Failed to create temporary directory: %v", tempDirectoryError)
	}
	defer os.RemoveAll(tempDirectory)

	testSizes := []struct {
		name string
		size int
	}{
		{"Small_1KB", 1024},
		{"Medium_100KB", 100 * 1024},
		{"Large_1MB", 1024 * 1024},
		{"ExtraLarge_10MB", 10 * 1024 * 1024},
	}

	for _, testSize := range testSizes {
		b.Run(testSize.name, func(b *testing.B) {
			// Prepare test data
			testData := make([]byte, testSize.size)
			for dataIndex := range testData {
				testData[dataIndex] = byte(dataIndex % 256)
			}

			b.ResetTimer()
			for iterationIndex := range b.N {
				targetPath := filepath.Join(tempDirectory, fmt.Sprintf("benchmark-%d.dat", iterationIndex))
				err := WriteDataToFile(testData, targetPath)
				if err != nil {
					b.Errorf("WriteDataToFile failed in iteration %d: %v", iterationIndex, err)
				}
			}
		})
	}
}

// TestErrorRecoveryScenarios verifies that the package handles various error conditions
// gracefully and provides appropriate error information for recovery.
func TestErrorRecoveryScenarios(t *testing.T) {
	t.Run("ConcurrentTemporaryFileCreation", func(t *testing.T) {
		// Test concurrent creation of temporary files to ensure no race conditions
		const concurrentOperations = 20
		results := make(chan error, concurrentOperations)

		for operationIndex := range concurrentOperations {
			go func(index int) {
				temporaryFile, createError := CreateTemporaryFile("concurrent-test-")
				if createError != nil {
					results <- createError
					return
				}

				// Verify file was created uniquely
				fileName := temporaryFile.Name()
				temporaryFile.Close()
				defer os.Remove(fileName)

				// Write some content to verify file works
				testContent := fmt.Sprintf("Concurrent test content for operation %d", index)
				writeError := os.WriteFile(fileName, []byte(testContent), 0600)
				results <- writeError
			}(operationIndex)
		}

		// Collect all results
		for operationIndex := range concurrentOperations {
			operationError := <-results
			if operationError != nil {
				t.Errorf("Concurrent operation %d failed: %v", operationIndex, operationError)
			}
		}
	})

	t.Run("LargeFileChecksumRecovery", func(t *testing.T) {
		// Test checksum verification with a large file and intentional corruption
		largeContent := strings.Repeat("Large file content for checksum testing. ", 10000) // ~400KB
		temporaryFilePath, createError := CreateTemporaryFileWithContent(largeContent)
		if createError != nil {
			t.Fatalf("Failed to create large temporary file: %v", createError)
		}
		defer os.Remove(temporaryFilePath)

		// Calculate correct checksum
		hasher := sha256.New()
		hasher.Write([]byte(largeContent))
		correctChecksum := hex.EncodeToString(hasher.Sum(nil))

		// Verify correct checksum works
		checksumValid, checksumError := VerifyFileSHA256Checksum(temporaryFilePath, correctChecksum)
		if checksumError != nil {
			t.Errorf("Checksum verification failed: %v", checksumError)
		}
		if !checksumValid {
			t.Error("Correct checksum should validate as true")
		}

		// Corrupt the file slightly
		fileHandle, openError := os.OpenFile(temporaryFilePath, os.O_WRONLY, 0600)
		if openError != nil {
			t.Fatalf("Failed to open file for corruption: %v", openError)
		}

		// Seek to middle of file and change one byte
		fileHandle.Seek(int64(len(largeContent)/2), 0)
		fileHandle.Write([]byte("X"))
		fileHandle.Close()

		// Verify corrupted file fails checksum
		corruptedChecksumValid, corruptedChecksumError := VerifyFileSHA256Checksum(temporaryFilePath, correctChecksum)
		if corruptedChecksumError != nil {
			t.Errorf("Corrupted file checksum verification failed with error: %v", corruptedChecksumError)
		}
		if corruptedChecksumValid {
			t.Error("Corrupted file should fail checksum verification")
		}
	})

	t.Run("InvalidChecksumFormats", func(t *testing.T) {
		// Create a test file
		testContent := "Test content for invalid checksum testing"
		testFilePath, createError := CreateTemporaryFileWithContent(testContent)
		if createError != nil {
			t.Fatalf("Failed to create test file: %v", createError)
		}
		defer os.Remove(testFilePath)

		invalidChecksums := []string{
			"", // Empty checksum
			"invalid", // Too short
			"not-hex-characters", // Invalid characters
			"ABCDEFG", // Too short but valid hex
			strings.Repeat("zz", 32), // Invalid hex characters
		}

		for _, invalidChecksum := range invalidChecksums {
			checksumValid, checksumError := VerifyFileSHA256Checksum(testFilePath, invalidChecksum)

			// Should either return false or error, but not crash
			if checksumError == nil && checksumValid {
				t.Errorf("Invalid checksum '%s' should not validate as correct", invalidChecksum)
			}

			// Verify it doesn't crash and provides reasonable error handling
			if checksumError != nil {
				if _, isIOError := checksumError.(*IOError); !isIOError {
					t.Errorf("Expected IOError for checksum failure, got %T", checksumError)
				}
			}
		}
	})
}