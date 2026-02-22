package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	stealthMode bool
	exportFile  string
	countryCode string
)

var rootCmd = &cobra.Command{
	Use:   "ferrin",
	Short: "FerrinIpScanner - High-performance IP reconnaissance tool",
	Long: `A senior-grade network utility designed for both internal LAN 
discovery and external IP range scanning with adaptive rate limiting 
and Vietnam ISP priority detection.`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(scanCmd)

	rootCmd.PersistentFlags().BoolVarP(&stealthMode, "stealth", "s", false, "Enable stealth mode (randomized delays)")
	rootCmd.PersistentFlags().StringVarP(&exportFile, "export", "e", "", "Path to export results (JSON format)")
	rootCmd.PersistentFlags().StringVarP(&countryCode, "country", "c", "", "Filter results by ISO country code (e.g., VN)")
}