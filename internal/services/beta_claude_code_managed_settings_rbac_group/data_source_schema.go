// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_code_managed_settings_rbac_group

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*BetaClaudeCodeManagedSettingsRBACGroupDataSource)(nil)

// statusAttributes are the arms of `rbac_group_status`, which both data sources
// read the same way.
func statusAttributes(ctx context.Context) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"active": schema.SingleNestedAttribute{
			Computed:   true,
			CustomType: customfield.NewNestedObjectType[BetaClaudeCodeManagedSettingsRBACGroupStatusModelActive](ctx),
			Attributes: map[string]schema.Attribute{},
		},
		"deleted": schema.SingleNestedAttribute{
			Computed:   true,
			CustomType: customfield.NewNestedObjectType[BetaClaudeCodeManagedSettingsRBACGroupStatusModelDeleted](ctx),
			Attributes: map[string]schema.Attribute{},
		},
		"unknown": schema.SingleNestedAttribute{
			Computed:   true,
			CustomType: customfield.NewNestedObjectType[BetaClaudeCodeManagedSettingsRBACGroupStatusModelUnknown](ctx),
			Attributes: map[string]schema.Attribute{},
		},
	}
}

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "The Claude Code managed settings of one RBAC Group. The API is in beta and available to Claude Enterprise organizations only.",
		Attributes: map[string]schema.Attribute{
			"rbac_group_id": schema.StringAttribute{
				Description: "ID of the RBAC Group, prefixed `rbac_group_`.",
				Required:    true,
			},
			"betas": schema.ListAttribute{
				Description: "Values to send in the `anthropic-beta` header, in addition to the provider's `betas`.",
				Optional:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"created_at": schema.StringAttribute{
				Description: "When the settings document this group uses was first stored, in RFC 3339 format. This can be earlier than when the group got its settings, and it changes if the group gets a different document.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"settings": schema.StringAttribute{
				Description: "The group's settings document as JSON, or `null` if it can no longer be read. Replacing it fixes this.",
				Computed:    true,
				CustomType:  jsontypes.NormalizedType{},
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
	}
}

func (d *BetaClaudeCodeManagedSettingsRBACGroupDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *BetaClaudeCodeManagedSettingsRBACGroupDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
