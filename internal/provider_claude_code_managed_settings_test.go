// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package internal_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/anthropics/terraform-provider-anthropic/internal"
)

const (
	managedSettingsBeta = "ce-claude-code-managed-settings-2026-10-06"
	managedSettingsPath = "/v1/organizations/claude_code/managed_settings/"

	configurationType = "anthropic_beta_claude_code_managed_settings_configuration"
	groupSettingsType = "anthropic_beta_claude_code_managed_settings_rbac_group"
	groupsListType    = "anthropic_beta_claude_code_managed_settings_rbac_groups"
	defaultType       = "anthropic_beta_claude_code_managed_settings_rbac_group_default"
)

// managedSettingsAPI keeps what the Claude Code Managed Settings API keeps: a
// mode, an order of the groups that have settings with its version, a document
// for each of those groups, and a default document.
type managedSettingsAPI struct {
	*httptest.Server
	t  *testing.T
	mu sync.Mutex

	mode          string
	modeUpdatedAt string
	order         []string
	version       int
	groups        map[string]*storedSettings
	fallback      *storedSettings
	clock         int

	// sent lists the requests to the API, with the body of each write.
	sent []string
	// disabled answers as an organization that the beta is not enabled for.
	disabled bool
	// afterRead runs once, after the next read of the configuration.
	afterRead func()
	// pageSize is how many groups one page of the list holds.
	pageSize int
}

type storedSettings struct{ document, createdAt, updatedAt string }

func newManagedSettingsAPI(t *testing.T) *managedSettingsAPI {
	isolateEnv(t)
	api := &managedSettingsAPI{t: t, mode: "organization", groups: map[string]*storedSettings{}, pageSize: 100}
	api.Server = httptest.NewServer(http.HandlerFunc(api.serve))
	t.Cleanup(api.Close)
	return api
}

func (api *managedSettingsAPI) now() string {
	api.clock++
	return fmt.Sprintf("2026-10-06T00:00:%02dZ", api.clock)
}

func (api *managedSettingsAPI) orderVersion() string { return fmt.Sprintf("v%d", api.version) }

// store gives a group settings, as a write to the API from anywhere does.
func (api *managedSettingsAPI) store(id, document string) {
	now := api.now()
	if held, ok := api.groups[id]; ok {
		held.document, held.updatedAt = document, now
		return
	}
	api.groups[id] = &storedSettings{document, now, now}
	api.order = append(api.order, id)
	api.version++
}

func (api *managedSettingsAPI) remove(id string) {
	delete(api.groups, id)
	api.order = slices.DeleteFunc(api.order, func(held string) bool { return held == id })
	api.version++
}

func (api *managedSettingsAPI) take() []string {
	api.mu.Lock()
	defer api.mu.Unlock()
	sent := api.sent
	api.sent = nil
	return sent
}

func (api *managedSettingsAPI) configuration() string {
	updated := "null"
	if api.modeUpdatedAt != "" {
		updated = `"` + api.modeUpdatedAt + `"`
	}
	order, _ := json.Marshal(append([]string{}, api.order...))
	return fmt.Sprintf(`{"type":"claude_code_managed_settings_configuration","mode":{"type":%q},"mode_updated_at":%s,"rbac_group_order":%s,"rbac_group_order_version":%q}`,
		api.mode, updated, order, api.orderVersion())
}

func (api *managedSettingsAPI) group(id string, withSettings bool) string {
	held := api.groups[id]
	settings := ""
	if withSettings {
		settings = `"settings":` + held.document + `,`
	}
	return fmt.Sprintf(`{"type":"claude_code_rbac_group_managed_settings","rbac_group_id":%q,%s"rbac_group_status":{"type":"active"},"created_at":%q,"updated_at":%q}`,
		id, settings, held.createdAt, held.updatedAt)
}

func (api *managedSettingsAPI) defaults() string {
	if api.fallback == nil {
		return `{"type":"claude_code_rbac_group_default_managed_settings","settings":null,"updated_at":null}`
	}
	return fmt.Sprintf(`{"type":"claude_code_rbac_group_default_managed_settings","settings":%s,"updated_at":%q}`, api.fallback.document, api.fallback.updatedAt)
}

func (api *managedSettingsAPI) serve(w http.ResponseWriter, r *http.Request) {
	api.mu.Lock()
	defer api.mu.Unlock()
	w.Header().Set("content-type", "application/json")
	w.Header().Set("anthropic-organization-id", testOrg)
	refuse := func(status int, errType, code, message string) {
		// The SDK would send a refused write again as it is, and wait before it does.
		w.Header().Set("x-should-retry", "false")
		w.WriteHeader(status)
		details := ""
		if code != "" {
			details = fmt.Sprintf(`,"details":{"error_code":%q}`, code)
		}
		fmt.Fprintf(w, `{"type":"error","error":{"type":%q,"message":%q%s}}`, errType, message, details)
	}
	name, ok := strings.CutPrefix(r.URL.Path, managedSettingsPath)
	if !ok {
		if r.URL.Path == "/v1/organizations/me" {
			fmt.Fprintf(w, `{"id":%q,"type":"organization","name":"test"}`, testOrg)
			return
		}
		fmt.Fprint(w, `{"data":[],"has_more":false,"first_id":null,"last_id":null}`)
		return
	}
	body, _ := io.ReadAll(r.Body)
	// The page size is the same on every list request, so the record leaves it out.
	query := r.URL.Query()
	query.Del("limit")
	if len(query) > 0 {
		name += "?" + query.Encode()
	}
	api.sent = append(api.sent, strings.TrimSpace(r.Method+" "+name+" "+string(body)))
	name, _, _ = strings.Cut(name, "?")
	if api.disabled || !strings.Contains(strings.Join(r.Header.Values("anthropic-beta"), ","), managedSettingsBeta) {
		refuse(http.StatusNotFound, "not_found_error", "", "Not found")
		return
	}
	var write struct {
		Mode         *struct{ Type string } `json:"mode"`
		Order        []string               `json:"rbac_group_order"`
		OrderVersion *string                `json:"rbac_group_order_version"`
		Settings     json.RawMessage        `json:"settings"`
	}
	if r.Method == http.MethodPost {
		if err := json.Unmarshal(body, &write); err != nil {
			refuse(http.StatusBadRequest, "invalid_request_error", "", err.Error())
			return
		}
	}

	switch id, isGroup := strings.CutPrefix(name, "rbac_groups/"); {
	case name == "configuration" && r.Method == http.MethodGet:
		fmt.Fprint(w, api.configuration())
		if api.afterRead != nil {
			api.afterRead()
			api.afterRead = nil
		}
	case name == "configuration" && r.Method == http.MethodPost:
		if write.Order != nil {
			if write.OrderVersion == nil || *write.OrderVersion != api.orderVersion() {
				refuse(http.StatusConflict, "conflict_error", "", "The order has changed since it was read.")
				return
			}
			if sorted, held := slices.Sorted(slices.Values(write.Order)), slices.Sorted(slices.Values(api.order)); !slices.Equal(sorted, held) {
				refuse(http.StatusBadRequest, "invalid_request_error", "", "rbac_group_order must list every RBAC Group that has settings once.")
				return
			}
			if !slices.Equal(write.Order, api.order) {
				api.order = write.Order
				api.version++
			}
		}
		if write.Mode != nil && write.Mode.Type != api.mode {
			if write.Mode.Type == "rbac_groups" && len(api.groups) == 0 && api.fallback == nil {
				// The organization settings, which are set in claude.ai.
				api.fallback = &storedSettings{document: `{"from":"organization"}`, updatedAt: api.now()}
			}
			api.mode, api.modeUpdatedAt = write.Mode.Type, api.now()
		}
		fmt.Fprint(w, api.configuration())
	case name == "rbac_group_default" && r.Method == http.MethodGet:
		fmt.Fprint(w, api.defaults())
	case name == "rbac_group_default" && r.Method == http.MethodPost:
		switch document := string(write.Settings); document {
		case "":
			refuse(http.StatusBadRequest, "invalid_request_error", "", "settings: Field required")
			return
		case "null":
			api.fallback = nil
		default:
			api.fallback = &storedSettings{document: document, updatedAt: api.now()}
		}
		fmt.Fprint(w, api.defaults())
	case name == "rbac_groups" && r.Method == http.MethodGet:
		start := 0
		if page := r.URL.Query().Get("page"); page != "" {
			fmt.Sscanf(page, "from_%d", &start)
		}
		end, next := min(start+api.pageSize, len(api.order)), "null"
		if end < len(api.order) {
			next = fmt.Sprintf(`"from_%d"`, end)
		}
		var items []string
		for _, held := range api.order[start:end] {
			items = append(items, api.group(held, false))
		}
		fmt.Fprintf(w, `{"data":[%s],"next_page":%s}`, strings.Join(items, ","), next)
	case isGroup && r.Method == http.MethodPost:
		if len(write.Settings) == 0 || string(write.Settings) == "null" {
			refuse(http.StatusBadRequest, "invalid_request_error", "", "settings: Field required")
			return
		}
		api.store(id, string(write.Settings))
		fmt.Fprint(w, api.group(id, true))
	case isGroup && api.groups[id] == nil:
		refuse(http.StatusNotFound, "not_found_error", "rbac_group_managed_settings_not_found", "The RBAC Group has no Claude Code managed settings.")
	case isGroup && r.Method == http.MethodGet:
		fmt.Fprint(w, api.group(id, true))
	case isGroup && r.Method == http.MethodDelete:
		api.remove(id)
		fmt.Fprintf(w, `{"type":"claude_code_rbac_group_managed_settings_deleted","rbac_group_id":%q}`, id)
	default:
		refuse(http.StatusNotFound, "not_found_error", "", "Not found")
	}
}

// run starts a provider, as Terraform does for each plan and each apply.
func (api *managedSettingsAPI) run() tfprotov6.ProviderServer {
	t, ctx := api.t, context.Background()
	t.Helper()
	srv := providerserver.NewProtocol6(internal.NewProvider("test")())()
	resp, err := srv.ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{
		Config: with(t, internal.ProviderSchema(ctx).Type().TerraformType(ctx), nil, map[string]tftypes.Value{
			"organization_id": tftypes.NewValue(tftypes.String, testOrg),
			"base_url":        tftypes.NewValue(tftypes.String, api.URL),
			"api_key":         tftypes.NewValue(tftypes.String, "sk-ant-admin-test"),
		}),
	})
	if err != nil || len(protoErrors(resp.Diagnostics)) != 0 {
		t.Fatalf("configure: %v %v", err, protoErrors(resp.Diagnostics))
	}
	api.take()
	return srv
}

// applied is what one apply of a resource leaves.
type applied struct {
	typ      tftypes.Type
	planned  map[string]tftypes.Value
	state    *tfprotov6.DynamicValue
	private  []byte
	warnings []string
}

func (a applied) attr(t *testing.T, name string) tftypes.Value {
	t.Helper()
	return attributes(t, a.typ, a.state)[name]
}

// apply plans and applies a configuration written as JSON over the prior state,
// which is nil for a create. Terraform fails an apply that returns another value
// than its plan promised, and so does this.
func (api *managedSettingsAPI) apply(srv tfprotov6.ProviderServer, typeName string, prior *applied, config string) applied {
	t, ctx := api.t, context.Background()
	t.Helper()
	typ := resourceType(t, srv, typeName)
	written := fromJSON(t, typ, config)
	priorState, proposed := null(t, typ), encode(t, typ, written)
	var priorPrivate []byte
	if prior != nil {
		configured := map[string]tftypes.Value{}
		if err := written.As(&configured); err != nil {
			t.Fatal(err)
		}
		// Terraform proposes the prior value of whatever the configuration leaves
		// out, except for an argument that the API never sets.
		set := map[string]tftypes.Value{}
		for name, v := range configured {
			if !v.IsNull() {
				set[name] = v
			}
		}
		for name, v := range attributes(t, typ, prior.state) {
			if _, ok := set[name]; !ok && (name == "betas" || name == "settings" || name == "mode") {
				set[name] = tftypes.NewValue(v.Type(), nil)
			}
		}
		priorState, proposed, priorPrivate = prior.state, with(t, typ, prior.state, set), prior.private
	}
	planned, err := srv.PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{TypeName: typeName, PriorState: priorState, ProposedNewState: proposed, Config: encode(t, typ, written), PriorPrivate: priorPrivate})
	if err != nil || len(protoErrors(planned.Diagnostics)) != 0 {
		t.Fatalf("plan: %v %v", err, protoErrors(planned.Diagnostics))
	}
	done, err := srv.ApplyResourceChange(ctx, &tfprotov6.ApplyResourceChangeRequest{TypeName: typeName, PriorState: priorState, PlannedState: planned.PlannedState, Config: encode(t, typ, written), PlannedPrivate: planned.PlannedPrivate})
	if err != nil || len(protoErrors(done.Diagnostics)) != 0 {
		t.Fatalf("apply: %v %v", err, protoErrors(done.Diagnostics))
	}
	result := applied{typ: typ, planned: attributes(t, typ, planned.PlannedState), state: done.NewState, private: done.Private, warnings: warnings(planned.Diagnostics)}
	for name, got := range attributes(t, typ, done.NewState) {
		if plan := result.planned[name]; plan.IsFullyKnown() && !plan.Equal(got) {
			t.Errorf("%s was planned as %s and is %s", name, plan, got)
		}
		if !got.IsFullyKnown() {
			t.Errorf("%s is unknown after the apply", name)
		}
	}
	return result
}

// refresh reads a resource, and returns nil when the read drops it from state.
func (api *managedSettingsAPI) refresh(srv tfprotov6.ProviderServer, typeName string, held applied) (*applied, []string) {
	t := api.t
	t.Helper()
	read, err := srv.ReadResource(context.Background(), &tfprotov6.ReadResourceRequest{TypeName: typeName, CurrentState: held.state, Private: held.private})
	if err != nil {
		t.Fatal(err)
	}
	if errs := protoErrors(read.Diagnostics); len(errs) != 0 {
		return &held, errs
	}
	if decode(t, held.typ, read.NewState).IsNull() {
		return nil, nil
	}
	held.state, held.private = read.NewState, read.Private
	return &held, nil
}

func (api *managedSettingsAPI) destroy(srv tfprotov6.ProviderServer, typeName string, held applied) {
	t := api.t
	t.Helper()
	gone, err := srv.ApplyResourceChange(context.Background(), &tfprotov6.ApplyResourceChangeRequest{TypeName: typeName, PriorState: held.state, PlannedState: null(t, held.typ), Config: null(t, held.typ), PlannedPrivate: held.private})
	if err != nil || len(protoErrors(gone.Diagnostics)) != 0 {
		t.Fatalf("destroy: %v %v", err, protoErrors(gone.Diagnostics))
	}
	if !decode(t, held.typ, gone.NewState).IsNull() {
		t.Error("the destroy left the resource in state")
	}
}

// read reads a data source whose configuration is written as JSON.
func (api *managedSettingsAPI) read(srv tfprotov6.ProviderServer, typeName, config string) map[string]tftypes.Value {
	t, ctx := api.t, context.Background()
	t.Helper()
	schemas, err := srv.GetProviderSchema(ctx, &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatal(err)
	}
	typ := schemas.DataSourceSchemas[typeName].ValueType()
	resp, err := srv.ReadDataSource(ctx, &tfprotov6.ReadDataSourceRequest{TypeName: typeName, Config: encode(t, typ, fromJSON(t, typ, config))})
	if err != nil || len(protoErrors(resp.Diagnostics)) != 0 {
		t.Fatalf("read: %v %v", err, protoErrors(resp.Diagnostics))
	}
	return attributes(t, typ, resp.State)
}

func wantSent(t *testing.T, api *managedSettingsAPI, want ...string) {
	t.Helper()
	if got := api.take(); !slices.Equal(got, want) {
		t.Errorf("the provider sent\n  %q, want\n  %q", got, want)
	}
}

// strings is a list of strings in state as a Go slice.
func stringsOf(t *testing.T, v tftypes.Value) []string {
	t.Helper()
	var elements []tftypes.Value
	if err := v.As(&elements); err != nil {
		t.Fatal(err)
	}
	out := []string{}
	for _, e := range elements {
		out = append(out, text(t, e))
	}
	return out
}

// only is the name of the one arm that a union in state holds.
func only(t *testing.T, v tftypes.Value) string {
	t.Helper()
	arms := map[string]tftypes.Value{}
	if err := v.As(&arms); err != nil {
		t.Fatal(err)
	}
	var set []string
	for name, arm := range arms {
		if !arm.IsNull() {
			set = append(set, name)
		}
	}
	slices.Sort(set)
	return strings.Join(set, ",")
}

// A group's settings are one document, sent whole on a create and on an update,
// and the values the API rewrites are planned as unknown so that an update can
// return them.
func TestGroupSettingsAreSetReadReplacedAndDeleted(t *testing.T) {
	api := newManagedSettingsAPI(t)
	srv := api.run()

	created := api.apply(srv, groupSettingsType, nil, `{"rbac_group_id": "rbac_group_a", "settings": "{\"permissions\": {\"deny\": [\"Bash(curl:*)\"]}}"}`)
	wantSent(t, api, `POST rbac_groups/rbac_group_a {"settings":{"permissions": {"deny": ["Bash(curl:*)"]}}}`)
	if got := text(t, created.attr(t, "id")); got != "rbac_group_a" {
		t.Errorf("id is %q, want the group's ID", got)
	}
	if got := only(t, created.attr(t, "rbac_group_status")); got != "active" {
		t.Errorf("rbac_group_status holds %q, want active", got)
	}
	if got := text(t, created.attr(t, "created_at")); got != "2026-10-06T00:00:01Z" {
		t.Errorf("created_at is %q", got)
	}

	refreshed, errs := api.refresh(srv, groupSettingsType, created)
	if errs != nil || refreshed == nil {
		t.Fatalf("the refresh failed or dropped the resource: %v", errs)
	}
	wantSent(t, api, "GET rbac_groups/rbac_group_a")
	if !decode(t, created.typ, refreshed.state).Equal(decode(t, created.typ, created.state)) {
		t.Errorf("the refresh changed state: %s", decode(t, created.typ, refreshed.state))
	}

	replaced := api.apply(srv, groupSettingsType, refreshed, `{"rbac_group_id": "rbac_group_a", "settings": "{\"permissions\": {\"deny\": []}}"}`)
	wantSent(t, api, `POST rbac_groups/rbac_group_a {"settings":{"permissions": {"deny": []}}}`)
	for _, name := range []string{"created_at", "updated_at", "rbac_group_status"} {
		if replaced.planned[name].IsFullyKnown() {
			t.Errorf("the update planned %s as %s, which the API can change", name, replaced.planned[name])
		}
	}
	if got := text(t, replaced.attr(t, "updated_at")); got != "2026-10-06T00:00:02Z" {
		t.Errorf("updated_at is %q, want the time of the update", got)
	}

	// A change of betas alone reaches the API with the next request, not with one of its own.
	api.apply(srv, groupSettingsType, &replaced, `{"rbac_group_id": "rbac_group_a", "settings": "{\"permissions\": {\"deny\": []}}", "betas": ["another-beta"]}`)
	wantSent(t, api)

	api.destroy(api.run(), groupSettingsType, replaced)
	wantSent(t, api, "DELETE rbac_groups/rbac_group_a")
	if len(api.groups) != 0 {
		t.Error("the group still has settings")
	}
}

// The API answers 404 for a group with no settings, and also for every request
// from an organization that the beta is not enabled for. Only the first means
// the settings are gone.
func TestOnlyTheSettingsNotFoundCodeDropsGroupSettingsFromState(t *testing.T) {
	api := newManagedSettingsAPI(t)
	srv := api.run()
	created := api.apply(srv, groupSettingsType, nil, `{"rbac_group_id": "rbac_group_a", "settings": "{}"}`)

	api.disabled = true
	if _, errs := api.refresh(srv, groupSettingsType, created); len(errs) != 1 {
		t.Errorf("a 404 without the code reported %v, want one error", errs)
	}
	api.disabled = false

	api.remove("rbac_group_a")
	if left, errs := api.refresh(srv, groupSettingsType, created); errs != nil || left != nil {
		t.Errorf("settings deleted outside Terraform: errors %v, still in state: %v", errs, left != nil)
	}
	// The destroy of settings that are already gone succeeds.
	api.destroy(api.run(), groupSettingsType, created)
}

func TestGroupSettingsImportByGroupID(t *testing.T) {
	api := newManagedSettingsAPI(t)
	api.store("rbac_group_a", `{"model":"claude-opus-5-5"}`)
	srv := api.run()

	imported, err := srv.ImportResourceState(context.Background(), &tfprotov6.ImportResourceStateRequest{TypeName: groupSettingsType, ID: "rbac_group_a"})
	if err != nil || len(protoErrors(imported.Diagnostics)) != 0 {
		t.Fatalf("import: %v %v", err, protoErrors(imported.Diagnostics))
	}
	wantSent(t, api, "GET rbac_groups/rbac_group_a")
	got := attributes(t, resourceType(t, srv, groupSettingsType), imported.ImportedResources[0].State)
	if text(t, got["id"]) != "rbac_group_a" || text(t, got["rbac_group_id"]) != "rbac_group_a" || text(t, got["settings"]) != `{"model":"claude-opus-5-5"}` {
		t.Errorf("imported %v", got)
	}
}

// The organization has one default document. A destroy clears it with null,
// because an empty object would store an empty document.
func TestDefaultSettingsAreSetReadAndCleared(t *testing.T) {
	api := newManagedSettingsAPI(t)
	srv := api.run()

	created := api.apply(srv, defaultType, nil, `{"settings": "{\"permissions\": {}}"}`)
	wantSent(t, api, `POST rbac_group_default {"settings":{"permissions": {}}}`)
	if got := text(t, created.attr(t, "updated_at")); got != "2026-10-06T00:00:01Z" {
		t.Errorf("updated_at is %q", got)
	}

	replaced := api.apply(srv, defaultType, &created, `{"settings": "{\"permissions\": {\"deny\": []}}"}`)
	wantSent(t, api, `POST rbac_group_default {"settings":{"permissions": {"deny": []}}}`)
	if replaced.planned["updated_at"].IsFullyKnown() {
		t.Errorf("the update planned updated_at as %s", replaced.planned["updated_at"])
	}

	api.destroy(api.run(), defaultType, replaced)
	wantSent(t, api, `POST rbac_group_default {"settings":null}`)
	if api.fallback != nil {
		t.Error("the default settings are still set")
	}
}

// The API answers 200 whether or not default settings are set, and `settings`
// is also null for a document it can no longer read. Only a null `updated_at`
// says that none are set.
func TestDefaultSettingsClearedOutsideTerraformLeaveState(t *testing.T) {
	api := newManagedSettingsAPI(t)
	srv := api.run()
	created := api.apply(srv, defaultType, nil, `{"settings": "{}"}`)

	api.fallback.document = "null"
	unreadable, errs := api.refresh(srv, defaultType, created)
	if errs != nil || unreadable == nil {
		t.Fatalf("a document that cannot be read: errors %v, still in state: %v", errs, unreadable != nil)
	}
	if got := unreadable.attr(t, "settings"); !got.IsNull() {
		t.Errorf("settings is %s, want null so that the next plan replaces the document", got)
	}

	api.fallback = nil
	if left, errs := api.refresh(srv, defaultType, created); errs != nil || left != nil {
		t.Errorf("cleared default settings: errors %v, still in state: %v", errs, left != nil)
	}
}

// Renaming the resource without a moved block creates the new address and
// destroys the old one in one apply. The destroy must not clear the document
// that the create just stored.
func TestRenamedDefaultSettingsAreNotCleared(t *testing.T) {
	api := newManagedSettingsAPI(t)
	old := api.apply(api.run(), defaultType, nil, `{"settings": "{\"a\": 1}"}`)

	srv := api.run()
	api.apply(srv, defaultType, nil, `{"settings": "{\"a\": 1}"}`)
	api.destroy(srv, defaultType, old)
	wantSent(t, api, `POST rbac_group_default {"settings":{"a": 1}}`)
	if api.fallback == nil {
		t.Error("the rename cleared the default settings")
	}
}

// The API takes a new order only with the version of the order it replaces, so
// the provider reads the version before each write of the order.
func TestConfigurationWritesTheOrderWithTheVersionItJustRead(t *testing.T) {
	api := newManagedSettingsAPI(t)
	api.store("rbac_group_a", `{}`)
	api.store("rbac_group_b", `{}`)
	srv := api.run()

	created := api.apply(srv, configurationType, nil, `{"mode": {"rbac_groups": {}}, "rbac_group_order": ["rbac_group_b", "rbac_group_a"]}`)
	wantSent(t, api,
		"GET configuration",
		`POST configuration {"mode":{"type":"rbac_groups"},"rbac_group_order":["rbac_group_b","rbac_group_a"],"rbac_group_order_version":"v2"}`,
	)
	if got := text(t, created.attr(t, "rbac_group_order_version")); got != "v3" {
		t.Errorf("rbac_group_order_version is %q, want the new order's", got)
	}
	if got := only(t, created.attr(t, "mode")); got != "rbac_groups" {
		t.Errorf("mode holds %q", got)
	}
	if !slices.Contains(created.warnings, "Resource Destruction Considerations") {
		t.Errorf("the create warned %q, want the note about destroying", created.warnings)
	}

	// Settings stored elsewhere join the end of the order, which the refresh shows.
	api.store("rbac_group_c", `{}`)
	refreshed, errs := api.refresh(srv, configurationType, created)
	if errs != nil || refreshed == nil {
		t.Fatal(errs)
	}
	if got, want := stringsOf(t, refreshed.attr(t, "rbac_group_order")), []string{"rbac_group_b", "rbac_group_a", "rbac_group_c"}; !slices.Equal(got, want) {
		t.Errorf("the refresh read the order %q, want %q", got, want)
	}
}

// Between the read of the version and the write, another write can change the
// order. The API answers 409, and only a new read can make the write succeed.
func TestConfigurationReadsTheVersionAgainAfterAConflict(t *testing.T) {
	api := newManagedSettingsAPI(t)
	api.store("rbac_group_a", `{}`)
	api.store("rbac_group_b", `{}`)
	srv := api.run()
	api.afterRead = func() { api.order, api.version = []string{"rbac_group_b", "rbac_group_a"}, api.version+1 }

	created := api.apply(srv, configurationType, nil, `{"mode": {"organization": {}}, "rbac_group_order": ["rbac_group_a", "rbac_group_b"]}`)
	wantSent(t, api,
		"GET configuration",
		`POST configuration {"mode":{"type":"organization"},"rbac_group_order":["rbac_group_a","rbac_group_b"],"rbac_group_order_version":"v2"}`,
		"GET configuration",
		`POST configuration {"mode":{"type":"organization"},"rbac_group_order":["rbac_group_a","rbac_group_b"],"rbac_group_order_version":"v3"}`,
	)
	if got, want := stringsOf(t, created.attr(t, "rbac_group_order")), []string{"rbac_group_a", "rbac_group_b"}; !slices.Equal(got, want) {
		t.Errorf("the order is %q, want %q", got, want)
	}
}

// Without rbac_group_order the provider sends the mode alone and keeps the
// API's order. That order can differ from state's after the write, so an update
// plans it as unknown.
func TestConfigurationWithoutAnOrderSendsTheModeAlone(t *testing.T) {
	api := newManagedSettingsAPI(t)
	api.store("rbac_group_a", `{}`)
	srv := api.run()

	created := api.apply(srv, configurationType, nil, `{"mode": {"organization": {}}}`)
	wantSent(t, api, `POST configuration {"mode":{"type":"organization"}}`)
	if got, want := stringsOf(t, created.attr(t, "rbac_group_order")), []string{"rbac_group_a"}; !slices.Equal(got, want) {
		t.Errorf("the order is %q, want the API's %q", got, want)
	}
	if got := created.attr(t, "mode_updated_at"); !got.IsNull() {
		t.Errorf("mode_updated_at is %s, want null for a mode that never changed", got)
	}

	api.store("rbac_group_b", `{}`)
	switched := api.apply(srv, configurationType, &created, `{"mode": {"rbac_groups": {}}}`)
	wantSent(t, api, `POST configuration {"mode":{"type":"rbac_groups"}}`)
	if switched.planned["rbac_group_order"].IsFullyKnown() {
		t.Errorf("the update planned the order as %s, which the API can change", switched.planned["rbac_group_order"])
	}
	if got, want := stringsOf(t, switched.attr(t, "rbac_group_order")), []string{"rbac_group_a", "rbac_group_b"}; !slices.Equal(got, want) {
		t.Errorf("the order is %q, want the API's %q", got, want)
	}
	if got := text(t, switched.attr(t, "mode_updated_at")); got == "null" {
		t.Error("mode_updated_at is null after a change of mode")
	}

	api.destroy(api.run(), configurationType, switched)
	wantSent(t, api)
	if api.mode != "rbac_groups" {
		t.Errorf("the destroy changed the mode to %q", api.mode)
	}
}

// An empty order is the right one for an organization where no group has
// settings, and it needs the version like any other.
func TestConfigurationSendsAnEmptyOrder(t *testing.T) {
	api := newManagedSettingsAPI(t)
	created := api.apply(api.run(), configurationType, nil, `{"mode": {"organization": {}}, "rbac_group_order": []}`)
	wantSent(t, api,
		"GET configuration",
		`POST configuration {"mode":{"type":"organization"},"rbac_group_order":[],"rbac_group_order_version":"v0"}`,
	)
	if got := stringsOf(t, created.attr(t, "rbac_group_order")); len(got) != 0 {
		t.Errorf("the order is %q, want an empty list", got)
	}
}

func TestConfigurationModeTakesExactlyOneArm(t *testing.T) {
	api := newManagedSettingsAPI(t)
	srv := api.run()
	typ := resourceType(t, srv, configurationType)
	for config, valid := range map[string]bool{
		`{"mode": {"organization": {}}}`:                    true,
		`{"mode": {"rbac_groups": {}}}`:                     true,
		`{"mode": {}}`:                                      false,
		`{"mode": {"organization": {}, "rbac_groups": {}}}`: false,
	} {
		resp, err := srv.ValidateResourceConfig(context.Background(), &tfprotov6.ValidateResourceConfigRequest{TypeName: configurationType, Config: encode(t, typ, fromJSON(t, typ, config))})
		if err != nil {
			t.Fatal(err)
		}
		if got := len(protoErrors(resp.Diagnostics)) == 0; got != valid {
			t.Errorf("%s: valid is %v, want %v: %v", config, got, valid, protoErrors(resp.Diagnostics))
		}
	}
}

func TestManagedSettingsDataSources(t *testing.T) {
	api := newManagedSettingsAPI(t)
	api.pageSize = 2
	for _, id := range []string{"rbac_group_a", "rbac_group_b", "rbac_group_c"} {
		api.store(id, fmt.Sprintf(`{"for":%q}`, id))
	}
	api.fallback = &storedSettings{document: `{"for":"everyone else"}`, updatedAt: api.now()}
	api.mode, api.modeUpdatedAt = "rbac_groups", api.now()
	srv := api.run()

	configuration := api.read(srv, configurationType, `{}`)
	wantSent(t, api, "GET configuration")
	if got, want := stringsOf(t, configuration["rbac_group_order"]), []string{"rbac_group_a", "rbac_group_b", "rbac_group_c"}; !slices.Equal(got, want) || only(t, configuration["mode"]) != "rbac_groups" || text(t, configuration["rbac_group_order_version"]) != "v3" {
		t.Errorf("the configuration read %v", configuration)
	}

	fallback := api.read(srv, defaultType, `{}`)
	wantSent(t, api, "GET rbac_group_default")
	if got := text(t, fallback["settings"]); got != `{"for":"everyone else"}` {
		t.Errorf("the default settings read %q", got)
	}

	group := api.read(srv, groupSettingsType, `{"rbac_group_id": "rbac_group_b"}`)
	wantSent(t, api, "GET rbac_groups/rbac_group_b")
	if text(t, group["settings"]) != `{"for":"rbac_group_b"}` || only(t, group["rbac_group_status"]) != "active" {
		t.Errorf("the group's settings read %v", group)
	}

	listed := func(items tftypes.Value) []string {
		var elements []tftypes.Value
		if err := items.As(&elements); err != nil {
			t.Fatal(err)
		}
		ids := []string{}
		for _, e := range elements {
			item := map[string]tftypes.Value{}
			if err := e.As(&item); err != nil {
				t.Fatal(err)
			}
			if only(t, item["rbac_group_status"]) != "active" {
				t.Errorf("an item's status holds %q", only(t, item["rbac_group_status"]))
			}
			ids = append(ids, text(t, item["rbac_group_id"]))
		}
		return ids
	}
	if got, want := listed(api.read(srv, groupsListType, `{}`)["items"]), []string{"rbac_group_a", "rbac_group_b", "rbac_group_c"}; !slices.Equal(got, want) {
		t.Errorf("the list read %q, want %q", got, want)
	}
	wantSent(t, api, "GET rbac_groups", "GET rbac_groups?page=from_2")
	if got, want := listed(api.read(srv, groupsListType, `{"max_items": 1}`)["items"]), []string{"rbac_group_a"}; !slices.Equal(got, want) {
		t.Errorf("the list with max_items read %q, want %q", got, want)
	}
	wantSent(t, api, "GET rbac_groups")
}
