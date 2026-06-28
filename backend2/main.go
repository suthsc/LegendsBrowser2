package main

import (
	"fmt"
	"log"
	"os"

	"github.com/robertjanetzko/LegendsBrowser2/backend2/server"
	"github.com/spf13/cobra"
)

var (
	file string
	port int
)

var rootCmd = &cobra.Command{
	Use:   "legendsbrowser2",
	Short: "Legends Browser 2 — sparse-index streaming XML backend",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Legends Browser 2 — sparse-index mode")
		if err := server.StartServer(file, port); err != nil {
			log.Fatal(err)
		}
	},
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&file, "world", "w", "", "path to legends.xml")
	rootCmd.PersistentFlags().IntVarP(&port, "port", "p", 58882, "port to listen on")
}
