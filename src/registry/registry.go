package registry

import (
	"fmt"
	"os"
	"path/filepath"

	"go.yaml.in/yaml/v3"
)

/* Addimage adds an image to the registry index. */
func Addimage(digest string, name string, url string, path string) (error){

	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	indexPath := filepath.Join(home, ".crane", "index.yaml")


	data := map[string]any{
		"schemaVersion": 1,
		"images": map[string]any{
			name: map[string]any{
				"digest":       digest,
				"name":         name,
				"url":          url,
				"path":         path,
			},
		},
	}

	output, err := yaml.Marshal(data)
	if err != nil {
		panic(err)
	}

	if err := os.WriteFile(indexPath, output, 0644); err != nil {
		panic(err)
	}
	return nil
}

/* FindImage finds an image in the registry index. */
func FindImage(name string) (map[string]any, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	indexPath := filepath.Join(home, ".crane", "index.yaml")

	data, err := os.ReadFile(indexPath)
	if err != nil {
		return nil, err
	}

	var index map[string]any

	if err := yaml.Unmarshal(data, &index); err != nil {
		return nil, err
	}

	images, ok := index["images"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("invalid image index")
	}

	image, exists := images[name]
	if !exists {
		return nil, fmt.Errorf("image %s not found", name)
	}

	imageData, ok := image.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("invalid image entry for %s", name)
	}

	return imageData, nil
}

func IsImage(name string) bool {
	home, err := os.UserHomeDir()
	if err != nil {
		return false
	}

	indexPath := filepath.Join(home, ".crane", "index.yaml")
	
	data, err := os.ReadFile(indexPath)
	if err != nil {
		return false
	}

	var index map[string]any

	if err := yaml.Unmarshal(data, &index); err != nil {
		return false
	}

	images, ok := index["images"].(map[string]any)
	if !ok {
		return false
	}

	_, exists := images[name]
	return exists
}