package cmd

import (
	"github.com/spf13/cobra"
	"os"
)

var Version = "v2.0.1"

var rootCmd = &cobra.Command{
	Use:     "device-cli",
	Short:   "Enterprise IoT DeviceOps CLI",
	Version: Version,
}

func cleanOldVersion() {
	exe, err := os.Executable()
	if err == nil {
		oldExe := exe + ".old"
		if _, err := os.Stat(oldExe); err == nil {
			_ = os.Remove(oldExe)
		}
	}
}

func Execute() {
	cleanOldVersion()
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
