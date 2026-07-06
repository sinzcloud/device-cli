package monitor

import (
	"fmt"
	"os"

	"github.com/sinzcloud/device-cli/internal/auth"
	svc "github.com/sinzcloud/device-cli/internal/monitor"
	"github.com/spf13/cobra"
)

var MonitorCmd = &cobra.Command{
	Use: "monitor",
	Run: func(cmd *cobra.Command, args []string) {
		token, _ := cmd.Flags().GetString("token")
		if token == "" {
			token, _ = auth.ReadSavedToken()
		}
		o, f, err := svc.Stats(token)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("ONLINE:", o)
		fmt.Println("OFFLINE:", f)
	},
}

