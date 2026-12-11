// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Acceptance tests for the anthropic_workspace_service_accounts data source. Organization-level: run with
//
//	TF_ACC=1 TF_ACC_ADMIN=1 TF_ACC_ORGANIZATION_ID=<scratch-org-uuid> ANTHROPIC_PROFILE=<org-admin-profile> go test ./internal/services/workspace_service_account/ -run TestAccWorkspaceServiceAccounts -v
//
// Destroy archives the workspace and the service account the test creates,
// which is permanent.
package workspace_service_account_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	tacc "github.com/anthropics/terraform-provider-anthropic/internal/acctest"
)

// A workspace with one explicit service account membership lists exactly
// that membership. The API sends implicit as null, not false, for an explicit
// membership.
func TestAccWorkspaceServiceAccounts_dataSource(t *testing.T) {
	name := "tf-acc-wsa-" + acctest.RandString(8)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.AdminPreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + `
resource "anthropic_workspace" "test" {
  name                = "` + name + `"
  deletion_protection = false
}

resource "anthropic_service_account" "test" {
  name                = "` + name + `"
  deletion_protection = false
}

resource "anthropic_workspace_service_account" "test" {
  workspace_id       = anthropic_workspace.test.id
  service_account_id = anthropic_service_account.test.id
  workspace_role     = "workspace_developer"
}

data "anthropic_workspace_service_accounts" "test" {
  workspace_id = anthropic_workspace_service_account.test.workspace_id
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.anthropic_workspace_service_accounts.test", "items.#", "1"),
					resource.TestCheckResourceAttrPair("data.anthropic_workspace_service_accounts.test", "items.0.service_account_id", "anthropic_service_account.test", "id"),
					resource.TestCheckResourceAttrPair("data.anthropic_workspace_service_accounts.test", "items.0.workspace_id", "anthropic_workspace.test", "id"),
					resource.TestCheckResourceAttr("data.anthropic_workspace_service_accounts.test", "items.0.workspace_role", "workspace_developer"),
					resource.TestCheckNoResourceAttr("data.anthropic_workspace_service_accounts.test", "items.0.implicit"),
					resource.TestCheckResourceAttrSet("data.anthropic_workspace_service_accounts.test", "items.0.created_by_actor_id"),
				),
			},
		},
	})
}
