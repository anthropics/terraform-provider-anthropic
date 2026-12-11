// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package workspace_member_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/workspace_member"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestWorkspaceMembersDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*workspace_member.WorkspaceMembersDataSourceModel)(nil)
	schema := workspace_member.ListDataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
