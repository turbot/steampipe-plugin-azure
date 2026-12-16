package azure

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/go-hclog"
	"github.com/turbot/steampipe-plugin-sdk/v6/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/context_key"
)

const costTestSub = "12345678-1234-1234-1234-123456789abc"

// One row for each documented scope form.
var validCostScopes = map[string]string{
	"subscription":                            "/subscriptions/" + costTestSub,
	"subscription, trailing slash":            "/subscriptions/" + costTestSub + "/",
	"subscription, upper case id":             "/subscriptions/" + strings.ToUpper(costTestSub),
	"resource group":                          "/subscriptions/" + costTestSub + "/resourceGroups/my-rg_1.(prod)",
	"resource group, fixed words in lower":    "/subscriptions/" + costTestSub + "/resourcegroups/my-rg",
	"billing account":                         "/providers/Microsoft.Billing/billingAccounts/1234567",
	"billing account, enterprise id":          "/providers/Microsoft.Billing/billingAccounts/1234567:89abcdef-0123-4567-89ab-cdef01234567_2019-05-31",
	"billing profile":                         "/providers/Microsoft.Billing/billingAccounts/ba1/billingProfiles/bp1",
	"invoice section":                         "/providers/Microsoft.Billing/billingAccounts/ba1/billingProfiles/bp1/invoiceSections/is1",
	"invoice section of a billing account":    "/providers/Microsoft.Billing/billingAccounts/ba1/invoiceSections/is1",
	"customer":                                "/providers/Microsoft.Billing/billingAccounts/ba1/customers/c1",
	"department of a billing account":         "/providers/Microsoft.Billing/billingAccounts/ba1/departments/d1",
	"enrollment account of a billing account": "/providers/Microsoft.Billing/billingAccounts/ba1/enrollmentAccounts/ea1",
	"department":                              "/providers/Microsoft.Billing/departments/12345",
	"enrollment account":                      "/providers/Microsoft.Billing/enrollmentAccounts/67890",
	"management group":                        "/providers/Microsoft.Management/managementGroups/my-group.1",
}

var invalidCostScopes = map[string]string{
	"not a scope":                       "production",
	"a bare subscription id":            costTestSub,
	"no leading slash":                  "subscriptions/" + costTestSub,
	"subscription id that is not an id": "/subscriptions/my-sub",
	"subscription with no id":           "/subscriptions/",
	"only the collection":               "/subscriptions",
	"an unknown form":                   "/subscriptions/" + costTestSub + "/providers/Microsoft.Compute/virtualMachines/vm1",
	"an unknown provider":               "/providers/Microsoft.Compute/virtualMachines/vm1",
	"double slash":                      "/subscriptions//resourceGroups/rg",
	"two trailing slashes":              "/subscriptions/" + costTestSub + "//",
	"dot dot segment":                   "/subscriptions/" + costTestSub + "/resourceGroups/..",
	"dot dot to another subscription":   "/subscriptions/" + costTestSub + "/resourceGroups/../../subscriptions/" + costTestSub,
	"single dot segment":                "/providers/Microsoft.Management/managementGroups/.",
	"a query string":                    "/subscriptions/" + costTestSub + "?api-version=1",
	"a fragment":                        "/subscriptions/" + costTestSub + "#x",
	"a percent escape":                  "/subscriptions/" + costTestSub + "/resourceGroups/a%2Fb",
	"a space":                           "/subscriptions/" + costTestSub + "/resourceGroups/my rg",
	"a newline":                         "/subscriptions/" + costTestSub + "\n",
	"an at sign":                        "/providers/Microsoft.Management/managementGroups/a@b",
	"a backslash":                       "/providers/Microsoft.Management/managementGroups/a\\b",
	"an empty billing account":          "/providers/Microsoft.Billing/billingAccounts/",
	"too deep":                          "/providers/Microsoft.Billing/billingAccounts/ba1/billingProfiles/bp1/invoiceSections/is1/x",
	"a billing sub-scope on a group":    "/providers/Microsoft.Management/managementGroups/g1/billingProfiles/bp1",
}

// costTableScope runs the input builder the cost tables share with the given scope qual
// (none when empty) and returns the scope it resolved and its error. The QueryData has no
// connection or cache, so a builder that went on to a session or a request would panic.
func costTableScope(scope string) (string, error) {
	_, d := costScopeQuery(scope)
	_, got, err := buildCostQueryInput(context.Background(), d, "DAILY", []string{"ServiceName"})
	return got, err
}

func TestCostTable_AcceptsEachDocumentedScopeForm(t *testing.T) {
	for name, scope := range validCostScopes {
		t.Run(name, func(t *testing.T) {
			got, err := costTableScope(scope)
			if err != nil || got != scope {
				t.Fatalf("scope %q = %q, %v; want it accepted as given", scope, got, err)
			}
		})
	}
}

func TestCostTable_RefusesAMalformedScopeNamingTheForms(t *testing.T) {
	for name, scope := range invalidCostScopes {
		t.Run(name, func(t *testing.T) {
			_, err := costTableScope(scope)
			if err == nil {
				t.Fatalf("scope %q was accepted; want an error", scope)
			}
			for _, form := range []string{"invalid scope", "/subscriptions/{subscriptionId}", "/subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}", "managementGroups/{managementGroupId}", "billingAccounts/{billingAccountId}"} {
				if !strings.Contains(err.Error(), form) {
					t.Errorf("error %q does not name %q", err, form)
				}
			}
		})
	}
}

func costScopeQuery(scope string) (context.Context, *plugin.QueryData) {
	ctx := context.WithValue(context.Background(), context_key.Logger, hclog.NewNullLogger())
	quals := plugin.KeyColumnEqualsQualMap{
		"cost_type": {Value: &proto.QualValue_StringValue{StringValue: "ActualCost"}},
	}
	if scope != "" {
		quals["scope"] = &proto.QualValue{Value: &proto.QualValue_StringValue{StringValue: scope}}
	}
	return ctx, &plugin.QueryData{EqualsQuals: quals, QueryContext: &plugin.QueryContext{}, Table: &plugin.Table{List: &plugin.ListConfig{}}}
}

// A bad scope has to stop every cost table's input builder, before a session or a request.
func TestCostTableInputs_RefuseABadScopeBeforeAnyRequest(t *testing.T) {
	bad := "/subscriptions/" + costTestSub + "/resourceGroups/.."

	builders := map[string]func(*plugin.QueryData) error{
		"cost by service and resource group": func(d *plugin.QueryData) error {
			_, _, err := buildCostQueryInput(context.Background(), d, "DAILY", []string{"ServiceName"})
			return err
		},
		"cost forecast": func(d *plugin.QueryData) error {
			_, _, err := buildForecastQueryInput(context.Background(), d, "Daily")
			return err
		},
		"cost usage": func(d *plugin.QueryData) error {
			_, _, _, _, _, err := buildCostUsageInputFromQuals(context.Background(), d)
			return err
		},
	}
	for name, build := range builders {
		t.Run(name, func(t *testing.T) {
			_, d := costScopeQuery(bad)
			err := build(d)
			if err == nil || !strings.Contains(err.Error(), "invalid scope") || !strings.Contains(err.Error(), "/subscriptions/{subscriptionId}") {
				t.Fatalf("build with scope %q = %v; want an invalid scope error naming the forms", bad, err)
			}
		})
	}
}

// With no scope qual the builder keeps the default, which streamCostAndUsage resolves to the
// connection's subscription.
func TestCostTable_NoScopeQualKeepsTheDefault(t *testing.T) {
	got, err := costTableScope("")
	if err != nil || got != "/subscriptions/placeholder" {
		t.Fatalf("no scope qual = %q, %v; want the default placeholder and no error", got, err)
	}
}
