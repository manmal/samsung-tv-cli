package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "samsung-tv",
	Short: "Control Samsung Smart TVs from the command line",
	Long:  `A comprehensive CLI for controlling Samsung Smart TVs via WebSocket API.`,
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
