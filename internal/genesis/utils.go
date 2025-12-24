package genesis

import (
	"fmt"
	"os"
)

// saveToFile saves data to a file
func saveToFile(filename string, data []byte) error {
	// Create directory if it doesn't exist
	dir := filename[:len(filename)-len(filename[len(filename)-1:])]
	if dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory: %w", err)
		}
	}

	// Write file
	if err := os.WriteFile(filename, data, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

// loadFromFile loads data from a file
func loadFromFile(filename string) ([]byte, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}
	return data, nil
}
