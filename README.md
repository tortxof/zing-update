# ⚡📦 zing-update

A Go library and CLI tools for creating file manifests with content-defined chunking to enable efficient delta updates.

## Overview

This project is a work-in-progress Go library and CLI tools for building and verifying file manifests using content-defined chunking. It splits files into chunks using Rabin fingerprinting and computes SHA-256 hashes for each chunk, enabling efficient delta updates.

## Features

- **Content-defined chunking**: Uses Rabin fingerprinting (via restic/chunker) for automatic chunk boundaries
- **Manifest generation**: Creates JSON manifests with file metadata and chunk hashes
- **Manifest verification**: Validates files against manifests to detect changes
- **Z85 encoding**: Compact encoding for hashes and polynomial values (safe for JSON)

## Planned Features

- Deduplication of unchanged chunks
- Delta update downloads
- Client update mechanism

## Installation

```bash
go get github.com/yourusername/updater
```

## Components

### Library (`updater.go`)

The core library provides:

- `BuildManifest(path, version)` - Creates a manifest for a directory with a random polynomial
- `BuildManifestWithPol(path, version, pol)` - Creates a manifest with a specific polynomial
- `Manifest` struct - Contains version, polynomial, and file nodes with chunk information
- `Node` struct - Represents a file with its chunks
- `Chunk` struct - Contains offset, length, and SHA-256 hash of a chunk

### CLI Tools

#### build-manifest

Creates a JSON manifest for a directory:

```bash
go run ./cmd/build-manifest /path/to/directory > manifest.json
```

Output format:
```json
{
  "version": "0.0.0",
  "pol": "encoded-polynomial",
  "nodes": [
    {
      "path": "filename",
      "type": 0,
      "size": 12345,
      "chunks": [
        {"o": 0, "l": 1024, "h": "encoded-hash"}
      ]
    }
  ]
}
```

**Field descriptions:**
- `version`: Manifest version string
- `pol`: Z85-encoded Rabin polynomial used for chunking
- `nodes`: Array of file nodes (regular files only)
  - `path`: File path (includes the path passed to BuildManifest)
  - `type`: File type indicator (always 0 for regular files)
  - `size`: File size in bytes
  - `chunks`: Array of content-defined chunks
    - `o`: Byte offset where chunk starts in the file
    - `l`: Chunk length in bytes
    - `h`: Z85-encoded SHA-256 hash of the chunk data

#### check-manifest

Verifies files against a manifest, reporting any changed chunks:

```bash
go run ./cmd/check-manifest manifest.json
```

Reports mismatches between current files and manifest chunks.

## Future Use Case

When complete, this system will be designed for software update scenarios where:

1. A server maintains the canonical file versions
2. Clients have potentially outdated versions
3. Network bandwidth should be minimized
4. Only changed portions of files need to be transferred

Currently, the manifest serves as a catalog for detecting file changes. Future versions will enable clients to download only the chunks they need.

## Dependencies

- `github.com/restic/chunker` - Content-defined chunking using Rabin fingerprints
- `github.com/tortxof/z85` - Z85 (ZeroMQ Base-85) encoding for compact hash representation
