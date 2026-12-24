// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Acceptance test for the anthropic_rbac_group_members data source. Claude Enterprise only: run with
//
//	TF_ACC=1 TF_ACC_ENTERPRISE=1 TF_ACC_USER_ID=<user_...> TF_ACC_ORGANIZATION_ID=<scratch-org-uuid> ANTHROPIC_API_KEY=<key with the groups and members scopes> go test ./internal/services/rbac_group_member/ -run TestAccRBACGroupMembers -v
package rbac_group_member_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	tacc "github.com/anthropics/terraform-provider-anthropic/internal/acctest"
)

// A fresh group with one member lists exactly that member. The data source
// reads the membership's own attributes, so the two agree on each of them.
func TestAccRBACGroupMembers_dataSource(t *testing.T) {
	name := "tf-acc-group-" + acctest.RandString(8)
	userID := tacc.UserID(t)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.EnterprisePreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + rbacGroupMemberConfig(name, userID) + `
data "anthropic_rbac_group_members" "test" {
  rbac_group_id = anthropic_rbac_group_member.test.rbac_group_id
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.anthropic_rbac_group_members.test", "items.#", "1"),
					resource.TestCheckResourceAttr("data.anthropic_rbac_group_members.test", "items.0.user_id", userID),
					resource.TestCheckResourceAttrPair("data.anthropic_rbac_group_members.test", "items.0.rbac_group_id", "anthropic_rbac_group.test", "id"),
					resource.TestCheckResourceAttrPair("data.anthropic_rbac_group_members.test", "items.0.email", "anthropic_rbac_group_member.test", "email"),
					resource.TestCheckResourceAttrPair("data.anthropic_rbac_group_members.test", "items.0.created_at", "anthropic_rbac_group_member.test", "created_at"),
				),
			},
		},
	})
}
