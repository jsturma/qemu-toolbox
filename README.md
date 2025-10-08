# QEMU Toolbox

A Go library and toolset for interacting with QEMU virtual machines via the QMP (QEMU Machine Protocol).

## Features

- Connect to QEMU VMs via Unix socket or TCP
- Query VM status and information
- Control VM state (pause, resume, shutdown)
- Manage block devices and backups
- Listen for QMP events

## Installation

```bash
go get github.com/jsturma/qemu-toolbox
```

## Usage

### As a Library

```go
package main

import (
    "fmt"
    "log"
    "github.com/jsturma/qemu-toolbox/qmp"
)

func main() {
    // Connect to QMP socket
    client, err := qmp.Connect("/var/run/qemu-vm100.qmp", "unix")
    if err != nil {
        log.Fatal(err)
    }
    defer client.Close()

    // Query VM status
    status, err := client.QueryStatus()
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("VM is running: %v\n", status.Running)

    // List block devices
    disks, err := client.QueryBlock()
    if err != nil {
        log.Fatal(err)
    }
    for _, d := range disks {
        fmt.Printf("Disk: %s -> %s\n", d.Device, d.Inserted.File)
    }
}
```

### Building

Build for all platforms and architectures:

```bash
make build
```

This will create binaries in:
- `pkg/darwin-amd64/testclient` - macOS Intel (x86_64) binary
- `pkg/darwin-arm64/testclient` - macOS Apple Silicon (ARM64) binary
- `pkg/linux-amd64/testclient` - Linux AMD64/x86_64 binary
- `pkg/linux-arm64/testclient` - Linux ARM64 binary

Or build for specific platforms:

```bash
make build-darwin-amd64   # macOS Intel (x86_64)
make build-darwin-arm64   # macOS Apple Silicon (ARM64)
make build-linux-amd64    # Linux AMD64
make build-linux-arm64    # Linux ARM64
```

### Running the Test Client

The test client requires two parameters: socket path and network type.

```bash
# Unix socket connection
./testclient /var/run/qemu-vm100.qmp unix

# TCP connection
./testclient 127.0.0.1:4444 tcp
```

## API Reference

### Client Methods

- `Connect(socketPath, network string) (*Client, error)` - Connect to a QMP socket
- `Execute(command string, args map[string]interface{}) (*QMPResponse, error)` - Execute custom QMP command
- `QueryStatus() (*Status, error)` - Get VM status
- `QueryBlock() ([]BlockDevice, error)` - List block devices
- `Stop() error` - Pause the VM
- `Cont() error` - Resume the VM
- `Shutdown() error` - Gracefully power off the VM
- `Backup(jobID, device, target, syncMode string) error` - Start a backup job
- `CancelBackup(jobID string) error` - Cancel a backup job
- `Events(handler func(QMPResponse))` - Register event handler
- `Close() error` - Close the connection

## License

MIT

