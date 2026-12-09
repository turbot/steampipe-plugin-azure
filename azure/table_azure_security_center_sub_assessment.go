package azure

import (
	"context"
	"errors"

	"github.com/turbot/steampipe-plugin-sdk/v6/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
)

//// TABLE DEFINITION

func tableAzureSecurityCenterSubAssessment(_ context.Context) *plugin.Table {
	return &plugin.Table{
		Name:        "azure_security_center_sub_assessment",
		Description: "[DEPRECATED] Azure Security Center Sub Assessment",
		List: &plugin.ListConfig{
			Hydrate: listSecurityCenterSubAssessments,
			Tags: map[string]string{
				"service": "Microsoft.Security",
				"action":  "assessments/read",
			},
		},
		Columns: azureColumns([]*plugin.Column{
			{
				Name:        "id",
				Type:        proto.ColumnType_STRING,
				Description: "The resource id.",
			},
			{
				Name:        "name",
				Description: "The resource name.",
				Type:        proto.ColumnType_STRING,
			},
			{
				Name:        "type",
				Description: "The resource type.",
				Type:        proto.ColumnType_STRING,
			},
			{
				Name:        "assessment_name",
				Description: "The assessment name.",
				Type:        proto.ColumnType_STRING,
			},
			{
				Name:        "category",
				Description: "Category of the sub-assessment.",
				Type:        proto.ColumnType_STRING,
			},
			{
				Name:        "description",
				Description: "Human readable description of the assessment status.",
				Type:        proto.ColumnType_STRING,
			},
			{
				Name:        "display_name",
				Description: "User friendly display name of the sub-assessment.",
				Type:        proto.ColumnType_STRING,
			},
			{
				Name:        "impact",
				Description: "Description of the impact of this sub-assessment.",
				Type:        proto.ColumnType_STRING,
			},
			{
				Name:        "remediation",
				Description: "Information on how to remediate this sub-assessment.",
				Type:        proto.ColumnType_STRING,
			},
			{
				Name:        "time_generated",
				Description: "The date and time the sub-assessment was generated.",
				Type:        proto.ColumnType_STRING,
			},
			{
				Name:        "assessed_resource_type",
				Description: "Details of the sub-assessment.",
				Type:        proto.ColumnType_STRING,
			},
			{
				Name:        "container_registry_vulnerability_properties",
				Description: "ContainerRegistryVulnerabilityProperties details of the resource that was assessed.",
				Type:        proto.ColumnType_JSON,
			},
			{
				Name:        "resource_details",
				Description: "Details of the resource that was assessed.",
				Type:        proto.ColumnType_JSON,
			},
			{
				Name:        "status",
				Description: "The status of the sub-assessment.",
				Type:        proto.ColumnType_JSON,
			},
			{
				Name:        "server_vulnerability_properties",
				Description: "ServerVulnerabilityProperties details of the resource that was assessed.",
				Type:        proto.ColumnType_JSON,
			},
			{
				Name:        "sql_server_vulnerability_properties",
				Description: "SQLServerVulnerabilityProperties details of the resource that was assessed.",
				Type:        proto.ColumnType_JSON,
			},

			// Steampipe standard columns
			{
				Name:        "title",
				Description: ColumnDescriptionTitle,
				Type:        proto.ColumnType_STRING,
			},
			{
				Name:        "akas",
				Description: ColumnDescriptionAkas,
				Type:        proto.ColumnType_JSON,
			},

			// Azure standard columns
			{
				Name:        "resource_group",
				Description: ColumnDescriptionResourceGroup,
				Type:        proto.ColumnType_STRING,
			},
		}),
	}
}

//// LIST FUNCTION

func listSecurityCenterSubAssessments(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
	return nil, errors.New("the azure_security_center_sub_assessment table has been deprecated as Azure retired the sub-assessments API, please use azure_security_center_assessment table instead")
}
