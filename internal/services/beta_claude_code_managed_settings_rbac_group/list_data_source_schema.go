// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_code_managed_settings_rbac_group

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*BetaClaudeCodeManagedSettingsRBACGroupsDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "The RBAC Groups that have Claude Code managed settings, highest precedence first.\n\nEach item gives the group's status and timestamps, not its settings. The list includes deleted groups that still have settings, and leaves out the default settings. The API is in beta and available to Claude Enterprise organizations only.",
		Attributes: map[string]schema.Attribute{
			"betas": schema.ListAttribute{
				Description: "Values to send in the `anthropic-beta` header, in addition to the provider's `betas`.",
				Optional:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"max_items": schema.Int64Attribute{
				Description: "Maximum number of items to fetch. If unset or 0, all items are fetched.",
				Optional:    true,
				Validators: []validator.Int64{
					int64validator.AtLeast(0),
				},
			},
			"items": schema.ListNestedAttribute{
				Description: "The items returned by the data source",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectListType[BetaClaudeCodeManagedSettingsRBACGroupsItemsDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"created_at": schema.StringAttribute{
							Description: "When the settings document this group uses was first stored, in RFC 3339 format. This can be earlier than when the group got its settings, and it changes if the group gets a different document.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"rbac_group_id": schema.StringAttribute{
							Description: "The RBAC Group's ID, prefixed `rbac_group_`.",
							Computed:    true,
						},
						"updated_at": schema.StringAttribute{
							Description: "When this group's settings or its position in the order last changed, in RFC 3339 format. Its position changes whenever the number of groups ahead of it changes.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"rbac_group_status": schema.SingleNestedAttribute{
							Description: statusDescription,
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[BetaClaudeCodeManagedSettingsRBACGroupStatusModel](ctx),
							Attributes:  statusAttributes(ctx),
						},
					},
				},
			},
		},
	}
}

func (d *BetaClaudeCodeManagedSettingsRBACGroupsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *BetaClaudeCodeManagedSettingsRBACGroupsDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
