// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_code_managed_settings_rbac_group

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type BetaClaudeCodeManagedSettingsRBACGroupDataSourceModel struct {
	RBACGroupID     types.String                                                                `tfsdk:"rbac_group_id" path:"rbac_group_id,required"`
	Betas           customfield.List[types.String]                                              `tfsdk:"betas" header:"anthropic-beta,optional"`
	CreatedAt       timetypes.RFC3339                                                           `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	Settings        jsontypes.Normalized                                                        `tfsdk:"settings" json:"settings,computed"`
	UpdatedAt       timetypes.RFC3339                                                           `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	RBACGroupStatus customfield.NestedObject[BetaClaudeCodeManagedSettingsRBACGroupStatusModel] `tfsdk:"rbac_group_status" json:"rbac_group_status,computed"`
}

func (m *BetaClaudeCodeManagedSettingsRBACGroupDataSourceModel) toReadParams(_ context.Context) (params anthropic.BetaOrganizationClaudeCodeManagedSettingRBACGroupGetParams, diags diag.Diagnostics) {
	params = anthropic.BetaOrganizationClaudeCodeManagedSettingRBACGroupGetParams{
		Betas: customfield.Strings(m.Betas),
	}

	return
}
