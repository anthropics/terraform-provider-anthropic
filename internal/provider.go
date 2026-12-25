// Copyright 2026 Anthropic PBC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package internal

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/config"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/terraform-provider-anthropic/internal/apierror"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/anthropics/terraform-provider-anthropic/internal/httpclient"
	"github.com/anthropics/terraform-provider-anthropic/internal/logging"
	"github.com/anthropics/terraform-provider-anthropic/internal/orgguard"
	"github.com/anthropics/terraform-provider-anthropic/internal/platform"
	"github.com/anthropics/terraform-provider-anthropic/internal/ratelimit"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_agent"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_bedrock_agent"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_bedrock_memory"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_bedrock_memory_store"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_claude_code_managed_settings_configuration"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_claude_code_managed_settings_rbac_group"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_claude_code_managed_settings_rbac_group_default"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_claude_tag_bundle"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_claude_tag_bundle_target"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_claude_tag_slack_channel"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_claude_tag_slack_workspace"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_deployment"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_effective_spend_limit"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_environment"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_external_storage"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_memory"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_memory_store"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_organization_webhook"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_plugin_marketplace"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_rbac_group"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_rbac_group_member"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_rbac_role"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_rbac_role_permission"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_skill"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_spend_limit"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_telemetry_destination"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_tunnel"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_tunnel_certificate"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_vault"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_vault_credential"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_workspace"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/compliance_settings"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/effective_spend_limit"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/external_key"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/federation_issuer"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/federation_rule"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/federation_rule_workspace"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/model"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/organization"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/organization_user"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/rate_limit"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/rbac_group"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/rbac_group_member"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/rbac_role"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/rbac_role_permission"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/service_account"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/skill"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/telemetry_destination"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/workspace"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/workspace_member"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/workspace_rate_limit"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/workspace_service_account"
	"github.com/anthropics/terraform-provider-anthropic/internal/tunnelretry"
	"github.com/hashicorp/terraform-plugin-framework-validators/providervalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var _ provider.ProviderWithConfigValidators = (*AnthropicProvider)(nil)

// profileNamePattern is the shape of an auth profile name: it is used as a file
// name under the config directory, so nothing that could leave that directory.
var profileNamePattern = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)

type AnthropicProvider struct {
	version string
	// gatewayTransport replaces the network for gateway and STS requests. Only
	// tests set it, so nothing in a configuration or the environment can send
	// cloud credentials anywhere else.
	gatewayTransport http.RoundTripper
	// now replaces the clock that times waits on a rate limit. Only tests set it.
	now func() time.Time
}

type AnthropicProviderModel struct {
	OrganizationID      types.String                   `tfsdk:"organization_id" json:"organization_id,optional"`
	WorkspaceID         types.String                   `tfsdk:"workspace_id" json:"workspace_id,optional"`
	BaseURL             types.String                   `tfsdk:"base_url" json:"base_url,optional"`
	APIKey              types.String                   `tfsdk:"api_key" json:"api_key,optional,sensitive"`
	AuthToken           types.String                   `tfsdk:"auth_token" json:"auth_token,optional,sensitive"`
	Profile             types.String                   `tfsdk:"profile" json:"profile,optional"`
	Platform            types.String                   `tfsdk:"platform" json:"platform,optional"`
	AWSRegion           types.String                   `tfsdk:"aws_region" json:"aws_region,optional"`
	AWSProfile          types.String                   `tfsdk:"aws_profile" json:"aws_profile,optional"`
	AWSAccountID        types.String                   `tfsdk:"aws_account_id" json:"aws_account_id,optional"`
	GoogleCloudProject  types.String                   `tfsdk:"google_cloud_project" json:"google_cloud_project,optional"`
	GoogleCloudLocation types.String                   `tfsdk:"google_cloud_location" json:"google_cloud_location,optional"`
	Betas               customfield.List[types.String] `tfsdk:"betas" json:"betas,optional"`
}

func ProviderSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "The Anthropic provider manages resources in your Anthropic organization, such as workspaces and service accounts. It also manages Claude Managed Agents resources, such as agents, environments, and vaults.",
		Attributes: map[string]schema.Attribute{
			"organization_id": schema.StringAttribute{
				Description: "The UUID of the organization to manage, shown in the Claude Console settings and by `ant auth status`. Required when `platform` is `anthropic` and not allowed otherwise. The provider stops if the credentials belong to another organization. Set to `unchecked` to skip the check.",
				Optional:    true,
			},
			"workspace_id": schema.StringAttribute{
				Description: "The `wrkspc_...` ID of the workspace to manage. Required when `platform` is `aws` or `google_cloud`. An API key that isn't scoped to a workspace acts in this workspace. The provider stops if the credentials are for another workspace. Omit it for any other organization-level credential. When `platform` is `bedrock`, the Amazon Bedrock project ID instead: a `proj_...` ID, or `default` (used when unset). The provider doesn't check that the project exists.",
				Optional:    true,
			},
			"base_url": schema.StringAttribute{
				Description: "The API base URL. Can also be set with the `ANTHROPIC_BASE_URL` environment variable. Conflicts with `profile`. Applies only when `platform` is `anthropic`.",
				Optional:    true,
			},
			"api_key": schema.StringAttribute{
				Description: "An API key or Admin API key. Can also be set with the `ANTHROPIC_API_KEY` environment variable (`ANTHROPIC_AWS_API_KEY` when `platform` is `aws`). Not available when `platform` is `google_cloud` or `bedrock`. Conflicts with `auth_token` and `profile`.",
				Optional:    true,
				Sensitive:   true,
			},
			"auth_token": schema.StringAttribute{
				Description: "A bearer token, a Google access token when `platform` is `google_cloud`, or an API key when `platform` is `aws`. Can also be set with the `ANTHROPIC_AUTH_TOKEN` environment variable when `platform` is `anthropic`. Not available when `platform` is `bedrock`. Conflicts with `api_key` and `profile`.",
				Optional:    true,
				Sensitive:   true,
			},
			"profile": schema.StringAttribute{
				Description: "The name of an `ant` CLI or workload identity federation profile. The block uses this profile and ignores `ANTHROPIC_API_KEY` and `ANTHROPIC_AUTH_TOKEN`. Conflicts with `api_key`, `auth_token`, and `base_url`. Applies only when `platform` is `anthropic`.",
				Optional:    true,
				Validators: []validator.String{
					// The name becomes a file name under the config directory; the SDK
					// enforces the same shape, this reports it at validate time.
					stringvalidator.RegexMatches(profileNamePattern, "must be a bare profile name: letters, digits, '.', '_' and '-' only"),
					stringvalidator.NoneOf(".", ".."),
				},
			},
			"betas": schema.ListAttribute{
				Description: "Values to send in the `anthropic-beta` header for every resource and data source that has a `betas` attribute, in addition to that attribute's values.",
				Optional:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"platform": schema.StringAttribute{
				Description: "Where to manage resources: `anthropic` (the default), `aws` for Claude Platform on AWS, `google_cloud` for Claude Models on Google Cloud (Anthropic managed), or `bedrock` for Amazon Bedrock.",
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOf(platform.Names()...),
				},
			},
			"aws_region": schema.StringAttribute{
				Description: "The AWS region of the workspace, or of Amazon Bedrock. Required when `platform` is `aws` or `bedrock`.",
				Optional:    true,
			},
			"aws_profile": schema.StringAttribute{
				Description: "The AWS profile to sign requests with when `platform` is `aws` or `bedrock`. Defaults to the AWS default credential chain.",
				Optional:    true,
			},
			"aws_account_id": schema.StringAttribute{
				Description: "The ID of the AWS account to manage. Required when `platform` is `aws` or `bedrock`. The provider stops if the credentials belong to another account. Set to `unchecked` to skip the check. When `platform` is `aws`, an API key requires `unchecked`.",
				Optional:    true,
			},
			"google_cloud_project": schema.StringAttribute{
				Description: "The Google Cloud project ID. Required when `platform` is `google_cloud`.",
				Optional:    true,
			},
			"google_cloud_location": schema.StringAttribute{
				Description: "The Google Cloud location when `platform` is `google_cloud`. Defaults to `global`.",
				Optional:    true,
			},
		},
	}
}

func (p *AnthropicProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = ProviderSchema(ctx)
}

func (p *AnthropicProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	ctx, waits := ratelimit.Track(ctx)
	defer func() { resp.Diagnostics.Append(waits.Diagnostics()...) }()

	var data AnthropicProviderModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	product := httpclient.ProductToken(p.version, req.TerraformVersion)
	httpClient := &http.Client{Transport: platform.NoteAnswers(tunnelretry.Transport(ratelimit.Transport(httpclient.WithUserAgent(logging.Transport(http.DefaultTransport), product), p.now)))}
	opts := []option.RequestOption{option.WithHTTPClient(httpClient)}

	// The platform decides everything below, so it has to be known, and a
	// block that leaves the first-party API takes its own path.
	if data.Platform.IsUnknown() {
		resp.Diagnostics.AddAttributeError(path.Root("platform"), "platform must be known", "platform must be a literal or a value known at plan time.")
		return
	}
	if data.platformRules(&resp.Diagnostics, true); resp.Diagnostics.HasError() {
		return
	}
	if data.configuredPlatform() != platform.FirstParty {
		p.configurePlatform(ctx, data, product, resp)
		return
	}

	// Like organization_id below, the profile must be a known value: an unknown
	// one (fed from something computed) cannot say which identity the plan-time
	// reads would use, and quietly falling back to ambient credentials would
	// substitute a different one.
	if data.Profile.IsUnknown() {
		resp.Diagnostics.AddAttributeError(path.Root("profile"), "profile must be known", "profile must be a literal or a value known at plan time.")
		return
	}
	// A block that names a profile authenticates with that profile alone: the
	// key/token environment fallbacks below and the SDK's own environment
	// autoload are skipped, so no ambient credential can shadow the identity
	// the configuration asked for; and it talks to the endpoint the profile
	// resolves to (its recorded base_url, else ANTHROPIC_BASE_URL, which the
	// SDK's profile loader fills in for an omitted field, else the default) —
	// never to a base_url the configuration chose.
	useProfile := !data.Profile.IsNull()

	if data.refuseUnknownValues(&resp.Diagnostics); resp.Diagnostics.HasError() {
		return
	}

	if !data.BaseURL.IsNull() && !data.BaseURL.IsUnknown() {
		if useProfile {
			// Also a validate-time conflict; repeated here because this is the
			// line that would otherwise send the profile's credentials elsewhere.
			resp.Diagnostics.AddAttributeError(path.Root("base_url"), "base_url cannot be combined with profile", "A block that sets profile uses that profile's endpoint. Set it with `ant profile set base_url <url> --profile <name>` instead.")
			return
		}
		opts = append(opts, option.WithBaseURL(data.BaseURL.ValueString()))
		if platform.IsGatewayURL(data.BaseURL.ValueString()) {
			resp.Diagnostics.AddAttributeWarning(path.Root("base_url"), "base_url is a gateway", gatewayURLWarning)
		}
	} else if o, ok := os.LookupEnv("ANTHROPIC_BASE_URL"); ok && o != "" && !useProfile {
		opts = append(opts, option.WithBaseURL(o))
		if platform.IsGatewayURL(o) {
			resp.Diagnostics.AddWarning("ANTHROPIC_BASE_URL is a gateway", gatewayURLWarning)
		}
	}

	// A block sends one credential: the first of api_key, auth_token,
	// ANTHROPIC_API_KEY and ANTHROPIC_AUTH_TOKEN. Both go out as
	// `Authorization: Bearer`, so the one chosen here replaces any the SDK's
	// environment defaults set. X-Api-Key is removed because
	// ANTHROPIC_CUSTOM_HEADERS can set it, and the API authenticates by that
	// header whenever one is present. An empty value is skipped, except that an
	// api_key or auth_token written in the block, even empty, keeps its
	// environment variable out, so `api_key = var.key` or `auth_token = var.token`
	// with an empty default never picks up an exported credential of the same kind.
	// platformRules refuses a block where neither api_key nor auth_token is
	// empty, so at most one of the two has a value here.
	//
	// A block auth_token comes before an exported ANTHROPIC_API_KEY. The two can
	// belong to different identities, so the run warns that the key is ignored.
	blockKeySet := !data.APIKey.IsNull() && !data.APIKey.IsUnknown()
	blockTokenSet := !data.AuthToken.IsNull() && !data.AuthToken.IsUnknown()
	var envKey, envToken string
	if !useProfile {
		envKey, envToken = os.Getenv("ANTHROPIC_API_KEY"), os.Getenv("ANTHROPIC_AUTH_TOKEN")
	}
	if blockKeySet {
		envKey = ""
	}
	if blockTokenSet {
		envToken = ""
	}
	// The request cannot show which kind it was, so the organization check is told.
	credential := orgguard.Token
	withKey := func(v string) {
		opts = append(opts, option.WithAPIKey(v), option.WithHeaderDel("X-Api-Key"))
		credential = orgguard.KeyKind(v)
	}
	withToken := func(v string) { opts = append(opts, option.WithAuthToken(v), option.WithHeaderDel("X-Api-Key")) }
	// Where the credential came from, so that an error about a refused one says
	// which to fix. Profiles and the rest of the environment are named below.
	credentialSource := ""
	switch {
	case data.APIKey.ValueString() != "":
		withKey(data.APIKey.ValueString())
		credentialSource = "the provider block's api_key"
	case data.AuthToken.ValueString() != "":
		withToken(data.AuthToken.ValueString())
		credentialSource = "the provider block's auth_token"
		if envKey != "" {
			resp.Diagnostics.AddWarning("ANTHROPIC_API_KEY is ignored", "This provider block sets auth_token, so it ignores ANTHROPIC_API_KEY. Unset ANTHROPIC_API_KEY to remove this warning.")
		}
	case envKey != "":
		withKey(envKey)
		credentialSource = "the ANTHROPIC_API_KEY environment variable"
	case envToken != "":
		withToken(envToken)
		credentialSource = "the ANTHROPIC_AUTH_TOKEN environment variable"
	case blockKeySet:
		// An empty block value alone blanks the environment's. It sets nothing,
		// so a profile the SDK loads can still authenticate.
		opts = append(opts, option.WithHeaderDel("Authorization"), option.WithHeaderDel("X-Api-Key"))
		// An exported key or token comes before any profile, so blanking it
		// leaves the requests with no credential at all.
		if os.Getenv("ANTHROPIC_API_KEY") != "" || os.Getenv("ANTHROPIC_AUTH_TOKEN") != "" {
			credentialSource = "the provider block's api_key, which is empty"
		}
	case blockTokenSet:
		withToken("")
		credentialSource = "the provider block's auth_token, which is empty"
	}

	if useProfile {
		name := data.Profile.ValueString()
		dir := config.DefaultDir()
		if dir == "" {
			resp.Diagnostics.AddAttributeError(path.Root("profile"), "Cannot locate the Anthropic config directory", fmt.Sprintf("profile = %q: no home directory to find profiles under; set ANTHROPIC_CONFIG_DIR to the directory that holds configs/%s.json.", name, name))
			return
		}
		// Loaded here rather than deferred to the first request so a missing
		// or malformed profile is reported against the attribute that named it.
		cfg, err := config.LoadProfile(dir, name)
		if err != nil {
			detail := fmt.Sprintf("profile = %q: %s.", name, err)
			if errors.Is(err, fs.ErrNotExist) {
				detail = fmt.Sprintf("profile = %q: there is no such profile under %s. Run `ant profile list` to see your profiles, or run `ant auth login --profile %s` to create this one.", name, dir, name)
			}
			resp.Diagnostics.AddAttributeError(path.Root("profile"), "Cannot load auth profile", detail)
			return
		}
		opts = append(opts, option.WithoutEnvironmentDefaults(), option.WithConfig(cfg))
		credentialSource = fmt.Sprintf("the profile %q that the provider block names", name)
	}
	if credentialSource == "" {
		credentialSource = "the environment (the workload identity federation variables if they are set, otherwise the `ant` CLI's active profile)"
		if name := os.Getenv("ANTHROPIC_PROFILE"); name != "" {
			credentialSource = fmt.Sprintf("the profile %q that the ANTHROPIC_PROFILE environment variable names", name)
		}
	}

	client := anthropic.NewClient(
		opts...,
	)

	data.extendHeaders(&client)

	// Pin to one organization: resolve the configured id, ask the API which
	// organization the credentials belong to, refuse to continue on a
	// mismatch, and log where this run will act. The pin must be a known
	// value: an unknown one (fed from something computed) cannot guard the
	// plan-time reads that happen before it resolves.
	if data.OrganizationID.IsUnknown() {
		resp.Diagnostics.AddAttributeError(path.Root("organization_id"), "organization_id must be known", "organization_id must be a literal or a value known at plan time.")
		return
	}
	orgID, err := orgguard.Resolve(data.OrganizationID.ValueString())
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("organization_id"), "Missing or invalid organization_id", err.Error())
		return
	}
	// The optional workspace pin follows the same rules, and is checked
	// against the same response, or one more for a key that takes any workspace.
	if data.WorkspaceID.IsUnknown() {
		resp.Diagnostics.AddAttributeError(path.Root("workspace_id"), "workspace_id must be known", "workspace_id must be a literal or a value known at plan time.")
		return
	}
	workspaceID := ""
	if !data.WorkspaceID.IsNull() {
		workspaceID, err = orgguard.ResolveWorkspace(data.WorkspaceID.ValueString())
		if err != nil {
			resp.Diagnostics.AddAttributeError(path.Root("workspace_id"), "Invalid workspace_id", err.Error())
			return
		}
	}
	// "unchecked" makes no identity request, so nothing could check a workspace.
	if orgID == orgguard.Unchecked && workspaceID != "" {
		resp.Diagnostics.AddAttributeError(path.Root("workspace_id"), "workspace_id needs the organization check", fmt.Sprintf("workspace_id cannot be set together with organization_id = %q. Remove workspace_id, or set organization_id to the organization's UUID.", orgguard.Unchecked))
		return
	}
	identity, err := orgguard.Verify(ctx, &client, orgID, credential)
	if err != nil {
		if credentialRefused(err) {
			// Not reported on organization_id: that value may well be right.
			resp.Diagnostics.AddError("Authentication failed", fmt.Sprintf("The Anthropic API refused the credential from %s:\n%s\n\nCheck that the credential is complete and still active, or use another one.", credentialSource, apierror.Explain(err, nil)[0].Detail()))
			return
		}
		// The probe error can be an API error carrying a raw response body;
		// render it through the same redaction as every other diagnostic.
		resp.Diagnostics.AddAttributeError(path.Root("organization_id"), "Organization check failed", logging.ErrorDetail(err, nil))
		return
	}
	if identity.ID == orgguard.Unchecked {
		resp.Diagnostics.AddAttributeWarning(path.Root("organization_id"), "Organization check disabled", fmt.Sprintf("organization_id = %q turns off the organization check, so this run reads and changes whatever the credentials can reach. Set organization_id to the organization's UUID to turn the check on.", orgguard.Unchecked))
	} else if identity.OrganizationScoped && workspaceID == "" {
		// For a reader who turns the log on after a resource that the credential
		// cannot manage has failed.
		reach := "Most workspace-level resources need a credential for their workspace."
		switch {
		case identity.AdminAPIKey:
			reach = "It can't manage workspace-level resources. " + platform.NeedAnOrgAdminProfile
		case identity.NoWorkspaceKey:
			reach = "The role of its user or service account limits what it can change. To manage workspace-level resources, set workspace_id. " + platform.NeedAnOrgAdminProfile
		}
		tflog.Debug(ctx, fmt.Sprintf("This run reads and changes organization %s with an organization-level credential, %s. %s", identity.ID, identity.Credential(), reach))
	} else if workspaceID == "" {
		tflog.Debug(ctx, fmt.Sprintf("This run reads and changes resources in organization %s.", identity.ID))
	} else {
		also := ""
		if identity.NoWorkspaceKey {
			also = ", and organization-level resources"
			// Only this key needs its requests to name the workspace. Any other
			// credential goes on sending what it sends without workspace_id.
			httpClient.Transport = platform.SendWorkspace(httpClient.Transport, workspaceID)
			if identity, err = orgguard.SelectWorkspace(ctx, &client, identity, workspaceID); err != nil {
				resp.Diagnostics.AddAttributeError(path.Root("workspace_id"), "Workspace check failed", logging.ErrorDetail(err, nil))
				return
			}
		} else if err := orgguard.CheckWorkspace(identity, workspaceID); err != nil {
			resp.Diagnostics.AddAttributeError(path.Root("workspace_id"), "Workspace check failed", err.Error())
			return
		}
		tflog.Debug(ctx, fmt.Sprintf("This run reads and changes resources in workspace %s of organization %s%s.", identity.WorkspaceID, identity.ID, also))
	}

	// The workspace is empty when the check above named none.
	providerData := &platform.ProviderData{Client: &client, Platform: platform.FirstParty, WorkspaceID: identity.WorkspaceID, Credential: credentialPhrase(identity, credential), OrganizationScoped: identity.OrganizationScoped, AdminAPIKey: identity.AdminAPIKey, NoWorkspaceKey: identity.NoWorkspaceKey, WorkspaceFromBlock: identity.NoWorkspaceKey && workspaceID != ""}
	if identity.ID != orgguard.Unchecked {
		providerData.OrganizationID = identity.ID
	}
	resp.DataSourceData = providerData
	resp.ResourceData = providerData
}

// credentialRefused reports whether the API answered that it does not accept the
// credential, which says nothing about the organization it belongs to.
func credentialRefused(err error) bool {
	var apiErr *anthropic.Error
	return errors.As(err, &apiErr) && (apiErr.StatusCode == http.StatusUnauthorized || apiErr.StatusCode == http.StatusForbidden)
}

func (m AnthropicProviderModel) refuseUnknownValues(diags *diag.Diagnostics) {
	if m.BaseURL.IsUnknown() {
		diags.AddAttributeError(path.Root("base_url"), "base_url must be known", "base_url has no value at plan time. Set it from a known value, such as a variable, or use the ANTHROPIC_BASE_URL environment variable instead.")
	}
	if m.APIKey.IsUnknown() {
		diags.AddAttributeError(path.Root("api_key"), "api_key must be known", "api_key has no value at plan time. Set it from a known value, such as a variable, or use the ANTHROPIC_API_KEY environment variable instead.")
	}
	if m.AuthToken.IsUnknown() {
		diags.AddAttributeError(path.Root("auth_token"), "auth_token must be known", "auth_token has no value at plan time. Set it from a known value, such as a variable, or use the ANTHROPIC_AUTH_TOKEN environment variable instead.")
	}
}

// credentialPhrase names the kind of credential a run uses, for its error
// messages. It is empty when nothing asked the API what the credential is.
func credentialPhrase(identity orgguard.Identity, credential orgguard.CredentialKind) string {
	switch {
	case identity.ID == orgguard.Unchecked:
		return ""
	case identity.OrganizationScoped:
		return identity.Credential()
	}
	phrase := "a login or token"
	if credential != orgguard.Token {
		phrase = "an API key"
	}
	if identity.WorkspaceID != "" {
		phrase += " that acts in workspace " + identity.WorkspaceID
	}
	return phrase
}

func (p *AnthropicProvider) ConfigValidators(_ context.Context) []provider.ConfigValidator {
	return []provider.ConfigValidator{
		platformValidator{},
		// A profile is a complete credential source: a literal key or token
		// next to it would leave it ambiguous which identity the block uses...
		providervalidator.Conflicting(path.MatchRoot("profile"), path.MatchRoot("api_key")),
		providervalidator.Conflicting(path.MatchRoot("profile"), path.MatchRoot("auth_token")),
		// ...and it talks to the endpoint its profile resolves to, so the
		// configuration cannot point that profile's credentials at another host.
		providervalidator.Conflicting(path.MatchRoot("profile"), path.MatchRoot("base_url")),
	}
}

func (p *AnthropicProvider) Resources(ctx context.Context) []func() resource.Resource {
	resources := []func() resource.Resource{
		skill.NewResource,
		external_key.NewResource,
		federation_issuer.NewResource,
		federation_rule.NewResource,
		federation_rule_workspace.NewResource,
		service_account.NewResource,
		workspace.NewResource,
		workspace_member.NewResource,
		workspace_service_account.NewResource,
		compliance_settings.NewResource,
		rbac_group.NewResource,
		rbac_group_member.NewResource,
		telemetry_destination.NewResource,
		beta_agent.NewResource,
		beta_environment.NewResource,
		beta_deployment.NewResource,
		beta_vault.NewResource,
		beta_vault_credential.NewResource,
		beta_memory_store.NewResource,
		beta_memory.NewResource,
		beta_skill.NewResource,
		beta_tunnel.NewResource,
		beta_tunnel_certificate.NewResource,
		beta_external_storage.NewResource,
		beta_workspace.NewResource,
		beta_spend_limit.NewResource,
		beta_rbac_group.NewResource,
		beta_rbac_group_member.NewResource,
		beta_telemetry_destination.NewResource,
		beta_organization_webhook.NewResource,
		beta_claude_tag_slack_channel.NewResource,
		beta_claude_tag_slack_workspace.NewResource,
		beta_claude_tag_bundle_target.NewResource,
		beta_claude_code_managed_settings_configuration.NewResource,
		beta_claude_code_managed_settings_rbac_group.NewResource,
		beta_claude_code_managed_settings_rbac_group_default.NewResource,
		beta_bedrock_agent.NewResource,
		beta_bedrock_memory_store.NewResource,
		beta_bedrock_memory.NewResource,
	}
	for i, newResource := range resources {
		resources[i] = platform.GuardResource(newResource)
	}
	return resources
}

func (p *AnthropicProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	dataSources := []func() datasource.DataSource{
		model.NewModelsDataSource,
		skill.NewSkillDataSource,
		skill.NewSkillsDataSource,
		organization.NewOrganizationDataSource,
		federation_issuer.NewFederationIssuerDataSource,
		federation_issuer.NewFederationIssuersDataSource,
		federation_rule.NewFederationRuleDataSource,
		federation_rule.NewFederationRulesDataSource,
		service_account.NewServiceAccountDataSource,
		service_account.NewServiceAccountsDataSource,
		organization_user.NewOrganizationUserDataSource,
		organization_user.NewOrganizationUsersDataSource,
		workspace.NewWorkspaceDataSource,
		workspace.NewWorkspacesDataSource,
		workspace_rate_limit.NewWorkspaceRateLimitsDataSource,
		rate_limit.NewRateLimitsDataSource,
		compliance_settings.NewComplianceSettingsDataSource,
		effective_spend_limit.NewEffectiveSpendLimitsDataSource,
		rbac_group.NewRBACGroupDataSource,
		rbac_group.NewRBACGroupsDataSource,
		rbac_role.NewRBACRoleDataSource,
		rbac_role.NewRBACRolesDataSource,
		rbac_role_permission.NewRBACRolePermissionsDataSource,
		telemetry_destination.NewTelemetryDestinationDataSource,
		telemetry_destination.NewTelemetryDestinationsDataSource,
		beta_agent.NewBetaAgentDataSource,
		beta_agent.NewBetaAgentsDataSource,
		beta_environment.NewBetaEnvironmentDataSource,
		beta_environment.NewBetaEnvironmentsDataSource,
		beta_deployment.NewBetaDeploymentDataSource,
		beta_deployment.NewBetaDeploymentsDataSource,
		beta_vault.NewBetaVaultDataSource,
		beta_vault.NewBetaVaultsDataSource,
		beta_vault_credential.NewBetaVaultCredentialDataSource,
		beta_vault_credential.NewBetaVaultCredentialsDataSource,
		beta_memory_store.NewBetaMemoryStoreDataSource,
		beta_memory_store.NewBetaMemoryStoresDataSource,
		beta_memory.NewBetaMemoryDataSource,
		beta_memory.NewBetaMemoriesDataSource,
		beta_skill.NewBetaSkillDataSource,
		beta_skill.NewBetaSkillsDataSource,
		beta_tunnel.NewBetaTunnelDataSource,
		beta_tunnel.NewBetaTunnelsDataSource,
		beta_tunnel_certificate.NewBetaTunnelCertificateDataSource,
		beta_tunnel_certificate.NewBetaTunnelCertificatesDataSource,
		beta_external_storage.NewBetaExternalStorageDataSource,
		beta_external_storage.NewBetaExternalStoragesDataSource,
		beta_workspace.NewBetaWorkspaceDataSource,
		beta_workspace.NewBetaWorkspacesDataSource,
		beta_effective_spend_limit.NewBetaEffectiveSpendLimitsDataSource,
		beta_rbac_group.NewBetaRBACGroupDataSource,
		beta_rbac_group.NewBetaRBACGroupsDataSource,
		beta_rbac_role.NewBetaRBACRoleDataSource,
		beta_rbac_role.NewBetaRBACRolesDataSource,
		beta_rbac_role_permission.NewBetaRBACRolePermissionsDataSource,
		beta_plugin_marketplace.NewBetaPluginMarketplaceDataSource,
		beta_plugin_marketplace.NewBetaPluginMarketplacesDataSource,
		beta_telemetry_destination.NewBetaTelemetryDestinationDataSource,
		beta_telemetry_destination.NewBetaTelemetryDestinationsDataSource,
		beta_organization_webhook.NewBetaOrganizationWebhookDataSource,
		beta_organization_webhook.NewBetaOrganizationWebhooksDataSource,
		beta_claude_tag_slack_channel.NewBetaClaudeTagSlackChannelDataSource,
		beta_claude_tag_slack_channel.NewBetaClaudeTagSlackChannelsDataSource,
		beta_claude_tag_slack_workspace.NewBetaClaudeTagSlackWorkspaceDataSource,
		beta_claude_tag_slack_workspace.NewBetaClaudeTagSlackWorkspacesDataSource,
		beta_claude_tag_bundle.NewBetaClaudeTagBundleDataSource,
		beta_claude_tag_bundle.NewBetaClaudeTagBundlesDataSource,
		beta_claude_tag_bundle_target.NewBetaClaudeTagBundleTargetDataSource,
		beta_claude_tag_bundle_target.NewBetaClaudeTagBundleTargetsDataSource,
		beta_claude_code_managed_settings_configuration.NewBetaClaudeCodeManagedSettingsConfigurationDataSource,
		beta_claude_code_managed_settings_rbac_group.NewBetaClaudeCodeManagedSettingsRBACGroupDataSource,
		beta_claude_code_managed_settings_rbac_group.NewBetaClaudeCodeManagedSettingsRBACGroupsDataSource,
		beta_claude_code_managed_settings_rbac_group_default.NewBetaClaudeCodeManagedSettingsRBACGroupDefaultDataSource,
		beta_bedrock_agent.NewBetaBedrockAgentDataSource,
		beta_bedrock_agent.NewBetaBedrockAgentsDataSource,
		beta_bedrock_memory_store.NewBetaBedrockMemoryStoreDataSource,
		beta_bedrock_memory_store.NewBetaBedrockMemoryStoresDataSource,
		beta_bedrock_memory.NewBetaBedrockMemoryDataSource,
		beta_bedrock_memory.NewBetaBedrockMemoriesDataSource,
	}
	for i, newDataSource := range dataSources {
		dataSources[i] = platform.GuardDataSource(newDataSource)
	}
	return dataSources
}

func (data AnthropicProviderModel) extendHeaders(client *anthropic.Client) {
	if values := customfield.Strings(data.Betas); len(values) > 0 {
		added := []option.RequestOption{option.WithHeaderAdd("anthropic-beta", strings.Join(values, ","))}
		for _, options := range []*[]option.RequestOption{
			&client.Beta.Agents.Options,
			&client.Beta.Agents.Versions.Options,
			&client.Beta.Environments.Options,
			&client.Beta.Environments.Work.Options,
			&client.Beta.Deployments.Options,
			&client.Beta.Vaults.Options,
			&client.Beta.Vaults.Credentials.Options,
			&client.Beta.MemoryStores.Options,
			&client.Beta.MemoryStores.Memories.Options,
			&client.Beta.MemoryStores.MemoryVersions.Options,
			&client.Beta.Skills.Options,
			&client.Beta.Skills.Versions.Options,
			&client.Beta.Tunnels.Options,
			&client.Beta.Tunnels.Certificates.Options,
			&client.Beta.Organization.ExternalStorage.Options,
			&client.Beta.Organization.Workspaces.Options,
			&client.Beta.Organization.Workspaces.ServiceAccounts.Options,
			&client.Beta.Organization.SpendLimits.Options,
			&client.Beta.Organization.PluginMarketplaces.Options,
			&client.Beta.Organization.TelemetryDestinations.Options,
			&client.Beta.Organization.TelemetryDestinations.Workspaces.Options,
			&client.Beta.Organization.Webhooks.Options,
			&client.Beta.Organization.ClaudeTag.SlackChannels.Options,
			&client.Beta.Organization.ClaudeTag.SlackWorkspaces.Options,
			&client.Beta.Organization.ClaudeTag.Bundles.Options,
			&client.Beta.Organization.ClaudeTag.Bundles.Plugins.Options,
			&client.Beta.Organization.ClaudeTag.Bundles.Repositories.Options,
			&client.Beta.Organization.ClaudeTag.Bundles.Credentials.Options,
			&client.Beta.Organization.ClaudeTag.Bundles.Domains.Options,
			&client.Beta.Organization.ClaudeTag.Bundles.Targets.Options,
			&client.Beta.Organization.ClaudeCode.ManagedSettings.Configuration.Options,
			&client.Beta.Organization.ClaudeCode.ManagedSettings.RBACGroups.Options,
			&client.Beta.Organization.ClaudeCode.ManagedSettings.RBACGroupDefault.Options,
			&client.Beta.Bedrock.Agents.Options,
			&client.Beta.Bedrock.Agents.Versions.Options,
			&client.Beta.Bedrock.MemoryStores.Options,
			&client.Beta.Bedrock.MemoryStores.Memories.Options,
			&client.Beta.Bedrock.MemoryStores.MemoryVersions.Options,
		} {
			*options = slices.Concat(*options, added)
		}
	}
}
