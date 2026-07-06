package cmd

import (
	deviceCmd "device-cli/cmd/device"
	otaCmd "device-cli/cmd/ota"
	monitorCmd "device-cli/cmd/monitor"
)

func init() {
	rootCmd.AddCommand(deviceCmd.DeviceCmd)
	rootCmd.AddCommand(otaCmd.OTACmd)
	rootCmd.AddCommand(monitorCmd.MonitorCmd)
}
