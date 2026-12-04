package cmd

import (
	"Crane/src/runtime"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var hostname string

var runCmd = &cobra.Command{
	Use:          "run [flags] <executable> [arguments...]",
	Short:        "Run a command inside a container",
	Args:         cobra.MinimumNArgs(1),
	SilenceUsage: true,
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		target := args[0]
		targetArgs := args[1:]

		fmt.Printf("[EXEC] %s %v\n", target, targetArgs)
		
		if hostname != "" {
			runtime.Hostname = hostname
		}

		exitCode, err := runtime.StartContainer(target)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[FAIL] %v\n", err)
			return nil
		}

		fmt.Printf("[OK] Exit code: %d\n", exitCode)
		return nil
	},
}