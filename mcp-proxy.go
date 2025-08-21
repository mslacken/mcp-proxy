package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"mcp-proxy/internal/pkg/cmdline"
)

const defaultPort = 8666

var (
	stdioserver []string
	server      string = "localhost"
	port        int    = 8666
)

var rootCmd = &cobra.Command{
	Use:   "mcp-proxy",
	Short: "A proxy for MCP",
	Long:  `A proxy for MCP that can be configured via command line.`,
	RunE:  mainLoop,
}

func init() {
	rootCmd.Flags().StringArrayVarP(&stdioserver, "stdioserver", "s", []string{}, "stdio server command")
	rootCmd.Flags().StringVarP(&server, "server", "S", "", "server address")
	rootCmd.Flags().IntVarP(&port, "port", "p", 0, "server port")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func mainLoop(cmd *cobra.Command, args []string) error {
	if !cmd.Flags().Changed("port") {
		parsedHost, parsedPort, err := cmdline.ParseServerAndPort(server)
		if err != nil {
			return err
		}
		if parsedPort != 0 {
			server = parsedHost
			port = parsedPort
		}
	}

	fmt.Printf("stdioserver: %v\n", stdioserver)
	fmt.Printf("server: %s\n", server)
	fmt.Printf("port: %d\n", port)
	return nil
}
