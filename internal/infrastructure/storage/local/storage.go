package localstorage

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

type Storage struct {
	rootDir string
}

func New(rootDir string) (*Storage, error) {
	if rootDir == "" {
		rootDir = "var/storage"
	}

	if err := os.MkdirAll(rootDir, 0o755); err != nil {
		return nil, fmt.Errorf("create local storage root: %w", err)
	}

	return &Storage{rootDir: rootDir}, nil
}

func (s *Storage) Save(_ context.Context, key string, data []byte, _ string) (string, error) {
	path := filepath.Join(s.rootDir, filepath.FromSlash(key))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", fmt.Errorf("create local storage directory: %w", err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", fmt.Errorf("write local storage object: %w", err)
	}
	return key, nil
}

func (s *Storage) Delete(_ context.Context, location string) error {
	if location == "" {
		return nil
	}

	path := filepath.Join(s.rootDir, filepath.FromSlash(location))
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("delete local storage object: %w", err)
	}

	return nil
}
