// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_code_managed_settings_rbac_group

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type BetaClaudeCodeManagedSettingsRBACGroupsDataListDataSourceEnvelope struct {
	Data customfield.NestedObjectList[BetaClaudeCodeManagedSettingsRBACGroupsItemsDataSourceModel] `json:"data,computed"`
}

type BetaClaudeCodeManagedSettingsRBACGroupsDataSourceModel struct {
	Betas    customfield.List[types.String]                                                            `tfsdk:"betas" header:"anthropic-beta,optional"`
	MaxItems types.Int64                                                                               `tfsdk:"max_items"`
	Items    customfield.NestedObjectList[BetaClaudeCodeManagedSettingsRBACGroupsItemsDataSourceModel] `tfsdk:"items"`
}

func (m *BetaClaudeCodeManagedSettingsRBACGroupsDataSourceModel) toListParams(_ context.Context) (params anthropic.BetaOrganizationClaudeCodeManagedSettingRBACGroupListParams, diags diag.Diagnostics) {
	params = anthropic.BetaOrganizationClaudeCodeManagedSettingRBACGroupListParams{
		Betas: customfield.Strings(m.Betas),
		// The largest page the API serves.
		Limit: anthropic.Int(100),
	}

	return
}

type BetaClaudeCodeManagedSettingsRBACGroupsItemsDataSourceModel struct {
	CreatedAt       timetypes.RFC3339                                                           `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	RBACGroupID     types.String                                                                `tfsdk:"rbac_group_id" json:"rbac_group_id,computed"`
	UpdatedAt       timetypes.RFC3339                                                           `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	RBACGroupStatus customfield.NestedObject[BetaClaudeCodeManagedSettingsRBACGroupStatusModel] `tfsdk:"rbac_group_status" json:"rbac_group_status,computed"`
}
