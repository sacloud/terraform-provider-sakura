// Copyright 2016-2026 The terraform-provider-sakura Authors
// SPDX-License-Identifier: Apache-2.0

package networking_suite

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	networkingsuiteseg "github.com/sacloud/sacloud-sdk-go/api/networking-suite-seg"
	v1 "github.com/sacloud/sacloud-sdk-go/api/networking-suite-seg/apis/v1"
	"github.com/sacloud/terraform-provider-sakura/internal/common"
	sctypes "github.com/sacloud/terraform-provider-sakura/internal/types"
)

type segServiceAccessProfileDataSource struct {
	client *common.APIClient
}

var (
	_ datasource.DataSource              = &segServiceAccessProfileDataSource{}
	_ datasource.DataSourceWithConfigure = &segServiceAccessProfileDataSource{}
)

func NewSEGServiceAccessProfileDataSource() datasource.DataSource {
	return &segServiceAccessProfileDataSource{}
}

func (d *segServiceAccessProfileDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_networking_suite_seg_service_access_profile"
}

func (d *segServiceAccessProfileDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = common.GetApiClientFromProvider(req.ProviderData, &resp.Diagnostics)
}

type segServiceAccessProfileDataSourceModel struct {
	SRN            sctypes.SRN                                      `tfsdk:"srn"`
	Name           types.String                                     `tfsdk:"name"`
	Description    types.String                                     `tfsdk:"description"`
	Region         types.String                                     `tfsdk:"region"`
	AvailableZones types.List                                       `tfsdk:"available_zones"`
	GatewayClass   types.String                                     `tfsdk:"gateway_class"`
	Listeners      []segServiceAccessProfileListenerDataSourceModel `tfsdk:"listeners"`
	Zone           types.String                                     `tfsdk:"zone"`
}

type segServiceAccessProfileListenerDataSourceModel struct {
	HostnameTemplate types.String `tfsdk:"hostname_template"`
	Port             types.Int32  `tfsdk:"port"`
	Protocol         types.String `tfsdk:"protocol"`
}

func (d *segServiceAccessProfileDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"srn": common.SchemaDataSourceSRNAttr("The SRN of the service access profile."),
			"name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the Networking Suite SEG service access profile. Partial match is supported.",
			},
			"description": common.SchemaDataSourceDescription("Networking Suite SEG Service Access Profile"),
			"region": schema.StringAttribute{
				Computed:    true,
				Description: "The region code of the service access profile.",
			},
			"available_zones": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "The zone codes where this service access profile is available.",
			},
			"gateway_class": schema.StringAttribute{
				Computed:    true,
				Description: "The gateway class supported by this service access profile, such as private_access_p2p.",
			},
			"listeners": schema.ListNestedAttribute{
				Computed:    true,
				Description: "The listeners configured for this service access profile.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"hostname_template": schema.StringAttribute{
							Computed:    true,
							Description: "The hostname template of the listener destination.",
						},
						"port": schema.Int32Attribute{
							Computed:    true,
							Description: "The destination port of the listener.",
						},
						"protocol": schema.StringAttribute{
							Computed:    true,
							Description: "The connection protocol of the listener.",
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
		MarkdownDescription: "Get a Networking Suite SEG service access profile by name.",
	}
}

func (d *segServiceAccessProfileDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data segServiceAccessProfileDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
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
	profile, err := findSEGByName(ctx, data.Name.ValueString(), "service access profile", func(ctx context.Context, cursor string) ([]v1.ReadServiceAccessProfile, string, error) {
		var params v1.ListServiceAccessProfilesParams
		if cursor != "" {
			params.Cursor = v1.NewOptString(cursor)
		}
		page, err := op.ListServiceAccessProfiles(ctx, params)
		if err != nil {
			return nil, "", err
		}
		next, _ := page.NextCursor.Get()
		return page.Items, next, nil
	}, func(profile v1.ReadServiceAccessProfile, name string) bool {
		return strings.Contains(profile.Name, name)
	})
	if err != nil {
		resp.Diagnostics.AddError("Read: Search Error", err.Error())
		return
	}

	gatewayClass, err := flattenSEGGatewayClass(profile.GatewayClassName)
	if err != nil {
		resp.Diagnostics.AddError("Read: Gateway Class Error", err.Error())
		return
	}
	data.SRN = sctypes.SRNValue(profile.Srn)
	data.Name = types.StringValue(profile.Name)
	if description, ok := profile.Description.Get(); ok {
		data.Description = types.StringValue(description)
	} else {
		data.Description = types.StringNull()
	}
	data.Region = types.StringValue(profile.Region.Code)
	data.GatewayClass = types.StringValue(gatewayClass)
	data.Zone = types.StringValue(zone)
	data.AvailableZones = common.StringsToTlist(profile.AvailableZoneCodes)
	data.Listeners = make([]segServiceAccessProfileListenerDataSourceModel, len(profile.Listeners))
	for i, listener := range profile.Listeners {
		data.Listeners[i] = segServiceAccessProfileListenerDataSourceModel{
			HostnameTemplate: types.StringValue(listener.HostnameTemplate),
			Port:             types.Int32Value(listener.Port),
			Protocol:         types.StringValue(listener.Protocol),
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
