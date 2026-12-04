// Copyright 2016-2026 The terraform-provider-sakura Authors
// SPDX-License-Identifier: Apache-2.0

package networking_suite

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-nettypes/iptypes"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	networkingsuite "github.com/sacloud/sacloud-sdk-go/api/networking-suite"
	v1 "github.com/sacloud/sacloud-sdk-go/api/networking-suite/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/sacloud/terraform-provider-sakura/internal/common"
	"github.com/sacloud/terraform-provider-sakura/internal/common/utils"
	"github.com/sacloud/terraform-provider-sakura/internal/desc"
	sctypes "github.com/sacloud/terraform-provider-sakura/internal/types"
)

type addressResource struct {
	client *common.APIClient
}

var (
	_ resource.Resource                = &addressResource{}
	_ resource.ResourceWithConfigure   = &addressResource{}
	_ resource.ResourceWithImportState = &addressResource{}
)

func NewAddressResource() resource.Resource {
	return &addressResource{}
}

func (r *addressResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_networking_suite_address"
}

func (r *addressResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = common.GetApiClientFromProvider(req.ProviderData, &resp.Diagnostics)
}

type addressResourceModel struct {
	SRN         sctypes.SRN         `tfsdk:"srn"`
	SubnetSRN   sctypes.SRN         `tfsdk:"subnet_srn"`
	IPAddress   iptypes.IPv4Address `tfsdk:"ip_address"`
	AddressType types.String        `tfsdk:"address_type"`
	IPVersion   types.String        `tfsdk:"ip_version"`
	Timeouts    timeouts.Value      `tfsdk:"timeouts"`
}

func (r *addressResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Networking Suite Address.",
		Attributes: map[string]schema.Attribute{
			"srn":        common.SchemaResourceSRN("Networking Suite Address"),
			"subnet_srn": common.SchemaResourceSRNAttr("The SRN of the subnet containing the address.", true),
			"ip_address": schema.StringAttribute{
				CustomType:  iptypes.IPv4AddressType{},
				Optional:    true,
				Computed:    true,
				Description: "The IPv4 address. If omitted, an available address is assigned automatically.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplaceIfConfigured(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"address_type": schema.StringAttribute{
				Computed:    true,
				Description: desc.Sprintf("The address type. This will be one of [%s]", []string{"SERVICE_ENDPOINT_GATEWAY_ADDRESS"}),
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"ip_version": schema.StringAttribute{
				Computed:    true,
				Description: desc.Sprintf("The IP version. This will be one of [%s]", []string{"IPv4"}),
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"timeouts": timeouts.Attributes(ctx, timeouts.Opts{
				Create: true, Delete: true,
			}),
		},
	}
}

func (r *addressResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("srn"), req, resp)
}

func (r *addressResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan addressResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := common.SetupTimeoutCreate(ctx, plan.Timeouts, common.Timeout5min)
	defer cancel()

	zone := common.GetZoneFromSRN(plan.SubnetSRN.ValueSRN())
	if zone == "" {
		resp.Diagnostics.AddError("Create: Attribute Error", fmt.Sprintf("failed to get zone from subnet SRN: %s", plan.SubnetSRN.ValueString()))
		return
	}
	client, err := createClient(zone, r.client)
	if err != nil {
		resp.Diagnostics.AddError("Create: API Client Error", fmt.Sprintf("failed to create networking suite API client: %s", err))
		return
	}

	ssrn := plan.SubnetSRN.ValueString()
	common.SakuraMutexKV.Lock(ssrn)
	defer common.SakuraMutexKV.Unlock(ssrn)

	var ipAddress *string
	if utils.IsKnown(plan.IPAddress) {
		ipAddress = plan.IPAddress.ValueStringPointer()
	}
	created, err := networkingsuite.NewAddressesOp(client).Create(ctx, networkingsuite.AddressCreateParams{
		SubnetSRN: plan.SubnetSRN.ValueSRN(),
		IPAddress: ipAddress,
	})
	if err != nil {
		resp.Diagnostics.AddError("Create: API Error", fmt.Sprintf("failed to create address: %s", err))
		return
	}

	plan.updateState(created)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *addressResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state addressResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	zone := common.GetZoneFromSRN(state.SRN.ValueSRN())
	if zone == "" {
		resp.Diagnostics.AddError("Read: Attribute Error", fmt.Sprintf("failed to get zone from address SRN: %s", state.SRN.ValueString()))
		return
	}
	client, err := createClient(zone, r.client)
	if err != nil {
		resp.Diagnostics.AddError("Read: API Client Error", fmt.Sprintf("failed to create networking suite API client: %s", err))
		return
	}

	addr, err := networkingsuite.NewAddressesOp(client).Read(ctx, state.SRN.ValueSRN())
	if err != nil {
		if saclient.IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read: API Error", fmt.Sprintf("failed to read address[%s]: %s", state.SRN.ValueString(), err))
		return
	}

	state.updateState(addr)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *addressResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError("Update Error", "Updating an address is not supported.")
}

func (r *addressResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state addressResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := common.SetupTimeoutDelete(ctx, state.Timeouts, common.Timeout5min)
	defer cancel()

	zone := common.GetZoneFromSRN(state.SRN.ValueSRN())
	if zone == "" {
		resp.Diagnostics.AddError("Delete: Attribute Error", fmt.Sprintf("failed to get zone from address SRN: %s", state.SRN.ValueString()))
		return
	}
	client, err := createClient(zone, r.client)
	if err != nil {
		resp.Diagnostics.AddError("Delete: API Client Error", fmt.Sprintf("failed to create networking suite API client: %s", err))
		return
	}

	if err := networkingsuite.NewAddressesOp(client).Delete(ctx, state.SRN.ValueSRN()); err != nil && !saclient.IsNotFoundError(err) {
		resp.Diagnostics.AddError("Delete: API Error", fmt.Sprintf("failed to delete address[%s]: %s", state.SRN.ValueString(), err))
	}
}

func (m *addressResourceModel) updateState(address *v1.Address) {
	m.SRN = sctypes.SRNValue(address.SRN)
	m.SubnetSRN = sctypes.SRNValue(address.Subnet.SRN)
	m.IPAddress = iptypes.NewIPv4AddressValue(address.IPAddress)
	m.AddressType = types.StringValue(address.AddressType)
	m.IPVersion = types.StringValue(address.IPVersion)
}
