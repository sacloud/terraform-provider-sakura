// Copyright 2016-2026 The terraform-provider-sakura Authors
// SPDX-License-Identifier: Apache-2.0

package networking_suite

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	networkingsuiteseg "github.com/sacloud/sacloud-sdk-go/api/networking-suite-seg"
	v1 "github.com/sacloud/sacloud-sdk-go/api/networking-suite-seg/apis/v1"
	"github.com/sacloud/terraform-provider-sakura/internal/common"
	"github.com/sacloud/terraform-provider-sakura/internal/common/utils"
	sctypes "github.com/sacloud/terraform-provider-sakura/internal/types"
)

type segSubnetAssociationDataSource struct {
	client *common.APIClient
}

var (
	_ datasource.DataSource              = &segSubnetAssociationDataSource{}
	_ datasource.DataSourceWithConfigure = &segSubnetAssociationDataSource{}
)

func NewSEGSubnetAssociationDataSource() datasource.DataSource {
	return &segSubnetAssociationDataSource{}
}

func (d *segSubnetAssociationDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_networking_suite_seg_subnet_association"
}

func (d *segSubnetAssociationDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = common.GetApiClientFromProvider(req.ProviderData, &resp.Diagnostics)
}

type segSubnetAssociationDataSourceModel struct {
	SRN                    sctypes.SRN  `tfsdk:"srn"`
	Name                   types.String `tfsdk:"name"`
	GatewaySRN             sctypes.SRN  `tfsdk:"gateway_srn"`
	Zone                   types.String `tfsdk:"zone"`
	SubnetSRN              sctypes.SRN  `tfsdk:"subnet_srn"`
	AddressSRN             sctypes.SRN  `tfsdk:"address_srn"`
	Status                 types.String `tfsdk:"status"`
	ActiveServiceRouteSRNs types.List   `tfsdk:"active_service_route_srns"`
}

func (d *segSubnetAssociationDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Get a Networking Suite SEG subnet association by SRN or name. If both are specified, the SRN takes precedence. Name searches require exactly one matching subnet association.",
		Attributes: map[string]schema.Attribute{
			"srn":         common.SchemaDataSourceSRN("Networking Suite SEG Subnet Association"),
			"name":        common.SchemaDataSourceName("Networking Suite SEG Subnet Association"),
			"gateway_srn": common.SchemaDataSourceSRNAttr("The SRN of the gateway for this association."),
			"subnet_srn":  common.SchemaDataSourceSRNAttr("The SRN of the associated subnet."),
			"address_srn": common.SchemaDataSourceSRNAttr("The SRN of the endpoint address used by the association."),
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "The subnet association status.",
			},
			"active_service_route_srns": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "The SRNs of service routes active on this subnet association.",
			},
			"zone": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The zone of the subnet association. When specified, it is also used for the API endpoint (e.g. `is1c`, `tk1a`).",
			},
		},
	}
}

func (d *segSubnetAssociationDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data segSubnetAssociationDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !utils.IsKnown(data.SRN) && !utils.IsKnown(data.Name) {
		resp.Diagnostics.AddError("Read: Attribute Error", "either 'srn' or 'name' must be specified")
		return
	}
	zone := common.GetZone(data.Zone, d.client, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	client, err := createSEGClient(zone, d.client)
	if err != nil {
		resp.Diagnostics.AddError("Read: API Client Error", fmt.Sprintf("failed to create networking suite SEG API client: %s", err))
		return
	}
	op := networkingsuiteseg.NewSubnetAssociationOp(client)
	var association *v1.ReadSubnetAssociation
	if utils.IsKnown(data.SRN) {
		association, err = op.Read(ctx, data.SRN.ValueSRN())
		if err != nil {
			resp.Diagnostics.AddError("Read: API Error", fmt.Sprintf("failed to read networking suite SEG subnet association[%s]: %s", data.SRN.ValueString(), err))
			return
		}
	} else {
		association, err = findSEGByName(ctx, data.Name.ValueString(), "subnet association", func(ctx context.Context, cursor string) ([]v1.ReadSubnetAssociation, string, error) {
			var params v1.ListSubnetAssociationsParams
			if cursor != "" {
				params.Cursor = v1.NewOptString(cursor)
			}
			page, err := op.List(ctx, params)
			if err != nil {
				return nil, "", err
			}
			next, _ := page.NextCursor.Get()
			return page.Items, next, nil
		}, func(association v1.ReadSubnetAssociation) string { return association.Name })
		if err != nil {
			resp.Diagnostics.AddError("Read: Search Error", err.Error())
			return
		}
	}
	data.SRN = sctypes.SRNValue(association.Srn)
	data.Name = types.StringValue(association.Name)
	data.GatewaySRN = sctypes.SRNValue(association.Gateway.Srn)
	data.Zone = types.StringValue(association.Zone.Code)
	data.SubnetSRN = sctypes.SRNValue(association.Subnet.Srn)
	data.AddressSRN = sctypes.SRNValue(association.Address.Srn)
	data.Status = types.StringValue(string(association.Status))
	active := make([]string, len(association.ActiveServiceRoutes))
	for i, route := range association.ActiveServiceRoutes {
		active[i] = route.Srn
	}
	activeList, diags := types.ListValueFrom(ctx, types.StringType, active)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	data.ActiveServiceRouteSRNs = activeList
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
