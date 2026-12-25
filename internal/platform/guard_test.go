// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package platform_test

import (
	"context"
	"encoding/base64"
	"net/http"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dsschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/anthropics/terraform-provider-anthropic/internal"
	"github.com/anthropics/terraform-provider-anthropic/internal/platform"
)

// servedType is on both gateways' lists; unservedType is on neither.
const (
	servedType       = "anthropic_beta_agent"
	unservedType     = "anthropic_service_account"
	organizationType = "anthropic_compliance_settings"
	bedrockType      = "anthropic_beta_bedrock_agent"
)

var objType = tftypes.Object{AttributeTypes: map[string]tftypes.Type{"id": tftypes.String}}

// calls counts how often the wrapped resource ran, so a test can see that a
// refusal came first.
type calls struct{ create, read, update, del, plan, imported, dataRead int }

type toyModel struct {
	ID types.String `tfsdk:"id"`
}

type toyResource struct {
	suffix string
	calls  *calls
	// gone makes the API answer that the object does not exist.
	gone bool
	// send, when set, makes the requests of one operation.
	send func(context.Context)
}

func (r *toyResource) request(ctx context.Context) {
	if r.send != nil {
		r.send(ctx)
	}
}

// answered makes one request, which the API answers.
func answered(ctx context.Context) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.example.com/v1/toys/x", nil)
	if err != nil {
		panic(err)
	}
	_, _ = platform.NoteAnswers(roundTrip(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: http.NoBody}, nil
	})).RoundTrip(req)
}

// nothing makes no request.
func nothing(context.Context) {}

func (r *toyResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + r.suffix
}

func (r *toyResource) Schema(context.Context, resource.SchemaRequest, *resource.SchemaResponse) {}

func (r *toyResource) Create(ctx context.Context, _ resource.CreateRequest, resp *resource.CreateResponse) {
	r.calls.create++
	r.request(ctx)
	resp.Diagnostics.Append(resp.State.Set(ctx, &toyModel{ID: types.StringValue("x")})...)
}

func (r *toyResource) Read(ctx context.Context, _ resource.ReadRequest, _ *resource.ReadResponse) {
	r.calls.read++
	r.request(ctx)
}

func (r *toyResource) Update(ctx context.Context, _ resource.UpdateRequest, resp *resource.UpdateResponse) {
	r.calls.update++
	r.request(ctx)
	if r.gone {
		resp.Diagnostics.AddError("not found", "")
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &toyModel{ID: types.StringValue("x")})...)
}

func (r *toyResource) Delete(ctx context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
	r.calls.del++
	r.request(ctx)
}

func (r *toyResource) ModifyPlan(context.Context, resource.ModifyPlanRequest, *resource.ModifyPlanResponse) {
	r.calls.plan++
}

func (r *toyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	r.calls.imported++
	r.request(ctx)
	resp.Diagnostics.Append(resp.State.Set(ctx, &toyModel{ID: types.StringValue(req.ID)})...)
}

type toyDataSource struct {
	suffix string
	calls  *calls
	send   func(context.Context)
}

func (d *toyDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + d.suffix
}

func (d *toyDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = dsschema.Schema{Attributes: map[string]dsschema.Attribute{"id": dsschema.StringAttribute{Computed: true}}}
}

func (d *toyDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	d.calls.dataRead++
	if d.send != nil {
		d.send(ctx)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &toyModel{ID: types.StringValue("x")})...)
}

// withSchema gives a toy resource its one attribute.
type withSchema struct{ *toyResource }

func (r withSchema) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{Attributes: map[string]schema.Attribute{"id": schema.StringAttribute{Computed: true}}}
}

func (r withSchema) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	r.toyResource.ModifyPlan(ctx, req, resp)
}

func (r withSchema) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	r.toyResource.ImportState(ctx, req, resp)
}

// toyProvider serves the guarded toys and configures them for one platform.
type toyProvider struct {
	platform  platform.Platform
	account   string
	location  string
	org       string
	workspace string
	admin     bool
	fromBlock bool
	gone      bool
	send      func(context.Context)
	calls     *calls
}

func (p *toyProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "anthropic"
}

func (p *toyProvider) Schema(context.Context, provider.SchemaRequest, *provider.SchemaResponse) {}

func (p *toyProvider) Configure(_ context.Context, _ provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	data := &platform.ProviderData{Platform: p.platform, AWSAccountID: p.account, Location: p.location, OrganizationID: p.org, WorkspaceID: p.workspace, OrganizationScoped: p.admin, WorkspaceFromBlock: p.fromBlock}
	resp.ResourceData = data
	resp.DataSourceData = data
}

func (p *toyProvider) Resources(context.Context) []func() resource.Resource {
	var out []func() resource.Resource
	for _, suffix := range []string{strings.TrimPrefix(servedType, "anthropic"), strings.TrimPrefix(unservedType, "anthropic"), strings.TrimPrefix(organizationType, "anthropic"), strings.TrimPrefix(bedrockType, "anthropic"), "_beta_telemetry_destination", "_beta_tunnel", "_beta_tunnel_certificate", "_rbac_group"} {
		out = append(out, platform.GuardResource(func() resource.Resource {
			return withSchema{&toyResource{suffix: suffix, calls: p.calls, gone: p.gone, send: p.send}}
		}))
	}
	return out
}

func (p *toyProvider) DataSources(context.Context) []func() datasource.DataSource {
	var out []func() datasource.DataSource
	for _, suffix := range []string{"_beta_agents", "_beta_bedrock_agents", "_organization", "_rate_limits", "_workspace", "_workspaces"} {
		out = append(out, platform.GuardDataSource(func() datasource.DataSource {
			return &toyDataSource{suffix: suffix, calls: p.calls, send: p.send}
		}))
	}
	return out
}

// server is one configured provider process.
type server struct {
	t     *testing.T
	srv   tfprotov6.ProviderServer
	calls *calls
}

func newServer(t *testing.T, p platform.Platform) *server {
	t.Helper()
	return newServerAt(t, p, "", "")
}

func newServerAt(t *testing.T, p platform.Platform, location, workspace string) *server {
	t.Helper()
	return newServerFor(t, &toyProvider{platform: p, location: location, workspace: workspace})
}

func newServerFor(t *testing.T, p *toyProvider) *server {
	t.Helper()
	ctx := context.Background()
	c := &calls{}
	p.calls = c
	if p.send == nil {
		p.send = answered
	}
	srv := providerserver.NewProtocol6(p)()
	empty := tftypes.Object{AttributeTypes: map[string]tftypes.Type{}}
	config, err := tfprotov6.NewDynamicValue(empty, tftypes.NewValue(empty, map[string]tftypes.Value{}))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := srv.ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{Config: &config})
	if err != nil {
		t.Fatal(err)
	}
	failOn(t, resp.Diagnostics)
	return &server{t: t, srv: srv, calls: c}
}

func failOn(t *testing.T, diags []*tfprotov6.Diagnostic) {
	t.Helper()
	for _, d := range diags {
		if d.Severity == tfprotov6.DiagnosticSeverityError {
			t.Fatalf("%s: %s", d.Summary, d.Detail)
		}
	}
}

func refused(t *testing.T, diags []*tfprotov6.Diagnostic, summary string) {
	t.Helper()
	for _, d := range diags {
		if d.Severity == tfprotov6.DiagnosticSeverityError && d.Summary == summary {
			return
		}
	}
	t.Fatalf("want the error %q, got %+v", summary, diags)
}

func dynamic(t *testing.T, id any) *tfprotov6.DynamicValue {
	t.Helper()
	var val tftypes.Value
	if id == nil {
		val = tftypes.NewValue(objType, nil)
	} else {
		val = tftypes.NewValue(objType, map[string]tftypes.Value{"id": tftypes.NewValue(tftypes.String, id)})
	}
	dv, err := tfprotov6.NewDynamicValue(objType, val)
	if err != nil {
		t.Fatal(err)
	}
	return &dv
}

func (s *server) create(typeName string) *tfprotov6.ApplyResourceChangeResponse {
	s.t.Helper()
	return s.createOver(typeName, nil)
}

// createOver is a create whose plan carries private state.
func (s *server) createOver(typeName string, private []byte) *tfprotov6.ApplyResourceChangeResponse {
	s.t.Helper()
	resp, err := s.srv.ApplyResourceChange(context.Background(), &tfprotov6.ApplyResourceChangeRequest{
		TypeName:       typeName,
		PriorState:     dynamic(s.t, nil),
		PlannedState:   dynamic(s.t, tftypes.UnknownValue),
		Config:         dynamic(s.t, nil),
		PlannedPrivate: private,
	})
	if err != nil {
		s.t.Fatal(err)
	}
	return resp
}

func (s *server) read(private []byte) *tfprotov6.ReadResourceResponse {
	s.t.Helper()
	return s.readType(servedType, private)
}

func (s *server) readType(typeName string, private []byte) *tfprotov6.ReadResourceResponse {
	s.t.Helper()
	resp, err := s.srv.ReadResource(context.Background(), &tfprotov6.ReadResourceRequest{
		TypeName:     typeName,
		CurrentState: dynamic(s.t, "x"),
		Private:      private,
	})
	if err != nil {
		s.t.Fatal(err)
	}
	return resp
}

func (s *server) update(private []byte) *tfprotov6.ApplyResourceChangeResponse {
	s.t.Helper()
	return s.apply(servedType, "y", private)
}

// apply takes an object of typeName from "x" to planned, or destroys it when planned is nil.
func (s *server) apply(typeName string, planned any, private []byte) *tfprotov6.ApplyResourceChangeResponse {
	s.t.Helper()
	resp, err := s.srv.ApplyResourceChange(context.Background(), &tfprotov6.ApplyResourceChangeRequest{
		TypeName:       typeName,
		PriorState:     dynamic(s.t, "x"),
		PlannedState:   dynamic(s.t, planned),
		Config:         dynamic(s.t, nil),
		PlannedPrivate: private,
	})
	if err != nil {
		s.t.Fatal(err)
	}
	return resp
}

func (s *server) destroy(private []byte) *tfprotov6.ApplyResourceChangeResponse {
	s.t.Helper()
	resp, err := s.srv.ApplyResourceChange(context.Background(), &tfprotov6.ApplyResourceChangeRequest{
		TypeName:       servedType,
		PriorState:     dynamic(s.t, "x"),
		PlannedState:   dynamic(s.t, nil),
		Config:         dynamic(s.t, nil),
		PlannedPrivate: private,
	})
	if err != nil {
		s.t.Fatal(err)
	}
	return resp
}

func (s *server) plan(typeName string, prior any, private []byte) *tfprotov6.PlanResourceChangeResponse {
	s.t.Helper()
	resp, err := s.srv.PlanResourceChange(context.Background(), &tfprotov6.PlanResourceChangeRequest{
		TypeName:         typeName,
		PriorState:       dynamic(s.t, prior),
		ProposedNewState: dynamic(s.t, tftypes.UnknownValue),
		Config:           dynamic(s.t, nil),
		PriorPrivate:     private,
	})
	if err != nil {
		s.t.Fatal(err)
	}
	return resp
}

func (s *server) importResource(typeName string) *tfprotov6.ImportResourceStateResponse {
	s.t.Helper()
	resp, err := s.srv.ImportResourceState(context.Background(), &tfprotov6.ImportResourceStateRequest{TypeName: typeName, ID: "x"})
	if err != nil {
		s.t.Fatal(err)
	}
	return resp
}

func TestAStampFollowsTheResourceThroughItsLife(t *testing.T) {
	s := newServer(t, platform.AWS)
	created := s.create(servedType)
	failOn(t, created.Diagnostics)
	if !strings.Contains(string(created.Private), `"platform"`) {
		t.Fatalf("Create left no stamp: %q", created.Private)
	}
	read := s.read(created.Private)
	failOn(t, read.Diagnostics)
	updated := s.update(read.Private)
	failOn(t, updated.Diagnostics)
	reread := s.read(updated.Private)
	failOn(t, reread.Diagnostics)
	failOn(t, s.destroy(reread.Private).Diagnostics)
	if c := *s.calls; c.create != 1 || c.read != 2 || c.update != 1 || c.del != 1 {
		t.Errorf("calls = %+v", c)
	}
}

// A first-party run that knows no organization or workspace has nothing to record.
func TestFirstPartyWritesNoStampWithoutAWorkspace(t *testing.T) {
	s := newServer(t, platform.FirstParty)
	created := s.create(servedType)
	failOn(t, created.Diagnostics)
	if strings.Contains(string(created.Private), `"platform"`) {
		t.Fatalf("Create stamped first-party state: %q", created.Private)
	}
	failOn(t, s.read(nil).Diagnostics)
}

func TestAnotherPlatformsStateIsRefusedBeforeTheResourceRuns(t *testing.T) {
	stamped := newServer(t, platform.AWS).create(servedType).Private
	bedrockStamped := newServer(t, platform.Bedrock).create(bedrockType).Private
	const summary = "Resource belongs to another endpoint"
	for name, tc := range map[string]struct {
		platform platform.Platform
		private  []byte
	}{
		"aws state on first party":     {platform.FirstParty, stamped},
		"aws state on google":          {platform.GoogleCloud, stamped},
		"aws state on bedrock":         {platform.Bedrock, stamped},
		"first-party state on aws":     {platform.AWS, nil},
		"first-party state on bedrock": {platform.Bedrock, nil},
		"bedrock state on first party": {platform.FirstParty, bedrockStamped},
		"bedrock state on aws":         {platform.AWS, bedrockStamped},
	} {
		t.Run(name, func(t *testing.T) {
			s := newServer(t, tc.platform)
			refused(t, s.read(tc.private).Diagnostics, summary)
			refused(t, s.plan(servedType, "x", tc.private).Diagnostics, summary)
			refused(t, s.update(tc.private).Diagnostics, summary)
			refused(t, s.destroy(tc.private).Diagnostics, summary)
			if *s.calls != (calls{}) {
				t.Errorf("the resource ran: %+v", *s.calls)
			}
		})
	}
}

// A block pointed elsewhere would read every resource as missing and recreate it.
func TestAnotherLocationsOrWorkspacesStateIsRefused(t *testing.T) {
	const location, workspace = "us-east-1", "wrkspc_01a"
	stamped := newServerAt(t, platform.AWS, location, workspace).create(servedType).Private
	for name, tc := range map[string]struct {
		location, workspace, summary string
	}{
		"another location":  {"us-west-2", workspace, "Resource belongs to another location"},
		"another workspace": {location, "wrkspc_01b", "Resource belongs to another workspace"},
	} {
		t.Run(name, func(t *testing.T) {
			s := newServerAt(t, platform.AWS, tc.location, tc.workspace)
			refused(t, s.read(stamped).Diagnostics, tc.summary)
			refused(t, s.plan(servedType, "x", stamped).Diagnostics, tc.summary)
			refused(t, s.update(stamped).Diagnostics, tc.summary)
			refused(t, s.destroy(stamped).Diagnostics, tc.summary)
			if *s.calls != (calls{}) {
				t.Errorf("the resource ran: %+v", *s.calls)
			}
		})
	}
	s := newServerAt(t, platform.AWS, location, workspace)
	failOn(t, s.read(stamped).Diagnostics)
	failOn(t, s.update(stamped).Diagnostics)
}

// On Amazon Bedrock a request that names no project acts in the default one.
func TestABedrockBlockWithNoProjectActsInTheDefaultOne(t *testing.T) {
	for name, tc := range map[string]struct {
		from, to string
		moved    bool
	}{
		"no project to default": {from: "", to: "default"},
		"default to no project": {from: "default", to: ""},
		"no project to another": {from: "", to: "proj_example", moved: true},
		// A record from before blanks around a project were dropped.
		"a trailing blank":       {from: "proj_example ", to: "proj_example"},
		"a leading blank":        {from: " proj_example", to: "proj_example"},
		"a leading tab":          {from: "\tproj_example", to: "proj_example"},
		"a no-break space":       {from: "proj_example\u00a0", to: "proj_example"},
		"only blanks":            {from: "   ", to: ""},
		"only blanks to default": {from: "   ", to: "default"},
		"blanks, then another":   {from: " proj_other ", to: "proj_example", moved: true},
	} {
		t.Run(name, func(t *testing.T) {
			in := func(project string) *server {
				settings := platform.Settings{Platform: platform.Bedrock, AWSRegion: "us-east-1", WorkspaceID: project}
				return newServerAt(t, platform.Bedrock, settings.Location(), "")
			}
			stamped := in(tc.from).create(bedrockType).Private

			s := in(tc.to)
			read, planned := s.readType(bedrockType, stamped).Diagnostics, s.plan(bedrockType, "x", stamped).Diagnostics

			if tc.moved {
				refused(t, read, "Resource belongs to another location")
				refused(t, planned, "Resource belongs to another location")
				return
			}
			failOn(t, read)
			failOn(t, planned)
		})
	}
}

// The error leaves out the blanks that a record can hold around a project.
func TestARefusalNamesTheRecordedBedrockProjectWithoutBlanks(t *testing.T) {
	stamped := newServerAt(t, platform.Bedrock, "us-east-1/ proj_other ", "").create(bedrockType).Private
	read := newServerAt(t, platform.Bedrock, "us-east-1/proj_example", "").readType(bedrockType, stamped).Diagnostics
	refused(t, read, "Resource belongs to another location")
	if want := "belongs to location us-east-1/proj_other, but"; !strings.Contains(read[0].Detail, want) {
		t.Errorf("want %q in %q", want, read[0].Detail)
	}
}

// Only a project was ever recorded with blanks around it.
func TestOtherPlatformsCompareTheRecordedLocationAsWritten(t *testing.T) {
	for name, tc := range map[string]struct {
		platform platform.Platform
		from, to string
	}{
		"aws":          {platform.AWS, "us-east-1 ", "us-east-1"},
		"google_cloud": {platform.GoogleCloud, "my-project/ global", "my-project/global"},
	} {
		t.Run(name, func(t *testing.T) {
			stamped := newServerAt(t, tc.platform, tc.from, "wrkspc_01a").create(servedType).Private
			refused(t, newServerAt(t, tc.platform, tc.to, "wrkspc_01a").read(stamped).Diagnostics, "Resource belongs to another location")
		})
	}
}

// Credentials for another workspace of the organization would read every
// resource as missing and recreate it there.
func TestFirstPartyStateIsRefusedFromAnotherWorkspace(t *testing.T) {
	const summary = "Resource belongs to another workspace"
	home := newServerAt(t, platform.FirstParty, "", "wrkspc_01a")
	imported := home.importResource(servedType)
	failOn(t, imported.Diagnostics)
	for name, stamped := range map[string][]byte{
		"created":  home.create(servedType).Private,
		"imported": imported.ImportedResources[0].Private,
	} {
		t.Run(name, func(t *testing.T) {
			s := newServerAt(t, platform.FirstParty, "", "wrkspc_01b")
			refused(t, s.read(stamped).Diagnostics, summary)
			refused(t, s.plan(servedType, "x", stamped).Diagnostics, summary)
			refused(t, s.update(stamped).Diagnostics, summary)
			refused(t, s.destroy(stamped).Diagnostics, summary)
			if *s.calls != (calls{}) {
				t.Errorf("the resource ran: %+v", *s.calls)
			}
			s = newServerAt(t, platform.FirstParty, "", "wrkspc_01a")
			failOn(t, s.read(stamped).Diagnostics)
			failOn(t, s.plan(servedType, "x", stamped).Diagnostics)
			failOn(t, s.update(stamped).Diagnostics)
			failOn(t, s.destroy(stamped).Diagnostics)
		})
	}
}

// State written before first-party stamps existed holds none. It gains one with
// its next update, because Terraform counts a refresh that changes private state
// as a change.
func TestFirstPartyStateWithNoStampGainsOneWhenUpdated(t *testing.T) {
	s := newServerAt(t, platform.FirstParty, "", "wrkspc_01a")
	read := s.read(nil)
	failOn(t, read.Diagnostics)
	planned := s.plan(servedType, "x", read.Private)
	failOn(t, planned.Diagnostics)
	for step, private := range map[string][]byte{"Read": read.Private, "the plan": planned.PlannedPrivate} {
		if strings.Contains(string(private), `"platform"`) {
			t.Errorf("%s stamped the resource: %q", step, private)
		}
	}
	failOn(t, s.destroy(nil).Diagnostics)

	updated := s.update(nil)
	failOn(t, updated.Diagnostics)
	refused(t, newServerAt(t, platform.FirstParty, "", "wrkspc_01b").read(updated.Private).Diagnostics, "Resource belongs to another workspace")
}

// An object these credentials did not reach may live in another workspace.
func TestFirstPartyStampsNothingItDidNotReach(t *testing.T) {
	gone := newServerFor(t, &toyProvider{platform: platform.FirstParty, workspace: "wrkspc_01a", gone: true})
	if private := gone.update(nil).Private; strings.Contains(string(private), `"platform"`) {
		t.Errorf("a failed Update stamped the object: %q", private)
	}
	nothingSent := newServerFor(t, &toyProvider{platform: platform.FirstParty, workspace: "wrkspc_01a", send: nothing}).update(nil)
	failOn(t, nothingSent.Diagnostics)
	if strings.Contains(string(nothingSent.Private), `"platform"`) {
		t.Errorf("an Update with nothing to send stamped the object: %q", nothingSent.Private)
	}
}

// An Admin API key and organization_id = "unchecked" name no workspace.
// The API decides what they reach, and the stamp has to survive.
func TestFirstPartyCredentialsWithNoWorkspaceAreNotRefused(t *testing.T) {
	stamped := newServerAt(t, platform.FirstParty, "", "wrkspc_01a").create(servedType).Private
	s := newServer(t, platform.FirstParty)
	read := s.read(stamped)
	failOn(t, read.Diagnostics)
	failOn(t, s.plan(servedType, "x", read.Private).Diagnostics)
	updated := s.update(read.Private)
	failOn(t, updated.Diagnostics)
	failOn(t, s.destroy(updated.Private).Diagnostics)
	refused(t, newServerAt(t, platform.FirstParty, "", "wrkspc_01b").read(updated.Private).Diagnostics, "Resource belongs to another workspace")
}

// A tunnel lives in the workspace of the token that created it.
func TestATunnelAndItsCertificatesFollowTheirWorkspace(t *testing.T) {
	for _, typeName := range []string{"anthropic_beta_tunnel", "anthropic_beta_tunnel_certificate"} {
		stamped := newServerAt(t, platform.FirstParty, "", "wrkspc_01a").create(typeName).Private
		elsewhere := newServerAt(t, platform.FirstParty, "", "wrkspc_01b")
		refused(t, elsewhere.readType(typeName, stamped).Diagnostics, "Resource belongs to another workspace")
		if *elsewhere.calls != (calls{}) {
			t.Errorf("the %s ran: %+v", typeName, *elsewhere.calls)
		}
		failOn(t, newServerAt(t, platform.FirstParty, "", "wrkspc_01a").readType(typeName, stamped).Diagnostics)
		failOn(t, newServer(t, platform.FirstParty).readType(typeName, stamped).Diagnostics)
	}
}

// Tunnels take an `org:admin` federation token in its own workspace. Other types
// refuse it, and the API's refusal says more than a workspace check would.
func TestAnOrganizationTokensWorkspaceCountsOnlyForTunnels(t *testing.T) {
	admin := func(workspace string) *server {
		return newServerFor(t, &toyProvider{platform: platform.FirstParty, workspace: workspace, admin: true})
	}
	for _, typeName := range []string{"anthropic_beta_tunnel", "anthropic_beta_tunnel_certificate"} {
		stamped := admin("wrkspc_01a").create(typeName).Private
		refused(t, admin("wrkspc_01b").readType(typeName, stamped).Diagnostics, "Resource belongs to another workspace")
		failOn(t, admin("wrkspc_01a").readType(typeName, stamped).Diagnostics)
	}
	stamped := newServerAt(t, platform.FirstParty, "", "wrkspc_01a").create(servedType).Private
	failOn(t, admin("wrkspc_01b").read(stamped).Diagnostics)
	failOn(t, newServerAt(t, platform.FirstParty, "", "wrkspc_01a").read(admin("wrkspc_01b").create(servedType).Private).Diagnostics)
}

// A key that isn't scoped to a workspace reaches every type in the block's workspace.
func TestAWorkspaceFromTheBlockCountsForEveryWorkspaceLevelType(t *testing.T) {
	block := func(workspace string) *server {
		return newServerFor(t, &toyProvider{platform: platform.FirstParty, workspace: workspace, admin: true, fromBlock: true})
	}
	for _, typeName := range []string{servedType, "anthropic_beta_tunnel", "anthropic_beta_tunnel_certificate"} {
		stamped := block("wrkspc_01a").create(typeName).Private
		elsewhere := block("wrkspc_01b")
		refused(t, elsewhere.readType(typeName, stamped).Diagnostics, "Resource belongs to another workspace")
		if *elsewhere.calls != (calls{}) {
			t.Errorf("the %s ran: %+v", typeName, *elsewhere.calls)
		}
		failOn(t, block("wrkspc_01a").readType(typeName, stamped).Diagnostics)
	}
	failOn(t, block("wrkspc_01b").readType(organizationType, block("wrkspc_01a").create(organizationType).Private).Diagnostics)
}

const (
	orgA               = "aaaaaaaa-0000-0000-0000-000000000000"
	orgB               = "bbbbbbbb-0000-0000-0000-000000000000"
	movedOrganizations = "Resource belongs to another organization"
)

func inOrganization(t *testing.T, org, workspace string) *server {
	t.Helper()
	return newServerFor(t, &toyProvider{platform: platform.FirstParty, org: org, workspace: workspace, admin: workspace == ""})
}

// Credentials for another organization would read every resource as missing and
// recreate it there.
func TestFirstPartyStateIsRefusedFromAnotherOrganization(t *testing.T) {
	// The tunnel's credentials name no workspace.
	for typeName, workspace := range map[string]string{organizationType: "", unservedType: "", servedType: "wrkspc_01a", "anthropic_beta_tunnel": ""} {
		home := inOrganization(t, orgA, workspace)
		for name, stamped := range map[string][]byte{
			"created":  home.create(typeName).Private,
			"imported": home.importResource(typeName).ImportedResources[0].Private,
			"updated":  home.apply(typeName, "y", nil).Private, // state from before the stamp
		} {
			t.Run(typeName+" "+name, func(t *testing.T) {
				for _, s := range []*server{inOrganization(t, orgB, ""), inOrganization(t, orgB, "wrkspc_01b")} {
					read := s.readType(typeName, stamped).Diagnostics
					refused(t, read, movedOrganizations)
					if len(read) != 1 || !strings.Contains(read[0].Detail, orgA) || !strings.Contains(read[0].Detail, orgB) {
						t.Errorf("want one error that names both organizations, got %+v", read)
					}
					refused(t, s.plan(typeName, "x", stamped).Diagnostics, movedOrganizations)
					refused(t, s.apply(typeName, "y", stamped).Diagnostics, movedOrganizations)
					refused(t, s.apply(typeName, nil, stamped).Diagnostics, movedOrganizations)
					if *s.calls != (calls{}) {
						t.Errorf("the resource ran: %+v", *s.calls)
					}
				}
				s := inOrganization(t, orgA, workspace)
				failOn(t, s.readType(typeName, stamped).Diagnostics)
				failOn(t, s.plan(typeName, "x", stamped).Diagnostics)
				failOn(t, s.apply(typeName, "y", stamped).Diagnostics)
				failOn(t, s.apply(typeName, nil, stamped).Diagnostics)
			})
		}
	}
}

func TestAnOrganizationLevelResourceDoesNotFollowAWorkspace(t *testing.T) {
	stamped := inOrganization(t, orgA, "wrkspc_01a").create(unservedType).Private
	failOn(t, inOrganization(t, orgA, "wrkspc_01b").readType(unservedType, stamped).Diagnostics)
}

// organization_id = "unchecked" names no organization, and an organization-level
// credential no workspace. Neither is refused, and what the stamp holds survives.
func TestARunThatKnowsLessKeepsTheStamp(t *testing.T) {
	unchecked := inOrganization(t, "", "")
	for _, typeName := range []string{unservedType, servedType} {
		stamped := inOrganization(t, orgA, "wrkspc_01a").create(typeName).Private
		for _, s := range []*server{unchecked, inOrganization(t, orgA, "")} {
			failOn(t, s.readType(typeName, stamped).Diagnostics)
			updated := s.apply(typeName, "y", stamped)
			failOn(t, updated.Diagnostics)
			if string(updated.Private) != string(stamped) {
				t.Errorf("%s: the stamp changed from %q to %q", typeName, stamped, updated.Private)
			}
		}
	}
}

// Terraform plans a create over the stamp of the object its refresh just dropped,
// or of the one it replaces. The new object may live somewhere else.
func TestANewObjectInheritsNoStamp(t *testing.T) {
	for _, typeName := range []string{unservedType, servedType} {
		old := inOrganization(t, orgA, "wrkspc_01a").create(typeName).Private
		for name, s := range map[string]*server{"unchecked": inOrganization(t, "", ""), "organization alone": inOrganization(t, orgB, "")} {
			t.Run(typeName+" "+name, func(t *testing.T) {
				planned, created := s.plan(typeName, nil, old), s.createOver(typeName, old)
				failOn(t, planned.Diagnostics)
				failOn(t, created.Diagnostics)
				for step, private := range map[string]struct{ overOld, overNone []byte }{
					"the plan": {planned.PlannedPrivate, s.plan(typeName, nil, nil).PlannedPrivate},
					"Create":   {created.Private, s.create(typeName).Private},
				} {
					if string(private.overOld) != string(private.overNone) {
						t.Errorf("%s holds %q over the old stamp, but %q over none", step, private.overOld, private.overNone)
					}
					failOn(t, inOrganization(t, orgB, "wrkspc_01b").readType(typeName, private.overOld).Diagnostics)
				}
			})
		}
	}
}

// The Delete of a replaced object runs from the plan of the create that follows it.
func TestAFirstPartyResourceCanBeReplaced(t *testing.T) {
	stamped := inOrganization(t, orgA, "wrkspc_01a").create(servedType).Private
	for _, s := range []*server{inOrganization(t, orgA, "wrkspc_01a"), inOrganization(t, orgA, ""), inOrganization(t, "", "")} {
		planned := s.plan(servedType, nil, stamped)
		failOn(t, planned.Diagnostics)
		failOn(t, s.destroy(planned.PlannedPrivate).Diagnostics)
	}
}

// A run that knows the organization alone adds it to a stamp that lacks one.
func TestARunAddsWhatItKnowsToTheStamp(t *testing.T) {
	workspaceOnly := inOrganization(t, "", "wrkspc_01a").create(servedType).Private
	updated := inOrganization(t, orgA, "").update(workspaceOnly)
	failOn(t, updated.Diagnostics)
	refused(t, inOrganization(t, orgB, "wrkspc_01a").read(updated.Private).Diagnostics, movedOrganizations)
	refused(t, inOrganization(t, orgA, "wrkspc_01b").read(updated.Private).Diagnostics, "Resource belongs to another workspace")
	failOn(t, inOrganization(t, orgA, "wrkspc_01a").read(updated.Private).Diagnostics)
}

// State with no organization in its stamp reads as before, and neither a refresh
// nor an update that sends nothing adds one.
func TestStateWithNoOrganizationIsNotRefused(t *testing.T) {
	s := inOrganization(t, orgB, "wrkspc_01a")
	workspaceOnly := inOrganization(t, "", "wrkspc_01a").create(servedType).Private
	failOn(t, s.read(workspaceOnly).Diagnostics)
	read := s.readType(unservedType, nil)
	failOn(t, read.Diagnostics)
	nothingSent := newServerFor(t, &toyProvider{platform: platform.FirstParty, org: orgB, send: nothing}).apply(unservedType, "y", nil)
	failOn(t, nothingSent.Diagnostics)
	for step, private := range map[string][]byte{"Read": read.Private, "an Update with nothing to send": nothingSent.Private} {
		if strings.Contains(string(private), `"platform"`) {
			t.Errorf("%s stamped the resource: %q", step, private)
		}
	}
}

// An RBAC group belongs to the parent organization.
func TestAGroupIsReachedFromAnyOrganization(t *testing.T) {
	const group = "anthropic_rbac_group"
	created := inOrganization(t, orgA, "").create(group)
	failOn(t, created.Diagnostics)
	failOn(t, inOrganization(t, orgB, "").readType(group, created.Private).Diagnostics)
	known := registeredTypes()
	for name := range platform.SharedTypes() {
		if !known[name] || platform.WorkspaceLevelTypes()[name] {
			t.Errorf("%s must be a registered organization-level type", name)
		}
	}
	for name := range known {
		// Claude Code managed settings name an RBAC Group, but the mode, the order
		// and the documents are one organization's.
		if strings.Contains(name, "_managed_settings_") {
			continue
		}
		if strings.Contains(name, "rbac_group") && !strings.HasSuffix(name, "s") && !platform.SharedTypes()[name] {
			t.Errorf("%s is missing from sharedByOrganizations", name)
		}
	}
}

func TestAFirstPartyOrganizationLevelResourceHasNoStampWithoutAnOrganization(t *testing.T) {
	for _, typeName := range []string{organizationType, unservedType} {
		s := newServerAt(t, platform.FirstParty, "", "wrkspc_01a")
		created := s.create(typeName)
		failOn(t, created.Diagnostics)
		read := s.readType(typeName, created.Private)
		failOn(t, read.Diagnostics)
		if strings.Contains(string(read.Private), `"platform"`) {
			t.Errorf("%s was stamped: %q", typeName, read.Private)
		}
		failOn(t, newServerAt(t, platform.FirstParty, "", "wrkspc_01b").readType(typeName, read.Private).Diagnostics)
	}
}

// A gateway block with aws_account_id = "unchecked" must not erase the account.
func TestAGatewayStampIsNotRewritten(t *testing.T) {
	block := func(account string) *server {
		return newServerFor(t, &toyProvider{platform: platform.AWS, account: account, location: "us-east-1", workspace: "wrkspc_01a"})
	}
	stamped := block("111122223333").create(servedType).Private
	read := block("").read(stamped)
	failOn(t, read.Diagnostics)
	updated := block("").update(read.Private)
	failOn(t, updated.Diagnostics)
	refused(t, block("999988887777").read(updated.Private).Diagnostics, "Resource belongs to another AWS account")
}

func TestAnOrganizationLevelResourceFollowsItsLocationButNotAWorkspace(t *testing.T) {
	stamped := newServerAt(t, platform.AWS, "us-east-1", "wrkspc_01a").create(organizationType).Private
	failOn(t, newServerAt(t, platform.AWS, "us-east-1", "wrkspc_01b").readType(organizationType, stamped).Diagnostics)
	refused(t, newServerAt(t, platform.AWS, "us-west-2", "wrkspc_01a").readType(organizationType, stamped).Diagnostics, "Resource belongs to another location")
}

func TestAnotherAccountsStateIsRefusedEvenAtOrganizationLevel(t *testing.T) {
	block := func(account string) *server {
		return newServerFor(t, &toyProvider{platform: platform.AWS, account: account, location: "us-east-1", workspace: "wrkspc_01a"})
	}
	stamped := block("111122223333").create(organizationType).Private
	refused(t, block("999988887777").readType(organizationType, stamped).Diagnostics, "Resource belongs to another AWS account")
	failOn(t, block("").readType(organizationType, stamped).Diagnostics) // aws_account_id = "unchecked"
}

func TestAStampThatNamesOnlyThePlatformStillReads(t *testing.T) {
	stamped := newServer(t, platform.AWS).create(servedType).Private
	failOn(t, newServerAt(t, platform.AWS, "us-east-1", "wrkspc_01a").read(stamped).Diagnostics)
}

func TestAnUnreadableStampIsRefused(t *testing.T) {
	s := newServer(t, platform.AWS)
	refused(t, s.read([]byte(`{"platform":"e30="}`)).Diagnostics, "Unreadable record in state")
	if s.calls.read != 0 {
		t.Error("the resource ran")
	}
}

// Terraform plans the replacement of a tainted object as a create, with no
// private state, and applies the Delete of the old object from that same plan.
func TestATaintedResourceCanBeReplaced(t *testing.T) {
	s := newServer(t, platform.AWS)
	planned := s.plan(servedType, nil, nil)
	failOn(t, planned.Diagnostics)
	failOn(t, s.destroy(planned.PlannedPrivate).Diagnostics)
	if s.calls.del != 1 {
		t.Errorf("Delete ran %d times", s.calls.del)
	}
}

func TestFirstPartyPlansCarryNoStampWithoutAWorkspace(t *testing.T) {
	planned := newServer(t, platform.FirstParty).plan(servedType, nil, nil)
	failOn(t, planned.Diagnostics)
	if strings.Contains(string(planned.PlannedPrivate), `"platform"`) {
		t.Errorf("planned private = %q", planned.PlannedPrivate)
	}
}

// The advice for an object another platform owns is to go back there, so that
// refusal has to win over "not available here".
func TestTheOwnerRefusalComesFirst(t *testing.T) {
	stamped := newServer(t, platform.GoogleCloud).create(servedType).Private
	s := newServer(t, platform.AWS)
	resp, err := s.srv.ReadResource(context.Background(), &tfprotov6.ReadResourceRequest{TypeName: unservedType, CurrentState: dynamic(t, "x"), Private: stamped})
	if err != nil {
		t.Fatal(err)
	}
	refused(t, resp.Diagnostics, "Resource belongs to another endpoint")
}

func TestAnUnknownPlatformIsNamed(t *testing.T) {
	if got := platform.Platform("azure").Title(); !strings.Contains(got, "azure") {
		t.Errorf("Title = %q", got)
	}
}

func TestImportStampsTheResource(t *testing.T) {
	s := newServer(t, platform.GoogleCloud)
	imported := s.importResource(servedType)
	failOn(t, imported.Diagnostics)
	if len(imported.ImportedResources) != 1 {
		t.Fatalf("imported %d resources", len(imported.ImportedResources))
	}
	failOn(t, s.read(imported.ImportedResources[0].Private).Diagnostics)
}

func TestAnUnservedTypeIsRefused(t *testing.T) {
	const summary = "Resource not available on this platform"
	s := newServer(t, platform.AWS)
	refused(t, s.plan(unservedType, nil, nil).Diagnostics, summary)
	refused(t, s.importResource(unservedType).Diagnostics, summary)
	refused(t, s.create(unservedType).Diagnostics, summary)
	if *s.calls != (calls{}) {
		t.Errorf("the resource ran: %+v", *s.calls)
	}
	failOn(t, newServer(t, platform.FirstParty).plan(unservedType, nil, nil).Diagnostics)
}

func TestABedrockTypeIsServedOnBedrockOnly(t *testing.T) {
	for _, elsewhere := range []platform.Platform{platform.FirstParty, platform.AWS, platform.GoogleCloud} {
		s := newServer(t, elsewhere)
		const summary = "Resource not available on this platform"
		refused(t, s.plan(bedrockType, nil, nil).Diagnostics, summary)
		refused(t, s.importResource(bedrockType).Diagnostics, summary)
		refused(t, s.create(bedrockType).Diagnostics, summary)
		refused(t, s.readData("anthropic_beta_bedrock_agents"), "Data source not available on this platform")
		if *s.calls != (calls{}) {
			t.Errorf("%s: the resource or data source ran: %+v", elsewhere, *s.calls)
		}
	}
	s := newServer(t, platform.Bedrock)
	failOn(t, s.plan(bedrockType, nil, nil).Diagnostics)
	failOn(t, s.importResource(bedrockType).Diagnostics)
	created := s.create(bedrockType)
	failOn(t, created.Diagnostics)
	failOn(t, s.readType(bedrockType, created.Private).Diagnostics)
	failOn(t, s.readData("anthropic_beta_bedrock_agents"))
}

func TestBedrockServesNoOtherType(t *testing.T) {
	s := newServer(t, platform.Bedrock)
	const summary = "Resource not available on this platform"
	refused(t, s.plan(servedType, nil, nil).Diagnostics, summary)
	refused(t, s.importResource(servedType).Diagnostics, summary)
	refused(t, s.create(servedType).Diagnostics, summary)
	refused(t, s.readData("anthropic_beta_agents"), "Data source not available on this platform")
	if *s.calls != (calls{}) {
		t.Errorf("the resource or data source ran: %+v", *s.calls)
	}
}

func TestEveryTypeIsServedByEitherBedrockOrTheAnthropicAPI(t *testing.T) {
	for typeName := range registeredTypes() {
		if platform.Bedrock.Serves(typeName) == platform.FirstParty.Serves(typeName) {
			t.Errorf("%s must be served by exactly one of Amazon Bedrock and the Anthropic API", typeName)
		}
	}
}

// A type for Amazon Bedrock under another prefix would be sent to the Anthropic API.
func TestATypeNamedForBedrockIsServedThere(t *testing.T) {
	for typeName := range registeredTypes() {
		if strings.Contains(typeName, "bedrock") && !platform.Bedrock.Serves(typeName) {
			t.Errorf("Amazon Bedrock does not serve %s: update bedrockTypePrefix", typeName)
		}
	}
}

func (s *server) readData(typeName string) []*tfprotov6.Diagnostic {
	s.t.Helper()
	resp, err := s.srv.ReadDataSource(context.Background(), &tfprotov6.ReadDataSourceRequest{TypeName: typeName, Config: dynamic(s.t, nil)})
	if err != nil {
		s.t.Fatal(err)
	}
	return resp.Diagnostics
}

func TestAnUnservedDataSourceIsRefused(t *testing.T) {
	s := newServer(t, platform.AWS)
	refused(t, s.readData("anthropic_organization"), "Data source not available on this platform")
	if s.calls.dataRead != 0 {
		t.Error("the data source ran")
	}
	failOn(t, s.readData("anthropic_beta_agents"))
	failOn(t, newServer(t, platform.FirstParty).readData("anthropic_organization"))
}

func TestATelemetryDestinationFollowsItsOrganization(t *testing.T) {
	const destination = "anthropic_beta_telemetry_destination"
	stamped := newServerAt(t, platform.AWS, "us-east-1", "wrkspc_01a").create(destination).Private
	failOn(t, newServerAt(t, platform.AWS, "us-east-1", "wrkspc_01b").readType(destination, stamped).Diagnostics)
	failOn(t, newServer(t, platform.GoogleCloud).plan(destination, nil, nil).Diagnostics)
}

func TestDataSourcesServedOnOnePlatformOnly(t *testing.T) {
	const summary = "Data source not available on this platform"
	aws, gcp := newServer(t, platform.AWS), newServer(t, platform.GoogleCloud)
	refused(t, aws.readData("anthropic_rate_limits"), summary)
	failOn(t, gcp.readData("anthropic_rate_limits"))
}

type awareResource struct {
	*toyResource
	told platform.Platform
}

func (r *awareResource) UsePlatform(p platform.Platform) { r.told = p }

func TestAGuardTellsAResourceItsPlatform(t *testing.T) {
	inner := &awareResource{toyResource: &toyResource{suffix: "_toy", calls: &calls{}}}
	guarded := platform.GuardResource(func() resource.Resource { return inner })()
	req := resource.ConfigureRequest{ProviderData: &platform.ProviderData{Platform: platform.AWS}}
	guarded.(resource.ResourceWithConfigure).Configure(context.Background(), req, &resource.ConfigureResponse{})
	if inner.told != platform.AWS {
		t.Errorf("told = %q", inner.told)
	}
}

// A resource and its single data source share a type name, so these rows pin
// the entries that differ between the two platforms.
func TestTypesOnOnePlatformOnly(t *testing.T) {
	for _, tc := range []struct {
		typeName string
		aws, gcp bool
	}{
		{"anthropic_beta_external_storage", true, false},
		{"anthropic_beta_external_storages", true, false},
		{"anthropic_beta_deployment", false, true},
		{"anthropic_beta_deployments", false, true},
		{"anthropic_rate_limits", false, true},
		{"anthropic_workspace_rate_limits", false, true},
	} {
		if got := platform.AWS.Serves(tc.typeName); got != tc.aws {
			t.Errorf("AWS serves %s: got %t, want %t", tc.typeName, got, tc.aws)
		}
		if got := platform.GoogleCloud.Serves(tc.typeName); got != tc.gcp {
			t.Errorf("Google Cloud serves %s: got %t, want %t", tc.typeName, got, tc.gcp)
		}
	}
}

// registeredTypes are the names of the provider's resources and data sources.
func registeredTypes() map[string]bool {
	ctx := context.Background()
	p := internal.NewProvider("test")()
	known := map[string]bool{}
	for _, newResource := range p.Resources(ctx) {
		var resp resource.MetadataResponse
		newResource().Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "anthropic"}, &resp)
		known[resp.TypeName] = true
	}
	for _, newDataSource := range p.DataSources(ctx) {
		var resp datasource.MetadataResponse
		newDataSource().Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: "anthropic"}, &resp)
		known[resp.TypeName] = true
	}
	return known
}

// Neither gateway has routes for tunnels or organization webhooks.
func TestNoGatewayServesTunnelsOrOrganizationWebhooks(t *testing.T) {
	known := registeredTypes()
	for _, typeName := range []string{
		"anthropic_beta_organization_webhook", "anthropic_beta_organization_webhooks",
		"anthropic_beta_tunnel", "anthropic_beta_tunnels",
		"anthropic_beta_tunnel_certificate", "anthropic_beta_tunnel_certificates",
	} {
		// A misspelt name is served nowhere, so it would pass the check below.
		if !known[typeName] {
			t.Errorf("the provider does not register %s", typeName)
		}
		for _, gateway := range []platform.Platform{platform.AWS, platform.GoogleCloud} {
			if gateway.Serves(typeName) {
				t.Errorf("%s must not serve %s", gateway, typeName)
			}
		}
	}
}

// A typo in the served table would refuse a type a platform does serve.
func TestTheServedTableNamesRealTypes(t *testing.T) {
	known := registeredTypes()
	for _, plat := range []platform.Platform{platform.AWS, platform.GoogleCloud} {
		for name := range platform.ServedTypes(plat) {
			if !known[name] {
				t.Errorf("%s lists %s, which the provider does not register", plat, name)
			}
		}
	}
}

// A resource type on neither list is a new one: say where it lives. One wrongly
// called workspace-level is refused when the credentials' workspace changes.
func TestEveryResourceTypeSaysWhetherItLivesInAWorkspace(t *testing.T) {
	organizationLevel := map[string]bool{}
	for _, name := range []string{
		"anthropic_beta_claude_code_managed_settings_configuration",
		"anthropic_beta_claude_code_managed_settings_rbac_group",
		"anthropic_beta_claude_code_managed_settings_rbac_group_default",
		"anthropic_beta_claude_tag_bundle_target",
		"anthropic_beta_claude_tag_slack_channel",
		"anthropic_beta_claude_tag_slack_workspace",
		"anthropic_beta_external_storage",
		"anthropic_beta_organization_webhook",
		"anthropic_beta_rbac_group",
		"anthropic_beta_rbac_group_member",
		"anthropic_beta_spend_limit",
		"anthropic_beta_telemetry_destination",
		"anthropic_beta_workspace",
		"anthropic_compliance_settings",
		"anthropic_external_key",
		"anthropic_federation_issuer",
		"anthropic_federation_rule",
		"anthropic_federation_rule_workspace",
		"anthropic_rbac_group",
		"anthropic_rbac_group_member",
		"anthropic_service_account",
		"anthropic_telemetry_destination",
		"anthropic_workspace",
		"anthropic_workspace_member",
		"anthropic_workspace_service_account",
	} {
		organizationLevel[name] = true
	}
	ctx := context.Background()
	registered := map[string]bool{}
	for _, newResource := range internal.NewProvider("test")().Resources(ctx) {
		var resp resource.MetadataResponse
		newResource().Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "anthropic"}, &resp)
		registered[resp.TypeName] = true
		// A type on Amazon Bedrock lives in a project, and every type's location records that.
		if platform.Bedrock.Serves(resp.TypeName) {
			continue
		}
		if platform.WorkspaceLevelTypes()[resp.TypeName] == organizationLevel[resp.TypeName] {
			t.Errorf("%s must be on exactly one of the workspace-level and organization-level lists", resp.TypeName)
		}
	}
	for name := range platform.WorkspaceLevelTypes() {
		if !registered[name] {
			t.Errorf("%s is workspace-level, but the provider registers no such resource", name)
		}
	}
}

// A name that is not a workspace-level type would be ignored without a word,
// and that type's 404 from another workspace would be believed.
func TestTypesThatTakeAnOrganizationTokenAreWorkspaceLevel(t *testing.T) {
	for name := range platform.OrganizationTokenTypes() {
		if !platform.WorkspaceLevelTypes()[name] {
			t.Errorf("%s takes an organization token, but is not on the workspace-level list", name)
		}
	}
}

// The guards forward the framework's optional interfaces by hand, so one they
// do not forward would silently stop working on a resource that adopts it.
func TestNoResourceUsesAnInterfaceTheGuardDoesNotForward(t *testing.T) {
	ctx := context.Background()
	for _, newResource := range internal.NewProvider("test")().Resources(ctx) {
		inner := platform.Unguarded(newResource())
		if _, ok := inner.(resource.ResourceWithIdentity); ok {
			t.Errorf("%T implements ResourceWithIdentity: forward it in guardedResource", inner)
		}
		if _, ok := inner.(resource.ResourceWithUpgradeIdentity); ok {
			t.Errorf("%T implements ResourceWithUpgradeIdentity: forward it in guardedResource", inner)
		}
	}
}

// keyResource stands in for anthropic_external_key.
type keyResource struct{ withSchema }

func (r keyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{Attributes: map[string]schema.Attribute{
		"id":              schema.StringAttribute{Computed: true},
		"provider_config": schema.StringAttribute{Optional: true},
	}}
}

type keyProvider struct{ toyProvider }

func (p *keyProvider) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{platform.GuardResource(func() resource.Resource {
		return keyResource{withSchema{&toyResource{suffix: "_external_key", calls: p.calls}}}
	})}
}

// settledKey ends its plan with the config it started from, as anthropic_external_key
// does for a computed field the framework marked unknown.
type settledKey struct{ keyResource }

func (r settledKey) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	var before types.String
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("provider_config"), &before)...)
	resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("provider_config"), before)...)
}

type settledKeyProvider struct{ toyProvider }

func (p *settledKeyProvider) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{platform.GuardResource(func() resource.Resource {
		return settledKey{keyResource{withSchema{&toyResource{suffix: "_external_key", calls: p.calls}}}}
	})}
}

// On AWS an external key's id is its KMS ARN, so a new key config is a new key.
func TestAnAWSExternalKeyIsReplacedWhenItsConfigChanges(t *testing.T) {
	ctx := context.Background()
	keyType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"id": tftypes.String, "provider_config": tftypes.String}}
	value := func(config string) *tfprotov6.DynamicValue {
		dv, err := tfprotov6.NewDynamicValue(keyType, tftypes.NewValue(keyType, map[string]tftypes.Value{
			"id":              tftypes.NewValue(tftypes.String, "arn"),
			"provider_config": tftypes.NewValue(tftypes.String, config),
		}))
		if err != nil {
			t.Fatal(err)
		}
		return &dv
	}
	for _, tc := range []struct {
		name        string
		plat        platform.Platform
		provider    provider.Provider
		wantReplace bool
	}{
		{"aws", platform.AWS, &keyProvider{toyProvider{platform: platform.AWS, calls: &calls{}}}, true},
		{"aws, settled by the resource", platform.AWS, &settledKeyProvider{toyProvider{platform: platform.AWS, calls: &calls{}}}, false},
		{"gcp", platform.GoogleCloud, &keyProvider{toyProvider{platform: platform.GoogleCloud, calls: &calls{}}}, false},
		{"first party", platform.FirstParty, &keyProvider{toyProvider{platform: platform.FirstParty, calls: &calls{}}}, false},
	} {
		plat := tc.plat
		srv := providerserver.NewProtocol6(tc.provider)()
		empty := tftypes.Object{AttributeTypes: map[string]tftypes.Type{}}
		config, err := tfprotov6.NewDynamicValue(empty, tftypes.NewValue(empty, map[string]tftypes.Value{}))
		if err != nil {
			t.Fatal(err)
		}
		configured, err := srv.ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{Config: &config})
		if err != nil {
			t.Fatal(err)
		}
		failOn(t, configured.Diagnostics)
		var private []byte
		if plat != platform.FirstParty {
			private = []byte(`{"platform":"` + base64.StdEncoding.EncodeToString([]byte(`{"platform":"`+string(plat)+`"}`)) + `"}`)
		}
		resp, err := srv.PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{
			TypeName: "anthropic_external_key", PriorState: value("a"), ProposedNewState: value("b"), Config: value("b"), PriorPrivate: private,
		})
		if err != nil {
			t.Fatal(err)
		}
		failOn(t, resp.Diagnostics)
		if got := len(resp.RequiresReplace) > 0; got != tc.wantReplace {
			t.Errorf("%s: requires replace = %v", tc.name, got)
		}
	}
}
