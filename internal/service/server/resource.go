// Copyright 2016-2025 The terraform-provider-sakura Authors
// SPDX-License-Identifier: Apache-2.0

package server

import (
	"context"
	"fmt"
	"log"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/int32validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/sacloud/sacloud-sdk-go/api/iaas"
	"github.com/sacloud/sacloud-sdk-go/api/iaas/helper/power"
	iaastypes "github.com/sacloud/sacloud-sdk-go/api/iaas/types"
	networkingsuite "github.com/sacloud/sacloud-sdk-go/api/networking-suite"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	diskBuilder "github.com/sacloud/sacloud-sdk-go/service/iaas/disk/builder"
	serverBuilder "github.com/sacloud/sacloud-sdk-go/service/iaas/server/builder"
	"github.com/sacloud/sacloud-sdk-go/srn"
	"github.com/sacloud/terraform-provider-sakura/internal/common"
	"github.com/sacloud/terraform-provider-sakura/internal/common/utils"
	"github.com/sacloud/terraform-provider-sakura/internal/desc"
	sctypes "github.com/sacloud/terraform-provider-sakura/internal/types"
	sacloudvalidator "github.com/sacloud/terraform-provider-sakura/internal/validator"
)

type serverResource struct {
	client *common.APIClient
}

var (
	_ resource.Resource                = &serverResource{}
	_ resource.ResourceWithConfigure   = &serverResource{}
	_ resource.ResourceWithImportState = &serverResource{}
)

func NewServerResource() resource.Resource {
	return &serverResource{}
}

func (r *serverResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_server"
}

func (r *serverResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	apiclient := common.GetApiClientFromProvider(req.ProviderData, &resp.Diagnostics)
	if apiclient == nil {
		return
	}
	r.client = apiclient
}

type serverResourceModel struct {
	serverBaseModel
	UserData      types.String         `tfsdk:"user_data"`
	DiskEdit      *serverDiskEditModel `tfsdk:"disk_edit_parameter"`
	ForceShutdown types.Bool           `tfsdk:"force_shutdown"`
	Timeouts      timeouts.Value       `tfsdk:"timeouts"`
}

type serverDiskEditModel struct {
	Hostname            types.String                 `tfsdk:"hostname"`
	Password            types.String                 `tfsdk:"password"`
	PasswordWO          types.String                 `tfsdk:"password_wo"`
	PasswordWOVersion   types.Int32                  `tfsdk:"password_wo_version"`
	SSHKeyIDs           types.Set                    `tfsdk:"ssh_key_ids"`
	SSHKeys             types.Set                    `tfsdk:"ssh_keys"`
	DisablePwAuth       types.Bool                   `tfsdk:"disable_pw_auth"`
	EnableDHCP          types.Bool                   `tfsdk:"enable_dhcp"`
	ChangePartitionUUID types.Bool                   `tfsdk:"change_partition_uuid"`
	IPAddress           types.String                 `tfsdk:"ip_address"` // TODO: iptypes.IPv4Address `tfsdk:"ip_address"`
	Gateway             types.String                 `tfsdk:"gateway"`
	Netmask             types.Int32                  `tfsdk:"netmask"`
	Script              []*serverDiskEditScriptModel `tfsdk:"script"`
}

type serverDiskEditScriptModel struct {
	ID        types.String `tfsdk:"id"`
	APIKeyID  types.String `tfsdk:"api_key_id"`
	Variables types.Map    `tfsdk:"variables"`
}

func (r *serverResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id":          common.SchemaResourceId("Server"),
			"name":        common.SchemaResourceName("Server"),
			"description": common.SchemaResourceDescription("Server"),
			"tags":        common.SchemaResourceTags("Server"),
			"zone":        common.SchemaResourceZone("Server"),
			"icon_id":     common.SchemaResourceIconID("Server"),
			"core": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Default:     int64default.StaticInt64(1),
				Description: "The number of virtual CPUs",
			},
			"memory": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Default:     int64default.StaticInt64(1),
				Description: "The size of memory in GiB",
			},
			"gpu": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "The number of GPUs",
			},
			"gpu_model": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The model of gpu",
				PlanModifiers: []planmodifier.String{
					// gpu_modelはUpdate時のシャットダウン判定(IsNeedShutdown)で使われるため、Unknown時はStateの値を利用する
					// これをしないと""と"none"のような差分が出てしまい、不要な再起動が発生する
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"cpu_model": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The model of cpu",
				PlanModifiers: []planmodifier.String{
					// cpu_modelはUpdate時のシャットダウン判定(IsNeedShutdown)で使われるため、Unknown時はStateの値を利用する
					// これをしないと""と"uncategorized"のような差分が出てしまい、不要な再起動が発生する
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"commitment": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString(iaastypes.Commitments.Standard.String()),
				Description: desc.Sprintf("The policy of how to allocate virtual CPUs to the server. This must be one of [%s]", iaastypes.CommitmentStrings),
				Validators: []validator.String{
					stringvalidator.OneOf(iaastypes.CommitmentStrings...),
				},
			},
			"confidential_vm": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: "A flag indicating whether to use a confidential VM",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.RequiresReplaceIfConfigured(),
				},
			},
			"disks": schema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Description: "A list of disk id connected to the server",
				Validators: []validator.List{
					listvalidator.ValueStringsAre(sacloudvalidator.SakuraIDValidator()),
				},
			},
			"interface_driver": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString(iaastypes.InterfaceDrivers.VirtIO.String()),
				Description: desc.Sprintf("The driver name of network interface. This must be one of [%s]", iaastypes.InterfaceDriverStrings),
				Validators: []validator.String{
					stringvalidator.OneOf(iaastypes.InterfaceDriverStrings...),
				},
			},
			"network_interface": schema.ListNestedAttribute{
				Optional: true,
				Validators: []validator.List{
					listvalidator.SizeAtMost(10),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"srn": schema.StringAttribute{
							CustomType:  sctypes.SRNType,
							Computed:    true,
							Description: "The SRN of the Networking Suite interface connection when upstream is networking_suite_subnet, otherwise the SRN of the IaaS network interface",
						},
						"upstream": schema.StringAttribute{
							Required: true,
							Description: desc.Sprintf(
								"The upstream type or upstream switch id. This must be one of [%s]",
								[]string{"shared", "disconnect", "networking_suite_subnet", "<switch id>"},
							),
							Validators: []validator.String{
								// validateSakuraCloudServerNIC in v2. ここでしか使われていないのでStringFuncValidatorで実装
								sacloudvalidator.StringFuncValidator(func(v string) error {
									if v == "" || v == "shared" || v == "disconnect" || v == "networking_suite_subnet" {
										return nil
									}
									_, err := strconv.ParseInt(v, 10, 64)
									if err != nil {
										return fmt.Errorf("upstream must be SakuraCloud ID string(number only): %s", err)
									}

									return nil
								}),
							},
						},
						"subnet_srn": schema.StringAttribute{
							CustomType:  sctypes.SRNType,
							Optional:    true,
							Description: "The SRN of the Networking Suite Subnet. Required when upstream is networking_suite_subnet.",
						},
						"user_ip_address": schema.StringAttribute{
							//CustomType: iptypes.IPv4AddressType{},
							Optional:    true,
							Computed:    true,
							Description: "The IP address for only display. This value doesn't affect actual NIC settings",
							Validators: []validator.String{
								sacloudvalidator.IPAddressValidator(sacloudvalidator.IPv4),
							},
						},
						"packet_filter_id": schema.StringAttribute{
							Optional:    true,
							Description: "The id of the packet filter to attach to the network interface",
							Validators: []validator.String{
								sacloudvalidator.SakuraIDValidator(),
							},
						},
						"mac_address": schema.StringAttribute{
							Computed:    true,
							Description: "The MAC address",
						},
					},
				},
			},
			"cdrom_id": schema.StringAttribute{
				Optional:    true,
				Description: "The id of the CD-ROM to attach to the Server",
				Validators: []validator.String{
					sacloudvalidator.SakuraIDValidator(),
				},
			},
			"private_host_id": schema.StringAttribute{
				Optional:    true,
				Description: "The id of the PrivateHost which the Server is assigned",
				Validators: []validator.String{
					sacloudvalidator.SakuraIDValidator(),
				},
			},
			"private_host_name": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The name of the PrivateHost which the Server is assigned",
			},
			"user_data": schema.StringAttribute{
				Optional:    true,
				Description: desc.Sprintf("A string representing the user data used by cloud-init. %s", desc.Conflicts("disk_edit_parameter")),
				Validators: []validator.String{
					stringvalidator.ConflictsWith(path.MatchRelative().AtParent().AtName("disk_edit_parameter")),
				},
			},
			"disk_edit_parameter": schema.SingleNestedAttribute{
				Optional: true,
				Validators: []validator.Object{
					objectvalidator.ConflictsWith(path.MatchRelative().AtParent().AtName("user_data")),
				},
				Attributes: map[string]schema.Attribute{
					"hostname": schema.StringAttribute{
						Optional:    true,
						Description: desc.Sprintf("The hostname of the Server. %s", desc.Length(1, 64)),
						Validators: []validator.String{
							sacloudvalidator.HostnameValidator(),
						},
					},
					"password": schema.StringAttribute{
						Optional:    true,
						Sensitive:   true,
						Description: desc.Sprintf("The password of default user. %s. Use password_wo instead for newer deployments.", desc.Length(12, 128)),
						Validators: []validator.String{
							stringvalidator.LengthBetween(12, 128),
							stringvalidator.PreferWriteOnlyAttribute(path.MatchRoot("disk_edit_parameter").AtName("password_wo")),
							stringvalidator.ConflictsWith(path.MatchRelative().AtParent().AtName("password_wo")),
						},
					},
					"password_wo": schema.StringAttribute{
						Optional:    true,
						WriteOnly:   true,
						Description: desc.Sprintf("The password of default user. %s", desc.Length(12, 128)),
						Validators: []validator.String{
							stringvalidator.LengthBetween(12, 128),
							stringvalidator.ConflictsWith(path.MatchRelative().AtParent().AtName("password")),
							stringvalidator.AlsoRequires(path.MatchRelative().AtParent().AtName("password_wo_version")),
						},
					},
					"password_wo_version": schema.Int32Attribute{
						Optional:    true,
						Description: "The version of the password_wo field. This value must be greater than 0 when set. Increment this when changing password.",
						Validators: []validator.Int32{
							int32validator.AtLeast(1),
							int32validator.AlsoRequires(path.MatchRelative().AtParent().AtName("password_wo")),
						},
					},
					"ssh_key_ids": schema.SetAttribute{
						ElementType: types.StringType,
						Optional:    true,
						Description: "A set of the SSHKey id",
						Validators: []validator.Set{
							setvalidator.ValueStringsAre(sacloudvalidator.SakuraIDValidator()),
						},
					},
					"ssh_keys": schema.SetAttribute{
						ElementType: types.StringType,
						Optional:    true,
						Description: "A set of the SSHKey text",
					},
					"disable_pw_auth": schema.BoolAttribute{
						Optional:    true,
						Description: "The flag to disable password authentication",
					},
					"enable_dhcp": schema.BoolAttribute{
						Optional:    true,
						Description: "The flag to enable DHCP client",
					},
					"change_partition_uuid": schema.BoolAttribute{
						Optional:    true,
						Description: "The flag to change partition uuid",
					},
					"script": schema.ListNestedAttribute{
						Optional:    true,
						Description: "A list of the StartupScript",
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"id": schema.StringAttribute{
									Required:    true,
									Description: "The id of the script",
									Validators: []validator.String{
										sacloudvalidator.SakuraIDValidator(),
									},
								},
								"api_key_id": schema.StringAttribute{
									Optional:    true,
									Description: "The id of the API key to be injected into script when editing the disk",
									Validators: []validator.String{
										sacloudvalidator.SakuraIDValidator(),
									},
								},
								"variables": schema.MapAttribute{
									ElementType: types.StringType,
									Optional:    true,
									Description: "The value of the variable that be injected into script when editing the disk",
								},
							},
						},
					},
					"ip_address": schema.StringAttribute{
						//CustomType: iptypes.IPv4AddressType{},
						Optional:    true,
						Description: "The IP address to assign to the Server",
						Validators: []validator.String{
							sacloudvalidator.IPAddressValidator(sacloudvalidator.IPv4),
						},
					},
					"gateway": schema.StringAttribute{
						//CustomType: iptypes.IPv4AddressType{},
						Optional:    true,
						Description: "The gateway address used by the Server",
						Validators: []validator.String{
							sacloudvalidator.IPAddressValidator(sacloudvalidator.IPv4),
						},
					},
					"netmask": schema.Int32Attribute{
						Optional:    true,
						Description: "The bit length of the subnet to assign to the Server",
					},
				},
			},
			"ip_address": schema.StringAttribute{
				//CustomType:  iptypes.IPAddressType{},
				Computed:    true,
				Description: "The IP address assigned to the Server",
				Validators: []validator.String{
					sacloudvalidator.IPAddressValidator(sacloudvalidator.Both),
				},
			},
			"gateway": schema.StringAttribute{
				//CustomType:  iptypes.IPAddressType{},
				Computed:    true,
				Description: "The IP address of the gateway used by Server",
				Validators: []validator.String{
					sacloudvalidator.IPAddressValidator(sacloudvalidator.Both),
				},
			},
			"network_address": schema.StringAttribute{
				//CustomType:  iptypes.IPAddressType{},
				Computed:    true,
				Description: "The network address which the `ip_address` belongs",
				Validators: []validator.String{
					sacloudvalidator.IPAddressValidator(sacloudvalidator.Both),
				},
			},
			"netmask": schema.Int32Attribute{
				Computed:    true,
				Description: "The bit length of the subnet assigned to the Server",
			},
			"dns_servers": schema.ListAttribute{
				ElementType: types.StringType,
				Computed:    true,
				Description: "A list of IP address of DNS server in the zone",
			},
			"hostname": schema.StringAttribute{
				Computed:    true,
				Description: "The hostname of the Server",
			},
			"force_shutdown": schema.BoolAttribute{
				Optional:    true,
				Description: "The flag to use force shutdown when need to reboot/shutdown while applying",
			},
			"timeouts": timeouts.Attributes(ctx, timeouts.Opts{
				Create: true, Update: true, Delete: true,
			}),
		},
		MarkdownDescription: "Manages a Server.\n\n" +
			"### Networking Suite failure recovery\n\n" +
			"If connecting a newly created server to a Networking Suite subnet fails, the server is deleted and creation fails. " +
			"If connecting after an update fails, the updated server is saved in state with null SRNs for missing connections. " +
			"The next apply retries the connections. A boot failure only produces a warning; boot the server manually.",
	}
}

func (r *serverResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *serverResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	var plan, state *serverResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if state == nil || plan == nil {
		return
	}
	for i, nic := range state.NetworkInterface {
		if nic.Upstream.ValueString() == networkingSuiteSubnetUpstream && nic.SRN.IsNull() && i < len(plan.NetworkInterface) &&
			plan.NetworkInterface[i].Upstream.ValueString() == networkingSuiteSubnetUpstream {
			resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("network_interface").AtListIndex(i).AtName("srn"), sctypes.SRNUnknown())...)
		}
	}

	// これらの属性が変更された時はリソースIDが変更されるので、PlanのIDをUnknownにしてconsistent errorを防ぐ
	if (plan.Core.ValueInt64() != state.Core.ValueInt64()) ||
		(plan.Memory.ValueInt64() != state.Memory.ValueInt64()) ||
		(plan.CPUModel.ValueString() != state.CPUModel.ValueString()) ||
		(plan.GPUModel.ValueString() != state.GPUModel.ValueString()) ||
		(plan.GPU.ValueInt64() != state.GPU.ValueInt64()) ||
		(plan.Commitment.ValueString() != state.Commitment.ValueString()) {
		resp.Plan.SetAttribute(ctx, path.Root("id"), types.StringUnknown())
	}
}

func (r *serverResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan, config serverResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := common.SetupTimeoutCreate(ctx, plan.Timeouts, common.Timeout20min)
	defer cancel()

	zone := common.GetZone(plan.Zone, r.client, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	builder, err := expandServerBuilder(ctx, r.client, zone, &plan, nil, &config)
	if err != nil {
		resp.Diagnostics.AddError("Create: Expand Error", fmt.Sprintf("failed to expand server builder: %s", err))
		return
	}
	if err := builder.Validate(ctx, zone); err != nil {
		resp.Diagnostics.AddError("Create: Validate Error", fmt.Sprintf("failed to validate server builder: %s", err))
		return
	}
	result, err := builder.Build(ctx, zone)
	if err != nil {
		resp.Diagnostics.AddError("Create: API Error", fmt.Sprintf("failed to create server: %s", err))
		return
	}
	server := getServer(ctx, r.client, zone, result.ServerID, &resp.State, &resp.Diagnostics)
	if server == nil {
		return
	}

	// Networking SuiteのNICは未接続・停止状態で作成し、接続が完了してから起動する。
	if hasNetworkingSuiteNIC(plan.NetworkInterface) {
		if err := createNetworkingSuiteConnections(ctx, r.client, zone, server, plan.NetworkInterface); err != nil {
			if de := deleteNetworkingSuiteConnections(ctx, r.client, zone, plan.NetworkInterface); de != nil {
				resp.Diagnostics.AddError("Create: Cleanup Error after Networking Suite Connection Failure", fmt.Sprintf("failed to remove Networking Suite connections for Server[%s]. Delete the remaining connections and server manually: %s", server.ID, de))
				return
			}
			if de := iaas.NewServerOp(r.client).Delete(ctx, zone, server.ID); de != nil {
				resp.Diagnostics.AddError("Create: Cleanup Error after Networking Suite Connection Failure", fmt.Sprintf("failed to delete Server[%s]. Delete it manually: %s", server.ID, de))
				return
			}
			resp.Diagnostics.AddError("Create: Networking Suite Connection Failure", fmt.Sprintf("failed to create Networking Suite connections for Server[%s]. %s", server.ID, err))
			return
		}
		if err := reconcileNetworkingSuitePacketFilters(ctx, iaas.NewInterfaceOp(r.client), zone, server, plan.NetworkInterface); err != nil {
			resp.Diagnostics.AddError("Create: Packet Filter Error", fmt.Sprintf("failed to configure packet filters for Server[%s]. Delete its Networking Suite connections and the server manually: %s", server.ID, err))
			return
		}
		if err := bootServer(ctx, r.client, zone, server.ID, plan.UserData.ValueString()); err != nil {
			resp.Diagnostics.AddWarning("Create: Boot Error", fmt.Sprintf("failed to boot Server[%s] after connecting Networking Suite interfaces. Boot it manually: %s", server.ID, err))
		}
	}

	resp.Diagnostics.Append(saveServerState(ctx, &resp.State, plan, server, zone, plan.NetworkInterface)...)
}

func (r *serverResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state serverResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	zone := common.GetZone(state.Zone, r.client, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	server := getServer(ctx, r.client, zone, common.ExpandSakuraCloudID(state.ID), &resp.State, &resp.Diagnostics)
	if server == nil {
		return
	}

	// 接続SRNはIaaS APIを優先し、サブネット情報はstateから補完する。
	preNICs := state.NetworkInterface
	state.updateState(server, zone)
	preserveNetworkingSuiteNICsForRead(state.NetworkInterface, preNICs)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *serverResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state, config serverResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	zone := common.GetZone(plan.Zone, r.client, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := common.SetupTimeoutUpdate(ctx, plan.Timeouts, common.Timeout20min)
	defer cancel()

	sid := state.ID.ValueString()
	common.SakuraMutexKV.Lock(sid)
	defer common.SakuraMutexKV.Unlock(sid)

	builder, err := expandServerBuilder(ctx, r.client, zone, &plan, &state, &config)
	if err != nil {
		resp.Diagnostics.AddError("Update: Expand Error", fmt.Sprintf("failed to expand server builder: %s", err))
		return
	}
	if err := builder.Validate(ctx, zone); err != nil {
		resp.Diagnostics.AddError("Update: Validate Error", fmt.Sprintf("failed to validate server builder: %s", err))
		return
	}
	// NIC構成の変更に加え、プラン変更でサーバーIDが変わる場合も接続を作り直す。
	networkingSuiteChanged := networkingSuiteConfigChanged(plan.NetworkInterface, state.NetworkInterface) ||
		(hasNetworkingSuiteNIC(plan.NetworkInterface) && plan.ID.IsUnknown())
	wasRunning := false
	// builderがNICを更新する前に、サーバーを停止して旧NICへの接続を解除する。
	if networkingSuiteChanged {
		serverOp := iaas.NewServerOp(r.client)
		currentServer := getServer(ctx, r.client, zone, common.ExpandSakuraCloudID(state.ID), &resp.State, &resp.Diagnostics)
		if currentServer == nil {
			return
		}
		wasRunning = currentServer.InstanceStatus.IsUp()
		if wasRunning {
			if err := power.ShutdownServer(ctx, serverOp, zone, currentServer.ID, plan.ForceShutdown.ValueBool()); err != nil {
				resp.Diagnostics.AddError("Update: Shutdown Error", fmt.Sprintf("failed to stop Server[%s] before changing Networking Suite connection: %s", currentServer.ID, err))
				return
			}
		}
		if err := deleteNetworkingSuiteConnections(ctx, r.client, zone, state.NetworkInterface); err != nil {
			resp.Diagnostics.AddError("Update: Networking Suite Error before server update", fmt.Sprintf("failed to delete Networking Suite connections: %s", err))
			return
		}
		// 削除時にSRNをnullにするのでそれを保存することで、以降のAPI呼び出してエラーになっても状態を維持して次のapplyで解決できるようになる。
		resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	// 特定条件下ではIDを変更させるためにModifyPlanでUnknownにしているため、その場合はstateのIDをセットしてUpdateを実行する
	if plan.ID.IsUnknown() {
		builder.ServerID = common.ExpandSakuraCloudID(state.ID)
	}
	result, err := builder.Update(ctx, zone)
	if err != nil {
		resp.Diagnostics.AddError("Update: API Error", fmt.Sprintf("failed to update Server[%s]: %s", sid, err))
		return
	}

	// planの更新でIDが変更される場合があるため、今後の処理で失敗しても問題ないようにIDをstateに反映しておく
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(result.ServerID.String()))...)
	server := getServer(ctx, r.client, zone, result.ServerID, nil, &resp.Diagnostics)
	if server == nil {
		return
	}

	if !networkingSuiteChanged {
		preserveNetworkingSuiteNICs(plan.NetworkInterface, state.NetworkInterface)
	}

	// NICの追加・削除やサーバープラン変更後のIDを使って、設定されたサブネットへ再接続する。
	if networkingSuiteChanged && hasNetworkingSuiteNIC(plan.NetworkInterface) {
		if err := createNetworkingSuiteConnections(ctx, r.client, zone, server, plan.NetworkInterface); err != nil {
			resp.Diagnostics.AddError("Update: Networking Suite Error", fmt.Sprintf("failed to create Networking Suite connections: %s", err))
			resp.Diagnostics.Append(saveServerState(ctx, &resp.State, plan, server, zone, plan.NetworkInterface)...)
			return
		}
	}
	// ビルダーではNetworking SuiteのNICをdisconnectedで扱いパケットフィルターも削除するので、再設定が必要。
	if hasNetworkingSuiteNIC(plan.NetworkInterface) {
		if err := reconcileNetworkingSuitePacketFilters(ctx, iaas.NewInterfaceOp(r.client), zone, server, plan.NetworkInterface); err != nil {
			resp.Diagnostics.AddError("Update: Packet Filter Error", fmt.Sprintf("failed to configure packet filters for Server[%s]: %s", server.ID, err))
			resp.Diagnostics.Append(saveServerState(ctx, &resp.State, plan, server, zone, plan.NetworkInterface)...)
			return
		}
	}
	// 接続変更前に起動していた場合だけ再起動し、元から停止していたサーバーは停止状態を保つ。
	if networkingSuiteChanged && wasRunning {
		if err := bootServer(ctx, r.client, zone, server.ID, expandServerUserData(&plan, &state)); err != nil {
			resp.Diagnostics.AddWarning("Update: Boot Error", fmt.Sprintf("failed to boot Server[%s] after connecting Networking Suite interfaces. Boot it manually: %s", server.ID, err))
		}
	}

	resp.Diagnostics.Append(saveServerState(ctx, &resp.State, plan, server, zone, plan.NetworkInterface)...)
}

func (r *serverResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state serverResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	zone := common.GetZone(state.Zone, r.client, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := common.SetupTimeoutDelete(ctx, state.Timeouts, common.Timeout20min)
	defer cancel()

	sid := state.ID.ValueString()
	common.SakuraMutexKV.Lock(sid)
	defer common.SakuraMutexKV.Unlock(sid)

	serverOp := iaas.NewServerOp(r.client)
	server := getServer(ctx, r.client, zone, common.SakuraCloudID(sid), &resp.State, &resp.Diagnostics)
	if server == nil {
		return
	}
	if server.InstanceStatus.IsUp() {
		if err := power.ShutdownServer(ctx, serverOp, zone, server.ID, state.ForceShutdown.ValueBool()); err != nil {
			resp.Diagnostics.AddError("Delete: API Error", fmt.Sprintf("failed to stop Server[%s]: %s", server.ID, err))
			return
		}
	}
	// サーバーの削除前に、stateで管理しているNetworking Suiteの接続を解除する。
	if err := deleteNetworkingSuiteConnections(ctx, r.client, zone, state.NetworkInterface); err != nil {
		resp.Diagnostics.AddError("Delete: Networking Suite Error", err.Error())
		return
	}

	if err := serverOp.Delete(ctx, zone, server.ID); err != nil {
		resp.Diagnostics.AddError("Delete: API Error", fmt.Sprintf("failed to delete Server[%s]: %s", server.ID, err))
		return
	}
}

func getServer(ctx context.Context, client *common.APIClient, zone string, id iaastypes.ID, state *tfsdk.State, diags *diag.Diagnostics) *iaas.Server {
	serverOp := iaas.NewServerOp(client)
	server, err := serverOp.Read(ctx, zone, id)
	if err != nil {
		if state != nil && iaas.IsNotFoundError(err) {
			state.RemoveResource(ctx)
			return nil
		}
		diags.AddError("API Read Error", fmt.Sprintf("failed to read Server[%s]: %s", id, err))
		return nil
	}

	return server
}

func saveServerState(ctx context.Context, target *tfsdk.State, model serverResourceModel, server *iaas.Server, zone string, actualNICs []serverNetworkInterfaceModel) diag.Diagnostics {
	model.updateState(server, zone)
	preserveNetworkingSuiteNICs(model.NetworkInterface, actualNICs)
	return target.Set(ctx, &model)
}

func expandServerBuilder(ctx context.Context, client *common.APIClient, zone string, plan, state, config *serverResourceModel) (*serverBuilder.Builder, error) {
	if err := validateNetworkingSuiteNICs(plan.NetworkInterface); err != nil {
		return nil, err
	}

	diskBuilders, err := expandServerDisks(ctx, client, zone, plan, state, config)
	if err != nil {
		return nil, err
	}
	return &serverBuilder.Builder{
		ServerID:        common.ExpandSakuraCloudID(plan.ID),
		Name:            plan.Name.ValueString(),
		CPU:             int(plan.Core.ValueInt64()),
		MemoryGB:        int(plan.Memory.ValueInt64()),
		GPU:             int(plan.GPU.ValueInt64()),
		GPUModel:        plan.GPUModel.ValueString(),
		CPUModel:        plan.CPUModel.ValueString(),
		Commitment:      iaastypes.ECommitment(plan.Commitment.ValueString()),
		ConfidentialVM:  plan.ConfidentialVM.ValueBool(),
		Generation:      iaastypes.PlanGenerations.Default,
		InterfaceDriver: iaastypes.EInterfaceDriver(plan.InterfaceDriver.ValueString()),
		Description:     plan.Description.ValueString(),
		IconID:          common.ExpandSakuraCloudID(plan.IconID),
		Tags:            common.TsetToStrings(plan.Tags),
		CDROMID:         common.ExpandSakuraCloudID(plan.CDROMID),
		PrivateHostID:   common.ExpandSakuraCloudID(plan.PrivateHostID),
		NIC:             expandServerNIC(plan),
		AdditionalNICs:  expandServerAdditionalNICs(plan),
		DiskBuilders:    diskBuilders,
		Client:          serverBuilder.NewBuildersAPIClient(client),
		ForceShutdown:   plan.ForceShutdown.ValueBool(),
		BootAfterCreate: !hasNetworkingSuiteNIC(plan.NetworkInterface), // Networking Suiteへの接続はbuilderの作成完了後に行うため、自動起動を抑止する。
		UserData:        expandServerUserData(plan, state),
	}, nil
}

func expandServerUserData(plan *serverResourceModel, state *serverResourceModel) string {
	if state == nil {
		return plan.UserData.ValueString()
	} else if !plan.UserData.Equal(state.UserData) {
		return plan.UserData.ValueString()
	}
	return ""
}

func expandServerDisks(ctx context.Context, client *common.APIClient, zone string, plan, state, config *serverResourceModel) ([]diskBuilder.Builder, error) {
	var builders []diskBuilder.Builder
	diskIDs := common.ExpandSakuraCloudIDsFromList(plan.Disks)
	diskOp := iaas.NewDiskOp(client)
	for i, diskID := range diskIDs {
		disk, err := diskOp.Read(ctx, zone, diskID)
		if err != nil {
			return nil, err
		}
		b := &diskBuilder.ConnectedDiskBuilder{
			ID:          diskID,
			Name:        disk.Name,
			Description: disk.Description,
			Tags:        disk.Tags,
			IconID:      disk.IconID,
			Connection:  disk.Connection,
			Client:      diskBuilder.NewBuildersAPIClient(client),
		}
		// set only when value was changed
		if i == 0 && isDiskEditParameterChanged(plan, state) {
			if plan.DiskEdit != nil {
				password := ""
				if !plan.DiskEdit.Password.IsNull() {
					password = plan.DiskEdit.Password.ValueString()
				} else if !config.DiskEdit.PasswordWO.IsNull() {
					password = config.DiskEdit.PasswordWO.ValueString()
				}
				de := plan.DiskEdit
				log.Printf("[INFO] disk_edit_parameter is specified for Disk[%s]", diskID)
				b.EditParameter = &diskBuilder.UnixEditRequest{
					HostName:            de.Hostname.ValueString(),
					Password:            password,
					DisablePWAuth:       de.DisablePwAuth.ValueBool(),
					EnableDHCP:          de.EnableDHCP.ValueBool(),
					ChangePartitionUUID: de.ChangePartitionUUID.ValueBool(),
					IPAddress:           de.IPAddress.ValueString(),
					NetworkMaskLen:      int(de.Netmask.ValueInt32()),
					DefaultRoute:        de.Gateway.ValueString(),
					SSHKeys:             common.TsetToStringsOrDefault(de.SSHKeys),
					SSHKeyIDs:           common.ExpandSakuraCloudIDs(de.SSHKeyIDs),
					Notes:               expandDiskEditScripts(de),
				}
			}
		}
		builders = append(builders, b)
	}
	return builders, nil
}

func expandDiskEditScripts(model *serverDiskEditModel) []*iaas.DiskEditNote {
	var scripts []*iaas.DiskEditNote
	if model.Script != nil {
		for _, script := range model.Script {
			scripts = append(scripts, &iaas.DiskEditNote{
				ID:        common.ExpandSakuraCloudID(script.ID),
				APIKeyID:  common.ExpandSakuraCloudID(script.APIKeyID),
				Variables: tmapToVariables(script.Variables),
			})
		}
	}
	return scripts
}

func tmapToVariables(d types.Map) map[string]interface{} {
	if d.IsNull() || d.IsUnknown() {
		return nil
	}

	kv := make(map[string]interface{})
	for k, v := range d.Elements() {
		if vStr, ok := v.(types.String); ok && !vStr.IsNull() && !vStr.IsUnknown() {
			kv[k] = vStr.ValueString()
		}
	}
	return kv
}

func expandServerNIC(model *serverResourceModel) serverBuilder.NICSettingHolder {
	nics := model.NetworkInterface
	if len(nics) == 0 {
		return nil
	}

	nic := nics[0]
	upstream := nic.Upstream.ValueString()
	switch upstream {
	case "", "shared":
		return &serverBuilder.SharedNICSetting{
			PacketFilterID: common.ExpandSakuraCloudID(nic.PacketFilterID),
		}
	case "disconnect", "networking_suite_subnet":
		// networking_suite_subnetの場合はdisconnect(未接続)でNICを作り、その後にNetworking Suiteへ接続して状態を上書きする
		return &serverBuilder.DisconnectedNICSetting{}
	default:
		return &serverBuilder.ConnectedNICSetting{
			SwitchID:         common.SakuraCloudID(upstream),
			PacketFilterID:   common.ExpandSakuraCloudID(nic.PacketFilterID),
			DisplayIPAddress: nic.UserIPAddress.ValueString(),
		}
	}
}

func expandServerAdditionalNICs(model *serverResourceModel) []serverBuilder.AdditionalNICSettingHolder {
	var results []serverBuilder.AdditionalNICSettingHolder

	nics := model.NetworkInterface
	if len(nics) < 2 {
		return results
	}

	for i, nic := range nics {
		if i == 0 {
			continue
		}
		upstream := nic.Upstream.ValueString()
		switch upstream {
		case "disconnect", "networking_suite_subnet": // See expandServerNIC for network_suite_subnet handling
			results = append(results, &serverBuilder.DisconnectedNICSetting{})
		default:
			results = append(results, &serverBuilder.ConnectedNICSetting{
				SwitchID:         common.SakuraCloudID(upstream),
				PacketFilterID:   common.ExpandSakuraCloudID(nic.PacketFilterID),
				DisplayIPAddress: nic.UserIPAddress.ValueString(),
			})
		}
	}

	return results
}

const networkingSuiteSubnetUpstream = "networking_suite_subnet"

func validateNetworkingSuiteNICs(nics []serverNetworkInterfaceModel) error {
	for i, nic := range nics {
		if nic.Upstream.ValueString() == networkingSuiteSubnetUpstream {
			if nic.SubnetSRN.IsNull() { // 他リソースを参照する場合はUnknownになるためNullだけチェック
				return fmt.Errorf("network_interface[%d].subnet_srn is required when upstream is %q", i, networkingSuiteSubnetUpstream)
			}
			continue
		}
		if utils.IsKnown(nic.SubnetSRN) {
			return fmt.Errorf("network_interface[%d].subnet_srn can only be set when upstream is %q", i, networkingSuiteSubnetUpstream)
		}
	}
	return nil
}

func hasNetworkingSuiteNIC(nics []serverNetworkInterfaceModel) bool {
	for _, nic := range nics {
		if nic.Upstream.ValueString() == networkingSuiteSubnetUpstream {
			return true
		}
	}
	return false
}

// Networking SuiteにまつわるNICの作り直しが必要な構成かどうかをチェック
func networkingSuiteConfigChanged(plan, state []serverNetworkInterfaceModel) bool {
	if !hasNetworkingSuiteNIC(plan) && !hasNetworkingSuiteNIC(state) {
		return false
	}
	if len(plan) != len(state) {
		return true
	}
	// 他のNICの接続先変更もbuilderの更新対象になるため、Networking Suiteの接続を一旦解除する。
	for i := range plan {
		planNWS := plan[i].Upstream.ValueString() == networkingSuiteSubnetUpstream
		stateNWS := state[i].Upstream.ValueString() == networkingSuiteSubnetUpstream
		if planNWS && stateNWS && state[i].SRN.IsNull() {
			return true
		}
		if plan[i].Upstream.ValueString() != state[i].Upstream.ValueString() {
			return true
		}
		if (planNWS || stateNWS) && !plan[i].SubnetSRN.Equal(state[i].SubnetSRN) {
			return true
		}
	}
	return false
}

func networkingSuiteInterfaceSRN(zone string, interfaceID iaastypes.ID) (srn.SRN, error) {
	return srn.Parse(fmt.Sprintf("srnv1:sakura-%s:sakura.iaas.interface:%s", zone, interfaceID.String()))
}

func reconcileNetworkingSuitePacketFilters(ctx context.Context, op iaas.InterfaceAPI, zone string, server *iaas.Server, nics []serverNetworkInterfaceModel) error {
	for i, nic := range nics {
		if nic.Upstream.ValueString() != networkingSuiteSubnetUpstream {
			continue
		}
		if i >= len(server.Interfaces) || server.Interfaces[i] == nil {
			return fmt.Errorf("network interface[%d] is missing from Server[%s]", i, server.ID)
		}
		iface := server.Interfaces[i]
		pfID := common.ExpandSakuraCloudID(nic.PacketFilterID)
		if iface.PacketFilterID == pfID {
			continue
		}
		if !iface.PacketFilterID.IsEmpty() {
			if err := op.DisconnectFromPacketFilter(ctx, zone, iface.ID); err != nil {
				return fmt.Errorf("failed to disconnect packet filter from interface[%s]: %w", iface.ID, err)
			}
			iface.PacketFilterID = 0
		}
		if !pfID.IsEmpty() {
			if err := op.ConnectToPacketFilter(ctx, zone, iface.ID, pfID); err != nil {
				return fmt.Errorf("failed to connect packet filter[%s] to interface[%s]: %w", pfID, iface.ID, err)
			}
			iface.PacketFilterID = pfID
		}
	}
	return nil
}

func createNetworkingSuiteConnections(ctx context.Context, client *common.APIClient, zone string, server *iaas.Server, nics []serverNetworkInterfaceModel) error {
	for i := range nics {
		if nics[i].Upstream.ValueString() == networkingSuiteSubnetUpstream {
			nics[i].SRN = sctypes.SRNNull()
		}
	}
	zonedClient, err := client.SaClient.DupWith(saclient.WithZone(zone))
	if err != nil {
		return fmt.Errorf("failed to configure networking suite API client for zone[%s]: %w", zone, err)
	}
	apiClient, err := networkingsuite.NewClient(zonedClient)
	if err != nil {
		return fmt.Errorf("failed to create networking suite API client: %w", err)
	}
	return connectNetworkingSuiteNICs(ctx, networkingsuite.NewInterfaceConnectionOp(apiClient), zone, server, nics)
}

func connectNetworkingSuiteNICs(ctx context.Context, op networkingsuite.InterfaceConnectionAPI, zone string, server *iaas.Server, nics []serverNetworkInterfaceModel) error {
	for i := range nics {
		if nics[i].Upstream.ValueString() != networkingSuiteSubnetUpstream {
			continue
		}
		if i >= len(server.Interfaces) || server.Interfaces[i] == nil {
			return fmt.Errorf("network interface[%d] is missing from Server[%s]", i, server.ID)
		}

		interfaceSRN, err := networkingSuiteInterfaceSRN(zone, server.Interfaces[i].ID)
		if err != nil {
			return fmt.Errorf("failed to build network interface SRN: %w", err)
		}
		created, err := op.Create(ctx, networkingsuite.CreateInterfaceConnectionParams{
			InterfaceSRN: interfaceSRN,
			SubnetSRN:    nics[i].SubnetSRN.ValueSRN(),
		})
		if err != nil {
			return fmt.Errorf("failed to connect interface[%s] to subnet[%s]: %w", interfaceSRN, nics[i].SubnetSRN.ValueString(), err)
		}
		// Networking Suiteの場合はNIC自身ではなくinterface-connectionのSRNを保持。切断で利用する
		nics[i].SRN = sctypes.SRNValue(created.SRN)
	}
	return nil
}

func deleteNetworkingSuiteConnections(ctx context.Context, client *common.APIClient, zone string, nics []serverNetworkInterfaceModel) error {
	if !hasNetworkingSuiteNIC(nics) {
		return nil
	}

	zonedClient, err := client.SaClient.DupWith(saclient.WithZone(zone))
	if err != nil {
		return fmt.Errorf("failed to configure networking suite API client for zone[%s]: %w", zone, err)
	}
	apiClient, err := networkingsuite.NewClient(zonedClient)
	if err != nil {
		return fmt.Errorf("failed to create networking suite API client: %w", err)
	}
	op := networkingsuite.NewInterfaceConnectionOp(apiClient)
	for i := range nics {
		if err := deleteNetworkingSuiteNIC(ctx, op, &nics[i]); err != nil {
			return err
		}
	}
	return nil
}

func deleteNetworkingSuiteNIC(ctx context.Context, op networkingsuite.InterfaceConnectionAPI, nic *serverNetworkInterfaceModel) error {
	if nic.Upstream.ValueString() != networkingSuiteSubnetUpstream || !utils.IsKnown(nic.SRN) {
		return nil
	}
	if err := op.Delete(ctx, nic.SRN.ValueSRN()); err != nil && !saclient.IsNotFoundError(err) {
		return fmt.Errorf("failed to disconnect interface connection[%s]: %w", nic.SRN.ValueString(), err)
	}
	nic.SRN = sctypes.SRNNull()
	return nil
}

// ReadではSRN/packet filterのAPI優先等に違いがあるため実装をわける
func preserveNetworkingSuiteNICsForRead(target []serverNetworkInterfaceModel, source []serverNetworkInterfaceModel) {
	for i := range target {
		if i >= len(source) || source[i].Upstream.ValueString() != networkingSuiteSubnetUpstream {
			continue
		}
		target[i].SubnetSRN = source[i].SubnetSRN
		if target[i].Upstream.ValueString() != networkingSuiteSubnetUpstream {
			target[i].Upstream = source[i].Upstream
			target[i].SRN = sctypes.SRNNull() // 接続がないのでnullにして再設定できるようにしておく
		}
	}
}

// Server NICの取得結果に設定・state側のNetworking Suite接続情報を補う。 networking suite以外のNICのSRNやAPIから取得したMACアドレスなどは上書きしない。
func preserveNetworkingSuiteNICs(target []serverNetworkInterfaceModel, source []serverNetworkInterfaceModel) {
	for i := range target {
		if i >= len(source) || source[i].Upstream.ValueString() != networkingSuiteSubnetUpstream {
			continue
		}
		target[i].Upstream = source[i].Upstream
		target[i].SubnetSRN = source[i].SubnetSRN
		target[i].SRN = source[i].SRN
	}
}

// 作成・更新後の接続情報を補ったNIC一覧をstate保存用に返す。
func mergeNetworkingSuiteNICState(target []serverNetworkInterfaceModel, source []serverNetworkInterfaceModel) []serverNetworkInterfaceModel {
	preserveNetworkingSuiteNICs(target, source)
	return target
}

func bootServer(ctx context.Context, client *common.APIClient, zone string, id iaastypes.ID, userData string) error {
	serverOp := iaas.NewServerOp(client)
	if userData == "" {
		return power.BootServer(ctx, serverOp, zone, id)
	}
	return power.BootServer(ctx, serverOp, zone, id, userData)
}

func isDiskEditParameterChanged(plan, state *serverResourceModel) bool {
	// CreateにおいてHasChangesは常にtrueなので、Stateがnilの場合は常にtrueを返す
	// https://developer.hashicorp.com/terraform/plugin/framework/migrating/benefits#expanded-access-to-configuration-plan-and-state-data
	if state == nil {
		return true
	} else {
		if common.HasChange(plan.NetworkInterface, state.NetworkInterface) && isUpstreamChanged(plan.NetworkInterface, state.NetworkInterface) {
			return true
		}
		newDisks := common.TlistToStrings(plan.Disks)
		oldDisks := common.TlistToStrings(state.Disks)
		if common.HasChange(newDisks, oldDisks) {
			return true
		}
		if common.HasChange(plan.DiskEdit, state.DiskEdit) {
			return true
		}
		return false
	}
}

func isUpstreamChanged(new, old []serverNetworkInterfaceModel) bool {
	oldIsNil := len(old) == 0
	newIsNil := len(new) == 0

	if oldIsNil && newIsNil {
		return false
	}
	if oldIsNil != newIsNil {
		return true
	}
	if len(old) != len(new) {
		return true
	}

	for i := range old {
		oldUpstream := old[i].Upstream.ValueString()
		newUpstream := new[i].Upstream.ValueString()
		if oldUpstream != newUpstream {
			return true
		}
	}

	return false
}
