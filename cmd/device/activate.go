package device

import (
	"fmt"
	svc "github.com/sinzcloud/device-cli/internal/device"
	"github.com/spf13/cobra"
)

var activateCmd = &cobra.Command{
	Use: "activate [sn]",
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(svc.Activate(args[0]))
	},
}

func init() {
	DeviceCmd.AddCommand(activateCmd)
}
