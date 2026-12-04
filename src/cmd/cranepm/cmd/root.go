package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "Cranepm",
	Short: "Package manager for Crane",
	Long: ` cranepm is a CLI tool for crane that downloads and manages docker containers for Crane. `,

}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(pullCmd)
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}


