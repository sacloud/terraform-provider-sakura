// Copyright 2016-2026 The terraform-provider-sakura Authors
// SPDX-License-Identifier: Apache-2.0

package simple_ai

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	simpleai "github.com/sacloud/sacloud-sdk-go/api/simple-ai"
	v1 "github.com/sacloud/sacloud-sdk-go/api/simple-ai/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/sacloud/terraform-provider-sakura/internal/common"
	sacloudvalidator "github.com/sacloud/terraform-provider-sakura/internal/validator"
)

type workspaceResource struct {
	client *v1.Client
}

var (
	_ resource.Resource                = &workspaceResource{}
	_ resource.ResourceWithConfigure   = &workspaceResource{}
	_ resource.ResourceWithImportState = &workspaceResource{}
)

func NewWorkspaceResource() resource.Resource {
	return &workspaceResource{}
}

func (r *workspaceResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_simple_ai_workspace"
}

func (r *workspaceResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	client := common.GetApiClientFromProvider(req.ProviderData, &resp.Diagnostics)
	if client == nil {
		return
	}
	r.client = client.SimpleAiClient
}

type workspaceResourceModel struct {
	workspaceModel
	Timeouts timeouts.Value `tfsdk:"timeouts"`
}

func (r *workspaceResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id":   common.SchemaResourceUUID("Simple AI Workspace"),
			"name": common.SchemaResourceName("Simple AI Workspace"),
			"plan_id": schema.StringAttribute{
				Required:    true,
				Description: "The UUID of the plan applied to the workspace. Use the `sakura_simple_ai_plan` data source to find a plan.",
				Validators: []validator.String{
					sacloudvalidator.UUIDValidator,
				},
			},
			"plan_applied_at": schema.StringAttribute{
				Computed:    true,
				Description: "The time the current plan was applied, in RFC3339 format.",
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "The creation time of the workspace, in RFC3339 format.",
			},
			"timeouts": timeouts.Attributes(ctx, timeouts.Opts{
				Create: true, Update: true, Delete: true,
			}),
		},
		MarkdownDescription: "Manages a Simple AI workspace.",
	}
}

func (r *workspaceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *workspaceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan workspaceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := common.SetupTimeoutCreate(ctx, plan.Timeouts, common.Timeout20min)
	defer cancel()

	planID, _ := uuid.Parse(plan.PlanID.ValueString())
	workspace, err := simpleai.NewWorkspaceOp(r.client).Create(ctx, &v1.CreateWorkspaceReq{Name: plan.Name.ValueString(), PlanID: planID})
	if err != nil {
		resp.Diagnostics.AddError("Create: API Error", fmt.Sprintf("failed to create Simple AI workspace: %s", err))
		return
	}

	plan.updateState(workspace)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *workspaceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state workspaceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := uuid.Parse(state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Read: Attribute Error", fmt.Sprintf("invalid workspace ID: %s", err))
		return
	}
	workspace, err := simpleai.NewWorkspaceOp(r.client).Read(ctx, id)
	if err != nil {
		if saclient.IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read: API Error", fmt.Sprintf("failed to read Simple AI workspace[%s]: %s", id, err))
		return
	}

	state.updateState(workspace)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *workspaceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state workspaceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := common.SetupTimeoutUpdate(ctx, plan.Timeouts, common.Timeout5min)
	defer cancel()

	id, err := uuid.Parse(state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Update: Attribute Error", fmt.Sprintf("invalid workspace ID: %s", err))
		return
	}
	planID, _ := uuid.Parse(plan.PlanID.ValueString())
	workspaceOp := simpleai.NewWorkspaceOp(r.client)

	workspace, err := updateWorkspace(ctx, workspaceOp, id, planID, &plan, &state)
	if err != nil {
		if workspace != nil {
			state.updateState(workspace)
			resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
		}
		resp.Diagnostics.AddError("Update: API Error", fmt.Sprintf("failed to update Simple AI workspace[%s]: %s", id, err))
		return
	}
	if workspace == nil {
		workspace, err = workspaceOp.Read(ctx, id)
		if err != nil {
			resp.Diagnostics.AddError("Update: API Error", fmt.Sprintf("failed to read Simple AI workspace[%s]: %s", id, err))
			return
		}
	}

	plan.updateState(workspace)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func updateWorkspace(ctx context.Context, api simpleai.WorkspaceAPI, id, planID uuid.UUID, plan, state *workspaceResourceModel) (*v1.Workspace, error) {
	var workspace *v1.Workspace
	var err error

	if !plan.Name.Equal(state.Name) {
		workspace, err = api.Update(ctx, id, &v1.UpdateWorkspaceReq{Name: plan.Name.ValueString()})
		if err != nil {
			return nil, fmt.Errorf("update name: %w", err)
		}
	}
	if !plan.PlanID.Equal(state.PlanID) {
		var updated *v1.Workspace
		updated, err = api.UpdatePlan(ctx, id, planID)
		if err != nil {
			return workspace, fmt.Errorf("update plan: %w", err)
		}
		workspace = updated
	}

	return workspace, nil
}

func (r *workspaceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state workspaceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := common.SetupTimeoutDelete(ctx, state.Timeouts, common.Timeout5min)
	defer cancel()

	id, err := uuid.Parse(state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Delete: Attribute Error", fmt.Sprintf("invalid workspace ID: %s", err))
		return
	}
	if err := simpleai.NewWorkspaceOp(r.client).Delete(ctx, id); err != nil && !saclient.IsNotFoundError(err) {
		resp.Diagnostics.AddError("Delete: API Error", fmt.Sprintf("failed to delete Simple AI workspace[%s]: %s", id, err))
	}
}
