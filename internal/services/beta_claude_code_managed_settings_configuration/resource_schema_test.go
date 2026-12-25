// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_code_managed_settings_configuration_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_claude_code_managed_settings_configuration"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestBetaClaudeCodeManagedSettingsConfigurationModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*beta_claude_code_managed_settings_configuration.BetaClaudeCodeManagedSettingsConfigurationModel)(nil)
	schema := beta_claude_code_managed_settings_configuration.ResourceSchema(context.TODO())
	errs := test_helpers.ValidateResourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
