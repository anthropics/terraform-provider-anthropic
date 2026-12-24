// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package rbac_group_member_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/rbac_group_member"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestRBACGroupMembersDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*rbac_group_member.RBACGroupMembersDataSourceModel)(nil)
	schema := rbac_group_member.ListDataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}
