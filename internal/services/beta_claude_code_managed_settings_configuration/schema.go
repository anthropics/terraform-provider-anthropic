// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_code_managed_settings_configuration

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigValidators = (*BetaClaudeCodeManagedSettingsConfigurationResource)(nil)

const modeDescription = "How the organization serves managed settings. In `organization` mode every member receives the organization settings, which are set in claude.ai. In `rbac_groups` mode each member receives the settings of the first RBAC Group in `rbac_group_order` that they belong to. A member in none of them receives the default settings, or no settings if no default is set."

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "The organization's Claude Code managed settings mode, and the order of precedence of the RBAC Groups that have settings.\n\nA switch to `rbac_groups` mode with no RBAC Group settings and no default settings copies the organization settings into new default settings, so members keep the settings they had. Once a group has settings, the switch copies nothing: a member in no group of `rbac_group_order` then receives no settings, unless the default settings are set first. To set them first, make this resource depend on `anthropic_beta_claude_code_managed_settings_rbac_group_default`.\n\nDestroying this resource removes it from the Terraform state but does not change it in the API. To go back to the organization settings, apply `mode = { organization = {} }` before you remove the resource.\n\nThe API is in beta and available to Claude Enterprise organizations only. It accepts an organization-level Admin API key with the `read:claude_code_managed_settings` and `write:claude_code_managed_settings` scopes.",
		Attributes: map[string]schema.Attribute{
			"mode": schema.SingleNestedAttribute{
				Description: modeDescription,
				Required:    true,
				Attributes: map[string]schema.Attribute{
					"organization": schema.SingleNestedAttribute{
						Optional: true,
						Validators: []validator.Object{
							objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("rbac_groups")),
						},
						Attributes: map[string]schema.Attribute{},
					},
					"rbac_groups": schema.SingleNestedAttribute{
						Optional:   true,
						Attributes: map[string]schema.Attribute{},
					},
				},
			},
			"rbac_group_order": schema.ListAttribute{
				Description:   "The ID of every RBAC Group that has settings, each listed once, highest precedence first. A deleted group counts for as long as it has settings. Leave it unset to keep the order the API has, where new settings join the end.",
				Optional:      true,
				Computed:      true,
				CustomType:    customfield.NewListType[types.String](ctx),
				ElementType:   types.StringType,
				PlanModifiers: []planmodifier.List{listplanmodifier.UseStateForUnknown()},
			},
			"betas": schema.ListAttribute{
				Description: "Values to send in the `anthropic-beta` header, in addition to the provider's `betas`. Changing only this list updates the resource in place. If the API stops accepting a value, correct the list and run `terraform apply -refresh=false`.",
				Optional:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"mode_updated_at": schema.StringAttribute{
				Description:   "When the mode last changed, in RFC 3339 format, or `null` if it never has.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"rbac_group_order_version": schema.StringAttribute{
				Description:   "An opaque version of `rbac_group_order`, which changes whenever the order does.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *BetaClaudeCodeManagedSettingsConfigurationResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *BetaClaudeCodeManagedSettingsConfigurationResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
