package cmd

import (
	"Crane/src/cmd/cranepm/cmd/image"
	"fmt"

	"github.com/spf13/cobra"
)

var pullCmd = &cobra.Command{
	Use:   "pull",
	Short: "pulls an image",
	RunE: func(cmd *cobra.Command, args []string) error {
		imagename := args[0]

		fmt.Printf("[PULL] pulling image %v...", imagename)

		image.Pull(imagename)	

		return nil
	},
}

