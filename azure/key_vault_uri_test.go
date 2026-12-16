package azure

import "testing"

func TestKeyVaultDataPlaneURI_BuildsURIForVaultNames(t *testing.T) {
	tests := map[string]string{
		"turbottest94388":          "https://turbottest94388.vault.azure.net/",
		"kv1":                      "https://kv1.vault.azure.net/",
		"My-Vault-01":              "https://My-Vault-01.vault.azure.net/",
		"a23456789012345678901234": "https://a23456789012345678901234.vault.azure.net/",
	}
	for name, want := range tests {
		got, ok := keyVaultDataPlaneURI(name)
		if !ok || got != want {
			t.Errorf("keyVaultDataPlaneURI(%q) = %q, %v; want %q, true", name, got, ok, want)
		}
	}
}

func TestKeyVaultDataPlaneURI_RefusesNamesNoVaultCanHave(t *testing.T) {
	names := []string{
		"",
		"kv",                                // too short
		"a234567890123456789012345",         // 25 characters
		"1vault",                            // starts with a digit
		"-vault",                            // starts with a hyphen
		"vault/x",                           // slash
		"vault#",                            // hash
		"user@vault",                        // at sign
		"vault:443",                         // colon
		"steampipe@attacker.example:8443/#", // all four, aimed at another host
		"attacker.example",                  // dot
		"vault name",                        // space
		"vault\n",                           // trailing newline
		"vault?x=1",                         // query
	}
	for _, name := range names {
		if got, ok := keyVaultDataPlaneURI(name); ok || got != "" {
			t.Errorf("keyVaultDataPlaneURI(%q) = %q, %v; want no URI", name, got, ok)
		}
	}
}
