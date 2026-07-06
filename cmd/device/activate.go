package device

import (
	"fmt"
	"os"

	"github.com/sinzcloud/device-cli/internal/auth"
	svc "github.com/sinzcloud/device-cli/internal/device"
	"github.com/spf13/cobra"
)

var activateCmd = &cobra.Command{
	Use:  "activate [sn]",
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		token, _ := cmd.Flags().GetString("token")
		if token == "" {
			token, _ = auth.ReadSavedToken()
		}
		res, err := svc.Activate(token, args[0])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(res)
	},
}

func init() {
	DeviceCmd.AddCommand(activateCmd)
}

