// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_code_managed_settings_configuration

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*BetaClaudeCodeManagedSettingsConfigurationDataSource)(nil)

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "The organization's Claude Code managed settings mode, and the order of precedence of the RBAC Groups that have settings. The API is in beta and available to Claude Enterprise organizations only.",
		Attributes: map[string]schema.Attribute{
			"betas": schema.ListAttribute{
				Description: "Values to send in the `anthropic-beta` header, in addition to the provider's `betas`.",
				Optional:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"mode_updated_at": schema.StringAttribute{
				Description: "When the mode last changed, in RFC 3339 format, or `null` if it never has.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"rbac_group_order_version": schema.StringAttribute{
				Description: "An opaque version of `rbac_group_order`, which changes whenever the order does.",
				Computed:    true,
			},
			"mode": schema.SingleNestedAttribute{
				Description: modeDescription,
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[BetaClaudeCodeManagedSettingsConfigurationModeDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"organization": schema.SingleNestedAttribute{
						Computed:   true,
						CustomType: customfield.NewNestedObjectType[BetaClaudeCodeManagedSettingsConfigurationModeDataSourceModelOrganization](ctx),
						Attributes: map[string]schema.Attribute{},
					},
					"rbac_groups": schema.SingleNestedAttribute{
						Computed:   true,
						CustomType: customfield.NewNestedObjectType[BetaClaudeCodeManagedSettingsConfigurationModeDataSourceModelRBACGroups](ctx),
						Attributes: map[string]schema.Attribute{},
					},
				},
			},
			"rbac_group_order": schema.ListAttribute{
				Description: "The ID of every RBAC Group with settings, deleted groups included, highest precedence first.",
				Computed:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
		},
	}
}

func (d *BetaClaudeCodeManagedSettingsConfigurationDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *BetaClaudeCodeManagedSettingsConfigurationDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
