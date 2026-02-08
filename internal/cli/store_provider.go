package cli

import "github.com/Mercury0226/vibekey/internal/vault"

// openStore is a test seam for replacing vault.OpenStore.
var openStore = vault.OpenStore
