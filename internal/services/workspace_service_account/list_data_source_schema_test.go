// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package workspace_service_account_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/workspace_service_account"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestWorkspaceServiceAccountsDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*workspace_service_account.WorkspaceServiceAccountsDataSourceModel)(nil)
	schema := workspace_service_account.ListDataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
