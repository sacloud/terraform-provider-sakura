// Copyright 2016-2026 The terraform-provider-sakura Authors
// SPDX-License-Identifier: Apache-2.0

package simple_ai

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	simpleai "github.com/sacloud/sacloud-sdk-go/api/simple-ai"
	v1 "github.com/sacloud/sacloud-sdk-go/api/simple-ai/apis/v1"
	"github.com/sacloud/terraform-provider-sakura/internal/common"
)

type workspaceDataSource struct {
	api simpleai.WorkspaceAPI
}

var (
	_ datasource.DataSource              = &workspaceDataSource{}
	_ datasource.DataSourceWithConfigure = &workspaceDataSource{}
)

func NewWorkspaceDataSource() datasource.DataSource {
	return &workspaceDataSource{}
}

func (d *workspaceDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_simple_ai_workspace"
}

func (d *workspaceDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	client := common.GetApiClientFromProvider(req.ProviderData, &resp.Diagnostics)
	if client == nil {
		return
	}
	d.api = simpleai.NewWorkspaceOp(client.SimpleAiClient)
}

func (d *workspaceDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Gets a Simple AI workspace by ID or name. Exactly one must be specified.",
		Attributes: map[string]schema.Attribute{
			"id":   common.SchemaDataSourceUUID("Simple AI workspace"),
			"name": common.SchemaDataSourceName("Simple AI workspace"),
			"plan_id": schema.StringAttribute{
				Computed:    true,
				Description: "The UUID of the plan applied to the workspace.",
			},
			"plan_applied_at": schema.StringAttribute{
				Computed:    true,
				Description: "The time the current plan was applied, in RFC3339 format.",
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "The creation time of the workspace, in RFC3339 format.",
			},
		},
	}
}

func (d *workspaceDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data workspaceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if data.ID.IsNull() == data.Name.IsNull() {
		resp.Diagnostics.AddError("Read: Attribute Error", "exactly one of 'id' or 'name' must be specified")
		return
	}
	var workspace *v1.Workspace
	var err error
	if !data.ID.IsNull() {
		id, parseErr := uuid.Parse(data.ID.ValueString())
		if parseErr != nil {
			resp.Diagnostics.AddError("Read: Invalid Workspace ID", parseErr.Error())
			return
		}
		workspace, err = d.api.Read(ctx, id)
	} else {
		var workspaces []v1.Workspace
		workspaces, err = d.api.List(ctx)
		if err == nil {
			workspace, err = findWorkspaceByName(workspaces, data.Name.ValueString())
		}
	}
	if err != nil {
		resp.Diagnostics.AddError("Read: Workspace Error", fmt.Sprintf("failed to find Simple AI workspace: %s", err))
		return
	}
	data.updateState(workspace)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func findWorkspaceByName(workspaces []v1.Workspace, name string) (*v1.Workspace, error) {
	var match *v1.Workspace
	for i := range workspaces {
		if workspaces[i].Name != name {
			continue
		}
		if match != nil {
			return nil, fmt.Errorf("multiple Simple AI workspaces found with name %q", name)
		}
		match = &workspaces[i]
	}
	if match == nil {
		return nil, fmt.Errorf("no Simple AI workspace found with name %q", name)
	}
	return match, nil
}
