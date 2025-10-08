package main

import (
	"fmt"
	"log"
	"os"

	"github.com/jsturma/qemu-toolbox/qmp"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintf(os.Stderr, "Usage: %s <socket-path> <network-type>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Example: %s /var/run/qemu-vm100.qmp unix\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "         %s 127.0.0.1:4444 tcp\n", os.Args[0])
		os.Exit(1)
	}

	socketPath := os.Args[1]
	networkType := os.Args[2]

	client, err := qmp.Connect(socketPath, networkType)
	if err != nil {
		log.Fatalf("connect error: %v", err)
	}
	defer client.Close()

	// Listen for QMP events (optional)
	client.Events(func(e qmp.QMPResponse) {
		fmt.Printf("Event: %s\n", e.Event)
	})

	// Get VM status
	status, err := client.QueryStatus()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("VM is running: %v\n", status.Running)

	// List disks
	disks, err := client.QueryBlock()
	if err != nil {
		log.Fatal(err)
	}
	for _, d := range disks {
		fmt.Printf("Disk: %s -> %s\n", d.Device, d.Inserted.File)
	}

	// Pause VM
	if err := client.Stop(); err != nil {
		log.Fatal(err)
	}
	fmt.Println("VM paused")

	// Resume VM
	if err := client.Cont(); err != nil {
		log.Fatal(err)
	}
	fmt.Println("VM resumed")

	// Start a backup
	if err := client.Backup("job0", "drive0", "/tmp/backup.qcow2", "full"); err != nil {
		log.Fatalf("Backup failed: %v", err)
	}
	fmt.Println("Backup started")
}
