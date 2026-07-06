package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/sinzcloud/device-cli/internal/auth"
	"github.com/spf13/cobra"
)

var (
	usernameFlag string
	passwordFlag string
)

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Log in with credentials to obtain a token",
	Run: func(cmd *cobra.Command, args []string) {
		username := usernameFlag
		password := passwordFlag

		reader := bufio.NewReader(os.Stdin)

		if username == "" {
			fmt.Print("Enter username: ")
			input, err := reader.ReadString('\n')
			if err != nil {
				fmt.Printf("Error reading username: %v\n", err)
				os.Exit(1)
			}
			username = strings.TrimSpace(input)
		}

		if password == "" {
			fmt.Print("Enter password: ")
			input, err := reader.ReadString('\n')
			if err != nil {
				fmt.Printf("Error reading password: %v\n", err)
				os.Exit(1)
			}
			password = strings.TrimSpace(input)
		}

		token, err := auth.Login(username, password)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Login failed: %v\n", err)
			os.Exit(1)
		}

		err = auth.SaveToken(token)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to save token: %v\n", err)
			os.Exit(1)
		}

		fmt.Println("Login successful! Token saved successfully.")
		fmt.Printf("Token: %s\n", token)
	},
}

func init() {
	loginCmd.Flags().StringVarP(&usernameFlag, "username", "u", "", "Username for authentication")
	loginCmd.Flags().StringVarP(&passwordFlag, "password", "p", "", "Password for authentication")
	rootCmd.AddCommand(loginCmd)
}
