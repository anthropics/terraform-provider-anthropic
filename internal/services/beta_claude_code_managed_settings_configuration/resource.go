// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_code_managed_settings_configuration

import (
	"context"
	"errors"
	"net/http"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/terraform-provider-anthropic/internal/apierror"
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/anthropics/terraform-provider-anthropic/internal/logging"
	"github.com/anthropics/terraform-provider-anthropic/internal/providerdata"
	type_helpers "github.com/anthropics/terraform-provider-anthropic/internal/types"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/tidwall/sjson"
)

var _ resource.ResourceWithConfigure = (*BetaClaudeCodeManagedSettingsConfigurationResource)(nil)
var _ resource.ResourceWithModifyPlan = (*BetaClaudeCodeManagedSettingsConfigurationResource)(nil)

// orderAttempts is how often a write of the order is tried. Each attempt reads
// the order's version again, so only a change that lands between that read and
// the write costs one.
const orderAttempts = 3

const destroyWarning = "Destroying this resource removes it from the Terraform state but does not change it in the API. To go back to the organization settings, apply `mode = { organization = {} }` before you remove the resource."

func NewResource() resource.Resource {
	return &BetaClaudeCodeManagedSettingsConfigurationResource{}
}

type BetaClaudeCodeManagedSettingsConfigurationResource struct {
	client *anthropic.Client
}

func (r *BetaClaudeCodeManagedSettingsConfigurationResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_beta_claude_code_managed_settings_configuration"
}

func (r *BetaClaudeCodeManagedSettingsConfigurationResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	client := providerdata.As[anthropic.Client](req.ProviderData, &resp.Diagnostics)
	if client == nil {
		return
	}

	r.client = client
}

// setsOrder reports whether the configuration writes `rbac_group_order`. The
// plan cannot say: it holds the API's order when the configuration leaves the
// attribute out.
func setsOrder(ctx context.Context, config tfsdk.Config) (bool, error) {
	var written *BetaClaudeCodeManagedSettingsConfigurationModel
	if diags := config.Get(ctx, &written); diags.HasError() {
		return false, errors.New(diags.Errors()[0].Detail())
	}
	return written != nil && !written.RBACGroupOrder.IsNull(), nil
}

// orderChanged reports whether the API refused a new order because the one it
// replaces is no longer the one that was read.
func orderChanged(err error) bool {
	var apiErr *anthropic.Error
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusConflict
}

// write sends the mode, and the order when the configuration sets one, in one
// request, and reads the answer's computed values into data. A nil body with an
// error means the request could not be built.
func (r *BetaClaudeCodeManagedSettingsConfigurationResource) write(ctx context.Context, data *BetaClaudeCodeManagedSettingsConfigurationModel, withOrder bool) (body []byte, err error) {
	body, err = data.MarshalJSON()
	if err != nil {
		return nil, err
	}
	if withOrder {
		// Written here and not left to the encoder, so that an empty order is sent
		// too: it is the right one when no group has settings.
		body, err = sjson.SetBytes(body, "rbac_group_order", customfield.Strings(data.RBACGroupOrder))
	} else {
		body, err = sjson.DeleteBytes(body, "rbac_group_order")
	}
	if err != nil {
		return nil, err
	}
	betas := customfield.Strings(data.Betas)

	var bytes []byte
	for attempt := 1; ; attempt++ {
		if withOrder {
			// The API takes a new order only with the version of the order it
			// replaces, and state's version may be older than the last write.
			current, err := r.client.Beta.Organization.ClaudeCode.ManagedSettings.Configuration.Get(
				ctx,
				anthropic.BetaOrganizationClaudeCodeManagedSettingConfigurationGetParams{Betas: betas},
			)
			if err != nil {
				return body, err
			}
			if body, err = sjson.SetBytes(body, "rbac_group_order_version", current.RBACGroupOrderVersion); err != nil {
				return nil, err
			}
		}
		_, err = r.client.Beta.Organization.ClaudeCode.ManagedSettings.Configuration.Update(
			ctx,
			anthropic.BetaOrganizationClaudeCodeManagedSettingConfigurationUpdateParams{Betas: betas},
			option.WithRequestBody("application/json", body),
			option.WithResponseBodyInto(&bytes),
		)
		if err == nil {
			break
		}
		if !withOrder || !orderChanged(err) || attempt == orderAttempts {
			return body, err
		}
	}

	if err = apijson.UnmarshalComputed(bytes, data); err != nil {
		return body, err
	}
	apijson.ResolveUnknowns(ctx, data)
	return body, nil
}

func (r *BetaClaudeCodeManagedSettingsConfigurationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *BetaClaudeCodeManagedSettingsConfigurationModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	withOrder, err := setsOrder(ctx, req.Config)
	if err != nil {
		resp.Diagnostics.AddError("failed to read the configuration", err.Error())
		return
	}
	body, err := r.write(ctx, data, withOrder)
	if err != nil {
		if body == nil {
			resp.Diagnostics.AddError("failed to serialize http request", logging.ErrorDetail(err, nil))
			return
		}
		resp.Diagnostics.Append(apierror.Explain(err, body)...)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BetaClaudeCodeManagedSettingsConfigurationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *BetaClaudeCodeManagedSettingsConfigurationModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if type_helpers.EqualIgnoringVolatile(req.Plan.Raw, req.State.Raw, "betas") {
		resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
		return
	}

	withOrder, err := setsOrder(ctx, req.Config)
	if err != nil {
		resp.Diagnostics.AddError("failed to read the configuration", err.Error())
		return
	}
	body, err := r.write(ctx, data, withOrder)
	if err != nil {
		if body == nil {
			resp.Diagnostics.AddError("failed to serialize http request", logging.ErrorDetail(err, nil))
			return
		}
		resp.Diagnostics.Append(apierror.Explain(err, body)...)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BetaClaudeCodeManagedSettingsConfigurationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *BetaClaudeCodeManagedSettingsConfigurationModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	var bytes []byte
	_, err := r.client.Beta.Organization.ClaudeCode.ManagedSettings.Configuration.Get(
		ctx,
		anthropic.BetaOrganizationClaudeCodeManagedSettingConfigurationGetParams{
			Betas: customfield.Strings(data.Betas),
		},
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

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Delete sends nothing: an organization always has a mode and an order.
func (r *BetaClaudeCodeManagedSettingsConfigurationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
}

func (r *BetaClaudeCodeManagedSettingsConfigurationResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		resp.Diagnostics.AddWarning("Resource Destruction Considerations", destroyWarning)
	}
	if req.Plan.Raw.IsNull() || type_helpers.EqualIgnoringVolatile(resp.Plan.Raw, req.State.Raw, "betas") {
		return
	}

	// An order that the configuration leaves out is the API's, and a write of the
	// mode can come back with a different one: another resource's new settings
	// join its end in the same apply.
	volatile := []string{"mode_updated_at", "rbac_group_order_version"}
	withOrder, err := setsOrder(ctx, req.Config)
	if err != nil {
		resp.Diagnostics.AddError("failed to read the configuration", err.Error())
		return
	}
	if !withOrder {
		volatile = append(volatile, "rbac_group_order")
	}
	type_helpers.ReplanVolatile(ctx, req, resp, volatile...)
}
