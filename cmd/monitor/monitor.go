package monitor

import (
	"fmt"
	svc "github.com/sinzcloud/device-cli/internal/monitor"
	"github.com/spf13/cobra"
)

var MonitorCmd = &cobra.Command{
	Use: "monitor",
	Run: func(cmd *cobra.Command, args []string) {
		o, f := svc.Stats()
		fmt.Println("ONLINE:", o)
		fmt.Println("OFFLINE:", f)
	},
}
