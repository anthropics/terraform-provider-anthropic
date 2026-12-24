# A monthly spend limit for every member of a group that your identity provider
# manages.
#
# A group that the identity provider provisions has the source type "scim". Its
# name and its members can't be changed through the API, so this configuration
# reads the group instead of declaring it. Each apply reads the members again:
# someone the identity provider adds to the group gets the limit, and the limit
# of someone it removes is deleted.
#
# Needs a Claude Enterprise organization, and a credential that can read the
# organization's groups and their members and set spend limits.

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

# The name of the group, as the identity provider sends it.
variable "group_name" {
  type = string
}

# In the minor unit of the organization's billing currency: "20000" is $200.00.
variable "monthly_amount" {
  type    = string
  default = "20000"
}

provider "anthropic" {
  organization_id = var.organization_id
}

data "anthropic_rbac_groups" "all" {}

locals {
  # Group names are not unique. The plan fails when more than one group has the
  # name, and when none has it.
  group_id = one([
    for group in data.anthropic_rbac_groups.all.items : group.id
    if group.name == var.group_name
  ])
}

data "anthropic_rbac_group_members" "group" {
  rbac_group_id = local.group_id
}

resource "anthropic_beta_spend_limit" "member" {
  for_each = {
    for member in data.anthropic_rbac_group_members.group.items : member.user_id => member
  }

  amount = var.monthly_amount
  scope  = { user = { user_id = each.key } }
  period = "monthly"
}

output "member_emails" {
  value = sort(data.anthropic_rbac_group_members.group.items[*].email)
}
