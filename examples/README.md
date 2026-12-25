# Examples

Each of these examples is a complete configuration that you can copy and run.

## Organization

| Example | What it creates | Credential |
| --- | --- | --- |
| [`quickstart`](organization/quickstart/) | A workspace with one member | `org:admin` profile or Admin API key |
| [`federated-ci`](organization/federated-ci/) | A workspace and a service account that GitHub Actions workflows can act as | `org:admin` profile |
| [`federated-ci-gitlab`](organization/federated-ci-gitlab/) | The same for GitLab pipelines | `org:admin` profile |
| [`federated-ci-hcp-terraform`](organization/federated-ci-hcp-terraform/) | The same for HCP Terraform runs on a self-hosted agent | `org:admin` profile |
| [`claude-code-managed-settings`](organization/claude-code-managed-settings/) | Claude Code managed settings for everyone, and stricter ones for one RBAC Group | Admin API key of a Claude Enterprise organization |

## Claude Managed Agents

These examples need an API key or profile for the target workspace, except `bedrock`, which needs AWS credentials.

| Example | What it creates |
| --- | --- |
| [`quickstart`](managed-agents/quickstart/) | An environment and an agent |
| [`scheduled-deployment`](managed-agents/scheduled-deployment/) | An agent that runs on a cron schedule |
| [`coding-agent`](managed-agents/coding-agent/) | An agent with MCP servers, a vault, a skill, a memory store, and a custom tool |
| [`multi-agent-team`](managed-agents/multi-agent-team/) | A coordinator agent with two specialists |
| [`multiple-identities`](managed-agents/multiple-identities/) | Resources under three identities, with aliased provider blocks |
| [`bedrock`](managed-agents/bedrock/) | An agent, a memory store, and a memory on Amazon Bedrock |

## Run an example

[Set up a credential](https://platform.claude.com/docs/en/cli-sdks-libraries/sdks/terraform/authentication), then run:

```bash
cd examples/managed-agents/quickstart
export TF_VAR_organization_id="<organization ID>" # `ant auth status` shows it
terraform init
terraform apply
```

The `bedrock` example takes `aws_account_id`, `aws_region`, and `agent_role_arn` instead of `organization_id`.

State and saved plans contain your configuration in plain text.
See [Keep state and plans safe](https://platform.claude.com/docs/en/cli-sdks-libraries/sdks/terraform/operations#keep-state-and-plans-safe).

The files in `resources/` and `provider/` are the snippets on the reference pages in [`docs`](../docs).
