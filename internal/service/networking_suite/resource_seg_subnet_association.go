// Copyright 2016-2026 The terraform-provider-sakura Authors
// SPDX-License-Identifier: Apache-2.0

package networking_suite

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	networkingsuiteseg "github.com/sacloud/sacloud-sdk-go/api/networking-suite-seg"
	v1 "github.com/sacloud/sacloud-sdk-go/api/networking-suite-seg/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/sacloud/sacloud-sdk-go/srn"
	"github.com/sacloud/terraform-provider-sakura/internal/common"
	sctypes "github.com/sacloud/terraform-provider-sakura/internal/types"
)

type segSubnetAssociationResource struct {
	client *common.APIClient
}

var (
	_ resource.Resource                = &segSubnetAssociationResource{}
	_ resource.ResourceWithConfigure   = &segSubnetAssociationResource{}
	_ resource.ResourceWithImportState = &segSubnetAssociationResource{}
)

func NewSEGSubnetAssociationResource() resource.Resource {
	return &segSubnetAssociationResource{}
}

func (r *segSubnetAssociationResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_networking_suite_seg_subnet_association"
}

func (r *segSubnetAssociationResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	apiClient := common.GetApiClientFromProvider(req.ProviderData, &resp.Diagnostics)
	if apiClient == nil {
		return
	}
	r.client = apiClient
}

type segSubnetAssociationResourceModel struct {
	SRN                    sctypes.SRN    `tfsdk:"srn"`
	Name                   types.String   `tfsdk:"name"`
	GatewaySRN             sctypes.SRN    `tfsdk:"gateway_srn"`
	Zone                   types.String   `tfsdk:"zone"`
	SubnetSRN              sctypes.SRN    `tfsdk:"subnet_srn"`
	AddressSRN             sctypes.SRN    `tfsdk:"address_srn"`
	Status                 types.String   `tfsdk:"status"`
	ActiveServiceRouteSRNs types.List     `tfsdk:"active_service_route_srns"`
	Timeouts               timeouts.Value `tfsdk:"timeouts"`
}

func (r *segSubnetAssociationResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"srn":         common.SchemaResourceSRN("Networking Suite SEG Subnet Association"),
			"name":        common.SchemaResourceName("Networking Suite SEG Subnet Association"),
			"zone":        common.SchemaResourceZone("Networking Suite SEG Subnet Association"),
			"gateway_srn": common.SchemaResourceSRNAttr("The SRN of the gateway for this association.", true),
			"subnet_srn":  common.SchemaResourceSRNAttr("The SRN of the subnet to associate with the gateway.", true),
			"address_srn": common.SchemaResourceSRNAttr("The SRN of the endpoint address used by the association.", true),
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "The subnet association status.",
			},
			"active_service_route_srns": schema.ListAttribute{
				ElementType: types.StringType,
				Computed:    true,
				Description: "The SRNs of service routes active on this subnet association.",
			},
			"timeouts": timeouts.Attributes(ctx, timeouts.Opts{
				Create: true, Delete: true,
			}),
		},
		MarkdownDescription: "Manages a Networking Suite Service Endpoint Gateway subnet association. Import using `zone/srn` or `srn` (using the provider's default zone).",
	}
}

func (r *segSubnetAssociationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importZonalSRN(ctx, req, resp, r.client)
}

func (r *segSubnetAssociationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan segSubnetAssociationResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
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

	op := networkingsuiteseg.NewSubnetAssociationOp(client)
	created, err := op.Create(ctx, v1.CreateSubnetAssociation{
		Name:    plan.Name.ValueString(),
		Gateway: v1.SakuraResourceNameRef{Srn: plan.GatewaySRN.ValueString()},
		Zone:    v1.ZoneRef{Code: zone},
		Subnet:  v1.SakuraResourceNameRef{Srn: plan.SubnetSRN.ValueString()},
		Address: v1.SakuraResourceNameRef{Srn: plan.AddressSRN.ValueString()},
	})
	if err != nil {
		resp.Diagnostics.AddError("Create: API Error", fmt.Sprintf("failed to create networking suite SEG subnet association: %s", err))
		return
	}
	if created == nil {
		resp.Diagnostics.AddError("Create: API Error", "networking suite SEG subnet association creation returned an empty response")
		return
	}

	createdSRN := created.Srn
	created, err = waitForSEGSubnetAssociation(ctx, op, created)
	if created != nil {
		resp.Diagnostics.Append(plan.updateState(ctx, created, zone)...)
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	}
	if err != nil {
		resp.Diagnostics.AddError("Create: API Error", fmt.Sprintf("failed to wait for networking suite SEG subnet association[%s] creation or failure status: %s", createdSRN, err))
	}
}

func waitForSEGSubnetAssociation(ctx context.Context, op networkingsuiteseg.SubnetAssociationAPI, association *v1.ReadSubnetAssociation) (*v1.ReadSubnetAssociation, error) {
	waitCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	id, err := srn.Parse(association.Srn)
	if err != nil {
		return nil, fmt.Errorf("failed to parse subnet association SRN[%s]: %w", association.Srn, err)
	}

	for {
		switch association.Status {
		case v1.SubnetAssociationStatusSUBNETASSOCIATIONSTATUSCREATED:
			return association, nil
		case v1.SubnetAssociationStatusSUBNETASSOCIATIONSTATUSFAILED:
			return nil, fmt.Errorf("subnet association[%s] entered failed status", association.Srn)
		case v1.SubnetAssociationStatusSUBNETASSOCIATIONSTATUSCREATING:
		default:
			return nil, fmt.Errorf("subnet association[%s] entered unexpected status %q", association.Srn, association.Status)
		}

		select {
		case <-waitCtx.Done():
			return nil, fmt.Errorf("waiting for subnet association[%s]: %w", association.Srn, waitCtx.Err())
		case <-time.After(10 * time.Second):
		}

		association, err = op.Read(waitCtx, id)
		if err != nil {
			return nil, fmt.Errorf("failed to read subnet association[%s]: %w", id, err)
		}
	}
}

func (r *segSubnetAssociationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state segSubnetAssociationResourceModel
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

	op := networkingsuiteseg.NewSubnetAssociationOp(client)
	found, err := op.Read(ctx, state.SRN.ValueSRN())
	if err != nil {
		if saclient.IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read: API Error", fmt.Sprintf("failed to read networking suite SEG subnet association[%s]: %s", state.SRN.ValueString(), err))
		return
	}

	resp.Diagnostics.Append(state.updateState(ctx, found, zone)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *segSubnetAssociationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError("Update: Not Supported", "networking suite SEG subnet associations do not support updates")
}

func (r *segSubnetAssociationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state segSubnetAssociationResourceModel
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

	op := networkingsuiteseg.NewSubnetAssociationOp(client)
	if err := op.Delete(ctx, state.SRN.ValueSRN()); err != nil && !saclient.IsNotFoundError(err) {
		resp.Diagnostics.AddError("Delete: API Error", fmt.Sprintf("failed to delete networking suite SEG subnet association[%s]: %s", state.SRN.ValueString(), err))
	}
}

func (m *segSubnetAssociationResourceModel) updateState(ctx context.Context, association *v1.ReadSubnetAssociation, zone string) diag.Diagnostics {
	m.SRN = sctypes.SRNValue(association.Srn)
	m.Name = types.StringValue(association.Name)
	m.GatewaySRN = sctypes.SRNValue(association.Gateway.Srn)
	m.Zone = types.StringValue(zone)
	m.SubnetSRN = sctypes.SRNValue(association.Subnet.Srn)
	m.AddressSRN = sctypes.SRNValue(association.Address.Srn)
	m.Status = types.StringValue(string(association.Status))

	activeServiceRouteSRNs := make([]string, len(association.ActiveServiceRoutes))
	for i, serviceRoute := range association.ActiveServiceRoutes {
		activeServiceRouteSRNs[i] = serviceRoute.Srn
	}
	activeServiceRouteSRNsList, diagnostics := types.ListValueFrom(ctx, types.StringType, activeServiceRouteSRNs)
	m.ActiveServiceRouteSRNs = activeServiceRouteSRNsList
	return diagnostics
}
