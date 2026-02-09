package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(auditCmd)
	auditCmd.Flags().Int("tail", 20, "Number of recent entries to show")
	auditCmd.AddCommand(auditVerifyCmd)
}

var auditCmd = &cobra.Command{
	Use:   "audit",
	Short: "View recent secret access audit log",
	RunE: func(cmd *cobra.Command, args []string) error {
		tail, _ := cmd.Flags().GetInt("tail")
		if tail < 1 {
			return fmt.Errorf("tail must be >= 1")
		}

		store, err := openStore()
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

var auditVerifyCmd = &cobra.Command{
	Use:   "verify",
	Short: "Verify audit log integrity (HMAC chain)",
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := openStore()
		if err != nil {
			return err
		}
		defer store.Close()

		ok, badIDs, err := store.VerifyAuditChain()
		if err != nil {
			return err
		}
		if ok {
			fmt.Println("Audit log integrity verified.")
			return nil
		}
		fmt.Printf("Audit log integrity FAILED for entry IDs: %v\n", badIDs)
		return nil
	},
}
