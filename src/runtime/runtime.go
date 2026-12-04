package runtime

import (
	"Crane/src/registry"
	"Crane/src/runtime/image"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

// Constants for environment variable names and default values.
const (
	hostnameEnv     = "CRANE_HOSTNAME"
	rootfsEnv       = "CRANE_ROOTFS"
	DefaultHostname = "Crane"
)

type ContainerConfig struct {
	Rootfs     string   `json:"rootfs"`
	Hostname   string   `json:"hostname"`
	WorkingDir string   `json:"working_dir"`
	Env        []string `json:"env"`
}

// Hostname and Rootfs configure the next process started by Crane.
var (
	Hostname = DefaultHostname
	Rootfs   string
)


/* StartProcess starts a new process with the given name and arguments. 
|  Crane starts itself first as PID 1 to configure the environment then
|  replaces itself with the program.
*/

/* Commented out because it is outdated and needs to be updated.
func StartProcess(name string, args ...string) (int, error) {

	// Find the Crane executable.
	executable, err := os.Executable()
	if err != nil {

		return -1, fmt.Errorf("failed to locate Crane executable: %w", err)

	}

	childArgs := append([]string{"_init", name}, args...)
	cmd := exec.Command(executable, childArgs...)
	cmd.Env = make([]string, 0, len(os.Environ())+2)
	for _, entry := range os.Environ() {
		if !strings.HasPrefix(entry, hostnameEnv+"=") && !strings.HasPrefix(entry, rootfsEnv+"=") {
			cmd.Env = append(cmd.Env, entry)
		}
	}
	cmd.Env = append(cmd.Env, hostnameEnv+"="+Hostname, rootfsEnv+"="+Rootfs)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	CreateSysProcAttr()

	if err := cmd.Start(); err != nil {

		return -1, fmt.Errorf("failed to start process: %w", err)

	}

	fmt.Printf("[OK] PID: %d\n", cmd.Process.Pid)

	if err := cmd.Wait(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {

			return exitErr.ExitCode(), nil

		}

		return -1, fmt.Errorf("failed waiting for process: %w", err)
	}

	return 0, nil
}
*/


func CreateSysProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{
		Cloneflags: syscall.CLONE_NEWUSER |
			syscall.CLONE_NEWPID |
			syscall.CLONE_NEWUTS |
			syscall.CLONE_NEWNS ,

		UidMappings: []syscall.SysProcIDMap{
			{
				ContainerID: 0,
				HostID:      os.Getuid(),
				Size:        1,
			},
		},

		GidMappings: []syscall.SysProcIDMap{
			{
				ContainerID: 0,
				HostID:      os.Getgid(),
				Size:        1,
			},
		},

		GidMappingsEnableSetgroups: false,
	}
}


func StartContainer(name string) (int, error) {

	// Find the Crane executable.
	executable, err := os.Executable()
	if err != nil {

		return -1, fmt.Errorf("failed to locate Crane executable: %w", err)

	}

	/* Use the Entrypoint of the image as the command to run. */
	config, err := image.GetConfigs(name)
	if err != nil {
		return -1, fmt.Errorf("failed to get image config: %w", err)
	}

	// Get the registry entry for the image.
	registryEntry, err := registry.FindImage(name)
	if err != nil {
		return -1, fmt.Errorf("failed to find image in registry: %w", err)
	}

	// Get the rootfs path for the image.
	rootfsPath, ok := registryEntry["path"].(string)
	if !ok || rootfsPath == "" {
		return -1, fmt.Errorf("image path missing from registry entry")
	}

	rootfsPath = filepath.Join(rootfsPath, "rootfs")

	entrypoint := config["Entrypoint"].([]string)
	cmdconf := config["Cmd"].([]string)

	if len(entrypoint) == 0 && len(cmdconf) == 0 {
		return -1, fmt.Errorf("image has no entrypoint or cmd")
	}

	args := append([]string{}, entrypoint...)
	args = append(args, cmdconf...)

	// Prepare the container configuration.
	containerConfig := ContainerConfig{
		Rootfs:     rootfsPath,
		Hostname:   Hostname,
		WorkingDir: config["WorkingDir"].(string),
		Env:        config["Env"].([]string),
	}

	if containerConfig.WorkingDir == "" {
		containerConfig.WorkingDir = "/"
	}

	// Create a pipe to communicate the container configuration.
	configRead, configWrite, err := os.Pipe()
	if err != nil {
		return -1, fmt.Errorf("failed to create configuration pipe: %w", err)
	}

	// Summon the child process inside the container.
	childArgs := append([]string{"_init"}, args...)
	cmd := exec.Command(executable, childArgs...)

	cmd.Env = containerConfig.Env
	cmd.ExtraFiles = []*os.File{configRead}

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	cmd.SysProcAttr = CreateSysProcAttr()

	if err := cmd.Start(); err != nil {
		configRead.Close()
		configWrite.Close()
		return -1, fmt.Errorf("failed to start process: %w", err)
	}

	configRead.Close()

	if err := json.NewEncoder(configWrite).Encode(containerConfig); err != nil {
		configWrite.Close()
		cmd.Process.Kill()
		cmd.Wait()
		return -1, fmt.Errorf("failed to send container configuration: %w", err)
	}

	if err := configWrite.Close(); err != nil {
		cmd.Process.Kill()
		cmd.Wait()
		return -1, fmt.Errorf("failed to close configuration pipe: %w", err)
	}

	fmt.Printf("[OK] PID: %d\n", cmd.Process.Pid)

	if err := cmd.Wait(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {

			return exitErr.ExitCode(), nil

		}

		return -1, fmt.Errorf("failed waiting for process: %w", err)
	}

	return 0, nil
}
