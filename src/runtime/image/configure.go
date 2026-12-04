package image

import (
	"Crane/src/registry"
	"fmt"
	"os"
	"path/filepath"

	"github.com/tidwall/gjson"
)

/* GetConfigs gets the configs for an image from the index. */
func GetConfigs(image string) (map[string]any, error) {
	imageData, err := registry.FindImage(image)
	if err != nil {
		return nil, fmt.Errorf("failed to find image: %w", err)
	}

	imagePath, ok := imageData["path"].(string)
	if !ok || imagePath == "" {
		return nil, fmt.Errorf("image path missing from index")
	}

	configData, err := os.ReadFile(filepath.Join(imagePath, "config.json"))
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	env := gjson.GetBytes(configData, "config.Env").Array()
	cmd := gjson.GetBytes(configData, "config.Cmd").Array()
	entrypoint := gjson.GetBytes(configData, "config.Entrypoint").Array()

	configs := make(map[string]any)

	configs["Env"] = make([]string, 0, len(env))
	for _, e := range env {
		configs["Env"] = append(configs["Env"].([]string), e.String())
	}

	configs["Cmd"] = make([]string, 0, len(cmd))
	for _, c := range cmd {
		configs["Cmd"] = append(configs["Cmd"].([]string), c.String())
	}

	configs["Entrypoint"] = make([]string, 0, len(entrypoint))
	for _, ep := range entrypoint {
		configs["Entrypoint"] = append(configs["Entrypoint"].([]string), ep.String())
	}

	configs["WorkingDir"] = gjson.GetBytes(configData, "config.WorkingDir").String()
	configs["User"] = gjson.GetBytes(configData, "config.User").String()

	return configs, nil
}