package cmd

import (
	"fmt"
	"os"

	"github.com/sinzcloud/device-cli/internal/auth"
	"github.com/spf13/cobra"
)

var logoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Log out and clear the saved token",
	Run: func(cmd *cobra.Command, args []string) {
		err := auth.ClearToken()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to clear token: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Logged out successfully. Local token cleared.")
	},
}

func init() {
	rootCmd.AddCommand(logoutCmd)
}
