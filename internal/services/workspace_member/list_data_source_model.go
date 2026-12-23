// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package workspace_member

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type WorkspaceMembersDataListDataSourceEnvelope struct {
	Data customfield.NestedObjectList[WorkspaceMembersItemsDataSourceModel] `json:"data,computed"`
}

type WorkspaceMembersDataSourceModel struct {
	WorkspaceID types.String                                                       `tfsdk:"workspace_id" path:"workspace_id,required"`
	MaxItems    types.Int64                                                        `tfsdk:"max_items"`
	Items       customfield.NestedObjectList[WorkspaceMembersItemsDataSourceModel] `tfsdk:"items"`
}

func (m *WorkspaceMembersDataSourceModel) toListParams(_ context.Context) (params anthropic.OrganizationWorkspaceMemberListParams, diags diag.Diagnostics) {
	params = anthropic.OrganizationWorkspaceMemberListParams{
		Limit: anthropic.Int(1000),
	}

	return
}

type WorkspaceMembersItemsDataSourceModel struct {
	UserID        types.String `tfsdk:"user_id" json:"user_id,computed"`
	WorkspaceID   types.String `tfsdk:"workspace_id" json:"workspace_id,computed"`
	WorkspaceRole types.String `tfsdk:"workspace_role" json:"workspace_role,computed"`
}
