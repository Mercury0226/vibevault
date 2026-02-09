package cli

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Mercury0226/vibevault/internal/project"
	"github.com/Mercury0226/vibevault/internal/vault"
)

func TestCliNoPlaintextInOutputs(t *testing.T) {
	secretValue := "SUPER_SECRET_VALUE_123"
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "vault.db")

	store, err := vault.OpenStoreAt(dbPath, "test-master-key")
	if err != nil {
		t.Fatalf("OpenStoreAt: %v", err)
	}
	if err := store.SetSecret("openai.api_key", secretValue, ""); err != nil {
		t.Fatalf("SetSecret: %v", err)
	}
	if err := store.CreateProfile("fullstack"); err != nil {
		t.Fatalf("CreateProfile: %v", err)
	}
	if err := store.AddProfileEntry("fullstack", "openai.api_key", "OPENAI_API_KEY"); err != nil {
		t.Fatalf("AddProfileEntry: %v", err)
	}
	if err := store.CreateUnlockSession(time.Hour); err != nil {
		t.Fatalf("CreateUnlockSession: %v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("Close store: %v", err)
	}

	cfg := &project.Config{
		VibeKey: project.VibeKeySection{Profiles: []string{"fullstack"}},
	}
	if _, err := project.WriteConfig(dir, cfg); err != nil {
		t.Fatalf("WriteConfig: %v", err)
	}

	originalOpenStore := openStore
	openStore = func() (*vault.Store, error) {
		return vault.OpenStoreAt(dbPath, "test-master-key")
	}
	defer func() { openStore = originalOpenStore }()

	originalDir, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("Chdir: %v", err)
	}
	defer os.Chdir(originalDir)

	if err := materializeCmd.Flags().Set("dotenv", ".env.local"); err != nil {
		t.Fatalf("set flag: %v", err)
	}
	stdout, stderr := captureOutput(t, func() {
		if err := materializeCmd.RunE(materializeCmd, []string{}); err != nil {
			t.Fatalf("materialize: %v", err)
		}
	})
	assertNoPlaintext(t, secretValue, stdout, "materialize stdout")
	assertNoPlaintext(t, secretValue, stderr, "materialize stderr")

	stdout, stderr = captureOutput(t, func() {
		if err := runCmd.RunE(runCmd, []string{"--", "go", "version"}); err != nil {
			t.Fatalf("run: %v", err)
		}
	})
	assertNoPlaintext(t, secretValue, stdout, "run stdout")
	assertNoPlaintext(t, secretValue, stderr, "run stderr")

	store, err = vault.OpenStoreAt(dbPath, "test-master-key")
	if err != nil {
		t.Fatalf("OpenStoreAt (audit): %v", err)
	}
	defer store.Close()

	entries, err := store.GetAuditLog(10)
	if err != nil {
		t.Fatalf("GetAuditLog: %v", err)
	}
	for _, e := range entries {
		assertNoPlaintext(t, secretValue, e.Variables, "audit variables")
	}
}

func captureOutput(t *testing.T, fn func()) (string, string) {
	t.Helper()
	oldOut := os.Stdout
	oldErr := os.Stderr

	rOut, wOut, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe stdout: %v", err)
	}
	rErr, wErr, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe stderr: %v", err)
	}

	os.Stdout = wOut
	os.Stderr = wErr

	var outBuf, errBuf bytes.Buffer
	doneOut := make(chan struct{})
	doneErr := make(chan struct{})

	go func() {
		_, _ = io.Copy(&outBuf, rOut)
		close(doneOut)
	}()
	go func() {
		_, _ = io.Copy(&errBuf, rErr)
		close(doneErr)
	}()

	fn()

	_ = wOut.Close()
	_ = wErr.Close()
	<-doneOut
	<-doneErr

	os.Stdout = oldOut
	os.Stderr = oldErr

	return outBuf.String(), errBuf.String()
}

func assertNoPlaintext(t *testing.T, secret, content, label string) {
	t.Helper()
	if strings.Contains(content, secret) {
		t.Fatalf("%s leaked secret value", label)
	}
}
