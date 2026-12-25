// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package internal_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/anthropics/terraform-provider-anthropic/internal"
)

// takenOver lists the types whose create returns the existing object. state is
// that object as the old resource holds it, and other is a second object that
// the create does not return.
var takenOver = []struct{ typeName, config, answer, state, other string }{
	{
		typeName: "anthropic_beta_spend_limit",
		config:   `{"amount": "50000", "scope": {"user": {"user_id": "user_a"}}}`,
		answer:   `{"id": "spl_1", "amount": "50000", "period": "monthly", "scope": {"type": "user", "user_id": "user_a"}}`,
		state:    `{"id": "spl_1", "amount": "50000", "period": "monthly", "scope": {"user": {"user_id": "user_a"}}}`,
		other:    `{"id": "spl_2", "amount": "50000", "period": "weekly", "scope": {"user": {"user_id": "user_a"}}}`,
	},
	{
		typeName: "anthropic_workspace_service_account",
		config:   `{"workspace_id": "wrkspc_1", "service_account_id": "svac_1", "workspace_role": "workspace_user"}`,
		answer:   `{"workspace_id": "wrkspc_1", "service_account_id": "svac_1", "workspace_role": "workspace_user"}`,
		state:    `{"id": "svac_1", "workspace_id": "wrkspc_1", "service_account_id": "svac_1", "workspace_role": "workspace_user"}`,
		other:    `{"id": "svac_1", "workspace_id": "wrkspc_2", "service_account_id": "svac_1", "workspace_role": "workspace_user"}`,
	},
	{
		typeName: "anthropic_federation_rule_workspace",
		config:   `{"federation_rule_id": "fdrl_1", "workspace_id": "wrkspc_1"}`,
		answer:   `{"federation_rule_id": "fdrl_1", "workspace_id": "wrkspc_1"}`,
		state:    `{"id": "wrkspc_1", "federation_rule_id": "fdrl_1", "workspace_id": "wrkspc_1"}`,
		other:    `{"id": "wrkspc_1", "federation_rule_id": "fdrl_2", "workspace_id": "wrkspc_1"}`,
	},
	{
		typeName: "anthropic_beta_claude_tag_bundle_target",
		config:   `{"bundle_id": "capp_1", "type": "slack_channel", "slack_channel_id": "slch_1"}`,
		answer:   `{"id": "btgt_1", "bundle_id": "capp_1", "type": "slack_channel", "slack_channel_id": "slch_1"}`,
		state:    `{"id": "btgt_1", "bundle_id": "capp_1", "type": "slack_channel", "slack_channel_id": "slch_1"}`,
		other:    `{"id": "btgt_2", "bundle_id": "capp_1", "type": "slack_channel", "slack_channel_id": "slch_2"}`,
	},
	{
		typeName: "anthropic_beta_claude_code_managed_settings_rbac_group",
		config:   `{"rbac_group_id": "rbac_group_1", "settings": "{\"permissions\": {}}"}`,
		answer:   `{"rbac_group_id": "rbac_group_1", "settings": {"permissions": {}}, "rbac_group_status": {"type": "active"}, "created_at": "2026-10-06T00:00:00Z", "updated_at": "2026-10-06T00:00:00Z"}`,
		state:    `{"id": "rbac_group_1", "rbac_group_id": "rbac_group_1", "settings": "{\"permissions\": {}}"}`,
		other:    `{"id": "rbac_group_2", "rbac_group_id": "rbac_group_2", "settings": "{\"permissions\": {}}"}`,
	},
	{
		typeName: "anthropic_beta_claude_tag_slack_channel",
		config:   `{"slack": {"workspace_id": "T1", "channel_id": "C1"}, "settings": {"enabled": false}}`,
		answer:   `{"id": "slch_1", "slack": {"workspace_id": "T1", "channel_id": "C1"}, "settings": {"enabled": false}}`,
		state:    `{"id": "slch_1", "slack": {"workspace_id": "T1", "channel_id": "C1"}, "settings": {"enabled": false}, "deletion_protection": false}`,
		other:    `{"id": "slch_2", "slack": {"workspace_id": "T1", "channel_id": "C2"}, "settings": {"enabled": false}, "deletion_protection": false}`,
	},
}

// Renaming a resource without a moved block creates the new address and deletes
// the old one side by side, and create_before_destroy deletes last. The delete
// must not remove the object that the create returned.
func TestADeleteLeavesWhatACreateTookOver(t *testing.T) {
	for _, tc := range takenOver {
		for _, run := range []struct {
			name  string
			steps func(api *takeoverAPI)
			want  []string
		}{
			{"create, then delete", func(api *takeoverAPI) {
				apply := api.run()
				api.create(apply, tc.config)
				api.delete(apply, tc.state, nil)
			}, []string{"POST"}},
			{"delete during the create", func(api *takeoverAPI) {
				apply := api.run()
				var deleted sync.WaitGroup
				api.beforePost = func() {
					deleted.Go(func() { api.delete(apply, tc.state, nil) })
					time.Sleep(100 * time.Millisecond)
				}
				api.create(apply, tc.config)
				deleted.Wait()
			}, []string{"POST"}},
			{"delete, then create", func(api *takeoverAPI) {
				apply := api.run()
				api.delete(apply, tc.state, nil)
				api.create(apply, tc.config)
			}, []string{"DELETE", "POST"}},
			{"create, then delete another object", func(api *takeoverAPI) {
				apply := api.run()
				api.create(apply, tc.config)
				api.delete(apply, tc.other, nil)
			}, []string{"POST", "DELETE"}},
			{"create, then delete in a later apply", func(api *takeoverAPI) {
				api.create(api.run(), tc.config)
				api.delete(api.run(), tc.state, nil)
			}, []string{"POST", "DELETE"}},
			{"create, then delete a resource from an earlier apply", func(api *takeoverAPI) {
				old := api.create(api.run(), tc.config)
				apply := api.run()
				api.create(apply, tc.config)
				api.delete(apply, tc.state, old)
			}, []string{"POST", "POST"}},
			// `terraform test` keeps a provider that the test file configures for every run and the teardown.
			{"one provider: create, then destroy", func(api *takeoverAPI) {
				srv := api.run()
				api.delete(srv, tc.state, api.create(srv, tc.config))
			}, []string{"POST", "DELETE"}},
			{"one provider: create, rename, then destroy", func(api *takeoverAPI) {
				srv := api.run()
				old := api.create(srv, tc.config)
				renamed := api.create(srv, tc.config)
				api.delete(srv, tc.state, old)
				if slices.Contains(api.methods, "DELETE") {
					api.t.Error("the rename deleted the object")
				}
				api.delete(srv, tc.state, renamed)
			}, []string{"POST", "POST", "DELETE"}},
			{"one provider: a delete clears the record", func(api *takeoverAPI) {
				srv := api.run()
				api.delete(srv, tc.state, api.create(srv, tc.config))
				api.delete(srv, tc.state, nil)
			}, []string{"POST", "DELETE", "DELETE"}},
			{"one provider: create, import, then destroy", func(api *takeoverAPI) {
				srv := api.run()
				api.create(srv, tc.config)
				api.read(srv, tc.state)
				api.delete(srv, tc.state, nil)
			}, []string{"POST", "DELETE"}},
		} {
			t.Run(tc.typeName+"/"+run.name, func(t *testing.T) {
				api := newTakeoverAPI(t, tc.typeName, tc.answer)
				run.steps(api)
				if !slices.Equal(api.methods, run.want) {
					t.Errorf("the provider sent %q, want %q", api.methods, run.want)
				}
			})
		}
	}
}

// takeoverAPI answers with the same object each time, and records the writes.
type takeoverAPI struct {
	*httptest.Server
	t          *testing.T
	typeName   string
	beforePost func()
	mu         sync.Mutex
	methods    []string
}

func newTakeoverAPI(t *testing.T, typeName, answer string) *takeoverAPI {
	isolateEnv(t)
	api := &takeoverAPI{t: t, typeName: typeName, beforePost: func() {}}
	api.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "application/json")
		w.Header().Set("anthropic-organization-id", testOrg)
		if r.Method == http.MethodGet {
			// One answer serves a read by ID and a read from a list.
			_, _ = w.Write([]byte(strings.TrimSuffix(answer, "}") + `,"data":[` + answer + `]}`))
			return
		}
		if r.Method == http.MethodPost {
			api.beforePost()
		}
		api.mu.Lock()
		api.methods = append(api.methods, r.Method)
		api.mu.Unlock()
		_, _ = w.Write([]byte(answer))
	}))
	t.Cleanup(api.Close)
	return api
}

// run starts a provider, as Terraform does for each apply.
func (api *takeoverAPI) run() tfprotov6.ProviderServer {
	t, ctx := api.t, context.Background()
	srv := providerserver.NewProtocol6(internal.NewProvider("test")())()
	resp, err := srv.ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{
		Config: with(t, internal.ProviderSchema(ctx).Type().TerraformType(ctx), nil, map[string]tftypes.Value{
			"organization_id": tftypes.NewValue(tftypes.String, testOrg),
			"base_url":        tftypes.NewValue(tftypes.String, api.URL),
			"auth_token":      tftypes.NewValue(tftypes.String, "token"),
		}),
	})
	if err != nil || len(protoErrors(resp.Diagnostics)) != 0 {
		t.Fatalf("configure: %v %v", err, protoErrors(resp.Diagnostics))
	}
	return srv
}

// create returns the new resource's private state.
func (api *takeoverAPI) create(srv tfprotov6.ProviderServer, src string) []byte {
	t, ctx := api.t, context.Background()
	typ := resourceType(t, srv, api.typeName)
	config := encode(t, typ, fromJSON(t, typ, src))
	planned, err := srv.PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{TypeName: api.typeName, PriorState: null(t, typ), ProposedNewState: config, Config: config})
	if err != nil || len(protoErrors(planned.Diagnostics)) != 0 {
		t.Fatalf("plan: %v %v", err, protoErrors(planned.Diagnostics))
	}
	created, err := srv.ApplyResourceChange(ctx, &tfprotov6.ApplyResourceChangeRequest{TypeName: api.typeName, PriorState: null(t, typ), PlannedState: planned.PlannedState, Config: config})
	if err != nil || len(protoErrors(created.Diagnostics)) != 0 {
		t.Fatalf("create: %v %v", err, protoErrors(created.Diagnostics))
	}
	return created.Private
}

func (api *takeoverAPI) read(srv tfprotov6.ProviderServer, src string) {
	t := api.t
	typ := resourceType(t, srv, api.typeName)
	read, err := srv.ReadResource(context.Background(), &tfprotov6.ReadResourceRequest{TypeName: api.typeName, CurrentState: encode(t, typ, fromJSON(t, typ, src))})
	if err != nil || len(read.Diagnostics) != 0 {
		t.Fatalf("read: %v %v", err, read.Diagnostics)
	}
}

// delete may run beside a create, so it reports a failure without stopping the test.
func (api *takeoverAPI) delete(srv tfprotov6.ProviderServer, src string, private []byte) {
	t := api.t
	typ := resourceType(t, srv, api.typeName)
	deleted, err := srv.ApplyResourceChange(context.Background(), &tfprotov6.ApplyResourceChangeRequest{TypeName: api.typeName, PriorState: encode(t, typ, fromJSON(t, typ, src)), PlannedState: null(t, typ), Config: null(t, typ), PlannedPrivate: private})
	if err != nil || len(protoErrors(deleted.Diagnostics)) != 0 {
		t.Errorf("delete: %v %v", err, protoErrors(deleted.Diagnostics))
	} else if !decode(t, typ, deleted.NewState).IsNull() {
		t.Error("the delete left the resource in state")
	}
}

// A change of type replaces the target, so a spelling that the API refuses has
// to fail before the apply. It must pass validation, which a destroy also runs.
func TestABundleTargetTypeMustBeLowerCase(t *testing.T) {
	const typeName = "anthropic_beta_claude_tag_bundle_target"
	for _, tc := range []struct {
		value string
		valid bool
	}{
		{"slack_channel", true},
		{"SLACK_CHANNEL", false},
		{"Slack_Channel", false},
		{"\u017flack_channel", false}, // a long s: lower case already, and equal to "s" when case is ignored
	} {
		t.Run(tc.value, func(t *testing.T) {
			srv := newTakeoverAPI(t, typeName, `{"id": "btgt_1"}`).run()
			typ := resourceType(t, srv, typeName)
			config := fromJSON(t, typ, `{"bundle_id": "capp_1", "type": "`+tc.value+`", "slack_channel_id": "slch_1"}`)
			validated, err := srv.ValidateResourceConfig(context.Background(), &tfprotov6.ValidateResourceConfigRequest{TypeName: typeName, Config: encode(t, typ, config)})
			if err != nil || len(protoErrors(validated.Diagnostics)) != 0 {
				t.Fatalf("validate: %v %v", err, protoErrors(validated.Diagnostics))
			}
			destroy, err := srv.PlanResourceChange(context.Background(), &tfprotov6.PlanResourceChangeRequest{TypeName: typeName, PriorState: encode(t, typ, config), ProposedNewState: null(t, typ), Config: null(t, typ)})
			if err != nil || len(protoErrors(destroy.Diagnostics)) != 0 {
				t.Fatalf("plan the destroy: %v %v", err, protoErrors(destroy.Diagnostics))
			}
			resp, err := srv.PlanResourceChange(context.Background(), &tfprotov6.PlanResourceChangeRequest{TypeName: typeName, PriorState: null(t, typ), ProposedNewState: encode(t, typ, config), Config: encode(t, typ, config)})
			if err != nil {
				t.Fatal(err)
			}
			if valid := len(protoErrors(resp.Diagnostics)) == 0; valid != tc.valid {
				t.Errorf("valid = %t, want %t: %v", valid, tc.valid, protoErrors(resp.Diagnostics))
			}
			if !tc.valid && !slices.ContainsFunc(resp.Diagnostics, func(d *tfprotov6.Diagnostic) bool { return strings.Contains(d.Detail, `"slack_channel"`) }) {
				t.Error("no error gives the spelling to write")
			}
		})
	}
}

// A type from another resource may not be known until the apply.
func TestAnUnknownBundleTargetTypePassesThePlan(t *testing.T) {
	const typeName = "anthropic_beta_claude_tag_bundle_target"
	srv := newTakeoverAPI(t, typeName, `{"id": "btgt_1"}`).run()
	typ := resourceType(t, srv, typeName)
	var attrs map[string]tftypes.Value
	if err := fromJSON(t, typ, `{"bundle_id": "capp_1", "slack_channel_id": "slch_1"}`).As(&attrs); err != nil {
		t.Fatal(err)
	}
	attrs["type"] = tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
	config := encode(t, typ, tftypes.NewValue(typ, attrs))
	resp, err := srv.PlanResourceChange(context.Background(), &tfprotov6.PlanResourceChangeRequest{TypeName: typeName, PriorState: null(t, typ), ProposedNewState: config, Config: config})
	if err != nil || len(protoErrors(resp.Diagnostics)) != 0 {
		t.Fatalf("plan: %v %v", err, protoErrors(resp.Diagnostics))
	}
}
