package azure

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/Azure/go-autorest/autorest"
	"github.com/Azure/go-autorest/autorest/azure/auth"
	"github.com/hashicorp/go-hclog"
	"github.com/turbot/steampipe-plugin-sdk/v6/connection"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/context_key"
)

// fakeAz stands in for an Azure CLI that is logged in to two tenants: sub-a in
// tenant-a, which is the default, and sub-b in tenant-b. The token names the
// tenant it is for. Like the real CLI, it refuses --subscription together with
// --tenant, and leaves out the subscription if --tenant is given.
const fakeAz = `#!/bin/sh
if [ "$2" = "show" ]; then
  echo '{"id": "sub-a", "tenantId": "tenant-a"}'
  exit
fi
while [ $# -gt 0 ]; do
  case "$1" in
    --subscription) sub="$2" ;;
    --tenant) tenant="$2" ;;
  esac
  shift
done
if [ -n "$sub" ] && [ -n "$tenant" ]; then
  echo "ERROR: Please specify only one of subscription and tenant, not both" >&2
  exit 1
fi
if [ -z "$tenant" ]; then
  sub="${sub:-sub-a}"
  tenant="tenant-${sub#sub-}"
  subscription="\"subscription\": \"$sub\","
fi
echo "{\"accessToken\": \"token-$tenant\", \"expiresOn\": \"2099-01-01 00:00:00.000000\", \"expires_on\": 4070908800, $subscription \"tenant\": \"$tenant\", \"tokenType\": \"Bearer\"}"
`

func TestCLIAuth_UsesTenantOfSubscription(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake Azure CLI is a shell script")
	}

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "az"), []byte(fakeAz), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv(auth.ClientID, "")
	t.Setenv(auth.EnvironmentName, "AZUREPUBLICCLOUD")

	tests := []struct {
		name             string
		subscriptionID   string
		tenantID         string
		wantSubscription string
		wantTenant       string
	}{
		{"nothing set", "", "", "sub-a", "tenant-a"},
		{"default subscription", "sub-a", "", "sub-a", "tenant-a"},
		{"subscription in another tenant", "sub-b", "", "sub-b", "tenant-b"},
		{"subscription and tenant", "sub-b", "tenant-b", "sub-b", "tenant-b"},
		{"tenant only", "", "tenant-b", "sub-a", "tenant-b"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.WithValue(context.Background(), context_key.Logger, hclog.NewNullLogger())
			t.Setenv(auth.SubscriptionID, tt.subscriptionID)
			t.Setenv(auth.TenantID, tt.tenantID)
			cache, err := connection.NewConnectionCache("test", 1<<20)
			if err != nil {
				t.Fatal(err)
			}
			d := &plugin.QueryData{ConnectionCache: cache}

			legacy, err := GetNewSession(ctx, d, "MANAGEMENT")
			if err != nil {
				t.Fatal(err)
			}
			req, err := http.NewRequest(http.MethodGet, "https://management.azure.com/", nil)
			if err != nil {
				t.Fatal(err)
			}
			req, err = autorest.Prepare(req, legacy.Authorizer.WithAuthorization())
			if err != nil {
				t.Fatal(err)
			}
			if got, want := req.Header.Get("Authorization"), "Bearer token-"+tt.wantTenant; got != want {
				t.Errorf("GetNewSession: Authorization = %q, want %q", got, want)
			}
			if legacy.SubscriptionID != tt.wantSubscription || legacy.TenantID != tt.wantTenant {
				t.Errorf("GetNewSession: got %s in %s, want %s in %s", legacy.SubscriptionID, legacy.TenantID, tt.wantSubscription, tt.wantTenant)
			}
			if legacy.Expires == nil || legacy.Expires.Year() < 2098 {
				t.Errorf("GetNewSession: Expires = %v, want the expiry of the token", legacy.Expires)
			}

			updated, err := GetNewSessionUpdated(ctx, d)
			if err != nil {
				t.Fatal(err)
			}
			token, err := updated.Cred.GetToken(ctx, policy.TokenRequestOptions{Scopes: []string{"https://management.azure.com/.default"}})
			if err != nil {
				t.Fatal(err)
			}
			if want := "token-" + tt.wantTenant; token.Token != want {
				t.Errorf("GetNewSessionUpdated: token = %q, want %q", token.Token, want)
			}
			if updated.SubscriptionID != tt.wantSubscription {
				t.Errorf("GetNewSessionUpdated: SubscriptionID = %q, want %q", updated.SubscriptionID, tt.wantSubscription)
			}
		})
	}
}
