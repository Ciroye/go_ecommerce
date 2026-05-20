package services

import (
	"ecommerce/internal/interfaces"
	"errors"
	"fmt"
	"mime/multipart"
	"path/filepath"
	"strings"
)

var validImageExtensions = map[string]bool{
	"jpg":  true,
	"jpeg": true,
	"png":  true,
	"gif":  true,
	"bmp":  true,
}

type UploadService struct {
	provider interfaces.UploadProvider
}

func NewUploadService(provider interfaces.UploadProvider) *UploadService {
	return &UploadService{provider: provider}
}

func (s *UploadService) UploadProductImage(file *multipart.FileHeader, productID int) (string, error) {
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(file.Filename), "."))
	if !validImageExtensions[ext] {
		return "", errors.New("invalid image extension")
	}

	path := fmt.Sprintf("products/%d/%s", productID, file.Filename)
	return s.provider.UploadFile(file, path)
}
