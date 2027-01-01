package azure

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/arm"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/eventhub/armeventhub"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/servicebus/armservicebus/v2"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
)

// namespaceColumnValue runs a column's own transform over the item its hydrate returns and
// dereferences the result, so string enums and bools compare as plain values.
func namespaceColumnValue(t *testing.T, table *plugin.Table, column string, item interface{}) interface{} {
	t.Helper()
	for _, c := range table.Columns {
		if c.Name != column {
			continue
		}
		v, err := c.Transform.Execute(context.Background(), &transform.TransformData{HydrateItem: item, ColumnName: column})
		if err != nil {
			t.Fatalf("%s: transform error: %v", column, err)
		}
		rv := reflect.ValueOf(v)
		if !rv.IsValid() || (rv.Kind() == reflect.Pointer && rv.IsNil()) {
			return nil
		}
		if rv.Kind() == reflect.Pointer {
			rv = rv.Elem()
		}
		if rv.Kind() == reflect.String {
			return rv.String()
		}
		return rv.Interface()
	}
	t.Fatalf("column %s not found", column)
	return nil
}

func TestServiceBusNamespaceTLSColumns(t *testing.T) {
	table := tableAzureServiceBusNamespace(context.Background())

	var ns armservicebus.SBNamespace
	body := `{"name":"ns1","properties":{"minimumTlsVersion":"1.2","publicNetworkAccess":"Disabled"}}`
	if err := json.Unmarshal([]byte(body), &ns); err != nil {
		t.Fatal(err)
	}
	for column, want := range map[string]interface{}{"minimum_tls_version": "1.2", "public_network_access": "Disabled"} {
		if got := namespaceColumnValue(t, table, column, &ns); got != want {
			t.Errorf("%s = %v, want %v", column, got, want)
		}
	}

	empty := armservicebus.SBNamespace{}
	for _, column := range []string{"minimum_tls_version", "public_network_access"} {
		if got := namespaceColumnValue(t, table, column, &empty); got != nil {
			t.Errorf("%s = %v, want nil when properties are absent", column, got)
		}
	}
}

func TestEventHubNamespaceTLSColumns(t *testing.T) {
	table := tableAzureEventHubNamespace(context.Background())

	var ns armeventhub.EHNamespace
	body := `{"name":"ns1","properties":{"minimumTlsVersion":"1.0","publicNetworkAccess":"Enabled","disableLocalAuth":true}}`
	if err := json.Unmarshal([]byte(body), &ns); err != nil {
		t.Fatal(err)
	}
	for column, want := range map[string]interface{}{"minimum_tls_version": "1.0", "public_network_access": "Enabled", "disable_local_auth": true} {
		if got := namespaceColumnValue(t, table, column, &ns); fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("%s = %v, want %v", column, got, want)
		}
	}

	empty := armeventhub.EHNamespace{}
	for _, column := range []string{"minimum_tls_version", "public_network_access", "disable_local_auth"} {
		if got := namespaceColumnValue(t, table, column, &empty); got != nil {
			t.Errorf("%s = %v, want nil when properties are absent", column, got)
		}
	}
}

func TestWithAPIVersion(t *testing.T) {
	base := &arm.ClientOptions{}
	base.APIVersion = "2021-11-01"
	got := withAPIVersion(base, namespaceTLSAPIVersion)
	if got.APIVersion != "2026-01-01" {
		t.Errorf("APIVersion = %q, want 2026-01-01", got.APIVersion)
	}
	if base.APIVersion != "2021-11-01" {
		t.Errorf("the session's own options changed to %q", base.APIVersion)
	}
	if withAPIVersion(nil, namespaceTLSAPIVersion).APIVersion != "2026-01-01" {
		t.Error("nil options did not get the API version")
	}
}
