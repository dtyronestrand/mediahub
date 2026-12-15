package importer

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

func copyFile(sourcePath string, destinationPath string) error {

	source, err := os.Open(sourcePath)
	if err != nil {
		return fmt.Errorf("opening %s: %w", sourcePath, err)
	}
	defer source.Close()

	partialPath := destinationPath + ".partial"
	destination, err := os.OpenFile(partialPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return fmt.Errorf("creating %s: %w", partialPath, err)
	}

	_, copyErr := io.Copy(destination, source)
	closeErr := destination.Close()
	if copyErr != nil || closeErr != nil {
		os.Remove(partialPath)
		return fmt.Errorf("copying to %s: %w", partialPath, errors.Join(copyErr, closeErr))
	}

	if err := os.Rename(partialPath, destinationPath); err != nil {
		os.Remove(partialPath)
		return fmt.Errorf("renaming %s to %s: %w", partialPath, destinationPath, err)
	}
	return nil
}

func ImportFile(sourcePath string, destinationPath string) error {
	if _, err := os.Stat(destinationPath); err == nil {
		return fmt.Errorf("importing to %s: %w", destinationPath, fs.ErrExist)

	}
	if err := os.MkdirAll(filepath.Dir(destinationPath), 0o755); err != nil {
		return fmt.Errorf("creating folder for %s: %w", destinationPath, err)
	}
	if err := os.Link(sourcePath, destinationPath); err == nil {
		return nil
	}
	return copyFile(sourcePath, destinationPath)
}
