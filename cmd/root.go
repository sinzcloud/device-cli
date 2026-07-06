package cmd

import (
	"github.com/sinzcloud/device-cli/internal/auth"
	"github.com/spf13/cobra"
	"os"
)

var Version = "v2.0.1"
var TokenFlag string

var rootCmd = &cobra.Command{
	Use:     "device-cli",
	Short:   "Enterprise IoT DeviceOps CLI",
	Version: Version,
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&TokenFlag, "token", "t", "", "Authentication token")
}

// GetToken returns the token from the CLI flag or the saved storage
func GetToken() string {
	if TokenFlag != "" {
		return TokenFlag
	}
	t, _ := auth.ReadSavedToken()
	return t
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

