package azure

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/Azure/go-autorest/autorest"
	"github.com/hashicorp/go-hclog"
	"github.com/turbot/steampipe-plugin-sdk/v6/connection"
	"github.com/turbot/steampipe-plugin-sdk/v6/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/context_key"
)

// stoppedBeforeSend is the error the recorder stops a request with. It is a token refresh
// error, which autorest's retry loop gives up on at once, so nothing is retried or sent.
type stoppedBeforeSend struct{}

func (stoppedBeforeSend) Error() string            { return "test: stopped before send" }
func (stoppedBeforeSend) Response() *http.Response { return nil }

// tokenRecorder stands in for the session's VAULT-audience bearer authorizer. It records
// the host of every request it is asked to put the token on, then stops the request
// before anything is sent.
type tokenRecorder struct{ hosts []string }

func (a *tokenRecorder) WithAuthorization() autorest.PrepareDecorator {
	return func(p autorest.Preparer) autorest.Preparer {
		return autorest.PreparerFunc(func(r *http.Request) (*http.Request, error) {
			r, err := p.Prepare(r)
			if err != nil {
				return r, err
			}
			a.hosts = append(a.hosts, r.URL.Host)
			return r, stoppedBeforeSend{}
		})
	}
}

// keyVaultGetQuery builds the query a `where vault_name = ... and name = ...` lookup
// makes, with a cached VAULT session whose authorizer is the recorder.
func keyVaultGetQuery(t *testing.T, vaultName string) (context.Context, *plugin.QueryData, *tokenRecorder) {
	t.Helper()
	// The deadline ends any retry wait, so a get that does go on to a request cannot hang the test
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	ctx = context.WithValue(ctx, context_key.Logger, hclog.NewNullLogger())

	cache, err := connection.NewConnectionCache("test", 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	recorder := &tokenRecorder{}
	if err := cache.Set(ctx, "GetNewSessionVAULT", &Session{Authorizer: recorder}); err != nil {
		t.Fatal(err)
	}

	d := &plugin.QueryData{
		ConnectionCache: cache,
		EqualsQuals: plugin.KeyColumnEqualsQualMap{
			"vault_name": {Value: &proto.QualValue_StringValue{StringValue: vaultName}},
			"name":       {Value: &proto.QualValue_StringValue{StringValue: "db-password"}},
		},
	}
	return ctx, d, recorder
}

var keyVaultGets = map[string]plugin.HydrateFunc{
	"azure_key_vault_secret":      getKeyVaultSecret,
	"azure_key_vault_certificate": getKeyVaultCertificate,
}

// The exploit: a vault_name qual that is a URL fragment, not a vault name, turns the
// data-plane base URI into one for another host, which then gets the Key Vault token.
func TestKeyVaultGet_SendsNoTokenForAVaultNameThatIsAHost(t *testing.T) {
	payload := "steampipe@attacker.example:8443/#"

	for table, get := range keyVaultGets {
		t.Run(table, func(t *testing.T) {
			ctx, d, recorder := keyVaultGetQuery(t, payload)

			item, err := get(ctx, d, &plugin.HydrateData{})

			if len(recorder.hosts) > 0 {
				t.Fatalf("the VAULT token was put on a request for host %q", recorder.hosts[0])
			}
			if err != nil || item != nil {
				t.Fatalf("get = %v, %v; want no row and no error", item, err)
			}
		})
	}
}

func TestKeyVaultGet_SendsTokenToTheVaultForAVaultName(t *testing.T) {
	for table, get := range keyVaultGets {
		t.Run(table, func(t *testing.T) {
			ctx, d, recorder := keyVaultGetQuery(t, "turbottest94388")

			_, err := get(ctx, d, &plugin.HydrateData{})

			if len(recorder.hosts) != 1 || recorder.hosts[0] != "turbottest94388.vault.azure.net" {
				t.Fatalf("token put on requests for hosts %q; want one for turbottest94388.vault.azure.net", recorder.hosts)
			}
			if !errors.As(err, &stoppedBeforeSend{}) {
				t.Fatalf("get error = %v; want the recorder's stop", err)
			}
		})
	}
}
