package cli

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(scanCmd)

	scanCmd.Flags().StringSlice("exclude", nil, "Glob patterns to exclude (e.g., '*.md', 'vendor/**')")
	scanCmd.Flags().Bool("quiet", false, "Only output findings (no headers)")
}

// secretPattern represents a known secret format to scan for.
type secretPattern struct {
	Name    string
	Pattern *regexp.Regexp
}

var secretPatterns = []secretPattern{
	{"OpenAI API Key", regexp.MustCompile(`sk-[A-Za-z0-9]{20,}`)},
	{"OpenAI Project Key", regexp.MustCompile(`sk-proj-[A-Za-z0-9_-]{20,}`)},
	{"Anthropic API Key", regexp.MustCompile(`sk-ant-[A-Za-z0-9_-]{20,}`)},
	{"Stripe Secret Key", regexp.MustCompile(`sk_live_[A-Za-z0-9]{20,}`)},
	{"Stripe Test Key", regexp.MustCompile(`sk_test_[A-Za-z0-9]{20,}`)},
	{"GitHub PAT", regexp.MustCompile(`ghp_[A-Za-z0-9]{36,}`)},
	{"GitHub OAuth Token", regexp.MustCompile(`gho_[A-Za-z0-9]{36,}`)},
	{"GitHub App Token", regexp.MustCompile(`ghs_[A-Za-z0-9]{36,}`)},
	{"AWS Access Key", regexp.MustCompile(`AKIA[0-9A-Z]{16}`)},
	{"Slack Token", regexp.MustCompile(`xox[bporas]-[A-Za-z0-9-]{10,}`)},
	{"Supabase Key", regexp.MustCompile(`eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9\.[A-Za-z0-9_-]{20,}\.[A-Za-z0-9_-]{20,}`)},
	{"Google API Key", regexp.MustCompile(`AIza[0-9A-Za-z_-]{35}`)},
	{"Twilio Auth Token", regexp.MustCompile(`[0-9a-f]{32}`)}, // Only matched in context
}

// contextPattern matches assignments that might contain secrets.
var contextPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)(api[_-]?key|secret[_-]?key|auth[_-]?token|access[_-]?token|password|credentials)\s*[=:]\s*["']([^"']{8,})["']`),
	regexp.MustCompile(`(?i)(OPENAI|ANTHROPIC|STRIPE|SUPABASE|AWS|GITHUB|SLACK|TWILIO)[_A-Z]*\s*[=:]\s*["']([^"']{8,})["']`),
}

// Ignore files by extension
var ignoredExtensions = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".ico": true,
	".svg": true, ".woff": true, ".woff2": true, ".ttf": true, ".eot": true,
	".zip": true, ".tar": true, ".gz": true, ".br": true,
	".exe": true, ".dll": true, ".so": true, ".dylib": true,
	".db": true, ".sqlite": true, ".vkb": true,
	".lock": true, ".sum": true,
}

// Ignore directories
var ignoredDirs = map[string]bool{
	".git": true, "node_modules": true, "vendor": true, ".vibevault": true,
	"dist": true, "build": true, "__pycache__": true, ".next": true,
	".cursor": true, ".vscode": true,
}

type scanFinding struct {
	File    string
	Line    int
	Pattern string
	Match   string
}

var scanCmd = &cobra.Command{
	Use:   "scan [path]",
	Short: "Scan for hardcoded secrets in source files",
	Long: `Scan source files for common patterns of hardcoded API keys and secrets.

Detects patterns for: OpenAI, Anthropic, Stripe, GitHub, AWS, Slack, Supabase, Google,
and generic assignment patterns that might contain credentials.

Use as a pre-commit hook to prevent accidental secret commits.

Examples:
  vibevault scan                    # Scan current directory
  vibevault scan ./src              # Scan specific directory
  vibevault scan --exclude '*.md'   # Exclude markdown files`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		dir := "."
		if len(args) > 0 {
			dir = args[0]
		}
		quiet, _ := cmd.Flags().GetBool("quiet")
		excludes, _ := cmd.Flags().GetStringSlice("exclude")

		if !quiet {
			fmt.Printf("Scanning %s for hardcoded secrets...\n\n", dir)
		}

		findings, err := scanDirectory(dir, excludes)
		if err != nil {
			return err
		}

		if len(findings) == 0 {
			if !quiet {
				fmt.Println("No hardcoded secrets detected.")
			}
			return nil
		}

		for _, f := range findings {
			fmt.Printf("  %s:%d  [%s]  %s\n", f.File, f.Line, f.Pattern, redactMatch(f.Match))
		}

		fmt.Printf("\n%d potential secret(s) found.\n", len(findings))
		fmt.Println("Store them securely with: vibevault set <name>")

		// Exit with non-zero for pre-commit hooks
		os.Exit(1)
		return nil
	},
}

func scanDirectory(root string, excludes []string) ([]scanFinding, error) {
	var findings []scanFinding

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // skip errors
		}

		// Skip ignored directories
		if info.IsDir() {
			if ignoredDirs[info.Name()] {
				return filepath.SkipDir
			}
			return nil
		}

		// Skip ignored extensions
		ext := strings.ToLower(filepath.Ext(path))
		if ignoredExtensions[ext] {
			return nil
		}

		// Skip large files (> 1MB)
		if info.Size() > 1024*1024 {
			return nil
		}

		// Check exclude patterns
		for _, pattern := range excludes {
			matched, _ := filepath.Match(pattern, filepath.Base(path))
			if matched {
				return nil
			}
		}

		fileFindings, err := scanFile(path)
		if err != nil {
			return nil // skip unreadable files
		}
		findings = append(findings, fileFindings...)
		return nil
	})

	return findings, err
}

func scanFile(path string) ([]scanFinding, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var findings []scanFinding
	scanner := bufio.NewScanner(f)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		// Skip comment-only lines
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "/*") {
			continue
		}

		// Check known secret patterns (excluding generic ones)
		for _, sp := range secretPatterns[:len(secretPatterns)-1] {
			if loc := sp.Pattern.FindString(line); loc != "" {
				findings = append(findings, scanFinding{
					File:    path,
					Line:    lineNum,
					Pattern: sp.Name,
					Match:   loc,
				})
			}
		}

		// Check context patterns (assignment-based detection)
		for _, cp := range contextPatterns {
			if matches := cp.FindStringSubmatch(line); len(matches) >= 3 {
				findings = append(findings, scanFinding{
					File:    path,
					Line:    lineNum,
					Pattern: "Credential Assignment",
					Match:   matches[0],
				})
			}
		}
	}

	return findings, scanner.Err()
}

// redactMatch shows the first 8 chars and redacts the rest.
func redactMatch(s string) string {
	if len(s) <= 12 {
		return s[:4] + "***"
	}
	return s[:8] + "***" + s[len(s)-4:]
}
