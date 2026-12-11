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

type segServiceRouteDataSource struct {
	client *common.APIClient
}

var (
	_ datasource.DataSource              = &segServiceRouteDataSource{}
	_ datasource.DataSourceWithConfigure = &segServiceRouteDataSource{}
)

func NewSEGServiceRouteDataSource() datasource.DataSource {
	return &segServiceRouteDataSource{}
}

func (d *segServiceRouteDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_networking_suite_seg_service_route"
}

func (d *segServiceRouteDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = common.GetApiClientFromProvider(req.ProviderData, &resp.Diagnostics)
}

type segServiceRouteDataSourceModel struct {
	SRN        sctypes.SRN               `tfsdk:"srn"`
	Name       types.String              `tfsdk:"name"`
	GatewaySRN sctypes.SRN               `tfsdk:"gateway_srn"`
	Region     types.String              `tfsdk:"region"`
	Rule       *segServiceRouteRuleModel `tfsdk:"rule"`
	Zone       types.String              `tfsdk:"zone"`
}

func (d *segServiceRouteDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Get a Networking Suite SEG service route by SRN or name. If both are specified, the SRN takes precedence. Name searches require exactly one matching service route.",
		Attributes: map[string]schema.Attribute{
			"srn":         common.SchemaDataSourceSRN("Networking Suite SEG Service Route"),
			"name":        common.SchemaDataSourceName("Networking Suite SEG Service Route"),
			"gateway_srn": common.SchemaDataSourceSRN("The SRN of the gateway for this service route."),
			"region": schema.StringAttribute{
				Computed:    true,
				Description: "The region code of the service route.",
			},
			"rule": schema.SingleNestedAttribute{
				Computed:    true,
				Description: "The service route rule.",
				Attributes: map[string]schema.Attribute{
					"backend": schema.SingleNestedAttribute{
						Computed:    true,
						Description: "The destination backend.",
						Attributes: map[string]schema.Attribute{
							"service_access_profile_srn": common.SchemaDataSourceSRNAttr("The SRN of the service access profile used by this route."),
						},
					},
				},
			},
			"zone": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The zone used for the API endpoint (e.g. `is1c`, `tk1a`).",
			},
		},
	}
}

func (d *segServiceRouteDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data segServiceRouteDataSourceModel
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
	op := networkingsuiteseg.NewServiceRouteOp(client)
	var route *v1.ReadServiceRoute
	if utils.IsKnown(data.SRN) {
		route, err = op.Read(ctx, data.SRN.ValueSRN())
		if err != nil {
			resp.Diagnostics.AddError("Read: API Error", fmt.Sprintf("failed to read networking suite SEG service route[%s]: %s", data.SRN.ValueString(), err))
			return
		}
	} else {
		route, err = findSEGByName(ctx, data.Name.ValueString(), "service route", func(ctx context.Context, cursor string) ([]v1.ReadServiceRoute, string, error) {
			var params v1.ListServiceRoutesParams
			if cursor != "" {
				params.Cursor = v1.NewOptString(cursor)
			}
			if utils.IsKnown(data.GatewaySRN) {
				params.GatewaySrn = v1.NewOptString(data.GatewaySRN.ValueSRN().String())
			}
			page, err := op.List(ctx, params)
			if err != nil {
				return nil, "", err
			}
			next, _ := page.NextCursor.Get()
			return page.Items, next, nil
		}, func(route v1.ReadServiceRoute) string { return route.Name })
		if err != nil {
			resp.Diagnostics.AddError("Read: Search Error", err.Error())
			return
		}
	}

	data.SRN = sctypes.SRNValue(route.Srn)
	data.Name = types.StringValue(route.Name)
	data.GatewaySRN = sctypes.SRNValue(route.Gateway.Srn)
	data.Region = types.StringValue(route.Region.Code)
	data.Rule = &segServiceRouteRuleModel{Backend: &segServiceRouteBackendModel{
		ServiceAccessProfileSRN: sctypes.SRNValue(route.Rule.Backend.ServiceAccessProfile.Srn),
	}}
	data.Zone = types.StringValue(zone)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
