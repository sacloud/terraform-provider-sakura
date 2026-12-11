// Copyright 2016-2026 The terraform-provider-sakura Authors
// SPDX-License-Identifier: Apache-2.0

package networking_suite

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	networkingsuiteseg "github.com/sacloud/sacloud-sdk-go/api/networking-suite-seg"
	v1 "github.com/sacloud/sacloud-sdk-go/api/networking-suite-seg/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/sacloud/terraform-provider-sakura/internal/common"
	sctypes "github.com/sacloud/terraform-provider-sakura/internal/types"
)

type segServiceRouteResource struct {
	client *common.APIClient
}

var (
	_ resource.Resource                = &segServiceRouteResource{}
	_ resource.ResourceWithConfigure   = &segServiceRouteResource{}
	_ resource.ResourceWithImportState = &segServiceRouteResource{}
)

func NewSEGServiceRouteResource() resource.Resource {
	return &segServiceRouteResource{}
}

func (r *segServiceRouteResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_networking_suite_seg_service_route"
}

func (r *segServiceRouteResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	apiClient := common.GetApiClientFromProvider(req.ProviderData, &resp.Diagnostics)
	if apiClient == nil {
		return
	}
	r.client = apiClient
}

type segServiceRouteResourceModel struct {
	SRN        sctypes.SRN               `tfsdk:"srn"`
	Name       types.String              `tfsdk:"name"`
	GatewaySRN sctypes.SRN               `tfsdk:"gateway_srn"`
	Region     types.String              `tfsdk:"region"`
	Rule       *segServiceRouteRuleModel `tfsdk:"rule"`
	Zone       types.String              `tfsdk:"zone"`
	Timeouts   timeouts.Value            `tfsdk:"timeouts"`
}

type segServiceRouteRuleModel struct {
	Backend *segServiceRouteBackendModel `tfsdk:"backend"`
}

type segServiceRouteBackendModel struct {
	ServiceAccessProfileSRN sctypes.SRN `tfsdk:"service_access_profile_srn"`
}

func (r *segServiceRouteResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"srn":         common.SchemaResourceSRN("Networking Suite SEG Service Route"),
			"name":        common.SchemaResourceName("Networking Suite SEG Service Route"),
			"zone":        common.SchemaResourceZone("Networking Suite SEG Service Route"),
			"gateway_srn": common.SchemaResourceSRNAttr("The SRN of the gateway for this service route.", true),
			"region": schema.StringAttribute{
				Required:    true,
				Description: "The region code in which the service route is created.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"rule": schema.SingleNestedAttribute{
				Required:    true,
				Description: "The service route rule.",
				Attributes: map[string]schema.Attribute{
					"backend": schema.SingleNestedAttribute{
						Required:    true,
						Description: "The destination backend.",
						Attributes: map[string]schema.Attribute{
							"service_access_profile_srn": common.SchemaResourceSRNAttr("The SRN of the service access profile used by this route.", false),
						},
					},
				},
			},
			"timeouts": timeouts.Attributes(ctx, timeouts.Opts{
				Create: true, Update: true, Delete: true,
			}),
		},
		MarkdownDescription: "Manages a Networking Suite Service Endpoint Gateway service route. Services requiring hostname template parameters are not supported.",
	}
}

func (r *segServiceRouteResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("srn"), req, resp)
}

func (r *segServiceRouteResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan segServiceRouteResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	rule, diags := expandSEGServiceRouteRule(plan.Rule)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := common.SetupTimeoutCreate(ctx, plan.Timeouts, common.Timeout5min)
	defer cancel()

	zone := common.GetZone(plan.Zone, r.client, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	client, err := createSEGClient(zone, r.client)
	if err != nil {
		resp.Diagnostics.AddError("Create: API Client Error", fmt.Sprintf("failed to create networking suite SEG API client: %s", err))
		return
	}

	op := networkingsuiteseg.NewServiceRouteOp(client)
	created, err := op.Create(ctx, v1.CreateServiceRoute{
		Name:    plan.Name.ValueString(),
		Gateway: v1.SakuraResourceNameRef{Srn: plan.GatewaySRN.ValueString()},
		Region:  v1.RegionRef{Code: plan.Region.ValueString()},
		Rule:    rule,
	})
	if err != nil {
		resp.Diagnostics.AddError("Create: API Error", fmt.Sprintf("failed to create networking suite SEG service route: %s", err))
		return
	}

	plan.updateState(created, zone)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *segServiceRouteResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state segServiceRouteResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	zone := common.GetZone(state.Zone, r.client, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	client, err := createSEGClient(zone, r.client)
	if err != nil {
		resp.Diagnostics.AddError("Read: API Client Error", fmt.Sprintf("failed to create networking suite SEG API client: %s", err))
		return
	}

	op := networkingsuiteseg.NewServiceRouteOp(client)
	found, err := op.Read(ctx, state.SRN.ValueSRN())
	if err != nil {
		if saclient.IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read: API Error", fmt.Sprintf("failed to read networking suite SEG service route[%s]: %s", state.SRN.ValueString(), err))
		return
	}

	state.updateState(found, zone)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *segServiceRouteResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan segServiceRouteResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	rule, diags := expandSEGServiceRouteRule(plan.Rule)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := common.SetupTimeoutUpdate(ctx, plan.Timeouts, common.Timeout5min)
	defer cancel()

	zone := common.GetZone(plan.Zone, r.client, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	client, err := createSEGClient(zone, r.client)
	if err != nil {
		resp.Diagnostics.AddError("Update: API Client Error", fmt.Sprintf("failed to create networking suite SEG API client: %s", err))
		return
	}

	op := networkingsuiteseg.NewServiceRouteOp(client)
	updated, err := op.Update(ctx, plan.SRN.ValueSRN(), v1.UpdateServiceRoute{
		Rule: rule,
	})
	if err != nil {
		resp.Diagnostics.AddError("Update: API Error", fmt.Sprintf("failed to update networking suite SEG service route[%s]: %s", plan.SRN.ValueString(), err))
		return
	}

	plan.updateState(updated, zone)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *segServiceRouteResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state segServiceRouteResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := common.SetupTimeoutDelete(ctx, state.Timeouts, common.Timeout5min)
	defer cancel()

	zone := common.GetZone(state.Zone, r.client, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	client, err := createSEGClient(zone, r.client)
	if err != nil {
		resp.Diagnostics.AddError("Delete: API Client Error", fmt.Sprintf("failed to create networking suite SEG API client: %s", err))
		return
	}

	op := networkingsuiteseg.NewServiceRouteOp(client)
	if err := op.Delete(ctx, state.SRN.ValueSRN()); err != nil && !saclient.IsNotFoundError(err) {
		resp.Diagnostics.AddError("Delete: API Error", fmt.Sprintf("failed to delete networking suite SEG service route[%s]: %s", state.SRN.ValueString(), err))
	}
}

func (m *segServiceRouteResourceModel) updateState(serviceRoute *v1.ReadServiceRoute, zone string) {
	m.SRN = sctypes.SRNValue(serviceRoute.Srn)
	m.Name = types.StringValue(serviceRoute.Name)
	m.GatewaySRN = sctypes.SRNValue(serviceRoute.Gateway.Srn)
	m.Region = types.StringValue(serviceRoute.Region.Code)
	m.Rule = &segServiceRouteRuleModel{
		Backend: &segServiceRouteBackendModel{
			ServiceAccessProfileSRN: sctypes.SRNValue(serviceRoute.Rule.Backend.ServiceAccessProfile.Srn),
		},
	}
	m.Zone = types.StringValue(zone)
}

func expandSEGServiceRouteRule(rule *segServiceRouteRuleModel) (v1.ServiceRouteRule, diag.Diagnostics) {
	var diags diag.Diagnostics
	if rule == nil || rule.Backend == nil {
		diags.AddError("Invalid service route rule", "The rule and backend must be configured.")
		return v1.ServiceRouteRule{}, diags
	}
	backend := rule.Backend
	result := v1.ServiceRouteRule{
		Backend: v1.ServiceRouteBackend{
			ServiceAccessProfile: v1.SakuraResourceNameRef{Srn: backend.ServiceAccessProfileSRN.ValueString()},
		},
	}
	return result, diags
}
