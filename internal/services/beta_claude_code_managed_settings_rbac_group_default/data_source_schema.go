// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_code_managed_settings_rbac_group_default

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*BetaClaudeCodeManagedSettingsRBACGroupDefaultDataSource)(nil)

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "The organization's default Claude Code managed settings, which members who belong to no RBAC Group in the group order receive in `rbac_groups` mode. The API is in beta and available to Claude Enterprise organizations only.",
		Attributes: map[string]schema.Attribute{
			"betas": schema.ListAttribute{
				Description: "Values to send in the `anthropic-beta` header, in addition to the provider's `betas`.",
				Optional:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"settings": schema.StringAttribute{
				Description: "The default settings document as JSON, or `null` if none are set or the document can no longer be read. To tell these apart, `updated_at` is `null` only when none are set.",
				Computed:    true,
				CustomType:  jsontypes.NormalizedType{},
			},
			"updated_at": schema.StringAttribute{
				Description: "When the default settings last changed, in RFC 3339 format, or `null` if none are set.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
		},
	}
}

func (d *BetaClaudeCodeManagedSettingsRBACGroupDefaultDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *BetaClaudeCodeManagedSettingsRBACGroupDefaultDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
