package cmd

import (
	deviceCmd "github.com/sinzcloud/device-cli/cmd/device"
	otaCmd "github.com/sinzcloud/device-cli/cmd/ota"
	monitorCmd "github.com/sinzcloud/device-cli/cmd/monitor"
)

func init() {
	rootCmd.AddCommand(deviceCmd.DeviceCmd)
	rootCmd.AddCommand(otaCmd.OTACmd)
	rootCmd.AddCommand(monitorCmd.MonitorCmd)
}
