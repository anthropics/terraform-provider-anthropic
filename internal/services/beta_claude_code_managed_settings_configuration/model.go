// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_code_managed_settings_configuration

import (
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

type BetaClaudeCodeManagedSettingsConfigurationModel struct {
	Mode                  *BetaClaudeCodeManagedSettingsConfigurationModeModel `tfsdk:"mode" json:"mode,required"`
	RBACGroupOrder        customfield.List[types.String]                       `tfsdk:"rbac_group_order" json:"rbac_group_order,computed_optional"`
	Betas                 customfield.List[types.String]                       `tfsdk:"betas" header:"anthropic-beta,optional"`
	ModeUpdatedAt         timetypes.RFC3339                                    `tfsdk:"mode_updated_at" json:"mode_updated_at,computed" format:"date-time"`
	RBACGroupOrderVersion types.String                                         `tfsdk:"rbac_group_order_version" json:"rbac_group_order_version,computed"`
}

func (m BetaClaudeCodeManagedSettingsConfigurationModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

type BetaClaudeCodeManagedSettingsConfigurationModeModel struct {
	Organization *BetaClaudeCodeManagedSettingsConfigurationModeModelOrganization `tfsdk:"organization" json:"organization,optional"`
	RBACGroups   *BetaClaudeCodeManagedSettingsConfigurationModeModelRBACGroups   `tfsdk:"rbac_groups" json:"rbac_groups,optional"`
}

type BetaClaudeCodeManagedSettingsConfigurationModeModelOrganization struct {
}

type BetaClaudeCodeManagedSettingsConfigurationModeModelRBACGroups struct {
}

func (u *BetaClaudeCodeManagedSettingsConfigurationModeModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "organization":
		u.RBACGroups = nil
		if u.Organization == nil {
			u.Organization = new(BetaClaudeCodeManagedSettingsConfigurationModeModelOrganization)
		}
		return apijson.Unmarshal(raw, u.Organization)
	case "rbac_groups":
		u.Organization = nil
		if u.RBACGroups == nil {
			u.RBACGroups = new(BetaClaudeCodeManagedSettingsConfigurationModeModelRBACGroups)
		}
		return apijson.Unmarshal(raw, u.RBACGroups)
	default:
		u.Organization = nil
		u.RBACGroups = nil
	}
	return nil
}

func (u *BetaClaudeCodeManagedSettingsConfigurationModeModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Organization != nil:
		return apijson.UnmarshalComputed(raw, u.Organization)
	case u.RBACGroups != nil:
		return apijson.UnmarshalComputed(raw, u.RBACGroups)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaClaudeCodeManagedSettingsConfigurationModeModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaClaudeCodeManagedSettingsConfigurationModeModel](state)
	switch {
	case u.Organization != nil:
		return apijson.MarshalVariant(u.Organization, prior, "Organization", update, "type", "organization")
	case u.RBACGroups != nil:
		return apijson.MarshalVariant(u.RBACGroups, prior, "RBACGroups", update, "type", "rbac_groups")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}
