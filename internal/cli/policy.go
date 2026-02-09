package cli

import (
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(policyCmd)
	policyCmd.AddCommand(policyAllowCmd)
	policyCmd.AddCommand(policyDenyCmd)
	policyCmd.AddCommand(policyListCmd)

	policyAllowCmd.Flags().String("project", "", "Project root path to authorize")
	policyAllowCmd.Flags().String("op", "", "Comma-separated operations (env_materialize, env_inject)")
	policyAllowCmd.MarkFlagRequired("project")
	policyAllowCmd.MarkFlagRequired("op")

	policyDenyCmd.Flags().String("project", "", "Project root path to deny")
	policyDenyCmd.Flags().String("op", "", "Comma-separated operations (env_materialize, env_inject)")
	policyDenyCmd.MarkFlagRequired("project")
	policyDenyCmd.MarkFlagRequired("op")

	policyListCmd.Flags().String("client", "", "Filter by client id")
	policyListCmd.Flags().String("project", "", "Filter by project root")
}

var policyCmd = &cobra.Command{
	Use:   "policy",
	Short: "Manage MCP access policy rules",
}

var policyAllowCmd = &cobra.Command{
	Use:   "allow <client>",
	Short: "Allow MCP operations for a client and project",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return upsertPolicy(cmd, args[0], true)
	},
}

var policyDenyCmd = &cobra.Command{
	Use:   "deny <client>",
	Short: "Deny MCP operations for a client and project",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return upsertPolicy(cmd, args[0], false)
	},
}

var policyListCmd = &cobra.Command{
	Use:   "list",
	Short: "List MCP policy rules",
	RunE: func(cmd *cobra.Command, args []string) error {
		clientID, _ := cmd.Flags().GetString("client")
		projectRoot, _ := cmd.Flags().GetString("project")
		if clientID != "" {
			if err := validateClientID(clientID); err != nil {
				return err
			}
		}

		store, err := openStore()
		if err != nil {
			return err
		}
		defer store.Close()

		rules, err := store.ListPolicyRules(clientID, projectRoot)
		if err != nil {
			return err
		}
		if len(rules) == 0 {
			fmt.Println("No policy rules found.")
			return nil
		}

		fmt.Printf("%-12s %-30s %-16s %-8s\n", "CLIENT", "PROJECT", "OPERATION", "ALLOWED")
		fmt.Printf("%-12s %-30s %-16s %-8s\n", "------", "-------", "---------", "-------")
		for _, r := range rules {
			project := r.ProjectRoot
			if len(project) > 28 {
				project = "..." + project[len(project)-25:]
			}
			allowed := "deny"
			if r.Allowed {
				allowed = "allow"
			}
			fmt.Printf("%-12s %-30s %-16s %-8s\n", r.ClientID, project, r.Operation, allowed)
		}
		return nil
	},
}

func upsertPolicy(cmd *cobra.Command, clientID string, allowed bool) error {
	if err := validateClientID(clientID); err != nil {
		return err
	}
	projectRoot, _ := cmd.Flags().GetString("project")
	if err := validateProjectRoot(projectRoot); err != nil {
		return err
	}
	opsFlag, _ := cmd.Flags().GetString("op")
	ops, err := parsePolicyOps(opsFlag)
	if err != nil {
		return err
	}

	store, err := openStore()
	if err != nil {
		return err
	}
	defer store.Close()

	for _, op := range ops {
		if err := store.SetPolicyRule(clientID, projectRoot, op, allowed); err != nil {
			return err
		}
	}

	action := "Allowed"
	if !allowed {
		action = "Denied"
	}
	fmt.Printf("%s %s for client %q on project %s\n", action, strings.Join(ops, ", "), clientID, projectRoot)
	return nil
}

func parsePolicyOps(opsFlag string) ([]string, error) {
	if strings.TrimSpace(opsFlag) == "" {
		return nil, fmt.Errorf("operation is required")
	}
	raw := strings.Split(opsFlag, ",")
	allowed := map[string]struct{}{
		"env_materialize": {},
		"env_inject":      {},
	}
	var ops []string
	for _, op := range raw {
		op = strings.TrimSpace(op)
		if op == "" {
			continue
		}
		if _, ok := allowed[op]; !ok {
			return nil, fmt.Errorf("unsupported operation %q (allowed: env_materialize, env_inject)", op)
		}
		ops = append(ops, op)
	}
	if len(ops) == 0 {
		return nil, fmt.Errorf("no valid operations provided")
	}
	return ops, nil
}

var clientIDRegex = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

func validateClientID(clientID string) error {
	if strings.TrimSpace(clientID) == "" {
		return fmt.Errorf("client id is required")
	}
	if !clientIDRegex.MatchString(clientID) {
		return fmt.Errorf("invalid client id %q (allowed: letters, numbers, dot, underscore, dash)", clientID)
	}
	return nil
}

func validateProjectRoot(projectRoot string) error {
	if strings.TrimSpace(projectRoot) == "" {
		return fmt.Errorf("project root is required")
	}
	info, err := os.Stat(projectRoot)
	if err != nil {
		return fmt.Errorf("project root not found: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("project root must be a directory")
	}
	return nil
}
