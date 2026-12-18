package utils

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/imposter-project/imposter-go/pkg/logger"
)

// ValidatePath validates a file path to ensure it is within the base directory
func ValidatePath(path string, baseDir string) (string, error) {
	cleanedBaseDir := filepath.Clean(baseDir)
	filePath := filepath.Clean(filepath.Join(cleanedBaseDir, path))
	relativePath, err := filepath.Rel(cleanedBaseDir, filePath)

	if err != nil || relativePath == ".." ||
		strings.HasPrefix(relativePath, ".."+string(filepath.Separator)) || filepath.IsAbs(relativePath) {
		msg := fmt.Sprintf("file path escapes base directory: %s", filePath)
		logger.Errorln(msg)
		return "", errors.New(msg)
	}
	return filePath, nil
}
