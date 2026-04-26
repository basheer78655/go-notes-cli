package storage

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Note represents a markdown note.
type Note struct {
	Title     string
	Content   string
	Path      string
	UpdatedAt time.Time
}

// GetStorageDir returns the directory where notes are stored.
// Defaults to ~/.local/share/go-notes-cli
func GetStorageDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(home, ".local", "share", "go-notes-cli")
	return dir, nil
}

// InitStorage ensures the storage directory exists.
func InitStorage() error {
	dir, err := GetStorageDir()
	if err != nil {
		return err
	}
	return os.MkdirAll(dir, 0755)
}

// ListNotes returns all notes in the storage directory.
func ListNotes() ([]Note, error) {
	dir, err := GetStorageDir()
	if err != nil {
		return nil, err
	}

	var notes []Note
	err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(d.Name(), ".md") {
			info, err := d.Info()
			if err != nil {
				return err
			}
			notes = append(notes, Note{
				Title:     strings.TrimSuffix(d.Name(), ".md"),
				Path:      path,
				UpdatedAt: info.ModTime(),
			})
		}
		return nil
	})

	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []Note{}, nil
		}
		return nil, err
	}
	return notes, nil
}

// SaveNote saves a note to disk.
func SaveNote(title, content string) error {
	dir, err := GetStorageDir()
	if err != nil {
		return err
	}

	// Simple sanitization for filename
	filename := strings.ReplaceAll(title, " ", "_") + ".md"
	path := filepath.Join(dir, filename)

	return os.WriteFile(path, []byte(content), 0644)
}

// ReadNote reads a note's content from disk.
func ReadNote(title string) (string, error) {
	dir, err := GetStorageDir()
	if err != nil {
		return "", err
	}

	filename := strings.ReplaceAll(title, " ", "_") + ".md"
	path := filepath.Join(dir, filename)

	content, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

// DeleteNote removes a note from disk.
func DeleteNote(title string) error {
	dir, err := GetStorageDir()
	if err != nil {
		return err
	}

	filename := strings.ReplaceAll(title, " ", "_") + ".md"
	path := filepath.Join(dir, filename)

	return os.Remove(path)
}
