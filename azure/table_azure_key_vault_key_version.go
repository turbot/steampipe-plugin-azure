package azure

import (
	"context"
	"strings"
	"sync"

	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/keyvault/armkeyvault/v2"
	"github.com/turbot/steampipe-plugin-sdk/v6/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"

	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
)

//// TABLE DEFINITION

func tableAzureKeyVaultKeyVersion(_ context.Context) *plugin.Table {
	return &plugin.Table{
		Name:        "azure_key_vault_key_version",
		Description: "Azure Key Vault Key Version",
		List: &plugin.ListConfig{
			Hydrate:       listKeyVaultKeyVersions,
			ParentHydrate: listKeyVaults,
			KeyColumns: plugin.KeyColumnSlice{
				{
					Name: "key_name", Require: plugin.Optional,
				},
			},
			Tags: map[string]string{
				"service": "Microsoft.KeyVault",
				"action":  "keys/versions/read",
			},
			IgnoreConfig: &plugin.IgnoreConfig{
				ShouldIgnoreErrorFunc: isNotFoundError([]string{"ResourceNotFound", "ResourceGroupNotFound", "404"}),
			},
		},
		HydrateConfig: []plugin.HydrateConfig{
			{
				Func: getKeyVaultKeyVersion,
				Tags: map[string]string{
					"service": "Microsoft.KeyVault",
					"action":  "keys/versions/read",
				},
			},
		},
		Columns: azureColumns([]*plugin.Column{
			{
				Name:        "name",
				Description: "The friendly name that identifies the key version.",
				Type:        proto.ColumnType_STRING,
			},
			{
				Name:        "key_name",
				Description: "The friendly name that identifies the key.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromP(extractKeyNameAndKeyIdFromVersionID, "KeyName"),
			},
			{
				Name:        "key_id",
				Description: "Contains ID to identify a key uniquely.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromP(extractKeyNameAndKeyIdFromVersionID, "KeyId"),
			},
			{
				Name:        "id",
				Description: "Contains ID to identify a key version uniquely.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromGo(),
			},
			{
				Name:        "vault_name",
				Description: "The friendly name that identifies the vault.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.From(extractVaultNameFromID),
			},
			{
				Name:        "enabled",
				Description: "Indicates whether the key version is enabled, or not.",
				Type:        proto.ColumnType_BOOL,
				Transform:   transform.FromField("Properties.Attributes.Enabled"),
			},
			{
				Name:        "key_type",
				Description: "The type of the key. Possible values are: 'EC', 'ECHSM', 'RSA', 'RSAHSM'.",
				Type:        proto.ColumnType_STRING,
				Hydrate:     getKeyVaultKeyVersion,
				Transform:   transform.FromField("Properties.Kty"),
			},
			{
				Name:        "created_at",
				Description: "Specifies the time when the key version is created.",
				Type:        proto.ColumnType_TIMESTAMP,
				Transform:   transform.FromField("Properties.Attributes.Created").Transform(transform.UnixToTimestamp),
			},
			{
				Name:        "curve_name",
				Description: "The elliptic curve name. Possible values are: 'P256', 'P384', 'P521', 'P256K'.",
				Type:        proto.ColumnType_STRING,
				Hydrate:     getKeyVaultKeyVersion,
				Transform:   transform.FromField("Properties.CurveName"),
			},
			{
				Name:        "expires_at",
				Description: "Specifies the time when the key version wil expire.",
				Type:        proto.ColumnType_TIMESTAMP,
				Transform:   transform.FromField("Properties.Attributes.Expires").Transform(transform.UnixToTimestamp),
			},
			{
				Name:        "key_size",
				Description: "The key size in bits.",
				Type:        proto.ColumnType_INT,
				Hydrate:     getKeyVaultKeyVersion,
				Transform:   transform.FromField("Properties.KeySize"),
			},
			{
				Name:        "key_uri",
				Description: "The URI to retrieve the current version of the key.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("Properties.KeyURI"),
			},
			{
				Name:        "key_uri_with_version",
				Description: "The URI to retrieve the specific version of the key.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("Properties.KeyURIWithVersion"),
			},
			{
				Name:        "location",
				Description: "Azure location of the key vault resource.",
				Type:        proto.ColumnType_STRING,
			},
			{
				Name:        "not_before",
				Description: "Specifies the time before which the key version is not usable.",
				Type:        proto.ColumnType_TIMESTAMP,
				Transform:   transform.FromField("Properties.Attributes.NotBefore").Transform(transform.UnixToTimestamp),
			},
			{
				Name:        "recovery_level",
				Description: "The deletion recovery level currently in effect for the object. If it contains 'Purgeable', then the object can be permanently deleted by a privileged user; otherwise, only the system can purge the object at the end of the retention interval.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("Properties.Attributes.RecoveryLevel"),
			},
			{
				Name:        "type",
				Description: "Type of the resource",
				Type:        proto.ColumnType_STRING,
			},
			{
				Name:        "updated_at",
				Description: "Specifies the time when the key was last updated.",
				Type:        proto.ColumnType_TIMESTAMP,
				Transform:   transform.FromField("Properties.Attributes.Updated").Transform(transform.UnixToTimestamp),
			},
			{
				Name:        "key_ops",
				Description: "A list of key operations.",
				Type:        proto.ColumnType_JSON,
				Hydrate:     getKeyVaultKeyVersion,
				Transform:   transform.FromField("Properties.KeyOps").Transform(transform.NullIfZeroValue),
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
				Transform:   transform.FromField("Location").Transform(toLower),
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

func listKeyVaultKeyVersions(ctx context.Context, d *plugin.QueryData, h *plugin.HydrateData) (interface{}, error) {
	// Get the details of key
	vault := h.Item.(*armkeyvault.Vault)
	resourceGroup := strings.Split(*vault.ID, "/")[4]

	// Create session
	session, err := GetNewSessionUpdated(ctx, d)
	if err != nil {
		plugin.Logger(ctx).Error("azure_key_vault_key_version.listKeyVaultKeyVersions", "session_error", err)
		return nil, err
	}

	client, err := armkeyvault.NewKeysClient(session.SubscriptionID, session.Cred, session.ClientOptions)
	if err != nil {
		plugin.Logger(ctx).Error("azure_key_vault_key_version.listKeyVaultKeyVersions", "client_error", err)
		return nil, err
	}

	var keys []*armkeyvault.Key
	pager := client.NewListPager(resourceGroup, *vault.Name, nil)
	for pager.More() {
		// Wait for rate limiting
		d.WaitForListRateLimit(ctx)

		page, err := pager.NextPage(ctx)
		if err != nil {
			plugin.Logger(ctx).Error("azure_key_vault_key_version.listKeyVaultKeyVersions", "api_error", err)
			return nil, err
		}
		keys = append(keys, page.Value...)
	}

	var wg sync.WaitGroup
	keyVersionCh := make(chan []*armkeyvault.Key, len(keys))
	errorCh := make(chan error, len(keys))

	// Iterating all the available keys
	for _, item := range keys {
		wg.Add(1)
		go getRowDataForKeyVersionAsync(ctx, d, h, client, item, &wg, keyVersionCh, errorCh)
	}

	// wait for all executions to be processed
	wg.Wait()
	close(keyVersionCh)
	close(errorCh)

	for err := range errorCh {
		return nil, err
	}

	for item := range keyVersionCh {
		for _, data := range item {
			d.StreamLeafListItem(ctx, data)

			// Context may get cancelled due to manual cancellation or if the limit has been reached
			if d.RowsRemaining(ctx) == 0 {
				return nil, nil
			}
		}
	}

	return nil, nil
}

func getRowDataForKeyVersionAsync(ctx context.Context, d *plugin.QueryData, h *plugin.HydrateData, client *armkeyvault.KeysClient, key *armkeyvault.Key, wg *sync.WaitGroup, keyVersionCh chan []*armkeyvault.Key, errorCh chan error) {
	defer wg.Done()

	rowData, err := getRowDataForKeyVersion(ctx, d, h, client, key)
	if err != nil {
		errorCh <- err
	} else if rowData != nil {
		keyVersionCh <- rowData
	}
}

func getRowDataForKeyVersion(ctx context.Context, d *plugin.QueryData, h *plugin.HydrateData, client *armkeyvault.KeysClient, key *armkeyvault.Key) ([]*armkeyvault.Key, error) {
	vault := h.Item.(*armkeyvault.Vault)
	keyName := d.EqualsQuals["key_name"].GetStringValue()
	var items []*armkeyvault.Key

	if keyName != "" && keyName != *key.Name {
		return items, nil
	}

	resourceGroup := strings.Split(*vault.ID, "/")[4]

	pager := client.NewListVersionsPager(resourceGroup, *vault.Name, *key.Name, nil)
	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			plugin.Logger(ctx).Error("azure_key_vault_key_version.getRowDataForKeyVersion", "api_error", err)
			return nil, err
		}
		items = append(items, page.Value...)
	}

	return items, nil
}

//// HYDRATE FUNCTIONS

func getKeyVaultKeyVersion(ctx context.Context, d *plugin.QueryData, h *plugin.HydrateData) (interface{}, error) {
	var vaultName, name, resourceGroup, keyVersion string
	data := h.Item.(*armkeyvault.Key)
	splitID := strings.Split(*data.ID, "/")
	vaultName = splitID[8]
	name = splitID[10]
	resourceGroup = splitID[4]
	keyVersion = *data.Name

	// Create session
	session, err := GetNewSessionUpdated(ctx, d)
	if err != nil {
		plugin.Logger(ctx).Error("azure_key_vault_key_version.getKeyVaultKeyVersion", "session_error", err)
		return nil, err
	}

	client, err := armkeyvault.NewKeysClient(session.SubscriptionID, session.Cred, session.ClientOptions)
	if err != nil {
		plugin.Logger(ctx).Error("azure_key_vault_key_version.getKeyVaultKeyVersion", "client_error", err)
		return nil, err
	}

	op, err := client.GetVersion(ctx, resourceGroup, vaultName, name, keyVersion, nil)
	if err != nil {
		plugin.Logger(ctx).Error("azure_key_vault_key_version.getKeyVaultKeyVersion", "api_error", err)
		return nil, err
	}

	// In some cases resource does not give any notFound error
	// instead of notFound error, it returns empty data
	if op.ID != nil {
		return &op.Key, nil
	}

	return nil, nil
}

//// TRANSFORM FUNCTION

func extractKeyNameAndKeyIdFromVersionID(ctx context.Context, d *transform.TransformData) (interface{}, error) {
	param := d.Param.(string)
	data := d.HydrateItem.(*armkeyvault.Key)
	splitVersion := strings.Split(*data.ID, "/")
	removedVersion := splitVersion[:len(splitVersion)-2]
	keyName := strings.Split(*data.ID, "/")[10]
	keyInfo := map[string]string{
		"KeyName": keyName,
		"KeyId":   strings.Join(removedVersion[:], "/"),
	}

	return keyInfo[param], nil
}
