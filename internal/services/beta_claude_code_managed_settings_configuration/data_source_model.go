// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_code_managed_settings_configuration

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

type BetaClaudeCodeManagedSettingsConfigurationDataSourceModel struct {
	Betas                 customfield.List[types.String]                                                          `tfsdk:"betas" header:"anthropic-beta,optional"`
	ModeUpdatedAt         timetypes.RFC3339                                                                       `tfsdk:"mode_updated_at" json:"mode_updated_at,computed" format:"date-time"`
	RBACGroupOrderVersion types.String                                                                            `tfsdk:"rbac_group_order_version" json:"rbac_group_order_version,computed"`
	Mode                  customfield.NestedObject[BetaClaudeCodeManagedSettingsConfigurationModeDataSourceModel] `tfsdk:"mode" json:"mode,computed"`
	RBACGroupOrder        customfield.List[types.String]                                                          `tfsdk:"rbac_group_order" json:"rbac_group_order,computed"`
}

func (m *BetaClaudeCodeManagedSettingsConfigurationDataSourceModel) toReadParams(_ context.Context) (params anthropic.BetaOrganizationClaudeCodeManagedSettingConfigurationGetParams, diags diag.Diagnostics) {
	params = anthropic.BetaOrganizationClaudeCodeManagedSettingConfigurationGetParams{
		Betas: customfield.Strings(m.Betas),
	}

	return
}

type BetaClaudeCodeManagedSettingsConfigurationModeDataSourceModel struct {
	Organization *BetaClaudeCodeManagedSettingsConfigurationModeDataSourceModelOrganization `tfsdk:"organization" json:"organization,computed"`
	RBACGroups   *BetaClaudeCodeManagedSettingsConfigurationModeDataSourceModelRBACGroups   `tfsdk:"rbac_groups" json:"rbac_groups,computed"`
}

type BetaClaudeCodeManagedSettingsConfigurationModeDataSourceModelOrganization struct {
}

type BetaClaudeCodeManagedSettingsConfigurationModeDataSourceModelRBACGroups struct {
}

func (u *BetaClaudeCodeManagedSettingsConfigurationModeDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	// Route the flat wire object into the one variant named by its
	// discriminator, and clear the other arm.
	u.Organization, u.RBACGroups = nil, nil
	switch gjson.GetBytes(raw, "type").String() {
	case "organization":
		u.Organization = new(BetaClaudeCodeManagedSettingsConfigurationModeDataSourceModelOrganization)
	case "rbac_groups":
		u.RBACGroups = new(BetaClaudeCodeManagedSettingsConfigurationModeDataSourceModelRBACGroups)
	}
	return nil
}

func (u *BetaClaudeCodeManagedSettingsConfigurationModeDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	return u.UnmarshalJSON(raw)
}
