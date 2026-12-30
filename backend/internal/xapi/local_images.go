package xapi

import (
	"fmt"
	"log/slog"
	"os"
	"path"
	"path/filepath"
	"regexp"

	"nest-backend/internal/models"
)

var imagePathPattern = regexp.MustCompile(`^x/[0-9]{1,19}/3_[0-9]+\.(jpg|png|webp)$`)

func SaveLocalImages(root, id string, images []models.ImportedImage) ([]models.ImageFile, error) {
	if len(images) == 0 {
		return nil, nil
	}
	if !postIDPattern.MatchString(id) {
		return nil, fmt.Errorf("invalid X post ID")
	}
	dir := filepath.Join(root, "x", id)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	var files []models.ImageFile
	for _, image := range images {
		if !imageKeyPattern.MatchString(image.MediaKey) {
			return nil, fmt.Errorf("invalid X media key")
		}
		var extension string
		switch image.ContentType {
		case "image/jpeg":
			extension = ".jpg"
		case "image/png":
			extension = ".png"
		case "image/webp":
			extension = ".webp"
		default:
			return nil, fmt.Errorf("unsupported photo format")
		}
		name := image.MediaKey + extension
		if err := writeImage(dir, name, image.Data); err != nil {
			return nil, err
		}
		image.Path = path.Join("x", id, name)
		files = append(files, image.ImageFile)
	}
	return files, nil
}

func writeImage(dir, name string, data []byte) error {
	file, err := os.CreateTemp(dir, ".download-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.Write(data)
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(file.Name(), filepath.Join(dir, name))
}

func OpenLocalImage(root, relativePath string) (*os.File, error) {
	if !imagePathPattern.MatchString(relativePath) {
		return nil, os.ErrNotExist
	}
	return os.Open(filepath.Join(root, filepath.FromSlash(relativePath)))
}

// ReadLocalImages loads photos saved by the earlier filesystem importer.
func ReadLocalImages(root, id string) ([]models.ImportedImage, error) {
	if !postIDPattern.MatchString(id) {
		return nil, nil
	}
	dir := filepath.Join(root, id)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var images []models.ImportedImage
	for _, entry := range entries {
		key := entry.Name()
		if !entry.Type().IsRegular() || !imageKeyPattern.MatchString(key) {
			continue
		}
		file, err := os.Open(filepath.Join(dir, key))
		if err != nil {
			slog.Warn("could not open local X photo", "post_id", id, "media_key", key, "error", err)
			continue
		}
		image, err := readImage(file)
		file.Close()
		if err != nil {
			slog.Warn("could not read local X photo", "post_id", id, "media_key", key, "error", err)
			continue
		}
		image.MediaKey = key
		image.Position = len(images) + 1
		images = append(images, image)
		if len(images) == maxImagesPerPost {
			break
		}
	}
	return images, nil
}
