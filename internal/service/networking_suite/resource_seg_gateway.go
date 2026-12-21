// Copyright 2016-2026 The terraform-provider-sakura Authors
// SPDX-License-Identifier: Apache-2.0

package networking_suite

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	nws_seg "github.com/sacloud/sacloud-sdk-go/api/networking-suite-seg"
	v1 "github.com/sacloud/sacloud-sdk-go/api/networking-suite-seg/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/sacloud/sacloud-sdk-go/srn"
	"github.com/sacloud/terraform-provider-sakura/internal/common"
	sctypes "github.com/sacloud/terraform-provider-sakura/internal/types"
)

type segGatewayResource struct {
	client *common.APIClient
}

var (
	_ resource.Resource                = &segGatewayResource{}
	_ resource.ResourceWithConfigure   = &segGatewayResource{}
	_ resource.ResourceWithImportState = &segGatewayResource{}
)

func NewSEGGatewayResource() resource.Resource {
	return &segGatewayResource{}
}

func (r *segGatewayResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_networking_suite_seg_gateway"
}

func (r *segGatewayResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	apiClient := common.GetApiClientFromProvider(req.ProviderData, &resp.Diagnostics)
	if apiClient == nil {
		return
	}
	r.client = apiClient
}

type segGatewayResourceModel struct {
	SRN            sctypes.SRN    `tfsdk:"srn"`
	Name           types.String   `tfsdk:"name"`
	Description    types.String   `tfsdk:"description"`
	Region         types.String   `tfsdk:"region"`
	SubnetGroupSRN sctypes.SRN    `tfsdk:"subnet_group_srn"`
	GatewayClass   types.String   `tfsdk:"gateway_class"`
	Status         types.String   `tfsdk:"status"`
	Zone           types.String   `tfsdk:"zone"`
	Timeouts       timeouts.Value `tfsdk:"timeouts"`
}

const segGatewayClassPrivateAccessP2P = "private_access_p2p"

func (r *segGatewayResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"srn":         common.SchemaResourceSRN("Networking Suite SEG Gateway"),
			"name":        common.SchemaResourceName("Networking Suite SEG Gateway"),
			"description": common.SchemaResourceDescription("Networking Suite SEG Gateway"),
			"zone":        common.SchemaResourceZone("Networking Suite SEG Gateway"),
			"region": schema.StringAttribute{
				Required:    true,
				Description: "The region code in which the gateway is created.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"subnet_group_srn": common.SchemaResourceSRNAttr("The SRN of the subnet group for this gateway.", true),
			"gateway_class": schema.StringAttribute{
				Required:    true,
				Description: "Gateway class. The supported value is private_access_p2p.",
				Validators: []validator.String{
					stringvalidator.OneOf(segGatewayClassPrivateAccessP2P),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "The gateway status.",
			},
			"timeouts": timeouts.Attributes(ctx, timeouts.Opts{
				Create: true, Update: true, Delete: true,
			}),
		},
		MarkdownDescription: "Manages a Networking Suite SEG Gateway. Import using `zone/srn` or `srn` (using the provider's default zone).",
	}
}

func (r *segGatewayResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importZonalSRN(ctx, req, resp, r.client)
}

func (r *segGatewayResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan segGatewayResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gatewayClass, err := expandSEGGatewayClass(plan.GatewayClass.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Create: Attribute Error", err.Error())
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

	op := nws_seg.NewGatewayOp(client)
	created, err := op.Create(ctx, v1.CreateGateway{
		Name:             plan.Name.ValueString(),
		Description:      expandSEGDescription(plan.Description),
		Region:           v1.RegionRef{Code: plan.Region.ValueString()},
		SubnetGroup:      v1.SakuraResourceNameRef{Srn: plan.SubnetGroupSRN.ValueString()},
		GatewayClassName: gatewayClass,
	})
	if err != nil {
		resp.Diagnostics.AddError("Create: API Error", fmt.Sprintf("failed to create networking suite SEG gateway: %s", err))
		return
	}

	if err := plan.updateState(created, zone); err != nil {
		resp.Diagnostics.AddError("Create: Attribute Error", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	created, err = waitForSEGGateway(ctx, op, created, 5*time.Second)
	if err != nil {
		resp.Diagnostics.AddError("Create: API Error", fmt.Sprintf("failed waiting for networking suite SEG gateway[%s] to be created: %s", plan.SRN.ValueString(), err))
	}
	if err := plan.updateState(created, zone); err != nil {
		resp.Diagnostics.AddError("Create: Attribute Error", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func waitForSEGGateway(ctx context.Context, op interface {
	Read(context.Context, srn.SRN) (*v1.ReadGateway, error)
}, gateway *v1.ReadGateway, pollInterval time.Duration) (*v1.ReadGateway, error) {
	id, err := srn.Parse(gateway.Srn)
	if err != nil {
		return nil, fmt.Errorf("failed to parse gateway SRN[%s]: %w", gateway.Srn, err)
	}

	for {
		switch gateway.Status {
		case v1.GatewayStatusGATEWAYSTATUSCREATED:
			return gateway, nil
		case v1.GatewayStatusGATEWAYSTATUSFAILED:
			return nil, fmt.Errorf("gateway[%s] entered failed status", gateway.Srn)
		case v1.GatewayStatusGATEWAYSTATUSCREATING:
		default:
			return nil, fmt.Errorf("gateway[%s] entered unexpected status %q", gateway.Srn, gateway.Status)
		}

		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("waiting for gateway[%s]: %w", gateway.Srn, ctx.Err())
		case <-time.After(pollInterval):
		}

		current, err := op.Read(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("failed to read gateway[%s]: %w", gateway.Srn, err)
		}
		gateway = current
	}
}

func (r *segGatewayResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state segGatewayResourceModel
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

	op := nws_seg.NewGatewayOp(client)
	found, err := op.Read(ctx, state.SRN.ValueSRN())
	if err != nil {
		if saclient.IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read: API Error", fmt.Sprintf("failed to read networking suite SEG gateway[%s]: %s", state.SRN.ValueString(), err))
		return
	}

	if err := state.updateState(found, zone); err != nil {
		resp.Diagnostics.AddError("Read: Attribute Error", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *segGatewayResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan segGatewayResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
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

	op := nws_seg.NewGatewayOp(client)
	updated, err := op.Update(ctx, plan.SRN.ValueSRN(), v1.UpdateGateway{
		Name:        plan.Name.ValueString(),
		Description: expandSEGDescription(plan.Description),
	})
	if err != nil {
		resp.Diagnostics.AddError("Update: API Error", fmt.Sprintf("failed to update networking suite SEG gateway[%s]: %s", plan.SRN.ValueString(), err))
		return
	}

	if err := plan.updateState(updated, zone); err != nil {
		resp.Diagnostics.AddError("Update: Attribute Error", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *segGatewayResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state segGatewayResourceModel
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

	op := nws_seg.NewGatewayOp(client)
	err = deleteSEGGateway(ctx, func(ctx context.Context) error {
		return op.Delete(ctx, state.SRN.ValueSRN())
	})
	if err != nil && !saclient.IsNotFoundError(err) {
		resp.Diagnostics.AddError("Delete: API Error", fmt.Sprintf("failed to delete networking suite SEG gateway[%s]: %s", state.SRN.ValueString(), err))
	}
}

func deleteSEGGateway(ctx context.Context, deleteGateway func(context.Context) error) error {
	const maxAttempts = 5
	for attempt := 1; ; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		err := deleteGateway(ctx)
		if err == nil || !isSEGGatewayInUseConflict(err) || attempt == maxAttempts {
			return err
		}

		tflog.Debug(ctx, "SEG gateway is in use, retrying delete", map[string]any{"attempt": attempt, "error": err.Error()})
		time.Sleep(5 * time.Second)
	}
}

func isSEGGatewayInUseConflict(err error) bool {
	if err == nil || !saclient.IsConflictError(err) {
		return false
	}

	var problemError *nws_seg.ProblemError
	errorCode := string(v1.ConflictProblemDetailsCodeNWSSEG4090003)
	return errors.As(err, &problemError) && problemError != nil && problemError.Code == errorCode
}

func (m *segGatewayResourceModel) updateState(gateway *v1.ReadGateway, zone string) error {
	gatewayClass, err := flattenSEGGatewayClass(gateway.GatewayClassName)
	if err != nil {
		return err
	}
	m.SRN = sctypes.SRNValue(gateway.Srn)
	m.Name = types.StringValue(gateway.Name)
	if description, ok := gateway.Description.Get(); ok {
		m.Description = types.StringValue(description)
	} else {
		m.Description = types.StringNull()
	}
	m.Region = types.StringValue(gateway.Region.Code)
	m.SubnetGroupSRN = sctypes.SRNValue(gateway.SubnetGroup.Srn)
	m.GatewayClass = types.StringValue(gatewayClass)
	m.Status = types.StringValue(string(gateway.Status))
	m.Zone = types.StringValue(zone)
	return nil
}

func expandSEGGatewayClass(class string) (v1.GatewayClass, error) {
	switch class {
	case segGatewayClassPrivateAccessP2P:
		return v1.GatewayClassGATEWAYCLASSSEGPRIVATEACCESSP2P, nil
	default:
		return "", fmt.Errorf("unsupported gateway class: %q", class)
	}
}

func flattenSEGGatewayClass(class v1.GatewayClass) (string, error) {
	switch class {
	case v1.GatewayClassGATEWAYCLASSSEGPRIVATEACCESSP2P:
		return segGatewayClassPrivateAccessP2P, nil
	default:
		return "", fmt.Errorf("unsupported gateway class returned by API: %q", class)
	}
}
func expandSEGDescription(description types.String) v1.OptString {
	if description.IsNull() || description.IsUnknown() {
		return v1.OptString{}
	}
	return v1.NewOptString(description.ValueString())
}
