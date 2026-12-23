// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package workspace_service_account

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var _ datasource.DataSourceWithConfigValidators = (*WorkspaceServiceAccountsDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"workspace_id": schema.StringAttribute{
				Description: "ID of the Workspace.",
				Required:    true,
			},
			"max_items": schema.Int64Attribute{
				Description: "Max items to fetch, default: 1000",
				Optional:    true,
				Validators: []validator.Int64{
					int64validator.AtLeast(0),
				},
			},
			"items": schema.ListNestedAttribute{
				Description: "The items returned by the data source",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectListType[WorkspaceServiceAccountsItemsDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"service_account_id": schema.StringAttribute{
							Description: "Tagged ID (`svac_...`) of the service account.",
							Computed:    true,
						},
						"workspace_id": schema.StringAttribute{
							Description: "ID of the Workspace.",
							Computed:    true,
						},
						"workspace_role": schema.StringAttribute{
							Description: "Role of the service account in this workspace.\nAvailable values: \"workspace_admin\", \"workspace_billing\", \"workspace_developer\", \"workspace_restricted_developer\", \"workspace_user\".",
							Computed:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive(
									"workspace_admin",
									"workspace_billing",
									"workspace_developer",
									"workspace_restricted_developer",
									"workspace_user",
								),
							},
						},
						"implicit": schema.BoolAttribute{
							Description: "True when this is the implicit default-workspace membership every service account has when no explicit membership exists. Implicit memberships have role `workspace_user` and cannot be removed.",
							Computed:    true,
						},
						"created_by_actor_id": schema.StringAttribute{
							Description: "Tagged ID (`user_...`/`svac_...`) of the actor who created this membership.",
							Computed:    true,
						},
					},
				},
			},
		},
	}
}

func (d *WorkspaceServiceAccountsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *WorkspaceServiceAccountsDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
