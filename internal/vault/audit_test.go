package vault

import "testing"

func TestVerifyAuditChainDetectsTampering(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	if err := store.LogAudit("materialize", "cli", "/tmp/project", []string{"OPENAI_API_KEY"}); err != nil {
		t.Fatalf("LogAudit: %v", err)
	}
	if err := store.LogAudit("inject", "cli", "/tmp/project", []string{"SUPABASE_URL"}); err != nil {
		t.Fatalf("LogAudit: %v", err)
	}

	ok, _, err := store.VerifyAuditChain()
	if err != nil {
		t.Fatalf("VerifyAuditChain: %v", err)
	}
	if !ok {
		t.Fatal("expected audit chain to be valid")
	}

	if _, err := store.db.Exec(`UPDATE audit_log SET variables = 'TAMPERED' WHERE id = 1`); err != nil {
		t.Fatalf("tamper audit log: %v", err)
	}

	ok, badIDs, err := store.VerifyAuditChain()
	if err != nil {
		t.Fatalf("VerifyAuditChain after tamper: %v", err)
	}
	if ok {
		t.Fatal("expected audit chain to be invalid after tampering")
	}
	if len(badIDs) == 0 {
		t.Fatal("expected bad entry IDs after tampering")
	}
}
