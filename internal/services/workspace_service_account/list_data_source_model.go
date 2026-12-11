// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package workspace_service_account

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type WorkspaceServiceAccountsDataListDataSourceEnvelope struct {
	Data customfield.NestedObjectList[WorkspaceServiceAccountsItemsDataSourceModel] `json:"data,computed"`
}

type WorkspaceServiceAccountsDataSourceModel struct {
	WorkspaceID types.String                                                               `tfsdk:"workspace_id" path:"workspace_id,required"`
	MaxItems    types.Int64                                                                `tfsdk:"max_items"`
	Items       customfield.NestedObjectList[WorkspaceServiceAccountsItemsDataSourceModel] `tfsdk:"items"`
}

func (m *WorkspaceServiceAccountsDataSourceModel) toListParams(_ context.Context) (params anthropic.OrganizationWorkspaceServiceAccountListParams, diags diag.Diagnostics) {
	params = anthropic.OrganizationWorkspaceServiceAccountListParams{
		Limit: anthropic.Int(100),
	}

	return
}

type WorkspaceServiceAccountsItemsDataSourceModel struct {
	ServiceAccountID types.String `tfsdk:"service_account_id" json:"service_account_id,computed"`
	WorkspaceID      types.String `tfsdk:"workspace_id" json:"workspace_id,computed"`
	WorkspaceRole    types.String `tfsdk:"workspace_role" json:"workspace_role,computed"`
	Implicit         types.Bool   `tfsdk:"implicit" json:"implicit,computed"`
	CreatedByActorID types.String `tfsdk:"created_by_actor_id" json:"created_by_actor_id,computed"`
}
