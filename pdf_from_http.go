package validate

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"path/filepath"
	"strings"
)

var (
	ErrFileTooLarge    = errors.New("file size exceeds the maximum allowed limit")
	ErrInvalidFileType = errors.New("invalid file type; only PDF files are allowed")
)

func ValidatePDFFile(fileHeader *multipart.FileHeader, size ...int) error {
	// Size limit: 10MB

	mb := 10
	if len(size) > 0 {
		mb = size[0]
	}

	maxFileSize := mb * 1024 * 1024
	if fileHeader.Size > int64(maxFileSize) {
		return fmt.Errorf("%w limit of 10MB", ErrFileTooLarge)
	}

	ext := filepath.Ext(fileHeader.Filename)
	if strings.ToLower(ext) != ".pdf" {
		return fmt.Errorf("%w invalid file extension: %q; only .pdf is supported", ErrInvalidFileType, ext)
	}

	// Content-Type MIME type must be application/pdf
	contentType := fileHeader.Header.Get("Content-Type")
	if contentType != "application/pdf" {
		return fmt.Errorf("invalid MIME type: %q; expected application/pdf", contentType)
	}

	// Read first 5 bytes to verify PDF header signature (%PDF-)
	file, err := fileHeader.Open()
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	header := make([]byte, 5)
	if _, err := io.ReadFull(file, header); err != nil {
		return fmt.Errorf("failed to read file header: %w", err)
	}

	if string(header) != "%PDF-" {
		return fmt.Errorf("invalid file content: not a valid PDF document")
	}

	return nil
}
