package azure

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/arm"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/cloud"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/relay/armrelay"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
)

const relayNamespaceID = "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.Relay/namespaces/ns1"

// A namespace as the 2026-01-01 API returns it, trimmed to the fields under test.
const relayNamespaceJSON = `{
  "id": "` + relayNamespaceID + `",
  "name": "ns1",
  "type": "Microsoft.Relay/Namespaces",
  "location": "East US",
  "sku": {"name": "Standard", "tier": "Standard"},
  "tags": {"env": "test"},
  "properties": {
    "provisioningState": "Succeeded",
    "status": "Active",
    "serviceBusEndpoint": "https://ns1.servicebus.windows.net:443/",
    "publicNetworkAccess": "Disabled",
    "minimumTlsVersion": "1.3"
  }
}`

func relayNamespaceColumnValue(t *testing.T, column string, item interface{}) interface{} {
	t.Helper()
	for _, c := range tableAzureRelayNamespace(context.Background()).Columns {
		if c.Name != column {
			continue
		}
		tr := c.Transform
		if tr == nil {
			tr = transform.FromCamel() // the plugin's DefaultTransform
		}
		v, err := tr.Execute(context.Background(), &transform.TransformData{HydrateItem: item, ColumnName: column})
		if err != nil {
			t.Fatalf("%s: transform error: %v", column, err)
		}
		return v
	}
	t.Fatalf("column %s not found", column)
	return nil
}

func TestRelayNamespaceColumns(t *testing.T) {
	var ns armrelay.Namespace
	if err := json.Unmarshal([]byte(relayNamespaceJSON), &ns); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"name":                  "ns1",
		"id":                    relayNamespaceID,
		"provisioning_state":    "Succeeded",
		"status":                "Active",
		"sku_name":              "Standard",
		"sku_tier":              "Standard",
		"public_network_access": "Disabled",
		"region":                "eastus",
		"resource_group":        "rg1",
	}
	for column, w := range want {
		got := relayNamespaceColumnValue(t, column, &ns)
		var s string
		switch v := got.(type) {
		case string:
			s = v
		case *string:
			s = *v
		case *armrelay.SKUName:
			s = string(*v)
		case *armrelay.SKUTier:
			s = string(*v)
		case *armrelay.PublicNetworkAccess:
			s = string(*v)
		default:
			t.Fatalf("%s has unexpected type %T", column, got)
		}
		if s != w {
			t.Errorf("%s = %q, want %q", column, s, w)
		}
	}

	var tls relayNamespaceTLSProperties
	if err := json.Unmarshal([]byte(relayNamespaceJSON), &tls); err != nil {
		t.Fatal(err)
	}
	if got, _ := relayNamespaceColumnValue(t, "minimum_tls_version", &tls).(*string); got == nil || *got != "1.3" {
		t.Errorf("minimum_tls_version = %v, want 1.3", got)
	}
	if got, _ := relayNamespaceColumnValue(t, "minimum_tls_version", &relayNamespaceTLSProperties{}).(*string); got != nil {
		t.Errorf("minimum_tls_version = %q, want nil when properties are absent", *got)
	}
}

func newTestARMClient(t *testing.T, handler http.HandlerFunc) *arm.Client {
	t.Helper()
	server := httptest.NewTLSServer(handler)
	t.Cleanup(server.Close)
	opts := &arm.ClientOptions{ClientOptions: policy.ClientOptions{
		Cloud: cloud.Configuration{
			ActiveDirectoryAuthorityHost: server.URL,
			Services: map[cloud.ServiceName]cloud.ServiceConfiguration{
				cloud.ResourceManager: {Endpoint: server.URL, Audience: "https://management.azure.com"},
			},
		},
		Transport: server.Client(),
		Retry:     policy.RetryOptions{MaxRetries: -1},
	}}
	client, err := arm.NewClient("armrelay", "v1.2.0", &fakeTokenCredential{token: "fake"}, opts)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestGetARMResourceAtAPIVersion(t *testing.T) {
	t.Run("reads the resource at the API version given", func(t *testing.T) {
		var gotPath, gotVersion string
		client := newTestARMClient(t, func(w http.ResponseWriter, r *http.Request) {
			gotPath, gotVersion = r.URL.Path, r.URL.Query().Get("api-version")
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(relayNamespaceJSON))
		})
		got, err := getARMResourceAtAPIVersion[relayNamespaceTLSProperties](context.Background(), client, relayNamespaceID, relayNamespaceTLSAPIVersion)
		if err != nil {
			t.Fatal(err)
		}
		if gotPath != relayNamespaceID || gotVersion != "2026-01-01" {
			t.Errorf("request = %s?api-version=%s, want %s?api-version=2026-01-01", gotPath, gotVersion, relayNamespaceID)
		}
		if got.Properties == nil || got.Properties.MinimumTLSVersion == nil || *got.Properties.MinimumTLSVersion != "1.3" {
			t.Errorf("minimumTlsVersion not decoded: %+v", got)
		}
	})

	t.Run("a non-200 response is an error, not an empty result", func(t *testing.T) {
		client := newTestARMClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"error":{"code":"AuthorizationFailed","message":"no"}}`))
		})
		got, err := getARMResourceAtAPIVersion[relayNamespaceTLSProperties](context.Background(), client, relayNamespaceID, relayNamespaceTLSAPIVersion)
		if err == nil {
			t.Fatalf("want an error, got %+v", got)
		}
	})
}
