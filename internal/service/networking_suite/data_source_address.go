// Copyright 2016-2026 The terraform-provider-sakura Authors
// SPDX-License-Identifier: Apache-2.0

package networking_suite

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-nettypes/iptypes"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	networkingsuite "github.com/sacloud/sacloud-sdk-go/api/networking-suite"
	v1 "github.com/sacloud/sacloud-sdk-go/api/networking-suite/apis/v1"
	"github.com/sacloud/terraform-provider-sakura/internal/common"
	"github.com/sacloud/terraform-provider-sakura/internal/common/utils"
	"github.com/sacloud/terraform-provider-sakura/internal/desc"
	sctypes "github.com/sacloud/terraform-provider-sakura/internal/types"
)

type addressDataSource struct {
	client *common.APIClient
}

var (
	_ datasource.DataSource              = &addressDataSource{}
	_ datasource.DataSourceWithConfigure = &addressDataSource{}
)

func NewAddressDataSource() datasource.DataSource {
	return &addressDataSource{}
}

func (r *addressDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_networking_suite_address"
}

func (r *addressDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	r.client = common.GetApiClientFromProvider(req.ProviderData, &resp.Diagnostics)
}

type addressDataSourceModel struct {
	SRN         sctypes.SRN         `tfsdk:"srn"`
	SubnetSRN   sctypes.SRN         `tfsdk:"subnet_srn"`
	IPAddress   iptypes.IPv4Address `tfsdk:"ip_address"`
	AddressType types.String        `tfsdk:"address_type"`
	IPVersion   types.String        `tfsdk:"ip_version"`
}

func (r *addressDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Get a Networking Suite address by SRN or by IPv4 address and subnet SRN.",
		Attributes: map[string]schema.Attribute{
			"srn": common.SchemaDataSourceSRN("Networking Suite Address"),
			"subnet_srn": schema.StringAttribute{
				CustomType:  sctypes.SRNType,
				Optional:    true,
				Computed:    true,
				Description: "The subnet SRN. Required when searching by IP address.",
			},
			"ip_address": schema.StringAttribute{
				CustomType:  iptypes.IPv4AddressType{},
				Optional:    true,
				Computed:    true,
				Description: "The IPv4 address. Requires subnet_srn when used for lookup.",
			},
			"address_type": schema.StringAttribute{
				Computed:    true,
				Description: desc.Sprintf("The address type. This will be one of [%s]", []string{"EPHEMERAL_ADDRESS", "SERVICE_ENDPOINT_GATEWAY_ADDRESS"}),
			},
			"ip_version": schema.StringAttribute{
				Computed:    true,
				Description: desc.Sprintf("The IP version. This will be one of [%s]", []string{"IPv4"}),
			},
		},
	}
}

func (r *addressDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data addressDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var zone string
	switch {
	case utils.IsKnown(data.SRN):
		zone = common.GetZoneFromSRN(data.SRN.ValueSRN())
	case utils.IsKnown(data.IPAddress):
		if !utils.IsKnown(data.SubnetSRN) {
			resp.Diagnostics.AddError("Read: Attribute Error", "subnet_srn is required when searching by ip_address")
			return
		}
		zone = common.GetZoneFromSRN(data.SubnetSRN.ValueSRN())
	default:
		resp.Diagnostics.AddError("Read: Attribute Error", "either 'srn' or 'ip_address' must be specified")
		return
	}
	if zone == "" {
		resp.Diagnostics.AddError("Read: Attribute Error", "failed to get zone from SRN")
		return
	}
	client, err := createClient(zone, r.client)
	if err != nil {
		resp.Diagnostics.AddError("Read: API Client Error", fmt.Sprintf("failed to create networking suite API client: %s", err))
		return
	}

	op := networkingsuite.NewAddressesOp(client)
	var addr *v1.Address
	if utils.IsKnown(data.SRN) {
		addr, err = op.Read(ctx, data.SRN.ValueSRN())
		if err != nil {
			resp.Diagnostics.AddError("Read: API Error", fmt.Sprintf("failed to read address[%s]: %s", data.SRN.ValueString(), err))
			return
		}
	} else {
		list, listErr := op.List(ctx, networkingsuite.AddressesListParams{SubnetSRN: data.SubnetSRN.ValueSRN()})
		if listErr != nil {
			resp.Diagnostics.AddError("Read: API Error", fmt.Sprintf("failed to list addresses: %s", listErr))
			return
		}
		addr, err = filterAddressByIP(list, data.IPAddress.ValueString())
		if err != nil {
			resp.Diagnostics.AddError("Read: Search Error", err.Error())
			return
		}
	}

	data.SRN = sctypes.SRNValue(addr.SRN)
	data.SubnetSRN = sctypes.SRNValue(addr.Subnet.SRN)
	data.IPAddress = iptypes.NewIPv4AddressValue(addr.IPAddress)
	data.AddressType = types.StringValue(addr.AddressType)
	data.IPVersion = types.StringValue(addr.IPVersion)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func filterAddressByIP(addresses []v1.Address, ipAddress string) (*v1.Address, error) {
	var found *v1.Address
	for i := range addresses {
		if addresses[i].IPAddress != ipAddress {
			continue
		}
		if found != nil {
			return nil, fmt.Errorf("multiple addresses found with ip_address=%q", ipAddress)
		}
		found = &addresses[i]
	}
	if found == nil {
		return nil, fmt.Errorf("no address found with ip_address=%q", ipAddress)
	}
	return found, nil
}
