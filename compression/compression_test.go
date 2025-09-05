// Package compression tests provide comprehensive test coverage for archive
// extraction functionality, including tar.gz processing, file permissions,
// and error handling scenarios.
//
// These tests ensure that compression operations work correctly across
// different archive structures, content types, and edge cases.
package compression

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// createTestTarGzArchive creates a test tar.gz archive with specified files and directories
// for use in testing extraction functionality.
func createTestTarGzArchive(entries map[string]string) (*bytes.Buffer, error) {
	// Create buffer to hold the compressed archive
	archiveBuffer := &bytes.Buffer{}

	// Create gzip writer
	gzipWriter := gzip.NewWriter(archiveBuffer)
	defer gzipWriter.Close()

	// Create tar writer
	tarWriter := tar.NewWriter(gzipWriter)
	defer tarWriter.Close()

	// Add each entry to the archive
	for entryPath, content := range entries {
		// Determine if this is a directory entry
		isDirectory := strings.HasSuffix(entryPath, "/")

		var header *tar.Header
		var writeError error

		if isDirectory {
			// Create directory entry
			header = &tar.Header{
				Name:     entryPath,
				Typeflag: tar.TypeDir,
				Mode:     0755,
				ModTime:  time.Now(),
			}
		} else {
			// Create file entry
			header = &tar.Header{
				Name:     entryPath,
				Typeflag: tar.TypeReg,
				Size:     int64(len(content)),
				Mode:     0644,
				ModTime:  time.Now(),
			}
		}

		// Write header
		if headerError := tarWriter.WriteHeader(header); headerError != nil {
			return nil, headerError
		}

		// Write content for files (directories have no content)
		if !isDirectory {
			_, writeError = tarWriter.Write([]byte(content))
			if writeError != nil {
				return nil, writeError
			}
		}
	}

	return archiveBuffer, nil
}

// TestExtractTarGzipArchive verifies that tar.gz archives are extracted correctly
// with proper file contents and directory structure.
func TestExtractTarGzipArchive(t *testing.T) {
	// Create temporary directory for extraction testing
	tempDir, tempDirError := os.MkdirTemp("", "compression-test-")
	if tempDirError != nil {
		t.Fatalf("Failed to create temporary directory: %v", tempDirError)
	}

	defer func() {
		if removeError := os.RemoveAll(tempDir); removeError != nil {
			t.Logf("Warning: failed to remove temporary directory: %v", removeError)
		}
	}()

	testCases := []struct {
		name        string
		entries     map[string]string
		description string
	}{
		{
			name: "SimpleFileExtraction",
			entries: map[string]string{
				"test.txt": "Hello, World!",
			},
			description: "Should extract single file correctly",
		},
		{
			name: "MultipleFiles",
			entries: map[string]string{
				"file1.txt": "Content 1",
				"file2.txt": "Content 2",
				"file3.txt": "Content 3",
			},
			description: "Should extract multiple files correctly",
		},
		{
			name: "DirectoryStructure",
			entries: map[string]string{
				"dir1/":           "",
				"dir1/file1.txt":  "File in dir1",
				"dir2/":           "",
				"dir2/file2.txt":  "File in dir2",
				"dir1/subdir/":    "",
				"dir1/subdir/file3.txt": "File in subdir",
			},
			description: "Should create directories and extract nested files",
		},
		{
			name: "EmptyFiles",
			entries: map[string]string{
				"empty.txt":    "",
				"nonempty.txt": "Not empty",
			},
			description: "Should handle empty files correctly",
		},
		{
			name: "LargeFile",
			entries: map[string]string{
				"large.txt": strings.Repeat("Large file content line.\n", 1000),
			},
			description: "Should handle large files correctly",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			// Create test archive
			archiveBuffer, archiveError := createTestTarGzArchive(testCase.entries)
			if archiveError != nil {
				t.Fatalf("Failed to create test archive: %v", archiveError)
			}

			// Create subdirectory for this test case
			testDir := filepath.Join(tempDir, testCase.name)

			// Extract archive
			extractionError := ExtractTarGzipArchive(archiveBuffer, testDir)
			if extractionError != nil {
				t.Errorf("Archive extraction failed: %v", extractionError)
				return
			}

			// Verify extracted contents
			for entryPath, expectedContent := range testCase.entries {
				fullPath := filepath.Join(testDir, entryPath)

				// Skip verification for directory entries
				if strings.HasSuffix(entryPath, "/") {
					// Verify directory exists
					dirInfo, dirStatError := os.Stat(fullPath)
					if dirStatError != nil {
						t.Errorf("Directory '%s' was not created: %v", entryPath, dirStatError)
						continue
					}
					if !dirInfo.IsDir() {
						t.Errorf("Path '%s' should be a directory but is not", entryPath)
					}
					continue
				}

				// Verify file exists
				if _, fileStatError := os.Stat(fullPath); fileStatError != nil {
					t.Errorf("File '%s' was not extracted: %v", entryPath, fileStatError)
					continue
				}

				// Read and verify file content
				actualContent, readError := os.ReadFile(fullPath)
				if readError != nil {
					t.Errorf("Failed to read extracted file '%s': %v", entryPath, readError)
					continue
				}

				if string(actualContent) != expectedContent {
					t.Errorf("Content mismatch for '%s'. Expected '%s', got '%s'",
						entryPath, expectedContent, string(actualContent))
				}
			}
		})
	}
}

// TestExtractTarGzipArchiveErrorConditions verifies that appropriate errors
// are returned for various failure scenarios.
func TestExtractTarGzipArchiveErrorConditions(t *testing.T) {
	// Create temporary directory for extraction testing
	tempDir, tempDirError := os.MkdirTemp("", "compression-error-test-")
	if tempDirError != nil {
		t.Fatalf("Failed to create temporary directory: %v", tempDirError)
	}

	defer func() {
		if removeError := os.RemoveAll(tempDir); removeError != nil {
			t.Logf("Warning: failed to remove temporary directory: %v", removeError)
		}
	}()

	t.Run("InvalidGzipData", func(t *testing.T) {
		// Create buffer with invalid gzip data
		invalidData := bytes.NewBufferString("This is not gzip data")

		// Attempt extraction
		err := ExtractTarGzipArchive(invalidData, tempDir)

		// Verify error occurred
		if err == nil {
			t.Error("Expected error for invalid gzip data, but got none")
			return
		}

		// Verify it's our custom CompressionError
		if _, ok := err.(*CompressionError); !ok {
			t.Errorf("Expected CompressionError, got %T", err)
		}
	})

	t.Run("CorruptedTarData", func(t *testing.T) {
		// Create buffer with valid gzip header but invalid tar data
		archiveBuffer := &bytes.Buffer{}
		gzipWriter := gzip.NewWriter(archiveBuffer)
		gzipWriter.Write([]byte("This is not valid tar data"))
		gzipWriter.Close()

		// Attempt extraction
		err := ExtractTarGzipArchive(archiveBuffer, tempDir)

		// Verify error occurred
		if err == nil {
			t.Error("Expected error for corrupted tar data, but got none")
			return
		}

		// Verify it's our custom CompressionError
		if _, ok := err.(*CompressionError); !ok {
			t.Errorf("Expected CompressionError, got %T", err)
		}
	})

	t.Run("UnsupportedEntryType", func(t *testing.T) {
		// Create tar.gz with unsupported entry type (symbolic link)
		archiveBuffer := &bytes.Buffer{}
		gzipWriter := gzip.NewWriter(archiveBuffer)
		tarWriter := tar.NewWriter(gzipWriter)

		// Add unsupported symbolic link entry
		header := &tar.Header{
			Name:     "symlink",
			Typeflag: tar.TypeSymlink,
			Linkname: "target",
			Mode:     0644,
			ModTime:  time.Now(),
		}

		tarWriter.WriteHeader(header)
		tarWriter.Close()
		gzipWriter.Close()

		// Attempt extraction
		err := ExtractTarGzipArchive(archiveBuffer, tempDir)

		// Verify error occurred
		if err == nil {
			t.Error("Expected error for unsupported entry type, but got none")
			return
		}

		// Verify it's our custom CompressionError
		if _, ok := err.(*CompressionError); !ok {
			t.Errorf("Expected CompressionError, got %T", err)
		}

		// Verify error message mentions unsupported type
		if !strings.Contains(err.Error(), "unsupported") {
			t.Errorf("Expected error message to mention 'unsupported', got: %s", err.Error())
		}
	})

	t.Run("EmptyArchive", func(t *testing.T) {
		// Create empty tar.gz archive
		archiveBuffer := &bytes.Buffer{}
		gzipWriter := gzip.NewWriter(archiveBuffer)
		tarWriter := tar.NewWriter(gzipWriter)
		tarWriter.Close()
		gzipWriter.Close()

		// This should succeed (empty archive is valid)
		err := ExtractTarGzipArchive(archiveBuffer, tempDir)
		if err != nil {
			t.Errorf("Empty archive should extract successfully, but got error: %v", err)
		}
	})
}

// TestHelperFunctions verifies that the helper functions work correctly
// in isolation.
func TestHelperFunctions(t *testing.T) {
	// Create temporary directory for testing
	tempDir, tempDirError := os.MkdirTemp("", "helper-test-")
	if tempDirError != nil {
		t.Fatalf("Failed to create temporary directory: %v", tempDirError)
	}

	defer func() {
		if removeError := os.RemoveAll(tempDir); removeError != nil {
			t.Logf("Warning: failed to remove temporary directory: %v", removeError)
		}
	}()

	t.Run("MakePathWithFileMode", func(t *testing.T) {
		// Test directory creation with specific permissions
		testDirPath := filepath.Join(tempDir, "test-dir")

		err := makePathWithFileMode(testDirPath, 0755)
		if err != nil {
			t.Errorf("makePathWithFileMode failed: %v", err)
			return
		}

		// Verify directory was created
		dirInfo, statError := os.Stat(testDirPath)
		if statError != nil {
			t.Errorf("Directory was not created: %v", statError)
			return
		}

		if !dirInfo.IsDir() {
			t.Error("Created path is not a directory")
		}
	})

	t.Run("ExtractFileWithMode", func(t *testing.T) {
		// Create a simple tar archive in memory for testing
		tarBuffer := &bytes.Buffer{}
		tarWriter := tar.NewWriter(tarBuffer)

		testContent := "Test file content"
		header := &tar.Header{
			Name:     "testfile.txt",
			Typeflag: tar.TypeReg,
			Size:     int64(len(testContent)),
			Mode:     0644,
			ModTime:  time.Now(),
		}

		tarWriter.WriteHeader(header)
		tarWriter.Write([]byte(testContent))
		tarWriter.Close()

		// Create tar reader
		tarReader := tar.NewReader(tarBuffer)
		tarReader.Next() // Position at first (and only) entry

		// Test file extraction
		testFilePath := filepath.Join(tempDir, "extracted-file.txt")
		err := extractFileWithMode(testFilePath, tarReader, 0644)
		if err != nil {
			t.Errorf("extractFileWithMode failed: %v", err)
			return
		}

		// Verify file was created with correct content
		actualContent, readError := os.ReadFile(testFilePath)
		if readError != nil {
			t.Errorf("Failed to read extracted file: %v", readError)
			return
		}

		if string(actualContent) != testContent {
			t.Errorf("Content mismatch. Expected '%s', got '%s'", testContent, string(actualContent))
		}
	})

	t.Run("SetModeForExtract", func(t *testing.T) {
		// Create a test file
		testFilePath := filepath.Join(tempDir, "permission-test.txt")
		testFile, createError := os.Create(testFilePath)
		if createError != nil {
			t.Errorf("Failed to create test file: %v", createError)
			return
		}
		testFile.Close()

		// Test permission setting
		targetMode := os.FileMode(0600)
		err := setModeForExtract(testFilePath, targetMode)
		if err != nil {
			t.Errorf("setModeForExtract failed: %v", err)
			return
		}

		// Verify permissions were set
		fileInfo, statError := os.Stat(testFilePath)
		if statError != nil {
			t.Errorf("Failed to stat file after permission change: %v", statError)
			return
		}

		if fileInfo.Mode().Perm() != targetMode {
			t.Errorf("Permission mismatch. Expected %v, got %v", targetMode, fileInfo.Mode().Perm())
		}
	})
}

// BenchmarkExtractTarGzipArchive provides performance benchmarks for archive extraction.
func BenchmarkExtractTarGzipArchive(b *testing.B) {
	// Create test archive with multiple files
	testEntries := make(map[string]string)
	for fileIndex := range 100 {
		fileName := filepath.Join("benchmark", fmt.Sprintf("file%03d.txt", fileIndex))
		testEntries[fileName] = strings.Repeat("Benchmark content ", 50)
	}

	archiveBuffer, archiveError := createTestTarGzArchive(testEntries)
	if archiveError != nil {
		b.Fatalf("Failed to create benchmark archive: %v", archiveError)
	}

	// Create temporary directory
	tempDir, tempDirError := os.MkdirTemp("", "benchmark-")
	if tempDirError != nil {
		b.Fatalf("Failed to create temporary directory: %v", tempDirError)
	}
	defer os.RemoveAll(tempDir)

	// Run benchmark
	b.ResetTimer()
	for iterationIndex := range b.N {
		// Create reader from buffer (need fresh reader for each iteration)
		reader := bytes.NewReader(archiveBuffer.Bytes())

		// Extract to unique directory for each iteration
		extractDirectory := filepath.Join(tempDir, fmt.Sprintf("extract-%d", iterationIndex))

		err := ExtractTarGzipArchive(reader, extractDirectory)
		if err != nil {
			b.Errorf("Extraction failed in benchmark iteration %d: %v", iterationIndex, err)
		}
	}
}