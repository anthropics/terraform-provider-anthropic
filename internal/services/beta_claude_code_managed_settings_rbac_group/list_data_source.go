// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_code_managed_settings_rbac_group

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/terraform-provider-anthropic/internal/apierror"
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/anthropics/terraform-provider-anthropic/internal/logging"
	"github.com/anthropics/terraform-provider-anthropic/internal/providerdata"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

type BetaClaudeCodeManagedSettingsRBACGroupsDataSource struct {
	client *anthropic.Client
}

var _ datasource.DataSourceWithConfigure = (*BetaClaudeCodeManagedSettingsRBACGroupsDataSource)(nil)

func NewBetaClaudeCodeManagedSettingsRBACGroupsDataSource() datasource.DataSource {
	return &BetaClaudeCodeManagedSettingsRBACGroupsDataSource{}
}

func (d *BetaClaudeCodeManagedSettingsRBACGroupsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_beta_claude_code_managed_settings_rbac_groups"
}

func (d *BetaClaudeCodeManagedSettingsRBACGroupsDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	client := providerdata.As[anthropic.Client](req.ProviderData, &resp.Diagnostics)
	if client == nil {
		return
	}

	d.client = client
}

func (d *BetaClaudeCodeManagedSettingsRBACGroupsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data *BetaClaudeCodeManagedSettingsRBACGroupsDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	params, diags := data.toListParams(ctx)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	maxItems := int(data.MaxItems.ValueInt64())
	acc := []attr.Value{}
	previousPage := ""

	page, err := d.client.Beta.Organization.ClaudeCode.ManagedSettings.RBACGroups.List(ctx, params)
	if err != nil {
		resp.Diagnostics.Append(apierror.Explain(err, nil)...)
		return
	}

	for page != nil {
		env := BetaClaudeCodeManagedSettingsRBACGroupsDataListDataSourceEnvelope{}
		bytes := []byte(page.RawJSON())
		err = apijson.UnmarshalComputed(bytes, &env)
		if err != nil {
			resp.Diagnostics.AddError("failed to unmarshal http request", logging.ErrorDetail(err, nil))
			return
		}
		if string(bytes) == previousPage {
			resp.Diagnostics.AddError("Unable to read the whole list", "The API returned the same page twice. Try again, and report this if it keeps happening.")
			return
		}
		previousPage = string(bytes)
		acc = append(acc, env.Data.Elements()...)
		if maxItems > 0 && len(acc) >= maxItems {
			break
		}
		page, err = page.GetNextPage()
		if err != nil {
			resp.Diagnostics.Append(apierror.Explain(err, nil)...)
			return
		}
	}

	if maxItems > 0 && len(acc) >= maxItems {
		acc = acc[:maxItems]
	}
	result, diags := customfield.NewObjectListFromAttributes[BetaClaudeCodeManagedSettingsRBACGroupsItemsDataSourceModel](ctx, acc)
	resp.Diagnostics.Append(diags...)
	data.Items = result

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
