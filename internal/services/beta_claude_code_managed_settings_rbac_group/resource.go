// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_code_managed_settings_rbac_group

import (
	"context"
	"errors"
	"net/http"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/terraform-provider-anthropic/internal/apierror"
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/anthropics/terraform-provider-anthropic/internal/importpath"
	"github.com/anthropics/terraform-provider-anthropic/internal/logging"
	"github.com/anthropics/terraform-provider-anthropic/internal/providerdata"
	"github.com/anthropics/terraform-provider-anthropic/internal/takeover"
	type_helpers "github.com/anthropics/terraform-provider-anthropic/internal/types"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigure = (*BetaClaudeCodeManagedSettingsRBACGroupResource)(nil)
var _ resource.ResourceWithModifyPlan = (*BetaClaudeCodeManagedSettingsRBACGroupResource)(nil)
var _ resource.ResourceWithImportState = (*BetaClaudeCodeManagedSettingsRBACGroupResource)(nil)

// settingsNotFound is the error code of the 404 that says the group has no
// settings. The API answers any other 404 for a request it does not serve at
// all, such as one from an organization that is not enabled for this beta, and
// that must not read as the settings being gone.
const settingsNotFound = "rbac_group_managed_settings_not_found"

func noSettings(err error) bool {
	var apiErr *anthropic.Error
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound && string(apiErr.ErrorCode()) == settingsNotFound
}

func NewResource() resource.Resource {
	return &BetaClaudeCodeManagedSettingsRBACGroupResource{}
}

type BetaClaudeCodeManagedSettingsRBACGroupResource struct {
	client *anthropic.Client
}

func (r *BetaClaudeCodeManagedSettingsRBACGroupResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_beta_claude_code_managed_settings_rbac_group"
}

func (r *BetaClaudeCodeManagedSettingsRBACGroupResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	client := providerdata.As[anthropic.Client](req.ProviderData, &resp.Diagnostics)
	if client == nil {
		return
	}

	r.client = client
}

// set sends the whole document, which is what the API takes on a create and on
// an update alike, and reads the answer's computed values into data.
func (r *BetaClaudeCodeManagedSettingsRBACGroupResource) set(ctx context.Context, data *BetaClaudeCodeManagedSettingsRBACGroupModel) (dataBytes []byte, err error) {
	dataBytes, err = data.MarshalJSON()
	if err != nil {
		return nil, err
	}
	var bytes []byte
	_, err = r.client.Beta.Organization.ClaudeCode.ManagedSettings.RBACGroups.Set(
		ctx,
		data.RBACGroupID.ValueString(),
		anthropic.BetaOrganizationClaudeCodeManagedSettingRBACGroupSetParams{
			Betas: customfield.Strings(data.Betas),
		},
		option.WithRequestBody("application/json", dataBytes),
		option.WithResponseBodyInto(&bytes),
	)
	if err != nil {
		return dataBytes, err
	}
	if err = apijson.UnmarshalComputed(bytes, data); err != nil {
		return dataBytes, err
	}
	apijson.ResolveUnknowns(ctx, data)
	data.ID = data.RBACGroupID
	return dataBytes, nil
}

func (r *BetaClaudeCodeManagedSettingsRBACGroupResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *BetaClaudeCodeManagedSettingsRBACGroupModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	place := r.lockGroup(data)
	defer place.Unlock()
	dataBytes, err := r.set(ctx, data)
	if err != nil {
		if dataBytes == nil {
			resp.Diagnostics.AddError("failed to serialize http request", logging.ErrorDetail(err, nil))
			return
		}
		resp.Diagnostics.Append(apierror.Explain(err, dataBytes)...)
		return
	}

	resp.Diagnostics.Append(place.Created(ctx, data.ID.ValueString(), resp.Private)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BetaClaudeCodeManagedSettingsRBACGroupResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *BetaClaudeCodeManagedSettingsRBACGroupModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if type_helpers.EqualIgnoringVolatile(req.Plan.Raw, req.State.Raw, "betas") {
		resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
		return
	}

	dataBytes, err := r.set(ctx, data)
	if err != nil {
		if dataBytes == nil {
			resp.Diagnostics.AddError("failed to serialize http request", logging.ErrorDetail(err, nil))
			return
		}
		resp.Diagnostics.Append(apierror.Explain(err, dataBytes)...)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BetaClaudeCodeManagedSettingsRBACGroupResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *BetaClaudeCodeManagedSettingsRBACGroupModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	var bytes []byte
	_, err := r.client.Beta.Organization.ClaudeCode.ManagedSettings.RBACGroups.Get(
		ctx,
		data.RBACGroupID.ValueString(),
		anthropic.BetaOrganizationClaudeCodeManagedSettingRBACGroupGetParams{
			Betas: customfield.Strings(data.Betas),
		},
		option.WithResponseBodyInto(&bytes),
	)
	if noSettings(err) {
		resp.Diagnostics.AddWarning("Resource not found", "The resource was not found on the server and will be removed from state.")
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.Append(apierror.Explain(err, nil)...)
		return
	}
	err = apijson.Unmarshal(bytes, &data)
	if err != nil {
		resp.Diagnostics.Append(apierror.Explain(err, nil)...)
		return
	}
	apijson.ResolveUnknowns(ctx, &data)
	data.ID = data.RBACGroupID
	r.lockGroup(data).Refreshed(data.ID.ValueString())

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BetaClaudeCodeManagedSettingsRBACGroupResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data *BetaClaudeCodeManagedSettingsRBACGroupModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	place := r.lockGroup(data)
	defer place.Unlock()
	if place.Taken(ctx, data.RBACGroupID.ValueString(), req.Private) {
		return
	}

	_, err := r.client.Beta.Organization.ClaudeCode.ManagedSettings.RBACGroups.Delete(
		ctx,
		data.RBACGroupID.ValueString(),
		anthropic.BetaOrganizationClaudeCodeManagedSettingRBACGroupDeleteParams{
			Betas: customfield.Strings(data.Betas),
		},
	)
	if noSettings(err) {
		err = nil // already deleted out of band: destroy is idempotent
	}
	if err != nil {
		resp.Diagnostics.Append(apierror.Explain(err, nil)...)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BetaClaudeCodeManagedSettingsRBACGroupResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	var data = new(BetaClaudeCodeManagedSettingsRBACGroupModel)

	path := ""
	diags := importpath.ParseImportID(
		req.ID,
		"<rbac_group_id>",
		&path,
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.RBACGroupID = types.StringValue(path)

	var bytes []byte
	_, err := r.client.Beta.Organization.ClaudeCode.ManagedSettings.RBACGroups.Get(
		ctx,
		path,
		anthropic.BetaOrganizationClaudeCodeManagedSettingRBACGroupGetParams{},
		option.WithResponseBodyInto(&bytes),
	)
	if err != nil {
		resp.Diagnostics.Append(apierror.Explain(err, nil)...)
		return
	}
	err = apijson.Unmarshal(bytes, &data)
	if err != nil {
		resp.Diagnostics.Append(apierror.Explain(err, nil)...)
		return
	}
	apijson.ResolveUnknowns(ctx, &data)
	data.ID = data.RBACGroupID

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BetaClaudeCodeManagedSettingsRBACGroupResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if type_helpers.EqualIgnoringVolatile(resp.Plan.Raw, req.State.Raw, "betas") {
		return
	}
	type_helpers.ReplanVolatile(ctx, req, resp, "created_at", "updated_at", "rbac_group_status")
}

// The API keeps one document for a group, and a create returns it when it is
// already there.
func (r *BetaClaudeCodeManagedSettingsRBACGroupResource) lockGroup(data *BetaClaudeCodeManagedSettingsRBACGroupModel) *takeover.Place {
	return takeover.Lock(r.client, "claude_code_managed_settings_rbac_group", data.RBACGroupID.ValueString())
}
