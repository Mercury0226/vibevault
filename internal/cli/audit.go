package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/Mercury0226/vibekey/internal/vault"
)

func init() {
	rootCmd.AddCommand(auditCmd)
	auditCmd.Flags().Int("tail", 20, "Number of recent entries to show")
}

var auditCmd = &cobra.Command{
	Use:   "audit",
	Short: "View recent secret access audit log",
	RunE: func(cmd *cobra.Command, args []string) error {
		tail, _ := cmd.Flags().GetInt("tail")

		store, err := vault.OpenStore()
		if err != nil {
			return err
		}
		defer store.Close()

		entries, err := store.GetAuditLog(tail)
		if err != nil {
			return err
		}

		if len(entries) == 0 {
			fmt.Println("No audit entries yet.")
			return nil
		}

		fmt.Printf("%-5s %-14s %-8s %-30s %s\n", "ID", "ACTION", "CLIENT", "PROJECT", "TIMESTAMP")
		fmt.Printf("%-5s %-14s %-8s %-30s %s\n", "--", "------", "------", "-------", "---------")
		for _, e := range entries {
			proj := e.Project
			if len(proj) > 28 {
				proj = "..." + proj[len(proj)-25:]
			}
			fmt.Printf("%-5d %-14s %-8s %-30s %s\n",
				e.ID, e.Action, e.Client, proj,
				e.Timestamp.Format("2006-01-02 15:04:05"),
			)
		}
		fmt.Printf("\nShowing %d most recent entries. Variables accessed per entry are logged but not shown here.\n", len(entries))
		return nil
	},
}
