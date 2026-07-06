package device

import (
	"fmt"
	svc "github.com/sinzcloud/device-cli/internal/device"
	"github.com/spf13/cobra"
)

var commandCmd = &cobra.Command{
	Use: "command [sn] [cmd]",
	Args: cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(svc.Command(args[0], args[1]))
	},
}

func init() {
	DeviceCmd.AddCommand(commandCmd)
}
