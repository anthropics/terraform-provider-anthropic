// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_code_managed_settings_rbac_group_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_claude_code_managed_settings_rbac_group"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestBetaClaudeCodeManagedSettingsRBACGroupsDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*beta_claude_code_managed_settings_rbac_group.BetaClaudeCodeManagedSettingsRBACGroupsDataSourceModel)(nil)
	schema := beta_claude_code_managed_settings_rbac_group.ListDataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
