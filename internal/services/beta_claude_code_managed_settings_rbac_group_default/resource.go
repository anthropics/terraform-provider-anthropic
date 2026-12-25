// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_code_managed_settings_rbac_group_default

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/terraform-provider-anthropic/internal/apierror"
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/anthropics/terraform-provider-anthropic/internal/logging"
	"github.com/anthropics/terraform-provider-anthropic/internal/providerdata"
	"github.com/anthropics/terraform-provider-anthropic/internal/takeover"
	type_helpers "github.com/anthropics/terraform-provider-anthropic/internal/types"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/tidwall/gjson"
)

var _ resource.ResourceWithConfigure = (*BetaClaudeCodeManagedSettingsRBACGroupDefaultResource)(nil)
var _ resource.ResourceWithModifyPlan = (*BetaClaudeCodeManagedSettingsRBACGroupDefaultResource)(nil)

// place is the takeover ID of the one document an organization has.
const place = "default"

// cleared is the body that clears the default settings. An empty object would
// store an empty document instead.
const cleared = `{"settings":null}`

func NewResource() resource.Resource {
	return &BetaClaudeCodeManagedSettingsRBACGroupDefaultResource{}
}

type BetaClaudeCodeManagedSettingsRBACGroupDefaultResource struct {
	client *anthropic.Client
}

func (r *BetaClaudeCodeManagedSettingsRBACGroupDefaultResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_beta_claude_code_managed_settings_rbac_group_default"
}

func (r *BetaClaudeCodeManagedSettingsRBACGroupDefaultResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	client := providerdata.As[anthropic.Client](req.ProviderData, &resp.Diagnostics)
	if client == nil {
		return
	}

	r.client = client
}

// set sends the whole document, which is what the API takes on a create and on
// an update alike, and reads the answer's computed values into data.
func (r *BetaClaudeCodeManagedSettingsRBACGroupDefaultResource) set(ctx context.Context, data *BetaClaudeCodeManagedSettingsRBACGroupDefaultModel) (dataBytes []byte, err error) {
	dataBytes, err = data.MarshalJSON()
	if err != nil {
		return nil, err
	}
	var bytes []byte
	_, err = r.client.Beta.Organization.ClaudeCode.ManagedSettings.RBACGroupDefault.Update(
		ctx,
		anthropic.BetaOrganizationClaudeCodeManagedSettingRBACGroupDefaultUpdateParams{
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
	return dataBytes, nil
}

func (r *BetaClaudeCodeManagedSettingsRBACGroupDefaultResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *BetaClaudeCodeManagedSettingsRBACGroupDefaultModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	lock := r.lock()
	defer lock.Unlock()
	dataBytes, err := r.set(ctx, data)
	if err != nil {
		if dataBytes == nil {
			resp.Diagnostics.AddError("failed to serialize http request", logging.ErrorDetail(err, nil))
			return
		}
		resp.Diagnostics.Append(apierror.Explain(err, dataBytes)...)
		return
	}

	resp.Diagnostics.Append(lock.Created(ctx, place, resp.Private)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BetaClaudeCodeManagedSettingsRBACGroupDefaultResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *BetaClaudeCodeManagedSettingsRBACGroupDefaultModel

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

func (r *BetaClaudeCodeManagedSettingsRBACGroupDefaultResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *BetaClaudeCodeManagedSettingsRBACGroupDefaultModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	var bytes []byte
	_, err := r.client.Beta.Organization.ClaudeCode.ManagedSettings.RBACGroupDefault.Get(
		ctx,
		anthropic.BetaOrganizationClaudeCodeManagedSettingRBACGroupDefaultGetParams{
			Betas: customfield.Strings(data.Betas),
		},
		option.WithResponseBodyInto(&bytes),
	)
	if err != nil {
		resp.Diagnostics.Append(apierror.Explain(err, nil)...)
		return
	}
	// The API answers 200 with no document when none is set. `settings` alone
	// cannot say so: it is also null for a document that can no longer be read,
	// which stays in place until it is replaced. `updated_at` is null only when
	// none is set.
	if gjson.GetBytes(bytes, "updated_at").Type == gjson.Null {
		resp.Diagnostics.AddWarning("Resource not found", "The default settings were cleared outside Terraform, so the resource will be removed from state.")
		resp.State.RemoveResource(ctx)
		return
	}
	err = apijson.Unmarshal(bytes, &data)
	if err != nil {
		resp.Diagnostics.Append(apierror.Explain(err, nil)...)
		return
	}
	apijson.ResolveUnknowns(ctx, &data)
	r.lock().Refreshed(place)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BetaClaudeCodeManagedSettingsRBACGroupDefaultResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data *BetaClaudeCodeManagedSettingsRBACGroupDefaultModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	lock := r.lock()
	defer lock.Unlock()
	if lock.Taken(ctx, place, req.Private) {
		return
	}

	_, err := r.client.Beta.Organization.ClaudeCode.ManagedSettings.RBACGroupDefault.Update(
		ctx,
		anthropic.BetaOrganizationClaudeCodeManagedSettingRBACGroupDefaultUpdateParams{
			Betas: customfield.Strings(data.Betas),
		},
		option.WithRequestBody("application/json", []byte(cleared)),
	)
	if err != nil {
		resp.Diagnostics.Append(apierror.Explain(err, []byte(cleared))...)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BetaClaudeCodeManagedSettingsRBACGroupDefaultResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if type_helpers.EqualIgnoringVolatile(resp.Plan.Raw, req.State.Raw, "betas") {
		return
	}
	type_helpers.ReplanVolatile(ctx, req, resp, "updated_at")
}

// The organization has one default document, and a create returns it when it is
// already there.
func (r *BetaClaudeCodeManagedSettingsRBACGroupDefaultResource) lock() *takeover.Place {
	return takeover.Lock(r.client, "claude_code_managed_settings_rbac_group_default")
}
