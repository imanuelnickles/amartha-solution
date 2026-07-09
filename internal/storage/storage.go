package storage

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
)

const defaultBasePath = "./local/"

type storage struct {
	basePath string
}

type StorageDownloadResponse struct {
	Filename    string
	ContentType string
	Data        []byte
}

type Storage interface {
	UploadImage(fileData []byte, destinationPath string, filename string) error
	DownloadImage(filename string) (StorageDownloadResponse, error)
}

func NewStorage() Storage {
	return &storage{basePath: defaultBasePath}
}

func (s *storage) UploadImage(fileData []byte, destinationPath string, filename string) error {
	dir := filepath.Join(s.basePath, destinationPath)
	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		return fmt.Errorf("failed to create destination dir: %w", err)
	}

	fullPath := filepath.Join(dir, filename)
	if err := os.WriteFile(fullPath, fileData, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

func (s *storage) DownloadImage(filename string) (StorageDownloadResponse, error) {
	fullPath := filepath.Join(s.basePath, filename)

	data, err := os.ReadFile(fullPath)
	if err != nil {
		return StorageDownloadResponse{}, fmt.Errorf("failed to read file: %w", err)
	}

	return StorageDownloadResponse{
		Filename:    filepath.Base(fullPath),
		ContentType: http.DetectContentType(data),
		Data:        data,
	}, nil
}
