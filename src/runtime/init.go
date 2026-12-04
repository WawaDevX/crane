package runtime

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"syscall"
)


func InitProcess(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("missing executable")
	}

	name := args[0]
	programArgs := args[1:]

	// Read the container configuration from the parent process.
	configFile := os.NewFile(3, "container-config")
	if configFile == nil {
		return fmt.Errorf("missing container configuration file")
	}
	defer configFile.Close()

	var config ContainerConfig
	if err := json.NewDecoder(configFile).Decode(&config); err != nil {
		return fmt.Errorf("failed to read container configuration: %w", err)
	}

	if config.Rootfs == "" {
		return fmt.Errorf("missing root filesystem path")
	}

	if err := syscall.Mount(
		"",
		"/",
		"",
		syscall.MS_REC|syscall.MS_PRIVATE,
		"",
	); err != nil {
		return fmt.Errorf("failed to make mounts private: %w", err)
	}

	if err := syscall.Chroot(config.Rootfs); err != nil {
		return fmt.Errorf("failed to change root filesystem to %s: %w", config.Rootfs, err)
	}

	if err := os.Chdir(config.WorkingDir); err != nil {
		return fmt.Errorf("failed to change working directory: %w", err)
	}

	if err := os.MkdirAll("/proc", 0755); err != nil {
	return fmt.Errorf("failed to create /proc: %w", err)
	}

	if err := syscall.Mount(
		"proc",
		"/proc",
		"proc",
		0,
		"",
	); err != nil {
		return fmt.Errorf("failed to mount proc: %w", err)
	}

	if config.Hostname != "" {
		if err := syscall.Sethostname([]byte(config.Hostname)); err != nil {
			return fmt.Errorf("failed to set hostname: %w", err)
		}
	}

	if config.WorkingDir != "" {
		if err := os.Chdir(config.WorkingDir); err != nil {
			return fmt.Errorf("failed to change working directory to %s: %w", config.WorkingDir, err)
		}
	}

	path, err := exec.LookPath(name)
	if err != nil {
		return fmt.Errorf("failed to locate executable %s: %w", name, err)
	}

	// Close the configuration file before executing the program.
	configFile.Close()

	// Swap Crane with the program.
	if err := syscall.Exec(
		path,
		append([]string{name}, programArgs...),
		config.Env,
	); err != nil {
		return fmt.Errorf("failed to execute %s: %w", name, err)
	}

	return nil
}
