// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_code_managed_settings_rbac_group_default

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigValidators = (*BetaClaudeCodeManagedSettingsRBACGroupDefaultResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "The organization's default Claude Code managed settings.\n\nIn `rbac_groups` mode, a member who belongs to no RBAC Group in the group order receives these settings, or no settings if none are set. They reach nobody in `organization` mode. `anthropic_beta_claude_code_managed_settings_configuration` sets the mode.\n\nAn organization has one default settings document. Creating this resource replaces it, and destroying this resource clears it. The API is in beta and available to Claude Enterprise organizations only. It accepts an organization-level Admin API key with the `read:claude_code_managed_settings` and `write:claude_code_managed_settings` scopes.",
		Attributes: map[string]schema.Attribute{
			"settings": schema.StringAttribute{
				Description: "The whole settings document: a JSON object of Claude Code managed settings, usually written with `jsonencode`. It replaces any stored document. At most 1 MiB, measured as compact JSON with non-ASCII characters written as Unicode escapes.",
				Required:    true,
				CustomType:  jsontypes.NormalizedType{},
			},
			"betas": schema.ListAttribute{
				Description: "Values to send in the `anthropic-beta` header, in addition to the provider's `betas`. Changing only this list updates the resource in place. If the API stops accepting a value, correct the list and run `terraform apply -refresh=false`.",
				Optional:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"updated_at": schema.StringAttribute{
				Description:   "When the default settings last changed, in RFC 3339 format.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *BetaClaudeCodeManagedSettingsRBACGroupDefaultResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *BetaClaudeCodeManagedSettingsRBACGroupDefaultResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
