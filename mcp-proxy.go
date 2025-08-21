package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"

	"mcp-proxy/internal/pkg/cmdline"
	"mcp-proxy/internal/pkg/proxy"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"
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

	stdioServers := [][]string{}
	for _, s := range stdioserver {
		parsed, err := cmdline.ParseCmd(s)
		if err != nil {
			return err
		}
		stdioServers = append(stdioServers, parsed)
	}

	ctx := context.Background()
	mcpProxy := proxy.NewProxy(ctx)

	for _, serverCmd := range stdioServers {
		log.Printf("Starting stdio server: %v", serverCmd)
		client := mcp.NewClient(&mcp.Implementation{Name: "mcp-client", Version: "v0.0.1"}, nil)
		transport := mcp.NewCommandTransport(exec.Command(serverCmd[0], serverCmd[1:]...))
		session, err := client.Connect(ctx, transport)
		if err != nil {
			return fmt.Errorf("failed to create client for stdio server %v: %w", serverCmd, err)
		}
		// Use the command as the ID
		id := strings.Join(serverCmd, " ")
		if err := mcpProxy.AddRemote(id, client, session); err != nil {
			return fmt.Errorf("failed to add remote for stdio server %v: %w", serverCmd, err)
		}
	}
	/*
	   addr := fmt.Sprintf("%s:%d", server, port)
	   return mcpProxy.ListenAndServe(addr)
	*/
	return nil
}
