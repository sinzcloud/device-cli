package device

import (
	"fmt"
	svc "github.com/sinzcloud/device-cli/internal/device"
	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use: "status [sn]",
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(svc.Status(args[0]))
	},
}

func init() {
	DeviceCmd.AddCommand(statusCmd)
}
