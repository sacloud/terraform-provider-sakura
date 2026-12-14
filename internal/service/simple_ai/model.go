// Copyright 2016-2026 The terraform-provider-sakura Authors
// SPDX-License-Identifier: Apache-2.0

package simple_ai

import (
	"time"

	"github.com/hashicorp/terraform-plugin-framework/types"
	v1 "github.com/sacloud/sacloud-sdk-go/api/simple-ai/apis/v1"
)

type workspaceModel struct {
	ID            types.String `tfsdk:"id"`
	Name          types.String `tfsdk:"name"`
	PlanID        types.String `tfsdk:"plan_id"`
	PlanAppliedAt types.String `tfsdk:"plan_applied_at"`
	CreatedAt     types.String `tfsdk:"created_at"`
}

func (m *workspaceModel) updateState(workspace *v1.Workspace) {
	m.ID = types.StringValue(workspace.ID.String())
	m.Name = types.StringValue(workspace.Name)
	m.PlanID = types.StringValue(workspace.Plan.ID.String())
	m.PlanAppliedAt = types.StringValue(workspace.Plan.AppliedAt.Format(time.RFC3339Nano))
	m.CreatedAt = types.StringValue(workspace.CreatedAt.Format(time.RFC3339Nano))
}
