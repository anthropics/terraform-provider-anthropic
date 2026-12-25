// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_code_managed_settings_rbac_group

import (
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

type BetaClaudeCodeManagedSettingsRBACGroupModel struct {
	ID              types.String                                                                `tfsdk:"id" json:"-,computed,create_only"`
	RBACGroupID     types.String                                                                `tfsdk:"rbac_group_id" path:"rbac_group_id,required"`
	Settings        jsontypes.Normalized                                                        `tfsdk:"settings" json:"settings,required"`
	Betas           customfield.List[types.String]                                              `tfsdk:"betas" header:"anthropic-beta,optional"`
	CreatedAt       timetypes.RFC3339                                                           `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	UpdatedAt       timetypes.RFC3339                                                           `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	RBACGroupStatus customfield.NestedObject[BetaClaudeCodeManagedSettingsRBACGroupStatusModel] `tfsdk:"rbac_group_status" json:"rbac_group_status,computed"`
}

func (m BetaClaudeCodeManagedSettingsRBACGroupModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

// BetaClaudeCodeManagedSettingsRBACGroupStatusModel is read-only, so the
// resource and both data sources share it.
type BetaClaudeCodeManagedSettingsRBACGroupStatusModel struct {
	Active  *BetaClaudeCodeManagedSettingsRBACGroupStatusModelActive  `tfsdk:"active" json:"active,computed"`
	Deleted *BetaClaudeCodeManagedSettingsRBACGroupStatusModelDeleted `tfsdk:"deleted" json:"deleted,computed"`
	Unknown *BetaClaudeCodeManagedSettingsRBACGroupStatusModelUnknown `tfsdk:"unknown" json:"unknown,computed"`
}

type BetaClaudeCodeManagedSettingsRBACGroupStatusModelActive struct {
}

type BetaClaudeCodeManagedSettingsRBACGroupStatusModelDeleted struct {
}

type BetaClaudeCodeManagedSettingsRBACGroupStatusModelUnknown struct {
}

func (u *BetaClaudeCodeManagedSettingsRBACGroupStatusModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	// Route the flat wire object into the one variant named by its
	// discriminator, and clear every other arm.
	u.Active, u.Deleted, u.Unknown = nil, nil, nil
	switch gjson.GetBytes(raw, "type").String() {
	case "active":
		u.Active = new(BetaClaudeCodeManagedSettingsRBACGroupStatusModelActive)
	case "deleted":
		u.Deleted = new(BetaClaudeCodeManagedSettingsRBACGroupStatusModelDeleted)
	case "unknown":
		u.Unknown = new(BetaClaudeCodeManagedSettingsRBACGroupStatusModelUnknown)
	}
	return nil
}

// The status can change between two reads, so a computed read replaces the arm
// instead of keeping the one it holds.
func (u *BetaClaudeCodeManagedSettingsRBACGroupStatusModel) UnmarshalComputedJSON(raw []byte) error {
	return u.UnmarshalJSON(raw)
}
