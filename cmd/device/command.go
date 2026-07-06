package device

import (
	"fmt"
	"os"

	"github.com/sinzcloud/device-cli/internal/auth"
	svc "github.com/sinzcloud/device-cli/internal/device"
	"github.com/spf13/cobra"
)

var commandCmd = &cobra.Command{
	Use:  "command [sn] [cmd]",
	Args: cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		token, _ := cmd.Flags().GetString("token")
		if token == "" {
			token, _ = auth.ReadSavedToken()
		}
		res, err := svc.Command(token, args[0], args[1])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(res)
	},
}

func init() {
	DeviceCmd.AddCommand(commandCmd)
}

