# Claude Code managed settings for a whole organization, with stricter settings
# for the members of one RBAC Group.
#
# In `rbac_groups` mode a member receives the settings of the first group in
# `rbac_group_order` that they belong to, and everyone else receives the default
# settings. The default settings are stored before the mode changes, so that
# nobody is left without settings in between.
#
# Needs a Claude Enterprise organization that is enabled for the Claude Code
# Managed Settings beta, and an organization-level Admin API key with the
# `read:claude_code_managed_settings` and `write:claude_code_managed_settings`
# scopes in ANTHROPIC_API_KEY.
# Destroying this configuration deletes the group's settings and clears the
# default settings, but leaves the mode as it is. To go back to the settings
# from claude.ai, first apply `mode = { organization = {} }`.

terraform {
  required_providers {
    anthropic = {
      source = "anthropics/anthropic"
    }
  }
}

variable "organization_id" {
  type = string
}

# The `rbac_group_...` ID of the group whose members get the stricter settings.
variable "restricted_group_id" {
  type = string
}

provider "anthropic" {
  organization_id = var.organization_id
}

resource "anthropic_beta_claude_code_managed_settings_rbac_group_default" "everyone" {
  settings = jsonencode({
    permissions = {
      deny = ["Read(./.env)", "Read(./secrets/**)"]
    }
  })
}

resource "anthropic_beta_claude_code_managed_settings_rbac_group" "restricted" {
  rbac_group_id = var.restricted_group_id
  settings = jsonencode({
    permissions = {
      deny = ["Read(./.env)", "Read(./secrets/**)", "Bash(curl:*)"]
    }
  })
}

resource "anthropic_beta_claude_code_managed_settings_configuration" "this" {
  mode = { rbac_groups = {} }

  # Every group that has settings, highest precedence first. The apply fails if
  # another group has settings that this list leaves out.
  rbac_group_order = [anthropic_beta_claude_code_managed_settings_rbac_group.restricted.rbac_group_id]

  depends_on = [anthropic_beta_claude_code_managed_settings_rbac_group_default.everyone]
}
