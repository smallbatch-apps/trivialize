package services

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

// images and short audio clips only, not large media
const MaxUploadSize = 15 << 20 // 15MB

var allowedUploadExtensions = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".gif":  true,
	".webp": true,
	".mp3":  true,
	".wav":  true,
	".ogg":  true,
	".m4a":  true,
}

// filename is a fresh UUID, not client-supplied, to avoid collisions/traversal
func SaveUploadedFile(uploadDir string, companyID uuid.UUID, file multipart.File, header *multipart.FileHeader) (location, filename, diskPath string, err error) {
	if header.Size > MaxUploadSize {
		return "", "", "", fmt.Errorf("file too large (max %dMB)", MaxUploadSize>>20)
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if !allowedUploadExtensions[ext] {
		return "", "", "", errors.New("unsupported file type")
	}

	companyDir := filepath.Join(uploadDir, companyID.String())
	if err := os.MkdirAll(companyDir, 0755); err != nil {
		return "", "", "", err
	}

	filename = uuid.NewString() + ext
	diskPath = filepath.Join(companyDir, filename)

	dest, err := os.Create(diskPath)
	if err != nil {
		return "", "", "", err
	}
	defer dest.Close()

	if _, err := io.Copy(dest, file); err != nil {
		os.Remove(diskPath)
		return "", "", "", err
	}

	location = "/uploads/" + companyID.String() + "/" + filename
	return location, filename, diskPath, nil
}
