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

	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// groupMembersAPI is the real provider, configured for an API whose one group,
// rbac_group_01, has three members that it lists in two pages. It records the
// list requests it gets.
func groupMembersAPI(t *testing.T) (tfprotov6.ProviderServer, func() []string) {
	t.Helper()
	isolateEnv(t)
	member := func(n string) string {
		return `{"type":"rbac_group_member","rbac_group_id":"rbac_group_01","user_id":"user_0` + n + `","email":"member` + n + `@example.com","created_at":"2026-01-0` + n + `T00:00:00Z"}`
	}
	pages := map[string]string{
		"":       `{"data":[` + member("1") + `,` + member("2") + `],"next_page":"page_2"}`,
		"page_2": `{"data":[` + member("3") + `],"next_page":null}`,
	}
	var mu sync.Mutex
	var requests []string
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "application/json")
		w.Header().Set("anthropic-organization-id", testOrg)
		switch r.URL.Path {
		case "/v1/organizations/me":
			_, _ = w.Write([]byte(`{"id":"` + testOrg + `","type":"organization"}`))
		case "/v1/organizations/rbac_groups/rbac_group_01/members":
			mu.Lock()
			requests = append(requests, r.Method+" "+r.URL.RequestURI())
			mu.Unlock()
			_, _ = w.Write([]byte(pages[r.URL.Query().Get("page")]))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"type":"error","error":{"type":"not_found_error","message":"RBAC Group not found."}}`))
		}
	}))
	t.Cleanup(api.Close)
	return (&workspaceAPI{Server: api}).block(t, "sk-ant-admin01-test", ""), func() []string {
		mu.Lock()
		defer mu.Unlock()
		return slices.Clone(requests)
	}
}

// readGroupMembers reads anthropic_rbac_group_members with the given arguments.
func readGroupMembers(t *testing.T, srv tfprotov6.ProviderServer, config map[string]tftypes.Value) (tftypes.Type, *tfprotov6.ReadDataSourceResponse) {
	t.Helper()
	const typeName = "anthropic_rbac_group_members"
	ctx := context.Background()
	schemas, err := srv.GetProviderSchema(ctx, &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatal(err)
	}
	schema, ok := schemas.DataSourceSchemas[typeName]
	if !ok {
		t.Fatalf("the provider has no %s data source", typeName)
	}
	typ := schema.ValueType()
	resp, err := srv.ReadDataSource(ctx, &tfprotov6.ReadDataSourceRequest{TypeName: typeName, Config: with(t, typ, nil, config)})
	if err != nil {
		t.Fatal(err)
	}
	return typ, resp
}

// groupMemberItems is the items of a read that succeeded.
func groupMemberItems(t *testing.T, typ tftypes.Type, resp *tfprotov6.ReadDataSourceResponse) []map[string]tftypes.Value {
	t.Helper()
	if errs := protoErrors(resp.Diagnostics); len(errs) != 0 {
		t.Fatalf("read failed: %v", errs)
	}
	var items []tftypes.Value
	if err := attributes(t, typ, resp.State)["items"].As(&items); err != nil {
		t.Fatal(err)
	}
	var out []map[string]tftypes.Value
	for _, item := range items {
		attrs := map[string]tftypes.Value{}
		if err := item.As(&attrs); err != nil {
			t.Fatal(err)
		}
		out = append(out, attrs)
	}
	return out
}

// The members come from every page of the group's member list, in the API's
// order, each with what the API says about it.
func TestGroupMembersListsEveryPage(t *testing.T) {
	srv, requests := groupMembersAPI(t)
	typ, resp := readGroupMembers(t, srv, map[string]tftypes.Value{
		"rbac_group_id": tftypes.NewValue(tftypes.String, "rbac_group_01"),
	})
	items := groupMemberItems(t, typ, resp)

	var users []string
	for _, item := range items {
		users = append(users, text(t, item["user_id"]))
	}
	if want := []string{"user_01", "user_02", "user_03"}; !slices.Equal(users, want) {
		t.Fatalf("items holds %v, want %v", users, want)
	}
	last := items[2]
	for name, want := range map[string]string{
		"email":         "member3@example.com",
		"rbac_group_id": "rbac_group_01",
		"created_at":    "2026-01-03T00:00:00Z",
	} {
		if got := text(t, last[name]); got != want {
			t.Errorf("%s is %q, want %q", name, got, want)
		}
	}

	want := []string{
		"GET /v1/organizations/rbac_groups/rbac_group_01/members?limit=1000",
		"GET /v1/organizations/rbac_groups/rbac_group_01/members?limit=1000&page=page_2",
	}
	if got := requests(); !slices.Equal(got, want) {
		t.Errorf("requests were %v, want %v", got, want)
	}
}

// max_items cuts the list short, and the pages after the one that fills it are
// not asked for.
func TestGroupMembersStopsAtMaxItems(t *testing.T) {
	srv, requests := groupMembersAPI(t)
	typ, resp := readGroupMembers(t, srv, map[string]tftypes.Value{
		"rbac_group_id": tftypes.NewValue(tftypes.String, "rbac_group_01"),
		"max_items":     tftypes.NewValue(tftypes.Number, 1),
	})
	items := groupMemberItems(t, typ, resp)
	if len(items) != 1 || text(t, items[0]["user_id"]) != "user_01" {
		t.Errorf("items holds %d members, want only user_01", len(items))
	}
	if got := requests(); len(got) != 1 {
		t.Errorf("requests were %v, want only the first page", got)
	}
}

// A group that does not exist is an error, not an empty list: a configuration
// that grants access to a group's members must not read a typo as "nobody".
func TestGroupMembersOfAMissingGroupIsAnError(t *testing.T) {
	srv, _ := groupMembersAPI(t)
	_, resp := readGroupMembers(t, srv, map[string]tftypes.Value{
		"rbac_group_id": tftypes.NewValue(tftypes.String, "rbac_group_missing"),
	})
	if errs := protoErrors(resp.Diagnostics); len(errs) != 1 {
		t.Fatalf("errors are %v, want one", errs)
	}
	for _, d := range resp.Diagnostics {
		if d.Severity == tfprotov6.DiagnosticSeverityError && !strings.Contains(d.Summary+"\n"+d.Detail, "RBAC Group not found.") {
			t.Errorf("the error is %q: %q, want the API's own message in it", d.Summary, d.Detail)
		}
	}
}
