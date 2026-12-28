// Copyright 2016-2026 The terraform-provider-sakura Authors
// SPDX-License-Identifier: Apache-2.0

package database_suite

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/boolvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/int32validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	dbsuite "github.com/sacloud/sacloud-sdk-go/api/database-suite-mysql"
	v1 "github.com/sacloud/sacloud-sdk-go/api/database-suite-mysql/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/sacloud/sacloud-sdk-go/srn"
	"github.com/sacloud/terraform-provider-sakura/internal/common"
	"github.com/sacloud/terraform-provider-sakura/internal/common/utils"
	sctypes "github.com/sacloud/terraform-provider-sakura/internal/types"
	sacloudvalidator "github.com/sacloud/terraform-provider-sakura/internal/validator"
)

type mysqlResource struct {
	client *common.APIClient
}

var (
	_ resource.Resource                = &mysqlResource{}
	_ resource.ResourceWithConfigure   = &mysqlResource{}
	_ resource.ResourceWithImportState = &mysqlResource{}
)

func NewMySQLResource() resource.Resource {
	return &mysqlResource{}
}

func (r *mysqlResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_database_suite_mysql_service"
}

func (r *mysqlResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = common.GetApiClientFromProvider(req.ProviderData, &resp.Diagnostics)
}

type mysqlResourceModel struct {
	SRN                 sctypes.SRN            `tfsdk:"srn"`
	Name                types.String           `tfsdk:"name"`
	EngineVersion       types.String           `tfsdk:"engine_version"`
	EngineVersionActual types.String           `tfsdk:"engine_version_actual"`
	InstanceType        types.String           `tfsdk:"instance_type"`
	Topology            types.String           `tfsdk:"topology"`
	User                types.String           `tfsdk:"user"`
	PasswordWO          types.String           `tfsdk:"password_wo"`
	PasswordWOVersion   types.Int32            `tfsdk:"password_wo_version"`
	Maintenance         *mysqlMaintenanceModel `tfsdk:"maintenance"`
	MonitoringSuite     types.Object           `tfsdk:"monitoring_suite"`
	DeletionProtection  types.Bool             `tfsdk:"deletion_protection"`
	Backup              types.Object           `tfsdk:"backup"`
	Port                types.Int64            `tfsdk:"port"`
	State               types.String           `tfsdk:"state"`
	CreatedAt           types.String           `tfsdk:"created_at"`
	Zone                types.String           `tfsdk:"zone"`
	Timeouts            timeouts.Value         `tfsdk:"timeouts"`
}

func (r *mysqlResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"srn": common.SchemaResourceSRN("Database Suite MySQL service"),
			"name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the Database Suite MySQL service.",
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 64),
					stringvalidator.RegexMatches(regexp.MustCompile(`^[\p{Zs}]*[^\p{Zs}\p{C}\p{Zl}\p{Zp}][^\p{C}\p{Zl}\p{Zp}]*$`), "must not be blank or contain control characters or line separators"),
				},
			},
			"engine_version": schema.StringAttribute{
				Required:    true,
				Description: "The MySQL version from the version catalog, in MAJOR.MINOR.PATCH format. Changing this forces replacement for now.",
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 16),
					stringvalidator.RegexMatches(regexp.MustCompile(`^[0-9]+\.[0-9]+(\.[0-9]+)?$`), "must be a MySQL version number"),
				},
				PlanModifiers: []planmodifier.String{
					// TODO: 将来的にはエンジンバージョンを変更した場合にはメンテナンスで更新が行われるようになるので、この制約は変更される
					stringplanmodifier.RequiresReplace(),
				},
			},
			"engine_version_actual": schema.StringAttribute{
				Computed:    true,
				Description: "The actual MySQL version in use, as reported by the API.",
			},
			"instance_type": schema.StringAttribute{
				Required:    true,
				Description: "The instance type from the catalog (e.g. `4core_8gb_100gb`). Changing this forces replacement.",
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 64),
					stringvalidator.RegexMatches(regexp.MustCompile(`^[0-9]+core_[0-9]+gb_[0-9]+gb$`), "must be in <cpu>core_<memory>gb_<disk>gb format"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"topology": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString("single"),
				Description: "The MySQL topology. Only `single` is supported.",
				Validators: []validator.String{
					stringvalidator.OneOf("single"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplaceIfConfigured(),
				},
			},
			"user": schema.StringAttribute{
				Required:    true,
				Description: "The database user name. Changing this forces replacement.",
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile(`^[a-z][a-z0-9_]{0,31}$`), "must start with a lowercase letter and contain up to 32 lowercase letters, digits or underscores"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"password_wo": schema.StringAttribute{
				Required:    true,
				WriteOnly:   true,
				Description: "The database password (12-128 printable ASCII characters).",
				Validators: []validator.String{
					sacloudvalidator.StringFuncValidator(func(value string) error {
						return v1.DbPassword(value).Validate()
					}).WithoutValue(),
					stringvalidator.AlsoRequires(path.MatchRelative().AtParent().AtName("password_wo_version")),
				},
			},
			"password_wo_version": schema.Int32Attribute{
				Required:    true,
				Description: "The version of password_wo. Must be at least 1. Increment this value to update the password.",
				Validators: []validator.Int32{
					int32validator.AtLeast(1),
					int32validator.AlsoRequires(path.MatchRelative().AtParent().AtName("password_wo")),
				},
			},
			"maintenance": schema.SingleNestedAttribute{
				Required:    true,
				Description: "The scheduled maintenance window in JST.",
				Attributes: map[string]schema.Attribute{
					"day_of_week": schema.StringAttribute{
						Required:    true,
						Description: "The maintenance day of week.",
						Validators: []validator.String{
							stringvalidator.OneOf(common.MapTo(v1.DayOfWeekMon.AllValues(), common.ToString)...),
						},
					},
					"start_time": schema.StringAttribute{
						Required:    true,
						Description: "The maintenance start time in JST, in HH:MM format at 30-minute intervals.",
						Validators: []validator.String{
							stringvalidator.RegexMatches(regexp.MustCompile(`^([01][0-9]|2[0-3]):(00|30)$`), "must be a time in HH:MM format at 30-minute intervals"),
						},
					},
				},
			},
			"monitoring_suite": schema.SingleNestedAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The Monitoring Suite integration settings. Currently only disabled is supported.",
				Attributes: map[string]schema.Attribute{
					"enabled": schema.BoolAttribute{
						Optional:    true,
						Computed:    true,
						Default:     booldefault.StaticBool(false),
						Description: "Whether Monitoring Suite integration is enabled. Currently only false is supported.",
						Validators: []validator.Bool{
							boolvalidator.Equals(false),
						},
					},
				},
			},
			"deletion_protection": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: "Whether deletion protection is enabled. Disable it before destroying the service. Defaults to false.",
			},
			"backup": schema.SingleNestedAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The automatic backup settings. Currently only disabled is supported.",
				Attributes: map[string]schema.Attribute{
					"enabled": schema.BoolAttribute{
						Optional:    true,
						Computed:    true,
						Default:     booldefault.StaticBool(false),
						Description: "Whether automatic backups are enabled. Currently only false is supported.",
						Validators: []validator.Bool{
							boolvalidator.Equals(false),
						},
					},
				},
			},
			"port": schema.Int64Attribute{
				Computed:    true,
				Description: "The TCP port used to connect to MySQL.",
			},
			"state": schema.StringAttribute{
				Computed:    true,
				Description: "The current service state.",
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "The service creation timestamp.",
			},
			"zone": common.SchemaResourceZone("Database Suite MySQL service"),
			"timeouts": timeouts.Attributes(ctx, timeouts.Opts{
				Create: true, Update: true, Delete: true,
			}),
		},
		MarkdownDescription: "Manages a Database Suite MySQL service.",
	}
}

func (r *mysqlResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if len(parts) == 1 {
		zone := common.GetZone(types.StringUnknown(), r.client, &resp.Diagnostics)
		parts = []string{zone, parts[0]}
	}
	if len(parts) != 2 || parts[0] == "" {
		resp.Diagnostics.AddError("Import: ID Format Error", "Expected import ID format: zone/srn or srn.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("zone"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("srn"), parts[1])...)
}

func (r *mysqlResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan mysqlResourceModel
	var password types.String
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("password_wo"), &password)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := common.SetupTimeoutCreate(ctx, plan.Timeouts, common.Timeout60min)
	defer cancel()

	zone := common.GetZone(plan.Zone, r.client, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := validateMySQLConfig(ctx, zone, r.client, &plan); err != nil {
		resp.Diagnostics.AddError("Create: Attribute Error", err.Error())
		return
	}

	api, operations, err := r.apis(zone)
	if err != nil {
		resp.Diagnostics.AddError("Create: API Client Error", err.Error())
		return
	}
	created, err := api.Create(ctx, plan.createRequest(password.ValueString()))
	if err != nil {
		resp.Diagnostics.AddError("Create: API Error", fmt.Sprintf("failed to create MySQL service: %s", err))
		return
	}
	if err := waitForMySQLOperation(ctx, operations, created.OperationSrn); err != nil {
		resp.Diagnostics.AddError("Create: API Error", fmt.Sprintf("failed to wait for MySQL service operation after creation. Check created instance[%s]: %s", created.ServiceSrn, err))
		return
	}

	createdSRN, err := srn.Parse(string(created.ServiceSrn))
	if err != nil {
		resp.Diagnostics.AddError("Create: Attribute Error", fmt.Sprintf("failed to parse created MySQL service SRN[%s]: %s", created.ServiceSrn, err))
		return
	}

	// Deletion protection cannot be enabled in the provision request.
	if plan.DeletionProtection.ValueBool() {
		_, err := api.PatchConfig(ctx, createdSRN, v1.ConfigChangeRequest{
			DeletionProtection: v1.NewOptBool(plan.DeletionProtection.ValueBool()),
		})
		if err != nil {
			resp.Diagnostics.AddError("Create: API Error", fmt.Sprintf("failed to configure MySQL service: %s", err))
			return
		}
	}

	found, err := api.Read(ctx, createdSRN)
	if err != nil {
		resp.Diagnostics.AddError("Create: API Error", fmt.Sprintf("failed to read MySQL service: %s", err))
		return
	}
	plan.updateState(found, zone)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *mysqlResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state mysqlResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	zone := common.GetZone(state.Zone, r.client, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	api, _, err := r.apis(zone)
	if err != nil {
		resp.Diagnostics.AddError("Read: API Client Error", err.Error())
		return
	}

	found, err := api.Read(ctx, state.SRN.ValueSRN())
	if err != nil {
		if saclient.IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read: API Error", fmt.Sprintf("failed to read MySQL service[%s]: %s", state.SRN.ValueString(), err))
		return
	}
	if found.State == v1.DbServiceStateDeleted {
		resp.State.RemoveResource(ctx)
		return
	}

	state.updateState(found, zone)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *mysqlResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state mysqlResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var password types.String
	passwordChanged := !plan.PasswordWOVersion.Equal(state.PasswordWOVersion)
	if passwordChanged {
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("password_wo"), &password)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}
	ctx, cancel := common.SetupTimeoutUpdate(ctx, plan.Timeouts, common.Timeout60min)
	defer cancel()

	zone := common.GetZone(plan.Zone, r.client, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := validateMySQLConfig(ctx, zone, r.client, &plan); err != nil {
		resp.Diagnostics.AddError("Update: Attribute Error", err.Error())
		return
	}

	api, operations, err := r.apis(zone)
	if err != nil {
		resp.Diagnostics.AddError("Update: API Client Error", err.Error())
		return
	}
	change, changed, err := plan.configChangeRequest(&state)
	if err != nil {
		resp.Diagnostics.AddError("Update: Terraform Error", fmt.Sprintf("failed to read MySQL service settings: %s", err))
		return
	}
	if changed {
		_, err := api.PatchConfig(ctx, plan.SRN.ValueSRN(), change)
		if err != nil {
			resp.Diagnostics.AddError("Update: API Error", fmt.Sprintf("failed to configure MySQL service: %s", err))
			return
		}
	}
	if passwordChanged {
		accepted, err := api.UpdatePassword(ctx, plan.SRN.ValueSRN(), v1.PasswordChangeRequest{
			Password: v1.DbPassword(password.ValueString()),
		})
		if err != nil {
			resp.Diagnostics.AddError("Update: API Error", fmt.Sprintf("failed to update MySQL password: %s", err))
			return
		}
		if err := waitForMySQLOperation(ctx, operations, accepted.OperationSrn); err != nil {
			resp.Diagnostics.AddError("Update: API Error", err.Error())
			return
		}
	}

	found, err := api.Read(ctx, plan.SRN.ValueSRN())
	if err != nil {
		resp.Diagnostics.AddError("Update: API Error", fmt.Sprintf("failed to read MySQL service: %s", err))
		return
	}
	plan.updateState(found, zone)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *mysqlResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state mysqlResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := common.SetupTimeoutDelete(ctx, state.Timeouts, common.Timeout60min)
	defer cancel()

	zone := common.GetZone(state.Zone, r.client, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	api, operations, err := r.apis(zone)
	if err != nil {
		resp.Diagnostics.AddError("Delete: API Client Error", err.Error())
		return
	}

	deleted, err := stopMySQLServiceBeforeDelete(ctx, api, operations, state.SRN.ValueSRN())
	if err != nil {
		resp.Diagnostics.AddError("Delete: API Error", fmt.Sprintf("failed to stop MySQL service[%s] before deletion: %s", state.SRN.ValueString(), err))
		return
	}
	if deleted {
		return
	}

	accepted, err := api.Delete(ctx, state.SRN.ValueSRN())
	if err != nil {
		if saclient.IsNotFoundError(err) {
			return
		}
		resp.Diagnostics.AddError("Delete: API Error", fmt.Sprintf("failed to delete MySQL service[%s]: %s", state.SRN.ValueString(), err))
		return
	}
	if err := waitForMySQLOperation(ctx, operations, accepted.OperationSrn); err != nil {
		resp.Diagnostics.AddError("Delete: API Error", err.Error())
	}
}

func stopMySQLServiceBeforeDelete(ctx context.Context, api dbsuite.DatabaseServiceAPI, operations dbsuite.OperationAPI, serviceSRN srn.SRN) (bool, error) {
	stopRequested := false
	for {
		service, err := api.Read(ctx, serviceSRN)
		if err != nil {
			if saclient.IsNotFoundError(err) {
				return true, nil
			}
			return false, fmt.Errorf("failed to read MySQL service[%s]: %w", serviceSRN, err)
		}
		if service == nil {
			return false, fmt.Errorf("read returned an empty MySQL service[%s]", serviceSRN)
		}

		switch service.State {
		case v1.DbServiceStateDeleted:
			return true, nil
		case v1.DbServiceStateStopped, v1.DbServiceStateFailed:
			return false, nil
		case v1.DbServiceStateRunning:
			if !stopRequested {
				accepted, err := api.Stop(ctx, serviceSRN)
				if err != nil {
					if saclient.IsNotFoundError(err) {
						return true, nil
					}
					return false, fmt.Errorf("failed to stop MySQL service[%s]: %w", serviceSRN, err)
				}
				if err := waitForMySQLOperation(ctx, operations, accepted.OperationSrn); err != nil {
					return false, err
				}
				stopRequested = true
				continue
			}
		case v1.DbServiceStateOperating, v1.DbServiceStateMaintaining:
		default:
			return false, fmt.Errorf("MySQL service[%s] has unexpected state %q before deletion", serviceSRN, service.State)
		}

		select {
		case <-ctx.Done():
			return false, fmt.Errorf("waiting for MySQL service[%s] to stop before deletion: %w", serviceSRN, ctx.Err())
		case <-time.After(5 * time.Second):
		}
	}
}

func (r *mysqlResource) apis(zone string) (dbsuite.DatabaseServiceAPI, dbsuite.OperationAPI, error) {
	dbClient, err := createMySQLClient(zone, r.client)
	if err != nil {
		return nil, nil, err
	}
	return dbsuite.NewDatabaseServiceOp(dbClient), dbsuite.NewOperationOp(dbClient), nil
}

func createMySQLClient(zone string, apiClient *common.APIClient) (*v1.Client, error) {
	client, err := apiClient.SaClient.DupWith(saclient.WithZone(zone))
	if err != nil {
		return nil, fmt.Errorf("failed to configure database suite API client: %w", err)
	}
	dbClient, err := dbsuite.NewClient(client)
	if err != nil {
		return nil, fmt.Errorf("failed to create database suite API client: %w", err)
	}
	return dbClient, nil
}

func validateMySQLConfig(ctx context.Context, zone string, client *common.APIClient, model *mysqlResourceModel) error {
	mysqlClient, err := createMySQLClient(zone, client)
	if err != nil {
		return fmt.Errorf("failed to create API client: %w", err)
	}
	catalog := dbsuite.NewCatalogOp(mysqlClient)

	dbVersions, err := catalog.ListDbVersions(ctx)
	if err != nil {
		return fmt.Errorf("failed to list DB versions: %w", err)
	} else {
		found := false
		for _, vers := range dbVersions {
			for _, v := range vers.Versions {
				if v.Version == model.EngineVersion.ValueString() {
					found = true
					break
				}
			}
		}
		if !found {
			availableVersions := make([]string, 0)
			for _, vers := range dbVersions {
				for _, v := range vers.Versions {
					availableVersions = append(availableVersions, v.Version)
				}
			}
			return fmt.Errorf("engine_version[%s] not found. Available versions: %v", model.EngineVersion.ValueString(), availableVersions)
		}
	}

	instanceTypes, err := catalog.ListInstanceTypes(ctx)
	if err != nil {
		return fmt.Errorf("failed to list instance types: %w", err)
	} else {
		found := false
		for _, t := range instanceTypes {
			if t.InstanceType == model.InstanceType.ValueString() {
				// TODO: Check the instance type is deprecated or not
				found = true
				break
			}
		}
		if !found {
			availableInstanceTypes := make([]string, 0)
			for _, t := range instanceTypes {
				availableInstanceTypes = append(availableInstanceTypes, t.InstanceType)
			}
			return fmt.Errorf("instance_type[%s] not found. Available instance types: %v", model.InstanceType.ValueString(), availableInstanceTypes)
		}
	}

	return nil
}

func (m *mysqlResourceModel) createRequest(password string) v1.ProvisionRequest {
	bb, _ := mysqlEnabledValue(m.Backup)
	req := v1.ProvisionRequest{
		Name: m.Name.ValueString(),
		Db: v1.ProvisionDatabase{
			EngineVersion: m.EngineVersion.ValueString(),
			InstanceType:  m.InstanceType.ValueString(),
			Topology:      v1.ProvisionDatabaseTopology(m.Topology.ValueString()),
			User:          m.User.ValueString(),
			Password:      v1.DbPassword(password),
		},
		Backup: v1.ProvisionBackup{
			Enabled: v1.ProvisionBackupEnabled(bb),
		},
		Maintenance: v1.ProvisionMaintenance{
			DayOfWeek: v1.DayOfWeek(m.Maintenance.DayOfWeek.ValueString()),
			StartTime: v1.HHMM(m.Maintenance.StartTime.ValueString()),
		},
	}
	if utils.IsKnown(m.MonitoringSuite) {
		msb, _ := mysqlEnabledValue(m.MonitoringSuite)
		req.MonitoringSuite = v1.NewOptProvisionMonitoringSuite(v1.ProvisionMonitoringSuite{
			Enabled: v1.NewOptProvisionMonitoringSuiteEnabled(v1.ProvisionMonitoringSuiteEnabled(msb)),
		})
	}
	return req
}

func (m *mysqlResourceModel) configChangeRequest(state *mysqlResourceModel) (v1.ConfigChangeRequest, bool, error) {
	var change v1.ConfigChangeRequest
	monitoringSuiteEnabled, err := mysqlEnabledValue(m.MonitoringSuite)
	if err != nil {
		return change, false, fmt.Errorf("failed to read planned Monitoring Suite settings: %w", err)
	}
	stateMonitoringSuiteEnabled, err := mysqlEnabledValue(state.MonitoringSuite)
	if err != nil {
		return change, false, fmt.Errorf("failed to read current Monitoring Suite settings: %w", err)
	}
	if !m.Name.Equal(state.Name) {
		change.Name = v1.NewOptString(m.Name.ValueString())
	}
	if !m.DeletionProtection.Equal(state.DeletionProtection) {
		change.DeletionProtection = v1.NewOptBool(m.DeletionProtection.ValueBool())
	}
	if monitoringSuiteEnabled != stateMonitoringSuiteEnabled {
		change.MonitoringSuite = v1.NewOptMonitoringSuiteUpdateRequest(v1.MonitoringSuiteUpdateRequest{
			Enabled: v1.NewOptMonitoringSuiteUpdateRequestEnabled(v1.MonitoringSuiteUpdateRequestEnabled(monitoringSuiteEnabled)),
		})
	}
	if state.Maintenance == nil || !m.Maintenance.DayOfWeek.Equal(state.Maintenance.DayOfWeek) ||
		!m.Maintenance.StartTime.Equal(state.Maintenance.StartTime) {
		change.Maintenance = v1.NewOptMaintenanceUpdateRequest(v1.MaintenanceUpdateRequest{
			DayOfWeek: v1.NewOptDayOfWeek(v1.DayOfWeek(m.Maintenance.DayOfWeek.ValueString())),
			StartTime: v1.NewOptHHMM(v1.HHMM(m.Maintenance.StartTime.ValueString())),
		})
	}
	return change, change.Name.IsSet() || change.DeletionProtection.IsSet() ||
		change.MonitoringSuite.IsSet() || change.Maintenance.IsSet(), nil
}

func (m *mysqlResourceModel) updateState(service *v1.DbService, zone string) {
	m.SRN = sctypes.SRNValue(string(service.ServiceSrn))
	m.Zone = types.StringValue(zone)
	m.Name = types.StringValue(service.Name)
	if !utils.IsKnown(m.EngineVersion) {
		m.EngineVersion = types.StringValue(service.Db.Version)
	}
	m.EngineVersionActual = types.StringValue(service.Db.Version)
	m.InstanceType = types.StringValue(service.Db.InstanceType)
	m.Topology = types.StringValue(string(service.Db.Topology))
	m.Maintenance = &mysqlMaintenanceModel{
		DayOfWeek: types.StringValue(string(service.Maintenance.DayOfWeek)),
		StartTime: types.StringValue(string(service.Maintenance.StartTime)),
	}
	m.MonitoringSuite = mysqlEnabledObject(service.MonitoringSuite.Enabled)
	m.DeletionProtection = types.BoolValue(service.DeletionProtection)
	m.Backup = mysqlEnabledObject(service.Backup.Enabled)
	m.Port = types.Int64Value(int64(service.Db.Port))
	m.State = types.StringValue(string(service.State))
	m.CreatedAt = types.StringValue(time.Time(service.CreatedAt).Format(time.RFC3339Nano))
}

func waitForMySQLOperation(ctx context.Context, api dbsuite.OperationAPI, operationSRN v1.SRN) error {
	id, err := srn.Parse(string(operationSRN))
	if err != nil {
		return fmt.Errorf("invalid MySQL operation SRN: %w", err)
	}
	for {
		op, err := api.Read(ctx, id)
		if err != nil {
			return fmt.Errorf("failed to read MySQL operation[%s]: %w", operationSRN, err)
		}
		state := string(op.State)
		switch state {
		case "succeeded":
			return nil
		case "failed", "cancelled":
			detail := ""
			if failure, ok := op.Error.Get(); ok {
				detail = failure.Message
			}
			return fmt.Errorf("MySQL %s operation[%s] %s: %s", op.Operation, operationSRN, state, detail)
		case "accepted", "running":
		default:
			return fmt.Errorf("MySQL %s operation[%s] has unexpected state %q", op.Operation, operationSRN, state)
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("waiting for MySQL %s operation[%s]: %w", op.Operation, operationSRN, ctx.Err())
		case <-time.After(5 * time.Second):
		}
	}
}
