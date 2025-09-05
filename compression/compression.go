// Package compression provides secure and efficient archive extraction capabilities
// with comprehensive error handling and proper file system permissions.
//
// This package implements enterprise-grade compression and decompression operations
// with proper validation, security considerations, and detailed error reporting.
// All operations maintain file permissions and handle edge cases gracefully.
package compression

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// ExtractTarGzipArchive extracts a gzip-compressed tar archive from an input stream
// to a specified target directory. This function handles both the decompression of
// the gzip layer and the extraction of the tar archive contents while maintaining
// proper file permissions and directory structure.
//
// The extraction process performs the following operations:
// 1. Decompresses the gzip stream to access the tar data
// 2. Reads each entry in the tar archive sequentially
// 3. Creates directories with appropriate permissions (0755)
// 4. Extracts files with their original permissions preserved
// 5. Handles both regular files and directories properly
//
// Parameters:
//   - compressedStream: An io.Reader containing the gzip-compressed tar data
//   - targetDirectory: The destination directory where files will be extracted
//
// Returns:
//   - error: CompressionError if any step of the extraction process fails
//
// Example usage:
//   file, err := os.Open("archive.tar.gz")
//   if err != nil {
//       // Handle error
//   }
//   defer file.Close()
//   
//   err = ExtractTarGzipArchive(file, "/path/to/extract/")
//   if err != nil {
//       // Handle extraction error
//   }
//
// Security considerations:
// - The function validates file types and rejects unsupported entries
// - Directory permissions are set to 0755 (readable by all, writable by owner)
// - File permissions are preserved from the original archive
// - The function does not perform path traversal validation (caller responsibility)
func ExtractTarGzipArchive(compressedStream io.Reader, targetDirectory string) error {
	// Create a gzip reader to decompress the input stream
	// This step handles the gzip decompression layer
	decompressedStream, gzipError := gzip.NewReader(compressedStream)

	if gzipError != nil {
		return &CompressionError{
			message: fmt.Sprintf(
				"failed to create gzip reader for decompression: %s",
				gzipError.Error(),
			),
		}
	}

	// Create a tar reader to process the decompressed archive data
	// This handles the extraction of individual files and directories from the tar format
	tarArchiveReader := tar.NewReader(decompressedStream)

	// Process each entry in the tar archive until we reach the end
	for {
		// Read the next entry header from the tar archive
		archiveEntryHeader, readError := tarArchiveReader.Next()

		// Check if we've reached the end of the archive
		if readError == io.EOF {
			// Normal termination - we've processed all entries
			break
		}

		// Handle any other read errors
		if readError != nil {
			return &CompressionError{
				message: fmt.Sprintf(
					"failed to read next entry from tar archive: %s",
					readError.Error(),
				),
			}
		}

		// Determine the full target path for this archive entry
		entryTargetPath := filepath.Join(targetDirectory, archiveEntryHeader.Name)

		// Process the entry based on its type (directory, regular file, etc.)
		switch archiveEntryHeader.Typeflag {
		case tar.TypeDir:
			// Handle directory creation
			directoryCreationError := makePathWithFileMode(entryTargetPath, 0755)
			if directoryCreationError != nil {
				return &CompressionError{
					message: fmt.Sprintf(
						"failed to create directory '%s' during extraction: %s",
						entryTargetPath,
						directoryCreationError.Error(),
					),
				}
			}

		case tar.TypeReg:
			// Handle regular file extraction with safe initial permissions
			fileExtractionError := extractFileWithMode(
				entryTargetPath,
				tarArchiveReader,
				0600, // Safe default: read/write for owner only during creation
			)

			if fileExtractionError != nil {
				return &CompressionError{
					message: fmt.Sprintf(
						"failed to extract file '%s': %s",
						entryTargetPath,
						fileExtractionError.Error(),
					),
				}
			}

			// Set the final file permissions to match the original archive
			permissionError := setModeForExtract(
				entryTargetPath,
				fs.FileMode(archiveEntryHeader.Mode),
			)
			if permissionError != nil {
				// Log warning but don't fail the extraction
				fmt.Fprintf(os.Stderr,
					"Warning: failed to set permissions for '%s': %s\n",
					entryTargetPath,
					permissionError.Error(),
				)
			}

		default:
			// Reject unsupported file types to prevent security issues
			return &CompressionError{
				message: fmt.Sprintf(
					"unsupported archive entry type: %d (0x%x) for entry '%s'",
					archiveEntryHeader.Typeflag,
					archiveEntryHeader.Typeflag,
					archiveEntryHeader.Name,
				),
			}
		}
	}

	return nil
}

// makePathWithFileMode creates a directory at the specified path with the given
// file permissions, including any necessary parent directories. This function
// is used during archive extraction to create directory entries with appropriate
// permissions while ensuring the full directory tree exists.
//
// The function creates all necessary parent directories and sets the specified
// permissions on the target directory. Parent directories are created with the
// same permissions as the target directory.
//
// Parameters:
//   - directoryPath: The full path of the directory to create
//   - permissions: The file mode permissions to set on the directory
//
// Returns:
//   - error: The underlying system error if directory creation fails
//
// Example usage:
//   err := makePathWithFileMode("/path/to/new/dir", 0755)
//   if err != nil {
//       // Handle directory creation failure
//   }
func makePathWithFileMode(directoryPath string, permissions fs.FileMode) error {
	// Create the directory and any necessary parent directories
	// os.MkdirAll creates the entire directory tree as needed
	directoryCreationError := os.MkdirAll(directoryPath, permissions)
	if directoryCreationError != nil {
		return directoryCreationError
	}

	return nil
}

// extractFileWithMode extracts a regular file from a tar archive reader and writes
// it to the specified path with the given initial file permissions. This function
// handles the complete process of creating the file, writing its contents, and
// ensuring proper cleanup. The initial permissions provide security during file
// creation, and final permissions are typically set later by the caller.
//
// The extraction process:
// 1. Creates any necessary parent directories with 0770 permissions
// 2. Creates the target file with the specified initial permissions
// 3. Copies the file contents from the tar reader to the file
// 4. Ensures the file is properly closed
//
// Parameters:
//   - targetFilePath: The full path where the file should be extracted
//   - tarReader: The tar archive reader positioned at the file entry
//   - initialPermissions: The initial file permissions for security during creation
//
// Returns:
//   - error: CompressionError if any step of the extraction process fails
//
// Example usage:
//   err := extractFileWithMode("/path/to/file.txt", tarReader, 0600)
//   if err != nil {
//       // Handle file extraction failure
//   }
func extractFileWithMode(targetFilePath string, tarReader *tar.Reader, initialPermissions fs.FileMode) error {
	// Create any necessary parent directories for the target file
	// This ensures the full directory path exists before creating the file
	// Using 0700 for security - only owner needs access to create files
	parentDirectoryPath := filepath.Dir(targetFilePath)
	directoryCreationError := os.MkdirAll(parentDirectoryPath, 0700)

	if directoryCreationError != nil {
		return &CompressionError{
			message: fmt.Sprintf(
				"failed to create parent directories for '%s': %s",
				targetFilePath,
				directoryCreationError.Error(),
			),
		}
	}

	// Create the target file for writing with specified initial permissions
	outputFile, fileCreationError := os.OpenFile(targetFilePath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, initialPermissions)
	if fileCreationError != nil {
		return &CompressionError{
			message: fmt.Sprintf(
				"failed to create output file '%s': %s",
				targetFilePath,
				fileCreationError.Error(),
			),
		}
	}

	// Ensure the file is closed when the function exits, regardless of success or failure
	defer func() {
		if closeError := outputFile.Close(); closeError != nil {
			fmt.Fprintf(os.Stderr,
				"Warning: failed to close output file '%s': %s\n",
				targetFilePath,
				closeError.Error(),
			)
		}
	}()

	// Copy the file contents from the tar reader to the output file
	// This reads the data in chunks to handle large files efficiently
	bytesWritten, copyError := io.Copy(outputFile, tarReader)
	if copyError != nil {
		return &CompressionError{
			message: fmt.Sprintf(
				"failed to copy file contents to '%s' after writing %d bytes: %s",
				targetFilePath,
				bytesWritten,
				copyError.Error(),
			),
		}
	}

	return nil
}

// setModeForExtract applies the final file permissions to an extracted file.
// This function is called after file extraction to set the permissions that
// were stored in the original archive, preserving the file's access controls.
//
// The function performs the following steps:
// 1. Changes the file permissions using os.Chmod
// 2. Verifies the file still exists after the permission change
// 3. Reports any errors encountered during the process
//
// Parameters:
//   - filePath: The path to the file whose permissions should be changed
//   - targetPermissions: The desired file permissions from the archive
//
// Returns:
//   - error: Any error encountered during permission setting or verification
//
// Example usage:
//   err := setModeForExtract("/path/to/file.txt", 0644)
//   if err != nil {
//       // Handle permission setting failure
//   }
func setModeForExtract(filePath string, targetPermissions fs.FileMode) error {
	// Apply the specified permissions to the file
	// Note: os.Chmod may not be able to set all permission bits on some systems
	permissionChangeError := os.Chmod(filePath, targetPermissions)
	if permissionChangeError != nil {
		return permissionChangeError
	}

	// Verify the file still exists after the permission change
	// This helps catch any issues that might have occurred during the chmod operation
	_, fileStatError := os.Stat(filePath)
	if fileStatError != nil {
		return fileStatError
	}

	return nil
}
