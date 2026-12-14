// Copyright 2016-2026 The terraform-provider-sakura Authors
// SPDX-License-Identifier: Apache-2.0

package simple_ai

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	simpleai "github.com/sacloud/sacloud-sdk-go/api/simple-ai"
	v1 "github.com/sacloud/sacloud-sdk-go/api/simple-ai/apis/v1"
	"github.com/sacloud/terraform-provider-sakura/internal/common"
)

type planDataSource struct {
	client *v1.Client
}

var (
	_ datasource.DataSource              = &planDataSource{}
	_ datasource.DataSourceWithConfigure = &planDataSource{}
)

func NewPlanDataSource() datasource.DataSource {
	return &planDataSource{}
}

func (d *planDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_simple_ai_plan"
}

func (d *planDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	client := common.GetApiClientFromProvider(req.ProviderData, &resp.Diagnostics)
	if client == nil {
		return
	}
	d.client = client.SimpleAiClient
}

type planModel struct {
	ID           types.String       `tfsdk:"id"`
	Name         types.String       `tfsdk:"name"`
	CreditLimits []creditLimitModel `tfsdk:"credit_limits"`
}

type creditLimitModel struct {
	Categories    []string `tfsdk:"categories"`
	WindowSeconds int64    `tfsdk:"window_seconds"`
	Credits       int64    `tfsdk:"credits"`
}

func (d *planDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Gets a Simple AI plan by its exact name.",
		Attributes: map[string]schema.Attribute{
			"id": common.SchemaDataSourceUUID("Simple AI plan"),
			"name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the Simple AI plan.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"credit_limits": schema.ListNestedAttribute{
				Computed:    true,
				Description: "The credit limits applied to the plan.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"categories": schema.ListAttribute{
							Computed:    true,
							ElementType: types.StringType,
							Description: "The inference categories sharing this credit limit.",
						},
						"window_seconds": schema.Int64Attribute{
							Computed:    true,
							Description: "The credit limit time window in seconds.",
						},
						"credits": schema.Int64Attribute{
							Computed:    true,
							Description: "The credit limit within the time window. -1 means unlimited.",
						},
					},
				},
			},
		},
	}
}

func (d *planDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data planModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	plans, err := simpleai.NewPlanOp(d.client).List(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Read: API Error", fmt.Sprintf("failed to list Simple AI plans: %s", err))
		return
	}

	plan, err := findPlanByName(plans, data.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Read: Search Error", err.Error())
		return
	}

	data.ID = types.StringValue(plan.ID.String())
	data.Name = types.StringValue(plan.Name)
	data.CreditLimits = make([]creditLimitModel, 0, len(plan.CreditLimits))
	for _, limit := range plan.CreditLimits {
		data.CreditLimits = append(data.CreditLimits, creditLimitModel{
			Categories: limit.Categories, WindowSeconds: int64(limit.WindowSeconds), Credits: int64(limit.Credits),
		})
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func findPlanByName(plans []v1.Plan, name string) (*v1.Plan, error) {
	var match *v1.Plan
	for i := range plans {
		if plans[i].Name != name {
			continue
		}
		if match != nil {
			return nil, fmt.Errorf("multiple Simple AI plans found with name %q", name)
		}
		match = &plans[i]
	}
	if match == nil {
		return nil, fmt.Errorf("no Simple AI plan found with name %q", name)
	}
	return match, nil
}
