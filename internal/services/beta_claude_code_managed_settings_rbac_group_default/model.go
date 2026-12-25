// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_code_managed_settings_rbac_group_default

import (
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type BetaClaudeCodeManagedSettingsRBACGroupDefaultModel struct {
	Settings  jsontypes.Normalized           `tfsdk:"settings" json:"settings,required"`
	Betas     customfield.List[types.String] `tfsdk:"betas" header:"anthropic-beta,optional"`
	UpdatedAt timetypes.RFC3339              `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
}

func (m BetaClaudeCodeManagedSettingsRBACGroupDefaultModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}
