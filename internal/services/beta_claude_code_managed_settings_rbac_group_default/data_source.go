// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_code_managed_settings_rbac_group_default

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/terraform-provider-anthropic/internal/apierror"
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/providerdata"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

type BetaClaudeCodeManagedSettingsRBACGroupDefaultDataSource struct {
	client *anthropic.Client
}

var _ datasource.DataSourceWithConfigure = (*BetaClaudeCodeManagedSettingsRBACGroupDefaultDataSource)(nil)

func NewBetaClaudeCodeManagedSettingsRBACGroupDefaultDataSource() datasource.DataSource {
	return &BetaClaudeCodeManagedSettingsRBACGroupDefaultDataSource{}
}

func (d *BetaClaudeCodeManagedSettingsRBACGroupDefaultDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_beta_claude_code_managed_settings_rbac_group_default"
}

func (d *BetaClaudeCodeManagedSettingsRBACGroupDefaultDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	client := providerdata.As[anthropic.Client](req.ProviderData, &resp.Diagnostics)
	if client == nil {
		return
	}

	d.client = client
}

func (d *BetaClaudeCodeManagedSettingsRBACGroupDefaultDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data *BetaClaudeCodeManagedSettingsRBACGroupDefaultDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	params, diags := data.toReadParams(ctx)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	var bytes []byte
	_, err := d.client.Beta.Organization.ClaudeCode.ManagedSettings.RBACGroupDefault.Get(
		ctx,
		params,
		option.WithResponseBodyInto(&bytes),
	)
	if err != nil {
		resp.Diagnostics.Append(apierror.Explain(err, nil)...)
		return
	}
	err = apijson.UnmarshalComputed(bytes, &data)
	if err != nil {
		resp.Diagnostics.Append(apierror.Explain(err, nil)...)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
