package cli

import (
	"context"
	"fmt"
	"os"

	gomcp "github.com/Mercury0226/vibekey/internal/mcp"
	"github.com/Mercury0226/vibekey/internal/vault"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(mcpServerCmd)
}

var mcpServerCmd = &cobra.Command{
	Use:    "mcp-server",
	Short:  "Start the MCP server (called by AI tools, not typically run manually)",
	Hidden: true, // Hide from main help since it's called by AI tools
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := vault.OpenStore()
		if err != nil {
			fmt.Fprintf(os.Stderr, "[vibekey-mcp] Error opening vault: %v\n", err)
			return err
		}
		defer store.Close()

		fmt.Fprintf(os.Stderr, "[vibekey-mcp] Server started\n")
		server := gomcp.RegisterTools(store)
		return server.Run(context.Background(), &mcp.StdioTransport{})
	},
}
