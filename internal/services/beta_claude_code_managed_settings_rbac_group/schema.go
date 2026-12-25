// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_code_managed_settings_rbac_group

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigValidators = (*BetaClaudeCodeManagedSettingsRBACGroupResource)(nil)

const statusDescription = "Whether the group is still one of the organization's RBAC Groups: `active` if it is, `deleted` if it is not, and `unknown` if that cannot be checked right now. A deleted group's settings stay in the group order but match no member."

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "The Claude Code managed settings of one RBAC Group.\n\nThe settings reach the group's members only while the organization's mode is `rbac_groups`, which `anthropic_beta_claude_code_managed_settings_configuration` sets. A member receives the settings of the first group in that resource's `rbac_group_order` that they belong to. New settings join the end of the order.\n\nCreating this resource replaces any settings the group already has. The API is in beta and available to Claude Enterprise organizations only. It accepts an organization-level Admin API key with the `read:claude_code_managed_settings` and `write:claude_code_managed_settings` scopes.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "ID of the RBAC Group.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown(), stringplanmodifier.RequiresReplace()},
			},
			"rbac_group_id": schema.StringAttribute{
				Description:   "ID of the RBAC Group, prefixed `rbac_group_`.\nCannot be updated in place: changing it replaces (destroys and re-creates) the resource.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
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
			"created_at": schema.StringAttribute{
				Description:   "When the settings document this group uses was first stored, in RFC 3339 format. This can be earlier than when the group got its settings, and it changes if the group gets a different document.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"updated_at": schema.StringAttribute{
				Description:   "When this group's settings or its position in the order last changed, in RFC 3339 format. Its position changes whenever the number of groups ahead of it changes.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"rbac_group_status": schema.SingleNestedAttribute{
				Description:   statusDescription,
				Computed:      true,
				CustomType:    customfield.NewNestedObjectType[BetaClaudeCodeManagedSettingsRBACGroupStatusModel](ctx),
				PlanModifiers: []planmodifier.Object{objectplanmodifier.UseStateForUnknown()},
				Attributes: map[string]schema.Attribute{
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
				},
			},
		},
	}
}

func (r *BetaClaudeCodeManagedSettingsRBACGroupResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *BetaClaudeCodeManagedSettingsRBACGroupResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
