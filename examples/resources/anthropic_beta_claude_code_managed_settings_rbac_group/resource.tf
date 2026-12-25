resource "anthropic_beta_claude_code_managed_settings_rbac_group" "example_beta_claude_code_managed_settings_rbac_group" {
  rbac_group_id = "rbac_group_01WxYzAbCdEfGhJkMnPqRsTu"
  settings = jsonencode({
    permissions = {
      deny = ["Bash(curl:*)"]
    }
  })
}
