package azure

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/cdn/armcdn/v4"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
)

// A custom domain as the 2026-10-01 API returns it, trimmed to the fields under test.
const frontDoorCustomDomainJSON = `{
  "id": "/subscriptions/00000000-0000-0000-0000-000000000000/resourcegroups/rg1/providers/Microsoft.Cdn/profiles/profile1/customDomains/domain1",
  "name": "domain1",
  "type": "Microsoft.Cdn/profiles/customDomains",
  "properties": {
    "hostName": "www.example.com",
    "tlsSettings": {
      "certificateType": "ManagedCertificate",
      "minimumTlsVersion": "TLS13",
      "cipherSuiteSetType": "TLS12_2023",
      "serverTlsGroupPolicy": "Custom",
      "serverTlsGroups": ["X25519MLKEM768", "X25519"]
    }
  }
}`

func frontDoorCustomDomainColumnValue(t *testing.T, item interface{}, column string) interface{} {
	t.Helper()
	for _, c := range tableAzureCDNFrontDoorCustomDomain(context.Background()).Columns {
		if c.Name != column {
			continue
		}
		v, err := c.Transform.Execute(context.Background(), &transform.TransformData{HydrateItem: item, ColumnName: column})
		if err != nil {
			t.Fatalf("%s: transform error: %v", column, err)
		}
		return v
	}
	t.Fatalf("column %s not found", column)
	return nil
}

func TestFrontDoorCustomDomainTLSColumns(t *testing.T) {
	var domain armcdn.AFDDomain
	if err := json.Unmarshal([]byte(frontDoorCustomDomainJSON), &domain); err != nil {
		t.Fatal(err)
	}

	want := map[string]string{
		"minimum_tls_version":     "TLS13",
		"cipher_suite_set_type":   "TLS12_2023",
		"server_tls_group_policy": "Custom",
	}
	for column, w := range want {
		got := frontDoorCustomDomainColumnValue(t, &domain, column)
		if s, ok := got.(*armcdn.AfdMinimumTLSVersion); ok && s != nil {
			got = string(*s)
		}
		if s, ok := got.(*armcdn.AfdCipherSuiteSetType); ok && s != nil {
			got = string(*s)
		}
		if s, ok := got.(*armcdn.AfdServerTLSGroupPolicy); ok && s != nil {
			got = string(*s)
		}
		if got != w {
			t.Errorf("%s = %v, want %s", column, got, w)
		}
	}

	groups, ok := frontDoorCustomDomainColumnValue(t, &domain, "server_tls_groups").([]*armcdn.AfdServerTLSGroup)
	if !ok {
		t.Fatalf("server_tls_groups has type %T", frontDoorCustomDomainColumnValue(t, &domain, "server_tls_groups"))
	}
	var names []string
	for _, g := range groups {
		names = append(names, string(*g))
	}
	if !reflect.DeepEqual(names, []string{"X25519MLKEM768", "X25519"}) {
		t.Errorf("server_tls_groups = %v", names)
	}
}

func TestFrontDoorCustomDomainTLSColumnsWithoutTLSSettings(t *testing.T) {
	domain := armcdn.AFDDomain{Properties: &armcdn.AFDDomainProperties{}}
	for _, column := range []string{"minimum_tls_version", "cipher_suite_set_type", "server_tls_group_policy", "server_tls_groups"} {
		got := frontDoorCustomDomainColumnValue(t, &domain, column)
		if got != nil && !reflect.ValueOf(got).IsNil() {
			t.Errorf("%s = %v, want nil when tlsSettings is absent", column, got)
		}
	}
}
