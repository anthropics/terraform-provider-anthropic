resource "anthropic_beta_claude_code_managed_settings_rbac_group_default" "example_beta_claude_code_managed_settings_rbac_group_default" {
  settings = jsonencode({
    permissions = {
      deny = ["Read(./.env)"]
    }
  })
}
