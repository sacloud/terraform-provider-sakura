// Copyright 2016-2026 The terraform-provider-sakura Authors
// SPDX-License-Identifier: Apache-2.0

package networking_suite

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	nws_seg "github.com/sacloud/sacloud-sdk-go/api/networking-suite-seg"
	v1 "github.com/sacloud/sacloud-sdk-go/api/networking-suite-seg/apis/v1"
	"github.com/sacloud/terraform-provider-sakura/internal/common"
	"github.com/sacloud/terraform-provider-sakura/internal/common/utils"
	sctypes "github.com/sacloud/terraform-provider-sakura/internal/types"
)

type segGatewayDataSource struct {
	client *common.APIClient
}

var (
	_ datasource.DataSource              = &segGatewayDataSource{}
	_ datasource.DataSourceWithConfigure = &segGatewayDataSource{}
)

func NewSEGGatewayDataSource() datasource.DataSource {
	return &segGatewayDataSource{}
}

func (d *segGatewayDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_networking_suite_seg_gateway"
}

func (d *segGatewayDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = common.GetApiClientFromProvider(req.ProviderData, &resp.Diagnostics)
}

type segGatewayDataSourceModel struct {
	SRN            sctypes.SRN  `tfsdk:"srn"`
	Name           types.String `tfsdk:"name"`
	Description    types.String `tfsdk:"description"`
	Region         types.String `tfsdk:"region"`
	SubnetGroupSRN sctypes.SRN  `tfsdk:"subnet_group_srn"`
	GatewayClass   types.String `tfsdk:"gateway_class"`
	Status         types.String `tfsdk:"status"`
	Zone           types.String `tfsdk:"zone"`
}

func (d *segGatewayDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Get information of a Networking Suite SEG Gateway by SRN or name. If both are specified, the SRN takes precedence. Name searches require exactly one matching gateway.",
		Attributes: map[string]schema.Attribute{
			"srn":              common.SchemaDataSourceSRN("Networking Suite SEG Gateway"),
			"name":             common.SchemaDataSourceName("Networking Suite SEG Gateway"),
			"description":      common.SchemaDataSourceDescription("Networking Suite SEG Gateway"),
			"subnet_group_srn": common.SchemaDataSourceSRNAttr("The SRN of the subnet group for this gateway."),
			"region": schema.StringAttribute{
				Computed:    true,
				Description: "The region code in which the gateway is created.",
			},
			"gateway_class": schema.StringAttribute{
				Computed:    true,
				Description: "The gateway class, such as private_access_p2p.",
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "The gateway status.",
			},
			"zone": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The zone used for the API endpoint (e.g. `is1c`, `tk1a`).",
			},
		},
	}
}

func (d *segGatewayDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data segGatewayDataSourceModel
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

	op := nws_seg.NewGatewayOp(client)
	var gateway *v1.ReadGateway
	if utils.IsKnown(data.SRN) {
		gateway, err = op.Read(ctx, data.SRN.ValueSRN())
		if err != nil {
			resp.Diagnostics.AddError("Read: API Error", fmt.Sprintf("failed to read networking suite SEG gateway[%s]: %s", data.SRN.ValueString(), err))
			return
		}
	} else {
		gateway, err = findSEGGatewayByName(ctx, op, data.Name.ValueString())
		if err != nil {
			resp.Diagnostics.AddError("Read: Search Error", err.Error())
			return
		}
	}

	gatewayClass, err := flattenSEGGatewayClass(gateway.GatewayClassName)
	if err != nil {
		resp.Diagnostics.AddError("Read: Gateway Class Error", err.Error())
		return
	}
	data.SRN = sctypes.SRNValue(gateway.Srn)
	data.Name = types.StringValue(gateway.Name)
	if description, ok := gateway.Description.Get(); ok {
		data.Description = types.StringValue(description)
	} else {
		data.Description = types.StringNull()
	}
	data.Region = types.StringValue(gateway.Region.Code)
	data.SubnetGroupSRN = sctypes.SRNValue(gateway.SubnetGroup.Srn)
	data.GatewayClass = types.StringValue(gatewayClass)
	data.Status = types.StringValue(string(gateway.Status))
	data.Zone = types.StringValue(zone)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func findSEGGatewayByName(ctx context.Context, op interface {
	List(context.Context, v1.ListGatewaysParams) (*v1.ListGatewaysResponse, error)
}, name string) (*v1.ReadGateway, error) {
	return findSEGByName(ctx, name, "gateway", func(ctx context.Context, cursor string) ([]v1.ReadGateway, string, error) {
		var params v1.ListGatewaysParams
		if cursor != "" {
			params.Cursor = v1.NewOptString(cursor)
		}
		page, err := op.List(ctx, params)
		if err != nil {
			return nil, "", err
		}
		next, _ := page.NextCursor.Get()
		return page.Items, next, nil
	}, func(gateway v1.ReadGateway) string { return gateway.Name })
}
