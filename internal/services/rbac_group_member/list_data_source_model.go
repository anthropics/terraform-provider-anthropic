// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package rbac_group_member

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type RBACGroupMembersDataListDataSourceEnvelope struct {
	Data customfield.NestedObjectList[RBACGroupMembersItemsDataSourceModel] `json:"data,computed"`
}

type RBACGroupMembersDataSourceModel struct {
	RBACGroupID types.String                                                       `tfsdk:"rbac_group_id" path:"rbac_group_id,required"`
	MaxItems    types.Int64                                                        `tfsdk:"max_items"`
	Items       customfield.NestedObjectList[RBACGroupMembersItemsDataSourceModel] `tfsdk:"items"`
}

func (m *RBACGroupMembersDataSourceModel) toListParams(_ context.Context) (params anthropic.OrganizationRBACGroupMemberListParams, diags diag.Diagnostics) {
	params = anthropic.OrganizationRBACGroupMemberListParams{
		Limit: anthropic.Int(1000),
	}

	return
}

type RBACGroupMembersItemsDataSourceModel struct {
	CreatedAt   timetypes.RFC3339 `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	Email       types.String      `tfsdk:"email" json:"email,computed"`
	RBACGroupID types.String      `tfsdk:"rbac_group_id" json:"rbac_group_id,computed"`
	UserID      types.String      `tfsdk:"user_id" json:"user_id,computed"`
}
