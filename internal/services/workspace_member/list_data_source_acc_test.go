// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Acceptance tests for the anthropic_workspace_members data source. Organization-level: run with
//
//	TF_ACC=1 TF_ACC_ADMIN=1 TF_ACC_ORGANIZATION_ID=<scratch-org-uuid> ANTHROPIC_PROFILE=<org-admin-profile> go test ./internal/services/workspace_member/ -run TestAccWorkspaceMembers -v
//
// Destroy archives the workspace the test creates, which is permanent. The
// organization needs a user with the developer or user role to add.
package workspace_member_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	tacc "github.com/anthropics/terraform-provider-anthropic/internal/acctest"
)

// A new workspace has no members. After one user is added, the list holds
// exactly that member.
func TestAccWorkspaceMembers_dataSource(t *testing.T) {
	name := "tf-acc-wm-" + acctest.RandString(8)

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

data "anthropic_organization_users" "all" {}

locals {
  user_id = [for u in data.anthropic_organization_users.all.items : u.id if contains(["developer", "user"], u.role)][0]
}

resource "anthropic_workspace_member" "test" {
  workspace_id   = anthropic_workspace.test.id
  user_id        = local.user_id
  workspace_role = "workspace_developer"
}

data "anthropic_workspace_members" "test" {
  workspace_id = anthropic_workspace_member.test.workspace_id
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.anthropic_workspace_members.test", "items.#", "1"),
					resource.TestCheckResourceAttrPair("data.anthropic_workspace_members.test", "items.0.user_id", "anthropic_workspace_member.test", "user_id"),
					resource.TestCheckResourceAttrPair("data.anthropic_workspace_members.test", "items.0.workspace_id", "anthropic_workspace.test", "id"),
					resource.TestCheckResourceAttr("data.anthropic_workspace_members.test", "items.0.workspace_role", "workspace_developer"),
				),
			},
		},
	})
}
