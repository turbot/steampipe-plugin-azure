package azure

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/cosmos/armcosmos/v3"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
)

func cosmosDBAccountColumnValue(t *testing.T, column string, item interface{}) interface{} {
	t.Helper()
	for _, c := range tableAzureCosmosDBAccount(context.Background()).Columns {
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

func TestCosmosDBAccountMinimalTLSVersionColumn(t *testing.T) {
	var account armcosmos.DatabaseAccountGetResults
	if err := json.Unmarshal([]byte(`{"name":"acct1","properties":{"minimalTlsVersion":"Tls11"}}`), &account); err != nil {
		t.Fatal(err)
	}
	got, ok := cosmosDBAccountColumnValue(t, "minimal_tls_version", &account).(*armcosmos.MinimalTLSVersion)
	if !ok || got == nil || string(*got) != "Tls11" {
		t.Errorf("minimal_tls_version = %v, want Tls11", got)
	}

	empty := armcosmos.DatabaseAccountGetResults{}
	if got, _ := cosmosDBAccountColumnValue(t, "minimal_tls_version", &empty).(*armcosmos.MinimalTLSVersion); got != nil {
		t.Errorf("minimal_tls_version = %v, want nil when properties are absent", *got)
	}
}
