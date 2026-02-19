# Automaatio IO

A minimal set of secure input/output convenience functions designed to reduce repetitive code in automation projects. This package provides basic file operations with proper error handling and security considerations, focusing on common use cases that appear frequently across projects.

**Important note**: This is not intended as a comprehensive IO replacement library. It provides a curated set of convenience functions that will be extended over time based on actual project needs.

## Purpose

This package eliminates common patterns that appear across automation projects:
- Creating temporary files with secure permissions
- Writing data to files with automatic directory creation
- Verifying file integrity with checksums
- Extracting archives safely

## Features

### Core file operations
- **Secure temporary file creation** with configurable prefixes and owner-only permissions
- **Safe data writing** with automatic parent directory creation
- **SHA256 checksum verification** for data integrity validation

### Archive processing
- **Tar.gz extraction** with proper file permissions and directory structure preservation
- **Secure extraction** with validation of entry types

### Security features
- **Secure file permissions** (owner-only access by default)
- **Safe directory creation** with minimal required permissions
- **Comprehensive error handling** with detailed error context

## Installation

```bash
go get git.omnifi.foundation/cloud/automaatio/io
```

## Quick start

### Basic file operations

```go
package main

import (
    "fmt"
    "log"
    
    "git.omnifi.foundation/cloud/automaatio/io"
)

func main() {
    // Create a temporary file
    tempFile, err := io.CreateTemporaryFile("myapp-")
    if err != nil {
        log.Fatal(err)
    }
    defer tempFile.Close()
    
    // Create a temporary file with content
    configData := `{"host": "localhost", "port": 8080}`
    configPath, err := io.CreateTemporaryFileWithContent(configData)
    if err != nil {
        log.Fatal(err)
    }
    defer os.Remove(configPath)
    
    // Write data to a specific path
    data := []byte("Important application data")
    err = io.WriteDataToFile(data, "/path/to/config/app.conf")
    if err != nil {
        log.Fatal(err)
    }
}
```

### Checksum verification

```go
package main

import (
    "fmt"
    "log"
    
    "git.omnifi.foundation/cloud/automaatio/io"
)

func main() {
    // Verify file integrity
    expectedChecksum := "a665a45920422f9d417e4867efdc4fb8a04a1f3fff1fa07e998e86f7f7a27ae3"
    isValid, err := io.VerifyFileSHA256Checksum("/path/to/file.txt", expectedChecksum)
    if err != nil {
        log.Fatal(err)
    }
    
    if isValid {
        fmt.Println("File integrity verified")
    } else {
        fmt.Println("File has been modified or corrupted")
    }
}
```

### Archive extraction

```go
package main

import (
    "log"
    "os"
    
    "git.omnifi.foundation/cloud/automaatio/io/compression"
)

func main() {
    // Extract tar.gz archive
    archiveFile, err := os.Open("application.tar.gz")
    if err != nil {
        log.Fatal(err)
    }
    defer archiveFile.Close()
    
    err = compression.ExtractTarGzipArchive(archiveFile, "/path/to/extract/")
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Println("Archive extracted successfully")
}
```

## API reference

### Core package functions

#### `CreateTemporaryFile(prefix string) (*os.File, error)`
Creates a temporary file with the specified prefix and secure permissions (0600).

#### `CreateTemporaryFileWithContent(content string) (string, error)`
Creates a temporary file with the given content and returns the file path.

#### `WriteDataToFile(data []byte, destinationPath string) error`
Writes binary data to a file, creating parent directories as needed with secure permissions.

#### `VerifyFileSHA256Checksum(filePath string, expectedChecksum string) (bool, error)`
Calculates SHA256 checksum of a file and compares it with the expected value.

### Compression package functions

#### `ExtractTarGzipArchive(compressedStream io.Reader, targetDirectory string) error`
Extracts a gzip-compressed tar archive while preserving file permissions and directory structure.

## Error handling

All functions return detailed error information through custom error types:

- **`IOError`**: General input/output operation failures
- **`CompressionError`**: Archive processing failures

Each error includes context about the operation that failed and the underlying cause.

## Security considerations

- Files are created with 0600 permissions (owner read/write only)
- Directories are created with 0700 permissions (owner access only)
- No support for symbolic links in archive extraction (security measure)
- Path traversal protection in archive extraction
- Input validation on all operations

## Performance

The library includes comprehensive benchmarks for all operations:

```bash
# Run performance benchmarks
go test -bench=. ./...
```

Typical performance characteristics:
- Temporary file creation: ~80-90μs per operation
- SHA256 verification: ~500MB/s throughput
- Data writing: ~400MB/s for large files
- Archive extraction: ~15ms for 100 files

## Testing

Run the complete test suite:

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run benchmarks
go test -bench=. ./...
```

The package includes:
- **Unit tests** for all public functions
- **Error recovery tests** for failure scenarios
- **Concurrent operation tests** for thread safety
- **Performance benchmarks** for all operations

## Requirements

- Go 1.25 or later
- No external dependencies (uses only Go standard library)

## License

This project is licensed under the GNU Lesser General Public License v3.0 (LGPL-3.0). See the [LICENSE.txt](LICENSE.txt) file for complete license terms.

## Contributing

This package follows strict code quality standards:

- Verbose comments and documentation
- No abbreviations in variable or function names
- Comprehensive error handling
- Security-first approach to all operations

## Development philosophy

This package prioritizes:
- **Minimal scope**: Only includes functions that solve real, recurring problems
- **Security by default**: All operations use secure permissions and practices
- **Gradual expansion**: New functions are added based on actual project needs
- **Consistency**: All functions follow the same patterns for error handling and security

## Roadmap

This library will expand gradually based on actual usage patterns in automation projects. Potential future additions may include:
- Additional hash algorithms (SHA512, Blake3)
- Configuration file processing (YAML, JSON, TOML)
- Stream processing for large files
- File system monitoring capabilities