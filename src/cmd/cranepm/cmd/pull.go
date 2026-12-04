package cmd

import (
	"Crane/src/cmd/cranepm/cmd/image"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var pullCmd = &cobra.Command{
	Use:   "pull",
	Short: "pulls an image",
	RunE: func(cmd *cobra.Command, args []string) error {
		imagename := args[0]

		name := strings.Split(imagename, ":")[0]
		tag := strings.Split(imagename, ":")[1]

		url := "https://registry-1.docker.io/v2/library/" + name +  "/manifests/" + tag 
		fmt.Printf("[PULL] pulling image %v...", imagename)

		image.Pull(imagename, url)	

		return nil
	},
}

