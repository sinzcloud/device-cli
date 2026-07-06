package ota

import (
	"fmt"
	svc "github.com/sinzcloud/device-cli/internal/ota"
	"github.com/spf13/cobra"
)

var deployCmd = &cobra.Command{
	Use: "deploy [version]",
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(svc.Deploy(args[0]))
	},
}

func init() {
	OTACmd.AddCommand(deployCmd)
}
