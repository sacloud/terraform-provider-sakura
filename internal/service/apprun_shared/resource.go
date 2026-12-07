// Copyright 2016-2025 The terraform-provider-sakura Authors
// SPDX-License-Identifier: Apache-2.0

package apprun_shared

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/int32validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/sacloud/sacloud-sdk-go/api/apprun"
	v1 "github.com/sacloud/sacloud-sdk-go/api/apprun/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/sacloud/terraform-provider-sakura/internal/common"
	"github.com/sacloud/terraform-provider-sakura/internal/common/utils"
	"github.com/sacloud/terraform-provider-sakura/internal/desc"
)

type apprunSharedResource struct {
	client *v1.Client
}

var (
	_ resource.Resource                   = &apprunSharedResource{}
	_ resource.ResourceWithConfigure      = &apprunSharedResource{}
	_ resource.ResourceWithImportState    = &apprunSharedResource{}
	_ resource.ResourceWithValidateConfig = &apprunSharedResource{}
)

func NewApprunSharedResource() resource.Resource {
	return &apprunSharedResource{}
}

func (r *apprunSharedResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_apprun_shared"
}

func (r *apprunSharedResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	apiclient := common.GetApiClientFromProvider(req.ProviderData, &resp.Diagnostics)
	if apiclient == nil {
		return
	}
	r.client = apiclient.AppRunClient
}

type apprunSharedResourceModel struct {
	apprunSharedBaseModel
	Traffics []apprunSharedTrafficsModel `tfsdk:"traffics"`
	Timeouts timeouts.Value              `tfsdk:"timeouts"`
}

type apprunSharedTrafficsModel struct {
	VersionIndex types.Int64 `tfsdk:"version_index"`
	Percent      types.Int32 `tfsdk:"percent"`
}

func (m apprunSharedTrafficsModel) AttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"version_index": types.Int64Type,
		"percent":       types.Int32Type,
	}
}

func (r *apprunSharedResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The UUID based ID of the AppRun Shared",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"resource_id": common.SchemaResourceId("AppRun Shared"),
			"name":        common.SchemaResourceName("AppRun Shared"),
			"timeout_seconds": schema.Int32Attribute{
				Required:    true,
				Description: "The time limit between accessing the AppRun Shared application's public URL, starting the instance, and receiving a response",
			},
			"port": schema.Int32Attribute{
				Required:    true,
				Description: "The port number where the AppRun Shared application listens for requests",
			},
			"min_scale": schema.Int32Attribute{
				Required:    true,
				Description: "The minimum number of scales for the entire AppRun Shared application",
			},
			"max_scale": schema.Int32Attribute{
				Required:    true,
				Description: "The maximum number of scales for the entire AppRun Shared application",
			},
			"components": schema.ListNestedAttribute{
				Required:    true,
				Description: "The AppRun Shared application component information",
				Validators: []validator.List{
					listvalidator.SizeAtLeast(1),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Required:    true,
							Description: "The component name",
							PlanModifiers: []planmodifier.String{
								stringplanmodifier.RequiresReplace(),
							},
						},
						"max_cpu": schema.StringAttribute{
							Required:    true,
							Description: desc.Sprintf("The maximum number of CPUs for a component. The values in the list must be in [%s]", apprun.ApplicationMaxCPUs),
							Validators: []validator.String{
								stringvalidator.OneOf(apprun.ApplicationMaxCPUs...),
							},
						},
						"max_memory": schema.StringAttribute{
							Required:    true,
							Description: desc.Sprintf("The maximum memory of component. The values in the list must be in [%s]", apprun.ApplicationMaxMemories),
							Validators: []validator.String{
								stringvalidator.OneOf(apprun.ApplicationMaxMemories...),
							},
						},
						"deploy_source": schema.SingleNestedAttribute{
							Required:    true,
							Description: "The sources that make up the component",
							Attributes: map[string]schema.Attribute{
								"container_registry": schema.SingleNestedAttribute{
									// API側は他のソースを将来的にサポートする可能性があるためOptionalになっているが、現状はcontainer_registryのみサポートしている。
									// Terraformでは設定エラーを早期に発見するためにRequiredにし、将来的に他のソースがサポートされた時に改めてOptionalにする
									// https://manual.sakura.ad.jp/api/cloud/apprun/#tag/アプリケーション/operation/postApplication
									Required:    true,
									Description: "Container registry settings",
									Attributes: map[string]schema.Attribute{
										"image": schema.StringAttribute{
											Required:    true,
											Description: "The container image name",
										},
										"server": schema.StringAttribute{
											Optional:    true,
											Computed:    true,
											Description: "The container registry server name",
										},
										"username": schema.StringAttribute{
											Optional:    true,
											Computed:    true,
											Description: "The container registry credentials",
											Validators: []validator.String{
												stringvalidator.LengthBetween(1, 63),
											},
										},
										"password": schema.StringAttribute{
											Optional:    true,
											Sensitive:   true,
											Description: "The container registry credentials. Use password_wo instead for newer deployments.",
											Validators: []validator.String{
												stringvalidator.LengthBetween(1, 63),
												stringvalidator.PreferWriteOnlyAttribute(path.MatchRoot("components").AtAnyListIndex().AtName("deploy_source").AtName("container_registry").AtName("password_wo")),
												stringvalidator.ConflictsWith(path.MatchRelative().AtParent().AtName("password_wo")),
											},
										},
										"password_wo": schema.StringAttribute{
											Optional:    true,
											WriteOnly:   true,
											Description: "The container registry credentials",
											Validators: []validator.String{
												stringvalidator.LengthBetween(1, 63),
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
									},
								},
							},
						},
						"env": schema.SetNestedAttribute{
							Optional:    true,
							Description: "The environment variables passed to components",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"key": schema.StringAttribute{
										Required:    true,
										Description: "The environment variable name",
									},
									"value": schema.StringAttribute{
										Required:    true,
										Sensitive:   true,
										Description: "environment variable value",
									},
								},
							},
						},
						"secret": schema.ListNestedAttribute{
							Optional:    true,
							Description: "The secrets passed to components",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"key": schema.StringAttribute{
										Required:    true,
										Description: "The secret name",
									},
									"value_wo": schema.StringAttribute{
										Required:    true,
										WriteOnly:   true,
										Description: "The secret value",
										Validators: []validator.String{
											stringvalidator.AlsoRequires(path.MatchRelative().AtParent().AtName("value_wo_version")),
										},
									},
									"value_wo_version": schema.Int32Attribute{
										Optional:    true,
										Description: "The version of the secret value. Increment this when changing value.",
										Validators: []validator.Int32{
											int32validator.AtLeast(1),
											int32validator.AlsoRequires(path.MatchRelative().AtParent().AtName("value_wo")),
										},
									},
								},
							},
						},
						"probe": schema.SingleNestedAttribute{
							Optional:    true,
							Description: "The component probe settings",
							Attributes: map[string]schema.Attribute{
								"http_get": schema.SingleNestedAttribute{
									Required:    true,
									Description: "HTTP probe settings",
									Attributes: map[string]schema.Attribute{
										"path": schema.StringAttribute{
											Required:    true,
											Description: "The path to access HTTP server to check probes",
										},
										"port": schema.Int32Attribute{
											Required:    true,
											Description: "The port number for accessing HTTP server and checking probes",
										},
										"headers": schema.SetNestedAttribute{
											Optional:    true,
											Description: "HTTP headers for probe",
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"name": schema.StringAttribute{
														Required:    true,
														Description: "The header field name",
													},
													"value": schema.StringAttribute{
														Required:    true,
														Description: "The header field value",
													},
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
			"traffics": schema.ListNestedAttribute{
				Optional:    true,
				Description: "The AppRun Shared application traffic",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"version_index": schema.Int64Attribute{
							Required:    true,
							Description: "The AppRun Shared application version index",
						},
						"percent": schema.Int32Attribute{
							Required:    true,
							Description: "The percentage of traffic dispersion",
						},
					},
				},
			},
			"packet_filter": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "The packet filter for the AppRun Shared application",
				Attributes: map[string]schema.Attribute{
					"enabled": schema.BoolAttribute{
						Required: true,
					},
					"settings": schema.ListNestedAttribute{
						Required:    true,
						Description: "The list of packet filter rule",
						Validators: []validator.List{
							listvalidator.SizeAtMost(5),
						},
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"from_ip": schema.StringAttribute{
									Required:    true,
									Description: "The source IP address of the rule",
								},
								"from_ip_prefix_length": schema.Int32Attribute{
									Required:    true,
									Description: "The prefix length (CIDR notation) of the from_ip address, indicating the network size",
								},
							},
						},
					},
				},
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "The AppRun Shared application status",
			},
			"public_url": schema.StringAttribute{
				Computed:    true,
				Description: "The public URL of the AppRun Shared application",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"timeouts": timeouts.Attributes(ctx, timeouts.Opts{
				Create: true, Update: true, Delete: true,
			}),
		},
		MarkdownDescription: "Manages an AppRun Shared Application(apprun_application in v2).",
	}
}

func (r *apprunSharedResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var components types.List
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("components"), &components)...)
	if resp.Diagnostics.HasError() || !utils.IsKnown(components) {
		return
	}

	var componentObjects []types.Object
	resp.Diagnostics.Append(components.ElementsAs(ctx, &componentObjects, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	for cIndex, component := range componentObjects {
		if !utils.IsKnown(component) {
			continue
		}

		componentPath := path.Root("components").AtListIndex(cIndex)
		var env types.Set
		var secretList types.List
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, componentPath.AtName("env"), &env)...)
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, componentPath.AtName("secret"), &secretList)...)
		if resp.Diagnostics.HasError() {
			return
		}
		if !utils.IsKnown(env) || !utils.IsKnown(secretList) {
			continue
		}

		var envs []apprunSharedComponentEnvModel
		resp.Diagnostics.Append(env.ElementsAs(ctx, &envs, true)...)
		if resp.Diagnostics.HasError() {
			return
		}
		keys := make(map[string]struct{}, len(envs))
		for _, env := range envs {
			if utils.IsKnown(env.Key) {
				keys[env.Key.ValueString()] = struct{}{}
			}
		}

		var secrets []apprunSharedComponentSecretModel
		resp.Diagnostics.Append(secretList.ElementsAs(ctx, &secrets, true)...)
		if resp.Diagnostics.HasError() {
			return
		}
		for i, secret := range secrets {
			if !utils.IsKnown(secret.Key) {
				continue
			}
			if _, ok := keys[secret.Key.ValueString()]; ok {
				resp.Diagnostics.AddAttributeError(
					path.Root("components").AtListIndex(cIndex).AtName("secret").AtListIndex(i).AtName("key"),
					"Duplicate env and secret key",
					fmt.Sprintf("The key %q is configured in both env and secret. The key must be unique across env and secret.", secret.Key.ValueString()),
				)
			}
		}
	}
}

func (r *apprunSharedResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *apprunSharedResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan, config apprunSharedResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := createUserIfNotExist(ctx, r.client); err != nil {
		resp.Diagnostics.AddError("Create: API Error", fmt.Sprintf("failed to create AppRun Shared user: %s", err))
		return
	}

	appOp := apprun.NewApplicationOp(r.client)
	params := v1.CreateApplicationBody{
		Name:           plan.Name.ValueString(),
		TimeoutSeconds: int(plan.TimeoutSeconds.ValueInt32()),
		Port:           int(plan.Port.ValueInt32()),
		MinScale:       int(plan.MinScale.ValueInt32()),
		MaxScale:       int(plan.MaxScale.ValueInt32()),
		Components:     expandApprunApplicationComponents(&plan, &config),
	}
	result, err := appOp.Create(ctx, &params)
	if err != nil {
		resp.Diagnostics.AddError("Create: API Error", fmt.Sprintf("failed to create AppRun Shared application: %s", err))
		return
	}

	pfOp := apprun.NewPacketFilterOp(r.client)
	if _, err := pfOp.Update(ctx, result.ID, expandApprunPacketFilter(&plan)); err != nil {
		resp.Diagnostics.AddError("Create: API Error", fmt.Sprintf("failed to update AppRun Shared's packet filter: %s", err))
		return
	}

	// 内部的にVersions/Traffics APIを利用してトラフィック分散の状態も変更する
	versions, err := getVersions(ctx, r.client, result.ID)
	if err != nil {
		resp.Diagnostics.AddError("Create: API Error", fmt.Sprintf("failed to get AppRun Shared's versions: %s", err))
		return
	}

	trafficOp := apprun.NewTrafficOp(r.client)
	traffics, err := expandApprunApplicationTraffics(&plan, versions)
	if err != nil {
		resp.Diagnostics.AddError("Create: Expand Traffics Error", fmt.Sprintf("failed to expand AppRun Shared's traffics: %s", err))
		return
	}

	_, err = trafficOp.Update(ctx, result.ID, traffics)
	if err != nil {
		resp.Diagnostics.AddError("Create: API Error", fmt.Sprintf("failed to update AppRun Shared's traffics: %s", err))
		return
	}

	if _, err := updateModel(ctx, &plan, r.client, result.ID); err != nil {
		resp.Diagnostics.AddError("Create: Terraform Error", fmt.Sprintf("failed to update AppRun Shared state: %s", err))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *apprunSharedResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state apprunSharedResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := createUserIfNotExist(ctx, r.client); err != nil {
		resp.Diagnostics.AddError("Read: API Error", fmt.Sprintf("failed to create AppRun Shared user: %s", err))
		return
	}

	if removeResource, err := updateModel(ctx, &state, r.client, state.ID.ValueString()); err != nil {
		if removeResource {
			resp.State.RemoveResource(ctx)
		}
		resp.Diagnostics.AddError("Read: Terraform Error", fmt.Sprintf("failed to update AppRun Shared state: %s", err))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *apprunSharedResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, config apprunSharedResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	appOp := apprun.NewApplicationOp(r.client)
	application, err := appOp.Read(ctx, plan.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Update: API Error", fmt.Errorf("failed to read AppRun Shared application: %s", err).Error())
		return
	}

	timeoutSeconds := int(plan.TimeoutSeconds.ValueInt32())
	port := int(plan.Port.ValueInt32())
	minScale := int(plan.MinScale.ValueInt32())
	maxScale := int(plan.MaxScale.ValueInt32())
	params := v1.PatchApplicationBody{
		TimeoutSeconds: v1.NewOptInt(timeoutSeconds),
		Port:           v1.NewOptInt(port),
		MinScale:       v1.NewOptInt(minScale),
		MaxScale:       v1.NewOptInt(maxScale),
		Components:     expandApprunApplicationComponentsForUpdate(&plan, &config),
	}
	result, err := appOp.Update(ctx, application.ID, &params)
	if err != nil {
		resp.Diagnostics.AddError("Update: API Error", fmt.Sprintf("failed to update AppRun Shared application: %s", err))
		return
	}

	pfOp := apprun.NewPacketFilterOp(r.client)
	if _, err := pfOp.Update(ctx, result.ID, expandApprunPacketFilter(&plan)); err != nil {
		resp.Diagnostics.AddError("Update: API Error", fmt.Sprintf("failed to update AppRun Shared's packet filter: %s", err))
		return
	}

	versions, err := getVersions(ctx, r.client, plan.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Update: API Error", fmt.Sprintf("failed to get AppRun Shared's versions: %s", err))
		return
	}

	trafficOp := apprun.NewTrafficOp(r.client)
	traffics, err := expandApprunApplicationTraffics(&plan, versions)
	if err != nil {
		resp.Diagnostics.AddError("Update: Expand Traffics Error", fmt.Sprintf("failed to expand AppRun Shared's traffics: %s", err))
		return
	}

	_, err = trafficOp.Update(ctx, plan.ID.ValueString(), traffics)
	if err != nil {
		resp.Diagnostics.AddError("Update: API Error", fmt.Sprintf("failed to update AppRun Shared's traffics: %s", err))
		return
	}

	if removeResource, err := updateModel(ctx, &plan, r.client, result.ID); err != nil {
		if removeResource {
			resp.State.RemoveResource(ctx)
		}
		resp.Diagnostics.AddError("Update: Terraform Error", fmt.Sprintf("failed to update AppRun Shared's state: %s", err))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *apprunSharedResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state apprunSharedResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	appOp := apprun.NewApplicationOp(r.client)
	application, err := appOp.Read(ctx, state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Delete: API Error", fmt.Sprintf("failed to read AppRun Shared application: %s", err))
		return
	}

	if err := appOp.Delete(ctx, application.ID); err != nil {
		resp.Diagnostics.AddError("Delete: API Error", fmt.Sprintf("failed to delete AppRun Shared application: %s", err))
		return
	}
}

func getVersions(ctx context.Context, client *v1.Client, applicationId string) ([]v1.HandlerListVersionsDataItem, error) {
	var versions []v1.HandlerListVersionsDataItem

	versionOp := apprun.NewVersionOp(client)

	pageNum := 1
	pageSize := 100
	for {
		vs, err := versionOp.List(ctx, applicationId, &v1.ListApplicationVersionsParams{
			PageNum:  v1.NewOptInt(pageNum),
			PageSize: v1.NewOptInt(pageSize),
		})
		if err != nil {
			return nil, err
		}
		if len(vs.Data) == 0 {
			break
		}

		versions = append(versions, vs.Data...)
		pageNum++
	}

	return versions, nil
}

// NOTE: AppRunは初回利用時に一度のみユーザーの作成を必要とする。
// SakuraCloud Providerでは明示的にユーザーの作成を行わず、CURD操作の開始時に暗黙的にユーザーの存在確認と作成を行う。
// ref. https://manual.sakura.ad.jp/sakura-apprun-api/spec.html#tag/%E3%83%A6%E3%83%BC%E3%82%B8%E3%83%A3
func createUserIfNotExist(ctx context.Context, client *v1.Client) error {
	userOp := apprun.NewUserOp(client)
	_, err := userOp.Read(ctx)

	if saclient.IsNotFoundError(err) {
		_, err = userOp.Create(ctx)
	}

	return err
}

func updateModel(ctx context.Context, model *apprunSharedResourceModel, client *v1.Client, id string) (bool, error) {
	appOp := apprun.NewApplicationOp(client)
	application, err := appOp.Read(ctx, id)
	if err != nil {
		if saclient.IsNotFoundError(err) {
			return true, nil
		}
		return false, fmt.Errorf("failed to read AppRun Shared application: %s", err)
	}

	versions, err := getVersions(ctx, client, id)
	if err != nil {
		return false, fmt.Errorf("failed to get AppRun Shared's versions: %s", err)
	}

	trafficOp := apprun.NewTrafficOp(client)
	traffics, err := trafficOp.List(ctx, id)
	if err != nil {
		return false, fmt.Errorf("failed to read AppRun Shared's traffics: %s", err)
	}

	pfOp := apprun.NewPacketFilterOp(client)
	pf, err := pfOp.Read(ctx, application.ID)
	if err != nil {
		return false, fmt.Errorf("failed to read AppRun Shared's packet filter: %s", err)
	}

	model.updateState(application, pf, false)
	model.Traffics = flattenApprunApplicationTraffics(traffics.Data, versions)
	return false, nil
}

func expandApprunApplicationComponentsForUpdate(model, config *apprunSharedResourceModel) []v1.PatchApplicationBodyComponentsItem {
	var components []v1.PatchApplicationBodyComponentsItem
	for i, component := range model.Components {
		cr := component.DeploySource.ContainerRegistry
		containerRegistry := v1.PatchApplicationBodyComponentsItemDeploySourceContainerRegistry{
			Image: cr.Image.ValueString(),
		}
		if !cr.Server.IsNull() && !cr.Server.IsUnknown() {
			containerRegistry.Server = v1.NewOptNilString(cr.Server.ValueString())
		}
		if !cr.Username.IsNull() && !cr.Username.IsUnknown() {
			containerRegistry.Username = v1.NewOptNilString(cr.Username.ValueString())
		}
		password := config.Components[i].DeploySource.ContainerRegistry.PasswordWO.ValueString()
		if password == "" {
			password = cr.Password.ValueString()
		}
		if password != "" {
			containerRegistry.Password = v1.NewOptNilString(password)
		}

		envParam := v1.NewOptNilRequestEnv([]v1.RequestEnvItem{})
		if utils.IsKnown(component.Env) {
			envModel := make([]apprunSharedComponentEnvModel, 0, len(component.Env.Elements()))
			_ = component.Env.ElementsAs(context.Background(), &envModel, false)
			if len(envModel) > 0 {
				env := make(v1.RequestEnv, 0, len(envModel))
				for _, e := range envModel {
					key := e.Key.ValueString()
					value := e.Value.ValueString()
					env = append(env, v1.RequestEnvItem{Key: key, Value: value})
				}
				envParam = v1.NewOptNilRequestEnv(env)
			}
		}

		probe := v1.OptNilPatchApplicationBodyComponentsItemProbe{}
		if !component.Probe.IsNull() && !component.Probe.IsUnknown() {
			var d apprunSharedProbeModel
			_ = component.Probe.As(context.Background(), &d, basetypes.ObjectAsOptions{})
			httpGet := v1.PatchApplicationBodyComponentsItemProbeHTTPGet{
				Path: d.HttpGet.Path.ValueString(),
				Port: int(d.HttpGet.Port.ValueInt32()),
			}

			if !d.HttpGet.Headers.IsNull() && !d.HttpGet.Headers.IsUnknown() {
				headersModel := make([]apprunSharedProbeHttpGetHeaderModel, 0, len(d.HttpGet.Headers.Elements()))
				_ = d.HttpGet.Headers.ElementsAs(context.Background(), &headersModel, false)
				var headers []v1.PatchApplicationBodyComponentsItemProbeHTTPGetHeadersItem
				for _, h := range headersModel {
					name := h.Name.ValueString()
					value := h.Value.ValueString()
					headers = append(headers, v1.PatchApplicationBodyComponentsItemProbeHTTPGetHeadersItem{
						Name:  v1.NewOptString(name),
						Value: v1.NewOptString(value),
					})
				}
				httpGet.Headers = headers
			}

			probe = v1.NewOptNilPatchApplicationBodyComponentsItemProbe(v1.PatchApplicationBodyComponentsItemProbe{
				HTTPGet: v1.NewOptNilPatchApplicationBodyComponentsItemProbeHTTPGet(httpGet),
			})
		}

		components = append(components, v1.PatchApplicationBodyComponentsItem{
			Name:      component.Name.ValueString(),
			MaxCPU:    v1.PatchApplicationBodyComponentsItemMaxCPU(component.MaxCpu.ValueString()),
			MaxMemory: v1.PatchApplicationBodyComponentsItemMaxMemory(component.MaxMemory.ValueString()),
			DeploySource: v1.PatchApplicationBodyComponentsItemDeploySource{
				ContainerRegistry: v1.NewOptPatchApplicationBodyComponentsItemDeploySourceContainerRegistry(containerRegistry),
			},
			Env:    envParam,
			Secret: expandApprunApplicationComponentSecretsForUpdate(component.Secret, config.Components[i].Secret),
			Probe:  probe,
		})
	}

	return components
}

func expandApprunApplicationComponents(model, config *apprunSharedResourceModel) []v1.CreateApplicationBodyComponentsItem {
	var components []v1.CreateApplicationBodyComponentsItem
	for i, component := range model.Components {
		cr := component.DeploySource.ContainerRegistry
		containerRegistry := v1.CreateApplicationBodyComponentsItemDeploySourceContainerRegistry{
			Image: cr.Image.ValueString(),
		}
		if !cr.Server.IsNull() && !cr.Server.IsUnknown() {
			containerRegistry.Server = v1.NewOptNilString(cr.Server.ValueString())
		}
		if !cr.Username.IsNull() && !cr.Username.IsUnknown() {
			containerRegistry.Username = v1.NewOptNilString(cr.Username.ValueString())
		}
		password := config.Components[i].DeploySource.ContainerRegistry.PasswordWO.ValueString()
		if password == "" {
			password = cr.Password.ValueString()
		}
		if password != "" {
			containerRegistry.Password = v1.NewOptNilString(password)
		}

		envModel := make([]apprunSharedComponentEnvModel, 0, len(component.Env.Elements()))
		_ = component.Env.ElementsAs(context.Background(), &envModel, false)
		envParam := v1.OptNilRequestEnv{}
		if len(envModel) > 0 {
			env := make(v1.RequestEnv, 0)
			for _, e := range envModel {
				key := e.Key.ValueString()
				value := e.Value.ValueString()
				env = append(env, v1.RequestEnvItem{Key: key, Value: value})
			}
			envParam = v1.NewOptNilRequestEnv(env)
		}

		probe := v1.OptNilCreateApplicationBodyComponentsItemProbe{}
		if !component.Probe.IsNull() && !component.Probe.IsUnknown() {
			var d apprunSharedProbeModel
			_ = component.Probe.As(context.Background(), &d, basetypes.ObjectAsOptions{})
			httpGet := v1.CreateApplicationBodyComponentsItemProbeHTTPGet{
				Path: d.HttpGet.Path.ValueString(),
				Port: int(d.HttpGet.Port.ValueInt32()),
			}

			if !d.HttpGet.Headers.IsNull() && !d.HttpGet.Headers.IsUnknown() {
				headersModel := make([]apprunSharedProbeHttpGetHeaderModel, 0, len(d.HttpGet.Headers.Elements()))
				_ = d.HttpGet.Headers.ElementsAs(context.Background(), &headersModel, false)
				var headers []v1.CreateApplicationBodyComponentsItemProbeHTTPGetHeadersItem
				for _, h := range headersModel {
					name := h.Name.ValueString()
					value := h.Value.ValueString()
					headers = append(headers, v1.CreateApplicationBodyComponentsItemProbeHTTPGetHeadersItem{
						Name:  v1.NewOptString(name),
						Value: v1.NewOptString(value),
					})
				}
				httpGet.Headers = headers
			}

			probe = v1.NewOptNilCreateApplicationBodyComponentsItemProbe(v1.CreateApplicationBodyComponentsItemProbe{
				HTTPGet: v1.NewOptNilCreateApplicationBodyComponentsItemProbeHTTPGet(httpGet),
			})
		}

		components = append(components, v1.CreateApplicationBodyComponentsItem{
			Name:      component.Name.ValueString(),
			MaxCPU:    v1.CreateApplicationBodyComponentsItemMaxCPU(component.MaxCpu.ValueString()),
			MaxMemory: v1.CreateApplicationBodyComponentsItemMaxMemory(component.MaxMemory.ValueString()),
			DeploySource: v1.CreateApplicationBodyComponentsItemDeploySource{
				ContainerRegistry: v1.NewOptCreateApplicationBodyComponentsItemDeploySourceContainerRegistry(containerRegistry),
			},
			Env:    envParam,
			Secret: expandApprunApplicationComponentSecrets(component.Secret, config.Components[i].Secret),
			Probe:  probe,
		})
	}

	return components
}

func expandApprunApplicationComponentSecretsForUpdate(secret, config types.List) v1.OptNilPatchApplicationBodyComponentsItemSecretItemArray {
	if secret.IsNull() || secret.IsUnknown() {
		return v1.NewOptNilPatchApplicationBodyComponentsItemSecretItemArray([]v1.PatchApplicationBodyComponentsItemSecretItem{})
	}

	var secretModel []apprunSharedComponentSecretModel
	_ = secret.ElementsAs(context.Background(), &secretModel, false)
	var configSecretModel []apprunSharedComponentSecretModel
	_ = config.ElementsAs(context.Background(), &configSecretModel, false)
	secrets := make([]v1.PatchApplicationBodyComponentsItemSecretItem, 0, len(secretModel))
	for index, item := range secretModel {
		secrets = append(secrets, v1.PatchApplicationBodyComponentsItemSecretItem{
			Key:   item.Key.ValueString(),
			Value: v1.NewOptString(configSecretModel[index].ValueWO.ValueString()),
		})
	}

	return v1.NewOptNilPatchApplicationBodyComponentsItemSecretItemArray(secrets)
}

func expandApprunApplicationComponentSecrets(secret, config types.List) v1.OptNilCreateApplicationBodyComponentsItemSecretItemArray {
	if secret.IsNull() || secret.IsUnknown() {
		return v1.OptNilCreateApplicationBodyComponentsItemSecretItemArray{}
	}

	var secretModel []apprunSharedComponentSecretModel
	_ = secret.ElementsAs(context.Background(), &secretModel, false)
	var configSecretModel []apprunSharedComponentSecretModel
	_ = config.ElementsAs(context.Background(), &configSecretModel, false)
	secrets := make([]v1.CreateApplicationBodyComponentsItemSecretItem, 0, len(secretModel))
	for index, item := range secretModel {
		secrets = append(secrets, v1.CreateApplicationBodyComponentsItemSecretItem{
			Key:   item.Key.ValueString(),
			Value: configSecretModel[index].ValueWO.ValueString(),
		})
	}

	return v1.NewOptNilCreateApplicationBodyComponentsItemSecretItemArray(secrets)
}

func expandApprunApplicationTraffics(model *apprunSharedResourceModel, versions []v1.HandlerListVersionsDataItem) (*v1.UpdateTrafficBody, error) {
	if len(model.Traffics) == 0 {
		body := v1.UpdateTrafficBody{
			v1.NewUpdateTrafficBodyItem0UpdateTrafficBodyItem(v1.UpdateTrafficBodyItem0{
				IsLatestVersion: true,
				Percent:         100,
			}),
		}
		return &body, nil
	}

	var traffics v1.UpdateTrafficBody
	for _, traffic := range model.Traffics {
		percent := int(traffic.Percent.ValueInt32())
		versionIndex := int(traffic.VersionIndex.ValueInt64())
		if len(versions) <= versionIndex {
			return nil, fmt.Errorf("index out of range, version_index: %d", versionIndex)
		}

		version := versions[versionIndex]
		traffics = append(traffics, v1.NewUpdateTrafficBodyItem1UpdateTrafficBodyItem(v1.UpdateTrafficBodyItem1{
			Percent:     percent,
			VersionName: version.Name,
		}))
	}

	return &traffics, nil
}

func expandApprunPacketFilter(model *apprunSharedResourceModel) *v1.PatchPacketFilterBody {
	ret := &v1.PatchPacketFilterBody{
		IsEnabled: v1.NewOptBool(false),
	}
	if model.PacketFilter != nil {
		enabled := model.PacketFilter.Enabled.ValueBool()
		var settings []v1.PatchPacketFilterBodySettingsItem
		for _, setting := range model.PacketFilter.Settings {
			settings = append(settings, v1.PatchPacketFilterBodySettingsItem{
				FromIP:             setting.FromIP.ValueString(),
				FromIPPrefixLength: int(setting.FromIPPrefixLength.ValueInt32()),
			})
		}

		ret.IsEnabled = v1.NewOptBool(enabled)
		ret.Settings = settings
	}
	return ret
}

func flattenApprunApplicationTraffics(traffics []v1.HandlerListTrafficDataItem, versions []v1.HandlerListVersionsDataItem) []apprunSharedTrafficsModel {
	if len(traffics) == 0 {
		return nil
	}

	var results []apprunSharedTrafficsModel
	for _, traffic := range traffics {
		if traffic.VersionName == "" {
			continue
		}
		for i, version := range versions {
			if traffic.VersionName == version.Name {
				results = append(results, apprunSharedTrafficsModel{
					VersionIndex: types.Int64Value(int64(i)),
					Percent:      types.Int32Value(int32(traffic.Percent)),
				})
				continue
			}
		}
	}
	return results
}
