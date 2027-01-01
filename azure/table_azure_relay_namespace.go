package azure

import (
	"context"
	"net/http"
	"net/url"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/arm"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/runtime"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/relay/armrelay"
	"github.com/turbot/steampipe-plugin-sdk/v6/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
)

// relayNamespaceTLSAPIVersion is the first Microsoft.Relay API version with minimumTlsVersion.
// armrelay v1.2.0 calls 2021-11-01, which predates it, so the setting is read with a plain
// ARM GET at this version until an armrelay release carries it.
const relayNamespaceTLSAPIVersion = "2026-01-01"

// relayNamespaceTLSProperties holds the namespace properties that only the newer API version returns.
type relayNamespaceTLSProperties struct {
	Properties *struct {
		MinimumTLSVersion *string `json:"minimumTlsVersion"`
	} `json:"properties"`
}

//// TABLE DEFINITION

func tableAzureRelayNamespace(_ context.Context) *plugin.Table {
	return &plugin.Table{
		Name:        "azure_relay_namespace",
		Description: "Azure Relay Namespace",
		Get: &plugin.GetConfig{
			KeyColumns: plugin.AllColumns([]string{"name", "resource_group"}),
			Hydrate:    getRelayNamespace,
			Tags: map[string]string{
				"service": "Microsoft.Relay",
				"action":  "namespaces/read",
			},
			IgnoreConfig: &plugin.IgnoreConfig{
				ShouldIgnoreErrorFunc: isNotFoundError([]string{"ResourceNotFound", "ResourceGroupNotFound", "404"}),
			},
		},
		List: &plugin.ListConfig{
			Hydrate: listRelayNamespaces,
			Tags: map[string]string{
				"service": "Microsoft.Relay",
				"action":  "namespaces/read",
			},
		},
		HydrateConfig: []plugin.HydrateConfig{
			{
				Func: getRelayNamespaceTLSProperties,
				Tags: map[string]string{
					"service": "Microsoft.Relay",
					"action":  "namespaces/read",
				},
			},
		},
		Columns: azureColumns([]*plugin.Column{
			{
				Name:        "name",
				Description: "The name of the namespace.",
				Type:        proto.ColumnType_STRING,
			},
			{
				Name:        "id",
				Description: "The resource ID of the namespace.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("ID"),
			},
			{
				Name:        "type",
				Description: "The resource type.",
				Type:        proto.ColumnType_STRING,
			},
			{
				Name:        "provisioning_state",
				Description: "The provisioning state of the namespace.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("Properties.ProvisioningState"),
			},
			{
				Name:        "status",
				Description: "The status of the namespace.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("Properties.Status"),
			},
			{
				Name:        "sku_name",
				Description: "The name of the namespace SKU.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("SKU.Name"),
			},
			{
				Name:        "sku_tier",
				Description: "The tier of the namespace SKU.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("SKU.Tier"),
			},
			{
				Name:        "service_bus_endpoint",
				Description: "The endpoint used for Relay operations.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("Properties.ServiceBusEndpoint"),
			},
			{
				Name:        "metric_id",
				Description: "The identifier for Azure Insights metrics.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("Properties.MetricID"),
			},
			{
				Name:        "minimum_tls_version",
				Description: "The minimum TLS version the namespace accepts: 1.2 or 1.3. Namespaces set to 1.0 or 1.1 report 1.2.",
				Type:        proto.ColumnType_STRING,
				Hydrate:     getRelayNamespaceTLSProperties,
				Transform:   transform.FromField("Properties.MinimumTLSVersion"),
			},
			{
				Name:        "public_network_access",
				Description: "Whether the namespace accepts traffic from public networks: Enabled, Disabled or SecuredByPerimeter.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("Properties.PublicNetworkAccess"),
			},
			{
				Name:        "created_at",
				Description: "The time the namespace was created.",
				Type:        proto.ColumnType_TIMESTAMP,
				Transform:   transform.FromField("Properties.CreatedAt"),
			},
			{
				Name:        "updated_at",
				Description: "The time the namespace was last updated.",
				Type:        proto.ColumnType_TIMESTAMP,
				Transform:   transform.FromField("Properties.UpdatedAt"),
			},
			{
				Name:        "private_endpoint_connections",
				Description: "The private endpoint connections of the namespace.",
				Type:        proto.ColumnType_JSON,
				Transform:   transform.FromField("Properties.PrivateEndpointConnections"),
			},
			{
				Name:        "system_data",
				Description: "Metadata about the creation and last modification of the namespace.",
				Type:        proto.ColumnType_JSON,
				Transform:   transform.FromField("SystemData"),
			},

			// Steampipe standard columns
			{
				Name:        "title",
				Description: ColumnDescriptionTitle,
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("Name"),
			},
			{
				Name:        "tags",
				Description: ColumnDescriptionTags,
				Type:        proto.ColumnType_JSON,
			},
			{
				Name:        "akas",
				Description: ColumnDescriptionAkas,
				Type:        proto.ColumnType_JSON,
				Transform:   transform.FromField("ID").Transform(idToAkas),
			},

			// Azure standard columns
			{
				Name:        "region",
				Description: ColumnDescriptionRegion,
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("Location").Transform(formatRegion).Transform(toLower),
			},
			{
				Name:        "resource_group",
				Description: ColumnDescriptionResourceGroup,
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("ID").Transform(extractResourceGroupFromID),
			},
		}),
	}
}

//// LIST FUNCTION

func listRelayNamespaces(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
	session, err := GetNewSessionUpdated(ctx, d)
	if err != nil {
		plugin.Logger(ctx).Error("azure_relay_namespace.listRelayNamespaces", "session_error", err)
		return nil, err
	}

	client, err := armrelay.NewNamespacesClient(session.SubscriptionID, session.Cred, session.ClientOptions)
	if err != nil {
		plugin.Logger(ctx).Error("azure_relay_namespace.listRelayNamespaces", "client_error", err)
		return nil, err
	}

	pager := client.NewListPager(nil)
	for pager.More() {
		d.WaitForListRateLimit(ctx)

		page, err := pager.NextPage(ctx)
		if err != nil {
			plugin.Logger(ctx).Error("azure_relay_namespace.listRelayNamespaces", "api_error", err)
			return nil, err
		}

		for _, namespace := range page.Value {
			d.StreamListItem(ctx, namespace)
			if d.RowsRemaining(ctx) == 0 {
				return nil, nil
			}
		}
	}

	return nil, nil
}

//// HYDRATE FUNCTIONS

func getRelayNamespace(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
	name := d.EqualsQualString("name")
	resourceGroup := d.EqualsQualString("resource_group")
	if name == "" || resourceGroup == "" {
		return nil, nil
	}

	session, err := GetNewSessionUpdated(ctx, d)
	if err != nil {
		plugin.Logger(ctx).Error("azure_relay_namespace.getRelayNamespace", "session_error", err)
		return nil, err
	}

	client, err := armrelay.NewNamespacesClient(session.SubscriptionID, session.Cred, session.ClientOptions)
	if err != nil {
		plugin.Logger(ctx).Error("azure_relay_namespace.getRelayNamespace", "client_error", err)
		return nil, err
	}

	resp, err := client.Get(ctx, resourceGroup, name, nil)
	if err != nil {
		plugin.Logger(ctx).Error("azure_relay_namespace.getRelayNamespace", "api_error", err)
		return nil, err
	}

	return &resp.Namespace, nil
}

// getRelayNamespaceTLSProperties reads the namespace at relayNamespaceTLSAPIVersion through the
// session's own ARM pipeline (same credential, cloud, retries and user agent as the SDK clients).
func getRelayNamespaceTLSProperties(ctx context.Context, d *plugin.QueryData, h *plugin.HydrateData) (interface{}, error) {
	namespace := h.Item.(*armrelay.Namespace)
	if namespace.ID == nil {
		return nil, nil
	}

	session, err := GetNewSessionUpdated(ctx, d)
	if err != nil {
		plugin.Logger(ctx).Error("azure_relay_namespace.getRelayNamespaceTLSProperties", "session_error", err)
		return nil, err
	}

	client, err := arm.NewClient("armrelay", "v1.2.0", session.Cred, session.ClientOptions)
	if err != nil {
		plugin.Logger(ctx).Error("azure_relay_namespace.getRelayNamespaceTLSProperties", "client_error", err)
		return nil, err
	}

	result, err := getARMResourceAtAPIVersion[relayNamespaceTLSProperties](ctx, client, *namespace.ID, relayNamespaceTLSAPIVersion)
	if err != nil {
		plugin.Logger(ctx).Error("azure_relay_namespace.getRelayNamespaceTLSProperties", "api_error", err)
		return nil, err
	}

	return result, nil
}

// getARMResourceAtAPIVersion GETs one ARM resource by its ID at the given API version and
// decodes the response body into T.
func getARMResourceAtAPIVersion[T any](ctx context.Context, client *arm.Client, resourceID, apiVersion string) (*T, error) {
	req, err := runtime.NewRequest(ctx, http.MethodGet, runtime.JoinPaths(client.Endpoint(), resourceID))
	if err != nil {
		return nil, err
	}
	query := url.Values{}
	query.Set("api-version", apiVersion)
	req.Raw().URL.RawQuery = query.Encode()
	req.Raw().Header["Accept"] = []string{"application/json"}

	resp, err := client.Pipeline().Do(req)
	if err != nil {
		return nil, err
	}
	if !runtime.HasStatusCode(resp, http.StatusOK) {
		return nil, runtime.NewResponseError(resp)
	}

	var result T
	if err := runtime.UnmarshalAsJSON(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
