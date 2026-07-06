package device

import (
	"fmt"
	svc "github.com/sinzcloud/device-cli/internal/device"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use: "list",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(svc.List())
	},
}

func init() {
	DeviceCmd.AddCommand(listCmd)
}
