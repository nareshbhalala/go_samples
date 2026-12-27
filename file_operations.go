package main

import (
	"fmt"
	"os"
)

func main() {
	// Create and open a unique temporary file for writing.
	file, err := os.CreateTemp("", "go-file-operations-*.txt")
	if err != nil {
		fmt.Printf("Could not create temporary file: %v\n", err)
		return
	}
	fileName := file.Name()
	defer os.Remove(fileName) // Clean up if a later operation fails.

	// Write content to the file.
	content := "Hello from Go!\nThis file was created with os.CreateTemp."
	if _, err := file.WriteString(content); err != nil {
		fmt.Printf("Could not write to %q: %v\n", fileName, err)
		file.Close()
		return
	}

	if err := file.Close(); err != nil {
		fmt.Printf("Could not close %q: %v\n", fileName, err)
		return
	}
	fmt.Printf("Created and wrote %q\n", fileName)

	// Read the complete file.
	data, err := os.ReadFile(fileName)
	if err != nil {
		fmt.Printf("Could not read %q: %v\n", fileName, err)
		return
	}
	fmt.Printf("Read %q:\n%s\n", fileName, data)

	// Delete the file.
	if err := os.Remove(fileName); err != nil {
		fmt.Printf("Could not delete %q: %v\n", fileName, err)
		return
	}
	fmt.Printf("Deleted %q\n", fileName)
}
