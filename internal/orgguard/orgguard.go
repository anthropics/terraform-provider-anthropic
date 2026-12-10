// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Package orgguard pins the provider to one Anthropic organization: the user
// names the organization they intend to manage, the provider asks the API
// which organization the credentials actually belong to, and refuses to plan
// or apply anything on a mismatch, and reports the organization id so every
// plan says where it is about to act. A configuration can also pin the
// workspace: the same response names the workspace the credentials act in, and
// CheckWorkspace refuses any other.
package orgguard

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

const (
	// orgIDHeader carries the credential's organization UUID on every
	// authenticated API response, and workspaceIDHeader the workspace it
	// resolved to; probePath is a cheap authenticated request made only to
	// read them. The probe rejects Admin API keys, and personal and service
	// account keys that aren't scoped to a workspace, so organizationProbePath
	// identifies those instead. A key that starts with adminAPIKeyPrefix skips
	// the probe.
	orgIDHeader           = "anthropic-organization-id"
	workspaceIDHeader     = "anthropic-workspace-id"
	probePath             = "v1/models?limit=1"
	organizationProbePath = "v1/organizations/me"
	adminAPIKeyPrefix     = "sk-ant-admin"

	// noWorkspaceKeyRefusal is part of the documented message of the 400 the API
	// sends for a key that isn't scoped to a workspace. The body has no code
	// to read instead.
	noWorkspaceKeyRefusal = "not scoped to a workspace"

	// Unchecked is the organization_id value that turns the check off: the
	// provider then neither asks the API which organization the credentials
	// belong to nor refuses any, and acts on whatever they can reach. It is an
	// explicit opt-out written in the configuration (never inferred, never
	// read from the environment), and every run says the check is off. Only
	// this exact text counts, so a search for it finds every block that opts out.
	Unchecked = "unchecked"
)

// CredentialKind is what the client authenticates with. The request cannot show
// it: every kind goes out as a bearer credential.
type CredentialKind int

const (
	// Token is a login or federation token, or a credential the SDK found itself.
	Token CredentialKind = iota
	// APIKey is an API key whose text does not say what it can reach.
	APIKey
	// AdminKey is an API key whose text says it is an Admin API key.
	AdminKey
)

// KeyKind classifies an API key by its text.
func KeyKind(key string) CredentialKind {
	if strings.HasPrefix(key, adminAPIKeyPrefix) {
		return AdminKey
	}
	return APIKey
}

// Identity is the organization the credentials resolve to.
type Identity struct {
	// ID is the organization UUID — or Unchecked, when the configuration
	// turned the check off and no organization was looked up.
	ID string
	// WorkspaceID is the workspace the credentials act in (`wrkspc_…`), or
	// empty when the response named none. For an `org:admin` token it is the
	// workspace the token is tied to, or else the default one.
	WorkspaceID string
	// OrganizationScoped is true when only the Admin API accepts the
	// credentials: an Admin API key, an `org:admin` login or federation token,
	// or a personal or service account key that isn't scoped to a workspace.
	// A run with such credentials acts on the whole organization.
	OrganizationScoped bool
	// AdminAPIKey is true when organization-scoped credentials are an Admin API
	// key rather than a token. The API rejects an Admin API key for service
	// accounts and federation, but accepts an `org:admin` token for them.
	AdminAPIKey bool
	// NoWorkspaceKey is true when organization-scoped credentials are a personal
	// or service account key that isn't scoped to a workspace. The role of the
	// user or service account it is linked to decides what it can reach.
	NoWorkspaceKey bool
}

// Credential names the kind of organization-scoped credential in messages.
func (i Identity) Credential() string {
	switch {
	case i.AdminAPIKey:
		return "an Admin API key"
	case i.NoWorkspaceKey:
		return "a personal or service account key that isn't scoped to a workspace"
	}
	return "an `org:admin` login or federation token"
}

func (i Identity) String() string { return i.ID }

var uuidPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// workspaceIDPattern recognizes a workspace id by its `wrkspc_` prefix. The
// format of the rest isn't a stable contract, so only its characters are
// checked. Ids are case-sensitive and are compared exactly as written.
var workspaceIDPattern = regexp.MustCompile(`^wrkspc_[0-9A-Za-z_]+$`)

// Resolve returns the organization UUID the provider is pinned to from the
// provider block's organization_id. Unchecked, spelled exactly, is accepted too
// and returned as is. Deliberately no environment fallback: the pin is part of
// the configuration it protects.
func Resolve(configured string) (string, error) {
	if configured == Unchecked {
		return Unchecked, nil
	}
	value := strings.TrimSpace(configured)
	if value == "" {
		return "", errors.New("organization_id is required in the provider block.")
	}
	if id := normalizeOrgID(value); id != "" {
		return id, nil
	}
	if strings.HasPrefix(value, "org_") {
		return "", fmt.Errorf("organization_id = %q: an `org_…` id isn't accepted here. Use the organization's UUID.", value)
	}
	return "", fmt.Errorf("organization_id = %q: expected an organization UUID, or %q to turn the check off", configured, Unchecked)
}

// ResolveWorkspace returns the workspace id the provider block's optional
// workspace_id pins. Like organization_id, it has no environment fallback.
func ResolveWorkspace(configured string) (string, error) {
	value := strings.TrimSpace(configured)
	if !workspaceIDPattern.MatchString(value) {
		return "", fmt.Errorf("workspace_id = %q: expected a workspace id of the form `wrkspc_…`. Omit workspace_id to skip the workspace check.", value)
	}
	return value, nil
}

// SelectWorkspace is the request option that names workspace id (an id from
// ResolveWorkspace) on every request. A personal or service account key that
// isn't scoped to a workspace acts in the workspace a request names this way.
func SelectWorkspace(id string) option.RequestOption {
	return option.WithHeader(workspaceIDHeader, id)
}

// CheckWorkspace fails unless the verified identity acts in workspace want (an
// id from ResolveWorkspace). A response that named no workspace fails too.
func CheckWorkspace(got Identity, want string) error {
	if got.OrganizationScoped {
		return fmt.Errorf("the configured credentials are %s, an organization-level credential, which cannot be combined with workspace_id = %s. Remove workspace_id, or use credentials for that workspace", got.Credential(), want)
	}
	if got.WorkspaceID == "" {
		return errors.New("could not verify which workspace the credentials act in: the API response did not identify a workspace")
	}
	if got.WorkspaceID != want {
		return fmt.Errorf("the configured credentials act in workspace %s, but the provider is pinned to workspace_id = %s; refusing to plan or apply. Use credentials for that workspace or update workspace_id", got.WorkspaceID, want)
	}
	return nil
}

// Verify asks the API which organization the client's credentials belong to
// and fails unless it is want (a UUID from Resolve). A want of Unchecked makes
// no request and passes: the configuration turned the check off.
func Verify(ctx context.Context, client *anthropic.Client, want string, kind CredentialKind) (Identity, error) {
	if want == Unchecked {
		return Identity{ID: Unchecked}, nil
	}
	got, err := Lookup(ctx, client, kind)
	if err != nil {
		return Identity{}, err
	}
	if !strings.EqualFold(got.ID, want) {
		return got, fmt.Errorf("the configured credentials belong to organization %s, but the provider is pinned to organization_id = %s; refusing to plan or apply. Use credentials for that organization or update organization_id", got, want)
	}
	return got, nil
}

// Lookup identifies the credentials' organization from the organization
// header on a cheap authenticated request. The probe rejects Admin API keys and
// keys that aren't scoped to a workspace, so either is tried against the Admin
// API before Lookup gives up. If the Admin API rejects the credential too, the
// probe's error is returned, or the Admin API's for a key the probe refused for
// having no workspace, unless refusedIdentity can still name a token's
// organization. Any other Admin API failure is returned itself: a valid
// organization-level credential gets the probe's rejection as well, so that
// rejection doesn't show the credential is at fault.
//
// An AdminKey asks the Admin API alone, because the probe is sure to reject it,
// so any failure returned for one is the Admin API's. Nothing else may skip the
// probe: the Admin API also answers a workspace's keys, which would then read as
// organization-level.
func Lookup(ctx context.Context, client *anthropic.Client, kind CredentialKind) (Identity, error) {
	if kind == AdminKey {
		identity, err := lookupOrganizationScoped(ctx, client, true)
		if err != nil {
			return Identity{}, fmt.Errorf("could not verify which organization the credentials belong to: %w", err)
		}
		return identity, nil
	}
	var raw *http.Response
	var ignored any
	err := client.Get(ctx, probePath, nil, &ignored, option.WithResponseInto(&raw))
	if err == nil {
		if id := headerOrgID(raw); id != "" {
			return Identity{ID: id, WorkspaceID: headerWorkspaceID(raw)}, nil
		}
		return Identity{}, errors.New("could not verify which organization the credentials belong to: the API response did not identify the organization")
	}
	noWorkspace := noWorkspaceKeyRefused(err)
	if noWorkspace || rejectedCredential(err) {
		identity, adminErr := lookupOrganizationScoped(ctx, client, kind != Token && !noWorkspace)
		if adminErr == nil {
			identity.NoWorkspaceKey = noWorkspace
			// Only a 403 comes after the API accepted the token, so only it names one.
			if kind == Token && raw != nil && raw.StatusCode == http.StatusForbidden {
				identity.WorkspaceID = headerWorkspaceID(raw)
			}
			return identity, nil
		}
		if noWorkspace || !rejectedCredential(adminErr) {
			err = adminErr
		}
		// Scopes apply only to tokens. A key refused everywhere fails here,
		// not on every resource.
		if identity, ok := refusedIdentity(raw, adminErr); ok && kind == Token {
			return identity, nil
		}
	}
	return Identity{}, fmt.Errorf("could not verify which organization the credentials belong to: %w", err)
}

// refusedIdentity identifies a token that both requests refused because its
// scopes allow neither: the probe's 403 still names the organization and
// workspace. No other status counts, because the API names the organization
// only of credentials it has accepted. The Admin API must have rejected the
// token first: the 403 an `org:admin` token gets names a workspace too, and
// such a token acts on the whole organization.
func refusedIdentity(probe *http.Response, adminErr error) (Identity, bool) {
	id := headerOrgID(probe)
	if id == "" || probe.StatusCode != http.StatusForbidden || !rejectedCredential(adminErr) {
		return Identity{}, false
	}
	return Identity{ID: id, WorkspaceID: headerWorkspaceID(probe)}, true
}

// rejectedCredential reports whether the API rejected the credential itself,
// as the probe does for an Admin API key, rather than failing in transport or
// on the server.
func rejectedCredential(err error) bool {
	var apiErr *anthropic.Error
	if !errors.As(err, &apiErr) {
		return false
	}
	switch apiErr.StatusCode {
	case http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound:
		return true
	}
	return false
}

// noWorkspaceKeyRefused reports whether the probe failed because the API key
// isn't scoped to a workspace. Any other 400 stays a failure: it doesn't show
// what kind of credential this is.
func noWorkspaceKeyRefused(err error) bool {
	var apiErr *anthropic.Error
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusBadRequest && strings.Contains(apiErr.RawJSON(), noWorkspaceKeyRefusal)
}

// lookupOrganizationScoped asks the Admin API which organization the
// credentials belong to, reading the organization header or, failing that, the
// ID in the response body.
func lookupOrganizationScoped(ctx context.Context, client *anthropic.Client, apiKey bool) (Identity, error) {
	var raw *http.Response
	var org struct {
		ID string `json:"id"`
	}
	if err := client.Get(ctx, organizationProbePath, nil, &org, option.WithResponseInto(&raw)); err != nil {
		return Identity{}, err
	}
	id := headerOrgID(raw)
	if id == "" {
		id = normalizeOrgID(org.ID)
	}
	if id == "" {
		return Identity{}, errors.New("the API response did not identify the organization")
	}
	return Identity{ID: id, OrganizationScoped: true, AdminAPIKey: apiKey}, nil
}

func headerOrgID(resp *http.Response) string {
	if resp == nil {
		return ""
	}
	return normalizeOrgID(resp.Header.Get(orgIDHeader))
}

// headerWorkspaceID is the workspace the response names, or empty when it names
// none or the value is not a workspace id.
func headerWorkspaceID(resp *http.Response) string {
	id := strings.TrimSpace(resp.Header.Get(workspaceIDHeader))
	if !workspaceIDPattern.MatchString(id) {
		return ""
	}
	return id
}

// normalizeOrgID is the organization UUID in s, trimmed and in lower case, or
// empty when s is not a UUID.
func normalizeOrgID(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if !uuidPattern.MatchString(s) {
		return ""
	}
	return s
}
