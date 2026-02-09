package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	gomcp "github.com/Mercury0226/vibekey/internal/mcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(mcpServerCmd)

	mcpServerCmd.Flags().String("client", "", "MCP client identifier (set by vibekey install)")
	mcpServerCmd.Flags().String("token", "", "MCP client token (use --token-env to read from env)")
	mcpServerCmd.Flags().String("token-env", "", "Environment variable containing the MCP client token")
}

var mcpServerCmd = &cobra.Command{
	Use:    "mcp-server",
	Short:  "Start the MCP server (called by AI tools, not typically run manually)",
	Hidden: true, // Hide from main help since it's called by AI tools
	RunE: func(cmd *cobra.Command, args []string) error {
		clientID, _ := cmd.Flags().GetString("client")
		if clientID == "" {
			clientID = os.Getenv("VIBEKEY_MCP_CLIENT")
		}
		token, _ := cmd.Flags().GetString("token")
		tokenEnv, _ := cmd.Flags().GetString("token-env")
		if token == "" {
			if tokenEnv == "" {
				tokenEnv = "VIBEKEY_MCP_TOKEN"
			}
			token = os.Getenv(tokenEnv)
		}

		store, err := openStore()
		if err != nil {
			fmt.Fprintf(os.Stderr, "[vibekey-mcp] Error opening vault: %v\n", err)
			return err
		}
		defer store.Close()

		authorized := false
		if clientID != "" && token != "" {
			ok, err := store.ValidateMcpClientToken(clientID, token)
			if err != nil {
				fmt.Fprintf(os.Stderr, "[vibekey-mcp] Error validating client token: %v\n", err)
			}
			authorized = ok
		}
		if !authorized {
			fmt.Fprintln(os.Stderr, "[vibekey-mcp] Warning: client token missing or invalid; sensitive tools disabled")
		}

		// Set up graceful shutdown with signal handling
		ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer cancel()

		fmt.Fprintf(os.Stderr, "[vibekey-mcp] Server started\n")
		server := gomcp.RegisterTools(store, gomcp.ServerOptions{
			ClientID:        clientID,
			EnableSensitive: authorized,
		})

		errCh := make(chan error, 1)
		go func() {
			errCh <- server.Run(ctx, &mcp.StdioTransport{})
		}()

		select {
		case err := <-errCh:
			return err
		case <-ctx.Done():
			fmt.Fprintf(os.Stderr, "[vibekey-mcp] Shutting down...\n")
			return nil
		}
	},
}
