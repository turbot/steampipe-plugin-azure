package azure

import "regexp"

// keyVaultNamePattern is Azure's naming rule for a Key Vault: 3 to 24 characters,
// letters, digits and hyphens, starting with a letter.
var keyVaultNamePattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9-]{2,23}$`)

// keyVaultDataPlaneURI returns the data-plane base URI of the named Key Vault.
//
// The name becomes the host of a request that carries a Key Vault bearer token, and in the
// get hydrates it comes straight from the query's vault_name qual. A name no vault can have
// (one with a slash, hash, at sign or colon, say) could point that request and its token at
// another host, so it builds no URI and returns false.
func keyVaultDataPlaneURI(vaultName string) (string, bool) {
	if !keyVaultNamePattern.MatchString(vaultName) {
		return "", false
	}
	return "https://" + vaultName + ".vault.azure.net/", true
}
