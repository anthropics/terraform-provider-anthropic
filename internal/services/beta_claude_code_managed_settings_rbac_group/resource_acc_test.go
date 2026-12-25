// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Acceptance test for anthropic_beta_claude_code_managed_settings_rbac_group.
// Claude Enterprise only, in an organization that is enabled for the Claude Code
// Managed Settings beta: run with
//
//	TF_ACC=1 TF_ACC_ENTERPRISE=1 TF_ACC_ORGANIZATION_ID=<scratch-org-uuid> ANTHROPIC_API_KEY=<key with the groups and Claude Code managed settings scopes> go test ./internal/services/beta_claude_code_managed_settings_rbac_group/ -run TestAccBetaClaudeCodeManagedSettingsRBACGroup -v
package beta_claude_code_managed_settings_rbac_group_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	tacc "github.com/anthropics/terraform-provider-anthropic/internal/acctest"
)

// The test gives settings to a fresh group, which has no members, and leaves the
// organization's mode and default settings alone, so it changes no member's
// settings. It stores a document, checks that the second plan is empty, replaces
// the document, and imports the settings by the group's ID.
func TestAccBetaClaudeCodeManagedSettingsRBACGroup_roundTrip(t *testing.T) {
	name := "tf-acc-group-" + acctest.RandString(8)
	const address = "anthropic_beta_claude_code_managed_settings_rbac_group.test"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.EnterprisePreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + groupSettingsConfig(name, "Bash(curl:*)"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair(address, "rbac_group_id", "anthropic_rbac_group.test", "id"),
					resource.TestCheckResourceAttrPair(address, "id", "anthropic_rbac_group.test", "id"),
					resource.TestCheckResourceAttrSet(address, "created_at"),
					resource.TestCheckResourceAttrSet(address, "updated_at"),
					resource.TestCheckResourceAttr(address, "rbac_group_status.active.%", "0"),
				),
			},
			{
				Config: tacc.ProviderConfig(t) + groupSettingsConfig(name, "Bash(curl:*)"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				Config: tacc.ProviderConfig(t) + groupSettingsConfig(name, "Bash(wget:*)"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate)},
				},
			},
			{
				ResourceName:      address,
				ImportState:       true,
				ImportStateVerify: true,
				// The API can write the same document with other spacing or key order.
				ImportStateVerifyIgnore: []string{"settings"},
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					rs, ok := s.RootModule().Resources[address]
					if !ok {
						return "", fmt.Errorf("%s not in state", address)
					}
					return rs.Primary.Attributes["rbac_group_id"], nil
				},
			},
		},
	})
}

func groupSettingsConfig(name, denied string) string {
	return `
resource "anthropic_rbac_group" "test" {
  name                = "` + name + `"
  deletion_protection = false
}

resource "anthropic_beta_claude_code_managed_settings_rbac_group" "test" {
  rbac_group_id = anthropic_rbac_group.test.id
  settings = jsonencode({
    permissions = {
      deny = ["` + denied + `"]
    }
  })
}
`
}
