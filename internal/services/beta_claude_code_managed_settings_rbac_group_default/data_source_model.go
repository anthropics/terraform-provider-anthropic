// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_code_managed_settings_rbac_group_default

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type BetaClaudeCodeManagedSettingsRBACGroupDefaultDataSourceModel struct {
	Betas     customfield.List[types.String] `tfsdk:"betas" header:"anthropic-beta,optional"`
	Settings  jsontypes.Normalized           `tfsdk:"settings" json:"settings,computed"`
	UpdatedAt timetypes.RFC3339              `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
}

func (m *BetaClaudeCodeManagedSettingsRBACGroupDefaultDataSourceModel) toReadParams(_ context.Context) (params anthropic.BetaOrganizationClaudeCodeManagedSettingRBACGroupDefaultGetParams, diags diag.Diagnostics) {
	params = anthropic.BetaOrganizationClaudeCodeManagedSettingRBACGroupDefaultGetParams{
		Betas: customfield.Strings(m.Betas),
	}

	return
}
