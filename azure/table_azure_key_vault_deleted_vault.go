package azure

import (
	"context"

	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/keyvault/armkeyvault/v2"

	"github.com/turbot/steampipe-plugin-sdk/v6/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"

	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
)

//// TABLE DEFINITION

func tableAzureKeyVaultDeletedVault(_ context.Context) *plugin.Table {
	return &plugin.Table{
		Name:        "azure_key_vault_deleted_vault",
		Description: "Azure Key Vault Deleted Vault",
		Get: &plugin.GetConfig{
			KeyColumns: plugin.AllColumns([]string{"name", "region"}),
			Hydrate:    getKeyVaultDeletedVault,
			Tags: map[string]string{
				"service": "Microsoft.KeyVault",
				"action":  "deletedVaults/read",
			},
			IgnoreConfig: &plugin.IgnoreConfig{
				ShouldIgnoreErrorFunc: isNotFoundError([]string{"ResourceNotFound", "ResourceGroupNotFound", "400"}),
			},
		},
		List: &plugin.ListConfig{
			Hydrate: listKeyVaultDeletedVaults,
			Tags: map[string]string{
				"service": "Microsoft.KeyVault",
				"action":  "deletedVaults/read",
			},
		},
		Columns: azureColumns([]*plugin.Column{
			{
				Name:        "name",
				Type:        proto.ColumnType_STRING,
				Description: "The friendly name that identifies the deleted vault.",
			},
			{
				Name:        "id",
				Description: "Contains ID to identify a deleted vault uniquely.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromGo(),
			},
			{
				Name:        "vault_id",
				Description: "The resource id of the original vault.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("Properties.VaultID"),
			},
			{
				Name:        "type",
				Description: "Type of the resource.",
				Type:        proto.ColumnType_STRING,
			},
			{
				Name:        "deletion_date",
				Description: "The deleted date of the vault.",
				Type:        proto.ColumnType_TIMESTAMP,
				Transform:   transform.FromField("Properties.DeletionDate"),
			},
			{
				Name:        "scheduled_purge_date",
				Description: "The scheduled purged date of the vault.",
				Type:        proto.ColumnType_TIMESTAMP,
				Transform:   transform.FromField("Properties.ScheduledPurgeDate"),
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
				Transform:   transform.FromField("Properties.Tags"),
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
				Transform:   transform.FromField("Properties.Location").Transform(toLower),
			},
			{
				Name:        "resource_group",
				Description: ColumnDescriptionResourceGroup,
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("Properties.VaultID").Transform(extractResourceGroupFromID),
			},
		}),
	}
}

//// LIST FUNCTION

func listKeyVaultDeletedVaults(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
	session, err := GetNewSessionUpdated(ctx, d)
	if err != nil {
		plugin.Logger(ctx).Error("azure_key_vault_deleted_vault.listKeyVaultDeletedVaults", "session_error", err)
		return nil, err
	}

	client, err := armkeyvault.NewVaultsClient(session.SubscriptionID, session.Cred, session.ClientOptions)
	if err != nil {
		plugin.Logger(ctx).Error("azure_key_vault_deleted_vault.listKeyVaultDeletedVaults", "client_error", err)
		return nil, err
	}

	pager := client.NewListDeletedPager(nil)
	for pager.More() {
		// Wait for rate limiting
		d.WaitForListRateLimit(ctx)

		page, err := pager.NextPage(ctx)
		if err != nil {
			plugin.Logger(ctx).Error("azure_key_vault_deleted_vault.listKeyVaultDeletedVaults", "api_error", err)
			return nil, err
		}
		for _, deletedVault := range page.Value {
			d.StreamListItem(ctx, deletedVault)
			// Check if context has been cancelled or if the limit has been hit (if specified)
			// if there is a limit, it will return the number of rows required to reach this limit
			if d.RowsRemaining(ctx) == 0 {
				return nil, nil
			}
		}
	}

	return nil, nil
}

//// HYDRATE FUNCTIONS

func getKeyVaultDeletedVault(ctx context.Context, d *plugin.QueryData, h *plugin.HydrateData) (interface{}, error) {
	plugin.Logger(ctx).Trace("getKeyVaultDeletedVault")

	name := d.EqualsQuals["name"].GetStringValue()
	region := d.EqualsQuals["region"].GetStringValue()

	// Return nil, if no input provide
	if name == "" || region == "" {
		return nil, nil
	}

	// Create session
	session, err := GetNewSessionUpdated(ctx, d)
	if err != nil {
		plugin.Logger(ctx).Error("azure_key_vault_deleted_vault.getKeyVaultDeletedVault", "session_error", err)
		return nil, err
	}

	client, err := armkeyvault.NewVaultsClient(session.SubscriptionID, session.Cred, session.ClientOptions)
	if err != nil {
		plugin.Logger(ctx).Error("azure_key_vault_deleted_vault.getKeyVaultDeletedVault", "client_error", err)
		return nil, err
	}

	op, err := client.GetDeleted(ctx, name, region, nil)
	if err != nil {
		return nil, err
	}

	// In some cases resource does not give any notFound error
	// instead of notFound error, it returns empty data
	if op.ID != nil {
		return &op.DeletedVault, nil
	}

	return nil, nil
}
